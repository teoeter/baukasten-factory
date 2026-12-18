// Package claudecli is an agent.Agent that runs one headless session of the
// Claude Code CLI per task. It uses the account the CLI is logged in with.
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
	"time"

	"github.com/teoeter/baukasten-factory/internal/agent"
)

const defaultBin = "claude"

// Agent runs `claude -p` once per task.
type Agent struct {
	// Bin is the CLI to run. Empty means "claude" from PATH.
	Bin string

	// exec runs the CLI and hands every line it prints to line. Tests replace
	// it; nil means run the real binary.
	exec func(ctx context.Context, bin string, args []string, dir, stdin string, line func([]byte)) error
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
	ToolName  string `json:"tool_name"`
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
			Type  string `json:"type"`
			Name  string `json:"name"`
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

// session follows one stream of the CLI: it reports the tool calls as they
// come and keeps the result.
type session struct {
	workspace  string
	onActivity func(agent.Activity)

	turns   int
	first   []byte // the first line, to say what came when no result did
	result  cliResult
	hasLine bool
}

// line reads one line of the stream. A line it does not understand is
// skipped: only the result decides how the session ended.
func (s *session) line(raw []byte) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return
	}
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
		if json.Unmarshal(raw, &result) == nil {
			s.result = result
		}
	case "assistant":
		var msg cliMessage
		if json.Unmarshal(raw, &msg) != nil {
			return
		}
		for _, block := range msg.Message.Content {
			if block.Type != "tool_use" {
				continue
			}
			// The CLI counts a turn per tool call, and one for the last
			// answer. The calls of a subagent belong to the call that
			// started it.
			if msg.ParentToolUseID == "" {
				s.turns++
			}
			if s.onActivity == nil {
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
			s.onActivity(agent.Activity{Turns: s.turns, Tool: block.Name, Detail: detail})
		}
	}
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
	stream := &session{workspace: task.Workspace, onActivity: task.OnActivity}
	runErr := run(ctx, bin, Args(task, system.Name()), task.Workspace, task.Prompt, stream.line)
	duration := time.Since(started)

	// A session that ends in an error still prints a result, which says what
	// it cost. Read it before looking at how the process ended.
	parsed := stream.result
	if parsed.Type != "result" {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return agent.Result{Duration: duration}, fmt.Errorf("%s timed out after %s", bin, task.Timeout)
		}
		if runErr != nil {
			return agent.Result{Duration: duration}, runErr
		}
		return agent.Result{Duration: duration}, fmt.Errorf("%s returned output that is not a result: %q", bin, firstLine(stream.first))
	}

	result := agent.Result{
		SessionID: parsed.SessionID,
		Report:    parsed.Result,
		Model:     cmp.Or(strings.Join(slices.Sorted(maps.Keys(parsed.ModelUsage)), ", "), task.Model),
		CostUSD:   parsed.TotalCostUSD,
		Turns:     parsed.NumTurns,
		Duration:  duration,
	}
	for _, d := range parsed.PermissionDenials {
		result.Denied = append(result.Denied, d.String())
	}
	if parsed.IsError || runErr != nil {
		reason := cmp.Or(strings.TrimSpace(parsed.Result), parsed.Subtype, "unknown error")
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

func runCLI(ctx context.Context, bin string, args []string, dir, stdin string, line func([]byte)) error {
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(stdin)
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
	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("running %s: %w: %s", bin, err, strings.TrimSpace(stderr.String()))
	}
	return nil
}
