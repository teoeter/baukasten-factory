// Package claudecli is an agent.Agent that runs one headless session of the
// Claude Code CLI per task. It uses the account the CLI is logged in with.
//
// The session reads its input as a stream of messages: the task is the
// first, and each prompt of a person is one more (ADR-0045). The CLI prints
// one result for each turn. A prompt that comes while the agent calls tools
// reaches the agent in the same turn, after those calls. A prompt that
// comes when a turn has ended starts a turn of its own.
package claudecli

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/teoeter/baukasten-factory/core/agent"
)

const defaultBin = "claude"

// Agent runs `claude -p` once per task.
type Agent struct {
	// Bin is the CLI to run. Empty means "claude" from PATH.
	Bin string

	// exec runs the CLI with stdin as its input and hands every line it
	// prints to line. Tests replace it; nil means run the real binary.
	exec func(ctx context.Context, bin string, args []string, dir string, stdin io.Reader, line func([]byte)) error
}

// cliInput is one message on the input of the CLI: the task, or a prompt of
// a person. The documentation of the Agent SDK gives this form.
type cliInput struct {
	Type    string `json:"type"`
	Message struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"message"`
	ParentToolUseID *string `json:"parent_tool_use_id"`
}

// cliResult holds the fields of the last line of the CLI's output that the
// agent reads.
type cliResult struct {
	Type              string   `json:"type"`
	Subtype           string   `json:"subtype"`
	IsError           bool     `json:"is_error"`
	Result            string   `json:"result"`
	SessionID         string   `json:"session_id"`
	TotalCostUSD      float64  `json:"total_cost_usd"`
	NumTurns          int      `json:"num_turns"`
	PermissionDenials []denial `json:"permission_denials"`
	// ModelUsage has one entry per model that the session used.
	ModelUsage map[string]json.RawMessage `json:"modelUsage"`
}

// denial is one tool call the session's permission rules refused.
type denial struct {
	ToolName string `json:"tool_name"`
	// ToolUseID is the id of the refused tool call in the stream.
	ToolUseID string `json:"tool_use_id"`
	ToolInput struct {
		Command  string `json:"command"`
		FilePath string `json:"file_path"`
	} `json:"tool_input"`
}

// maxDenied is how much of a refused command the record keeps.
const maxDenied = 120

// cliMessage holds the fields of an assistant line of the CLI's stream that
// the agent reads: the message and the tools it calls.
type cliMessage struct {
	// ParentToolUseID is set on a message of a subagent.
	ParentToolUseID string `json:"parent_tool_use_id"`
	Message         struct {
		Content []struct {
			Type string `json:"type"`
			ID   string `json:"id"`
			Name string `json:"name"`
			// Text is what the agent says, in a block of the type text.
			Text  string `json:"text"`
			Input struct {
				FilePath string `json:"file_path"`
				Command  string `json:"command"`
				Pattern  string `json:"pattern"`
			} `json:"input"`
		} `json:"content"`
	} `json:"message"`
}

// maxDetail is how much of a tool call's argument an activity keeps.
const maxDetail = 200

// maxOutput is how much of the output of a tool call a line of the console
// keeps (ADR-0038).
const maxOutput = 4000

// cliToolResults holds the fields of a user line of the CLI's stream that
// the agent reads: what the tools gave back.
type cliToolResults struct {
	// ParentToolUseID is set on a message inside a subagent.
	ParentToolUseID string `json:"parent_tool_use_id"`
	Message         struct {
		Content []struct {
			Type      string          `json:"type"`
			ToolUseID string          `json:"tool_use_id"`
			Content   json.RawMessage `json:"content"`
			IsError   bool            `json:"is_error"`
		} `json:"content"`
	} `json:"message"`
}

// text is what a tool gave back as text. The CLI writes it as one string or
// as a list of blocks, of which the text blocks count.
func text(raw json.RawMessage) string {
	var one string
	if json.Unmarshal(raw, &one) == nil {
		return one
	}
	var blocks []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &blocks) != nil {
		return ""
	}
	var parts []string
	for _, b := range blocks {
		if b.Type == "text" {
			parts = append(parts, b.Text)
		}
	}
	return strings.Join(parts, "\n")
}

// How far the answer to a prompt is.
const (
	// answered: no prompt waits for its answer.
	answered = iota
	// reaching: the agent has not got the prompt yet. It gets it with its
	// next request to the model, which follows the results of the tool
	// calls that run, or the end of the turn.
	reaching
	// answering: the next thing the agent says is its answer.
	answering
)

// session follows one stream of the CLI: it writes the task and the prompts
// to the input, reports the tool calls as they come, and keeps the results.
type session struct {
	workspace  string
	onActivity func(agent.Activity)
	onCall     func(agent.Call)
	onPrompt   func(agent.Prompt)
	onAnswer   func(agent.Answer)
	now        func() time.Time

	// in is the input of the CLI. closed is closed when in is: the session
	// takes no more input then.
	in     io.WriteCloser
	closed chan struct{}
	once   sync.Once

	// mu guards what follows, and keeps two callbacks from running at the
	// same time: the lines come from one goroutine and the prompts from
	// another.
	mu sync.Mutex
	// open are the tool calls that have no result yet, oldest first.
	open []agent.Call
	// idle says the last turn has ended and no other has begun.
	idle bool
	// answer is how far the answer to the newest prompt is.
	answer int

	turns   int
	first   []byte // the first line, to say what came when no result did
	results []cliResult
	hasLine bool
}

// write puts one message on the input of the CLI. It reports false when the
// session takes no more input.
func (s *session) write(text string) bool {
	msg := cliInput{Type: "user"}
	msg.Message.Role, msg.Message.Content = "user", text
	raw, err := json.Marshal(msg)
	if err != nil {
		return false
	}
	select {
	case <-s.closed:
		return false
	default:
	}
	_, err = s.in.Write(append(raw, '\n'))
	return err == nil
}

// shut closes the input of the CLI. The CLI still does what it has read,
// and then ends.
func (s *session) shut() {
	s.once.Do(func() {
		close(s.closed)
		_ = s.in.Close()
	})
}

// feed writes the task and then each prompt of a person to the input, until
// the session takes no more or done is closed.
func (s *session) feed(task agent.Task, done <-chan struct{}) {
	if !s.write(task.Prompt) {
		return
	}
	for {
		select {
		case <-done:
			return
		case <-s.closed:
			return
		case p, ok := <-task.Prompts:
			if !ok || !s.prompt(p) {
				return
			}
		}
	}
}

// prompt gives one prompt of a person to the session. It reports false when
// the session takes no more input. No line of the stream is read meanwhile,
// so the session knows which line came before the prompt and which after.
func (s *session) prompt(p agent.Prompt) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.write(p.Text) {
		return false
	}
	// A prompt that comes between two turns starts a turn. One that comes
	// within a turn reaches the agent with its next request to the model.
	s.answer = reaching
	if s.idle {
		s.answer = answering
	}
	if s.onPrompt != nil {
		s.onPrompt(p)
	}
	return true
}

// line reads one line of the stream. A line it does not understand is
// skipped: only the results decide how the session ended.
func (s *session) line(raw []byte) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.hasLine {
		s.first, s.hasLine = bytes.Clone(raw), true
	}
	var kind struct {
		Type string `json:"type"`
	}
	if json.Unmarshal(raw, &kind) != nil {
		return
	}
	switch kind.Type {
	case "result":
		var result cliResult
		if json.Unmarshal(raw, &result) != nil {
			return
		}
		s.results = append(s.results, result)
		s.idle = true
		if s.answer == reaching {
			s.answer = answering
		}
		// The agent has answered. The session takes no more prompts: one
		// that the CLI has read already still gets its turn.
		s.shut()
	case "assistant":
		var msg cliMessage
		if json.Unmarshal(raw, &msg) != nil {
			return
		}
		if msg.ParentToolUseID == "" {
			s.idle = false
		}
		for _, block := range msg.Message.Content {
			if block.Type == "text" && msg.ParentToolUseID == "" && s.answer == answering && strings.TrimSpace(block.Text) != "" {
				s.answer = answered
				if s.onAnswer != nil {
					s.onAnswer(agent.Answer{At: s.now(), Text: strings.TrimSpace(block.Text)})
				}
			}
			if block.Type != "tool_use" {
				continue
			}
			// The CLI counts a turn per tool call, and one for the last
			// answer. The calls of a subagent belong to the call that
			// started it.
			if msg.ParentToolUseID == "" {
				s.turns++
			}
			if s.onActivity == nil && s.onCall == nil {
				continue
			}
			detail := block.Input.Command
			switch {
			case block.Input.FilePath != "":
				detail = s.relative(block.Input.FilePath)
			case detail == "":
				detail = block.Input.Pattern
			}
			detail = strings.Join(strings.Fields(detail), " ")
			if len(detail) > maxDetail {
				detail = strings.ToValidUTF8(detail[:maxDetail], "") + "..."
			}
			if s.onActivity != nil {
				s.onActivity(agent.Activity{Turns: s.turns, Tool: block.Name, Detail: detail})
			}
			if s.onCall != nil {
				s.open = append(s.open, agent.Call{ID: block.ID, At: s.now(), Tool: block.Name, Detail: detail})
			}
		}
	case "user":
		var msg cliToolResults
		if json.Unmarshal(raw, &msg) != nil {
			return
		}
		for _, block := range msg.Message.Content {
			if block.Type != "tool_result" {
				continue
			}
			// The agent asks the model again after the results of its
			// tool calls, and a prompt that waits goes with that request.
			if msg.ParentToolUseID == "" && s.answer == reaching {
				s.answer = answering
			}
			if s.onCall != nil {
				s.close(block.ToolUseID, text(block.Content), block.IsError)
			}
		}
	}
}

// close ends the open call with id and reports it. A result that names no
// call ends the oldest one. A result without an open call is skipped.
func (s *session) close(id, output string, failed bool) {
	at := 0
	if id != "" {
		at = slices.IndexFunc(s.open, func(c agent.Call) bool { return c.ID == id })
	}
	if at < 0 || at >= len(s.open) {
		return
	}
	call := s.open[at]
	s.open = slices.Delete(s.open, at, at+1)
	call.Duration = s.now().Sub(call.At)
	call.Failed = failed
	call.Output = strings.TrimRight(output, "\n")
	if len(call.Output) > maxOutput {
		call.Output, call.Cut = strings.ToValidUTF8(call.Output[:maxOutput], ""), true
	}
	s.onCall(call)
}

// flush reports the calls that got no result, at the end of the session.
func (s *session) flush() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.onCall == nil {
		s.open = nil
		return
	}
	for _, call := range s.open {
		call.Duration = s.now().Sub(call.At)
		s.onCall(call)
	}
	s.open = nil
}

// relative shortens a path inside the workspace to the part below it.
func (s *session) relative(path string) string {
	if rel, err := filepath.Rel(s.workspace, path); err == nil && filepath.IsLocal(rel) {
		return filepath.ToSlash(rel)
	}
	return path
}

// String names the tool and, in short, what it was asked to do.
func (d denial) String() string {
	what := cmp.Or(d.ToolInput.Command, d.ToolInput.FilePath)
	what = strings.Join(strings.Fields(what), " ")
	if len(what) > maxDenied {
		what = strings.ToValidUTF8(what[:maxDenied], "") + "..."
	}
	if what == "" {
		return d.ToolName
	}
	return d.ToolName + ": " + what
}

// Run starts a session in the task's workspace and waits for it to end.
//
// The session sees the step brief and nothing else of the harness: no
// CLAUDE.md, no installed skills or rules, no hooks, no MCP servers. Nobody
// answers permission prompts, so the task's tools are all the agent may use.
func (a Agent) Run(ctx context.Context, task agent.Task) (agent.Result, error) {
	system, err := os.CreateTemp("", "factory-system-*.md")
	if err != nil {
		return agent.Result{}, err
	}
	defer os.Remove(system.Name())
	if _, err := system.WriteString(task.System); err != nil {
		system.Close()
		return agent.Result{}, err
	}
	if err := system.Close(); err != nil {
		return agent.Result{}, err
	}

	if task.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, task.Timeout)
		defer cancel()
	}

	run := a.exec
	if run == nil {
		run = runCLI
	}
	bin := cmp.Or(a.Bin, defaultBin)
	started := time.Now()
	input, in := io.Pipe()
	stream := &session{
		workspace: task.Workspace, now: time.Now, in: in, closed: make(chan struct{}),
		onActivity: task.OnActivity, onCall: task.OnCall, onPrompt: task.OnPrompt, onAnswer: task.OnAnswer,
	}
	// A session that is cut off takes no more input. A prompt that is on
	// its way to the CLI is then let go.
	cut := context.AfterFunc(ctx, func() {
		stream.shut()
		_ = input.Close()
	})
	defer cut()
	done := make(chan struct{})
	var feeding sync.WaitGroup
	feeding.Go(func() { stream.feed(task, done) })
	runErr := run(ctx, bin, Args(task, system.Name()), task.Workspace, input, stream.line)
	duration := time.Since(started)
	close(done)
	stream.shut()
	_ = input.Close()
	feeding.Wait()
	stream.flush()

	// A session that ends in an error still prints a result, which says what
	// it cost. Read it before looking at how the process ended.
	if len(stream.results) == 0 {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return agent.Result{Duration: duration}, fmt.Errorf("%s timed out after %s", bin, task.Timeout)
		}
		if runErr != nil {
			return agent.Result{Duration: duration}, runErr
		}
		return agent.Result{Duration: duration}, fmt.Errorf("%s returned output that is not a result: %q", bin, firstLine(stream.first))
	}

	// The CLI prints one result for each turn. A session that nobody
	// prompted has one. The cost of a result is that of the session so far,
	// and its turns are those of its own turn.
	last := stream.results[len(stream.results)-1]
	result := agent.Result{SessionID: last.SessionID, Duration: duration}
	var reports, models []string
	failed := last
	for _, turn := range slices.Backward(stream.results) {
		if turn.IsError {
			failed = turn
			break
		}
	}
	for _, turn := range stream.results {
		if strings.TrimSpace(turn.Result) != "" {
			reports = append(reports, turn.Result)
		}
		result.CostUSD = max(result.CostUSD, turn.TotalCostUSD)
		result.Turns += turn.NumTurns
		models = append(models, slices.Collect(maps.Keys(turn.ModelUsage))...)
		for _, d := range turn.PermissionDenials {
			if d.ToolUseID != "" && slices.Contains(result.Refused, d.ToolUseID) {
				continue
			}
			result.Denied = append(result.Denied, d.String())
			if d.ToolUseID != "" {
				result.Refused = append(result.Refused, d.ToolUseID)
			}
		}
	}
	result.Report = strings.Join(reports, "\n\n")
	slices.Sort(models)
	result.Model = cmp.Or(strings.Join(slices.Compact(models), ", "), task.Model)

	switch {
	case failed.IsError:
		reason := cmp.Or(strings.TrimSpace(failed.Result), failed.Subtype, "unknown error")
		return result, fmt.Errorf("%s session ended with an error: %s", bin, reason)
	case runErr != nil && errors.Is(ctx.Err(), context.DeadlineExceeded):
		return result, fmt.Errorf("%s timed out after %s", bin, task.Timeout)
	case runErr != nil:
		reason := cmp.Or(strings.TrimSpace(last.Result), last.Subtype, "unknown error")
		return result, fmt.Errorf("%s session ended with an error: %s", bin, reason)
	}
	return result, nil
}

// Args is the command line for one task. systemFile holds the task's system
// prompt.
func Args(task agent.Task, systemFile string) []string {
	args := []string{
		"-p",
		"--safe-mode",
		"--disable-slash-commands",
		"--input-format", "stream-json",
		"--output-format", "stream-json", "--verbose",
		"--permission-mode", "acceptEdits",
		"--permission-prompts", "none",
		"--append-system-prompt-file", systemFile,
	}
	if task.Model != "" {
		args = append(args, "--model", task.Model)
	}
	if task.BudgetUSD > 0 {
		args = append(args, "--max-budget-usd", strconv.FormatFloat(task.BudgetUSD, 'f', 2, 64))
	}
	if len(task.Tools) > 0 {
		args = append(args, "--allowedTools")
		args = append(args, task.Tools...)
	}
	var refused []string
	for _, path := range task.Protected {
		pattern := path
		if strings.HasSuffix(path, "/") {
			pattern = path + "**"
		}
		refused = append(refused, "Edit("+pattern+")", "Write("+pattern+")")
	}
	refused = append(refused, task.DenyTools...)
	if len(refused) > 0 {
		args = append(args, "--disallowedTools")
		args = append(args, refused...)
	}
	return args
}

func firstLine(out []byte) string {
	line, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	if len(line) > 200 {
		line = line[:200]
	}
	return line
}

func runCLI(ctx context.Context, bin string, args []string, dir string, stdin io.Reader, line func([]byte)) error {
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = dir
	cmd.Stdin = stdin
	cmd.Stderr = &stderr
	cmd.WaitDelay = 5 * time.Second

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("running %s: %w", bin, err)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("running %s: %w", bin, err)
	}
	// A line of the stream can be long: it carries whole files. A reader
	// without a line limit takes them all.
	reader := bufio.NewReader(stdout)
	for {
		raw, readErr := reader.ReadBytes('\n')
		if len(raw) > 0 {
			line(raw)
		}
		if readErr != nil {
			if readErr != io.EOF {
				// Read what is left, so the process can end.
				_, _ = io.Copy(io.Discard, stdout)
			}
			break
		}
	}
	// The CLI printed its last line. Nothing reads the input any more, so
	// whoever still writes to it is told.
	if closer, ok := stdin.(io.Closer); ok {
		_ = closer.Close()
	}
	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("running %s: %w: %s", bin, err, strings.TrimSpace(stderr.String()))
	}
	return nil
}
