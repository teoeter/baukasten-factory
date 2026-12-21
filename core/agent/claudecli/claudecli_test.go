package claudecli

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/core/agent"
)

const success = `{"type":"result","subtype":"success","is_error":false,"result":"Wrote specs/a.md.",` +
	`"session_id":"s-1","total_cost_usd":0.25,"num_turns":7,"permission_denials":[{"tool_name":"Bash","tool_input":{"command":"mkdir -p plans &&\n  cat > plans/a.md"}},{"tool_name":"WebFetch"}]}`

type call struct {
	bin, dir, stdin, system string
	args                    []string
}

// messages reads the input of the CLI and gives the text of each message.
// The channel is closed when the input is.
func messages(stdin io.Reader) <-chan string {
	out := make(chan string, 16)
	go func() {
		defer close(out)
		lines := bufio.NewScanner(stdin)
		lines.Buffer(nil, 1<<20)
		for lines.Scan() {
			var msg cliInput
			if json.Unmarshal(lines.Bytes(), &msg) != nil || msg.Type != "user" || msg.Message.Role != "user" || msg.ParentToolUseID != nil {
				out <- "not a message: " + lines.Text()
				continue
			}
			out <- msg.Message.Content
		}
	}()
	return out
}

// stub returns an Agent whose CLI prints out and fails with err, and records
// how it was called. It reads the task from its input first, as the CLI
// does.
func stub(out string, err error) (Agent, *call) {
	got := &call{}
	return Agent{exec: func(_ context.Context, bin string, args []string, dir string, stdin io.Reader, line func([]byte)) error {
		got.bin, got.args, got.dir = bin, args, dir
		got.stdin = <-messages(stdin)
		if i := slices.Index(args, "--append-system-prompt-file"); i >= 0 {
			content, _ := os.ReadFile(args[i+1])
			got.system = string(content)
		}
		for _, l := range strings.Split(out, "\n") {
			line([]byte(l))
		}
		return err
	}}, got
}

func task() agent.Task {
	return agent.Task{
		Workspace: "/ws",
		System:    "# Step brief",
		Prompt:    "Write the specs.",
		Tools:     []string{"Read", "Edit", "Bash(go *)"},
		Protected: []string{"apm_modules/", "factory.yaml"},
	}
}

func TestRunStartsAnIsolatedHeadlessSession(t *testing.T) {
	a, got := stub(success, nil)

	if _, err := a.Run(context.Background(), task()); err != nil {
		t.Fatal(err)
	}

	if got.bin != "claude" || got.dir != "/ws" || got.stdin != "Write the specs." || got.system != "# Step brief" {
		t.Errorf("call = %+v, want claude in /ws with the task as the first message on stdin and the system prompt in a file", got)
	}
	want := []string{
		"-p", "--safe-mode", "--disable-slash-commands",
		"--input-format", "stream-json",
		"--output-format", "stream-json", "--verbose",
		"--permission-mode", "acceptEdits",
		"--permission-prompts", "none",
		"--append-system-prompt-file", got.args[13],
		"--allowedTools", "Read", "Edit", "Bash(go *)",
		"--disallowedTools", "Edit(apm_modules/**)", "Write(apm_modules/**)", "Edit(factory.yaml)", "Write(factory.yaml)",
	}
	if !slices.Equal(got.args, want) {
		t.Errorf("args =\n%q\nwant\n%q", got.args, want)
	}
}

func TestModelAndBudgetArePassedOnlyWhenSet(t *testing.T) {
	a, got := stub(success, nil)
	tk := task()
	tk.Model, tk.BudgetUSD = "sonnet", 1.5

	if _, err := a.Run(context.Background(), tk); err != nil {
		t.Fatal(err)
	}

	joined := strings.Join(got.args, " ")
	if !strings.Contains(joined, "--model sonnet") || !strings.Contains(joined, "--max-budget-usd 1.50") {
		t.Errorf("args = %q, want the model and the budget", got.args)
	}
}

func TestRunReadsTheResult(t *testing.T) {
	a, _ := stub(success, nil)

	got, err := a.Run(context.Background(), task())
	if err != nil {
		t.Fatal(err)
	}

	if got.SessionID != "s-1" || got.Report != "Wrote specs/a.md." || got.CostUSD != 0.25 || got.Turns != 7 {
		t.Errorf("result = %+v", got)
	}
	if want := []string{"Bash: mkdir -p plans && cat > plans/a.md", "WebFetch"}; !slices.Equal(got.Denied, want) {
		t.Errorf("denied = %q, want %q", got.Denied, want)
	}
}

func TestAnErrorResultIsAnErrorThatKeepsTheCost(t *testing.T) {
	out := `{"type":"result","subtype":"error_max_budget_usd","is_error":true,"session_id":"s-2","total_cost_usd":2.01,"num_turns":30}`
	a, _ := stub(out, errors.New("exit status 1"))

	got, err := a.Run(context.Background(), task())

	if err == nil || !strings.Contains(err.Error(), "error_max_budget_usd") {
		t.Errorf("err = %v, want one naming the result's subtype", err)
	}
	if got.CostUSD != 2.01 || got.SessionID != "s-2" {
		t.Errorf("result = %+v, want the cost and the session of the failed session", got)
	}
}

func TestOutputThatIsNotAResultIsAnError(t *testing.T) {
	for _, out := range []string{"Not logged in", `{"type":"system"}`, ""} {
		a, _ := stub(out, nil)
		if _, err := a.Run(context.Background(), task()); err == nil {
			t.Errorf("output %q was accepted", out)
		}
	}
}

func TestAFailedProcessWithoutAResultReportsTheProcessError(t *testing.T) {
	a, _ := stub("", errors.New("running claude: executable file not found"))

	_, err := a.Run(context.Background(), task())

	if err == nil || !strings.Contains(err.Error(), "executable file not found") {
		t.Errorf("err = %v, want the process error", err)
	}
}

func TestASessionPastItsTimeoutIsAnError(t *testing.T) {
	a := Agent{exec: func(ctx context.Context, _ string, _ []string, _ string, _ io.Reader, _ func([]byte)) error {
		<-ctx.Done()
		return ctx.Err()
	}}
	tk := task()
	tk.Timeout = 10 * time.Millisecond

	_, err := a.Run(context.Background(), tk)

	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Errorf("err = %v, want a timeout", err)
	}
}

func TestDeniedToolsAreRefusedBesideTheProtectedPaths(t *testing.T) {
	denied := task()
	denied.DenyTools = []string{"Bash(go install *)", "WebFetch"}

	args := Args(denied, "system.md")

	at := slices.Index(args, "--disallowedTools")
	want := []string{"Edit(apm_modules/**)", "Write(apm_modules/**)", "Edit(factory.yaml)", "Write(factory.yaml)", "Bash(go install *)", "WebFetch"}
	if at < 0 || !slices.Equal(args[at+1:], want) {
		t.Errorf("args = %q\nwant --disallowedTools followed by %q", args, want)
	}

	only := agent.Task{DenyTools: []string{"WebFetch"}}
	if args := Args(only, "system.md"); !slices.Equal(args[len(args)-2:], []string{"--disallowedTools", "WebFetch"}) {
		t.Errorf("args = %q, want the denied tool refused without protected paths too", args)
	}
}

func recorded(t *testing.T) string {
	t.Helper()
	session, err := os.ReadFile("testdata/session.ndjson")
	if err != nil {
		t.Fatal(err)
	}
	return string(session)
}

func TestRunReportsEachToolCallWhileTheSessionRuns(t *testing.T) {
	a, _ := stub(recorded(t), nil)
	tk := task()
	var seen []agent.Activity
	tk.OnActivity = func(act agent.Activity) { seen = append(seen, act) }

	got, err := a.Run(context.Background(), tk)
	if err != nil {
		t.Fatal(err)
	}

	want := []agent.Activity{
		{Turns: 1, Tool: "Read", Detail: "hello.txt"},
		{Turns: 2, Tool: "Write", Detail: "out.txt"},
	}
	if !slices.Equal(seen, want) {
		t.Errorf("activities = %+v\nwant         %+v", seen, want)
	}
	if got.SessionID != "s-live" || got.Turns != 3 || got.CostUSD != 0.16 || !strings.HasPrefix(got.Report, "I read `hello.txt`") {
		t.Errorf("result = %+v, want the last line of the stream", got)
	}
}

func TestAnActivityShowsTheCommandOrThePatternInShort(t *testing.T) {
	stream := `{"type":"assistant","message":{"id":"m1","content":[{"type":"tool_use","name":"Bash","input":{"command":"go -C app test ./...\n  2>&1 | tail"}}]}}` + "\n" +
		`{"type":"assistant","message":{"id":"m1","content":[{"type":"tool_use","name":"Grep","input":{"pattern":"func Test","path":"/ws/app"}}]}}` + "\n" +
		`{"type":"assistant","message":{"id":"m2","content":[{"type":"tool_use","name":"Edit","input":{"file_path":"/elsewhere/notes.md"}}]}}` + "\n" +
		`{"type":"assistant","message":{"id":"m3","content":[{"type":"tool_use","name":"TodoWrite","input":{"todos":[]}}]}}` + "\n" +
		`{"type":"assistant","parent_tool_use_id":"t1","message":{"id":"m4","content":[{"type":"tool_use","name":"Read","input":{"file_path":"/ws/x"}}]}}` + "\n" +
		success
	a, _ := stub(stream, nil)
	tk := task()
	var seen []agent.Activity
	tk.OnActivity = func(act agent.Activity) { seen = append(seen, act) }

	if _, err := a.Run(context.Background(), tk); err != nil {
		t.Fatal(err)
	}

	// The CLI counts a turn per tool call, also for calls of one message. A
	// path outside the workspace stays as it is. The calls of a subagent do
	// not count.
	want := []agent.Activity{
		{Turns: 1, Tool: "Bash", Detail: "go -C app test ./... 2>&1 | tail"},
		{Turns: 2, Tool: "Grep", Detail: "func Test"},
		{Turns: 3, Tool: "Edit", Detail: "/elsewhere/notes.md"},
		{Turns: 4, Tool: "TodoWrite"},
		{Turns: 4, Tool: "Read", Detail: "x"},
	}
	if !slices.Equal(seen, want) {
		t.Errorf("activities = %+v\nwant         %+v", seen, want)
	}
}

func TestAStreamWithoutAResultIsAnError(t *testing.T) {
	stream := `{"type":"system","subtype":"init"}` + "\n" + `{"type":"assistant","message":{"id":"m1","content":[{"type":"text","text":"Working."}]}}`
	a, _ := stub(stream, nil)

	if _, err := a.Run(context.Background(), task()); err == nil || !strings.Contains(err.Error(), "not a result") {
		t.Errorf("err = %v, want one that says the output is not a result", err)
	}
}

func TestRunNamesTheModelsTheSessionUsed(t *testing.T) {
	reported := `{"type":"result","subtype":"success","is_error":false,"result":"Done.","session_id":"s-1","modelUsage":{"claude-sonnet-5-5":{"costUSD":0.2},"claude-haiku-5-5":{"costUSD":0.01}}}`
	silent := `{"type":"result","subtype":"success","is_error":false,"result":"Done.","session_id":"s-1"}`
	asked := task()
	asked.Model = "sonnet"

	a, _ := stub(reported, nil)
	if got, err := a.Run(context.Background(), asked); err != nil || got.Model != "claude-haiku-5-5, claude-sonnet-5-5" {
		t.Errorf("model = %q, err = %v; want the models the CLI reports, sorted", got.Model, err)
	}
	a, _ = stub(silent, nil)
	if got, err := a.Run(context.Background(), asked); err != nil || got.Model != "sonnet" {
		t.Errorf("model = %q, err = %v; want the model that was asked for when the CLI names none", got.Model, err)
	}
}

func TestRunReportsEachToolCallWithItsOutputWhenItEnded(t *testing.T) {
	long := strings.Repeat("x", maxOutput+10)
	stream := `{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t1","name":"Read","input":{"file_path":"/ws/a.go"}},{"type":"tool_use","id":"t2","name":"Bash","input":{"command":"go install x"}}]}}` + "\n" +
		`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t2","content":"denied","is_error":true}]}}` + "\n" +
		`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":[{"type":"text","text":"package a\n"},{"type":"image"}]}]}}` + "\n" +
		`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t3","name":"Bash","input":{"command":"cat big"}}]}}` + "\n" +
		`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t3","content":"` + long + `"}]}}` + "\n" +
		`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t4","name":"Bash","input":{"command":"sleep 100"}}]}}` + "\n" +
		`{"type":"result","subtype":"success","result":"Done.","num_turns":5,"permission_denials":[{"tool_name":"Bash","tool_use_id":"t2","tool_input":{"command":"go install x"}}]}`
	a, _ := stub(stream, nil)
	tk := task()
	var calls []agent.Call
	tk.OnCall = func(c agent.Call) { calls = append(calls, c) }

	got, err := a.Run(context.Background(), tk)
	if err != nil {
		t.Fatal(err)
	}

	if len(calls) != 4 {
		t.Fatalf("calls = %+v, want four: one for each tool call", calls)
	}
	// A call is reported when it ended, so the order is the order of the results.
	if c := calls[0]; c.ID != "t2" || c.Tool != "Bash" || c.Detail != "go install x" || c.Output != "denied" || !c.Failed {
		t.Errorf("first call = %+v, want the failed Bash call", c)
	}
	if c := calls[1]; c.ID != "t1" || c.Detail != "a.go" || c.Output != "package a" || c.Failed || c.At.IsZero() {
		t.Errorf("second call = %+v, want the Read call with the text of its result", c)
	}
	if c := calls[2]; len(c.Output) != maxOutput || !c.Cut {
		t.Errorf("third call keeps %d bytes, cut %v: want the output cut at %d", len(c.Output), c.Cut, maxOutput)
	}
	if c := calls[3]; c.ID != "t4" || c.Output != "" {
		t.Errorf("fourth call = %+v, want the call that got no result, reported at the end", c)
	}
	if !slices.Equal(got.Refused, []string{"t2"}) {
		t.Errorf("refused = %v, want the id of the refused call", got.Refused)
	}
}

func TestAResultThatNamesNoCallEndsTheOldestOne(t *testing.T) {
	a, _ := stub(recorded(t), nil)
	tk := task()
	var calls []agent.Call
	tk.OnCall = func(c agent.Call) { calls = append(calls, c) }

	if _, err := a.Run(context.Background(), tk); err != nil {
		t.Fatal(err)
	}

	if len(calls) != 2 || calls[0].Tool != "Read" || calls[0].Output != "ok" || calls[1].Tool != "Write" {
		t.Errorf("calls = %+v, want Read and Write, each with its output", calls)
	}
}

// The lines of a stream, as the CLI prints them.
func said(text string) string {
	raw, _ := json.Marshal(text)
	return `{"type":"assistant","message":{"content":[{"type":"text","text":` + string(raw) + `}]}}`
}

func calls(id, command string) string {
	return `{"type":"assistant","message":{"content":[{"type":"tool_use","id":"` + id + `","name":"Bash","input":{"command":"` + command + `"}}]}}`
}

func gave(id, output string) string {
	return `{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"` + id + `","content":"` + output + `"}]}}`
}

func turnEnded(text string, cost float64, turns int) string {
	raw, _ := json.Marshal(map[string]any{"type": "result", "subtype": "success", "is_error": false, "result": text, "session_id": "s-1", "total_cost_usd": cost, "num_turns": turns})
	return string(raw)
}

// prompted is what a session heard about its prompts, in order.
type prompted struct{ heard []string }

func (p *prompted) listen(tk *agent.Task) {
	tk.OnPrompt = func(q agent.Prompt) { p.heard = append(p.heard, "prompt of "+q.By+": "+q.Text) }
	tk.OnAnswer = func(a agent.Answer) { p.heard = append(p.heard, "answer: "+a.Text) }
	tk.OnCall = func(c agent.Call) { p.heard = append(p.heard, "call: "+c.Detail) }
}

func TestRunGivesAPromptToTheRunningSession(t *testing.T) {
	prompts := make(chan agent.Prompt)
	var read []string
	a := Agent{exec: func(_ context.Context, _ string, _ []string, _ string, stdin io.Reader, line func([]byte)) error {
		in := messages(stdin)
		read = append(read, <-in)
		line([]byte(said("I run the tests.")))
		line([]byte(calls("t1", "go test ./...")))
		// A person writes while the tool call runs. The agent gets the
		// prompt with its next request to the model, after the call.
		prompts <- agent.Prompt{By: "ana", Text: "Explain what you did so far"}
		read = append(read, <-in)
		line([]byte(gave("t1", "ok")))
		line([]byte(said("So far I ran the tests.")))
		line([]byte(said("All of them pass.")))
		line([]byte(turnEnded("The tests pass.", 0.30, 2)))
		// The turn ended, so the input is closed.
		if rest, open := <-in; open {
			t.Errorf("the input is still open and holds %q", rest)
		}
		return nil
	}}
	tk := task()
	tk.Prompts = prompts
	var got prompted
	got.listen(&tk)

	result, err := a.Run(context.Background(), tk)
	if err != nil {
		t.Fatal(err)
	}

	if want := []string{"Write the specs.", "Explain what you did so far"}; !slices.Equal(read, want) {
		t.Errorf("the CLI read %q, want the task and then the prompt, each as one message", read)
	}
	want := []string{"prompt of ana: Explain what you did so far", "call: go test ./...", "answer: So far I ran the tests."}
	if !slices.Equal(got.heard, want) {
		t.Errorf("heard\n%q\nwant\n%q", got.heard, want)
	}
	if result.Report != "The tests pass." || result.CostUSD != 0.30 || result.Turns != 2 {
		t.Errorf("result = %+v, want the one turn of the session", result)
	}
}

func TestWhatTheAgentSaysBeforeItGotThePromptIsNoAnswer(t *testing.T) {
	prompts := make(chan agent.Prompt)
	a := Agent{exec: func(_ context.Context, _ string, _ []string, _ string, stdin io.Reader, line func([]byte)) error {
		in := messages(stdin)
		<-in
		// The prompt comes while the model writes its last message. That
		// message is about the task. The prompt starts a turn of its own.
		prompts <- agent.Prompt{By: "ben", Text: "Why?"}
		<-in
		line([]byte(said("I wrote the specs.")))
		line([]byte(turnEnded("I wrote the specs.", 0.20, 1)))
		line([]byte(said("Because the request asks for them.")))
		line([]byte(turnEnded("Because the request asks for them.", 0.25, 1)))
		return nil
	}}
	tk := task()
	tk.Prompts = prompts
	var got prompted
	got.listen(&tk)

	result, err := a.Run(context.Background(), tk)
	if err != nil {
		t.Fatal(err)
	}

	if want := []string{"prompt of ben: Why?", "answer: Because the request asks for them."}; !slices.Equal(got.heard, want) {
		t.Errorf("heard %q, want %q", got.heard, want)
	}
	// The cost of a result is that of the session so far. Its turns are
	// those of its own turn.
	if result.Report != "I wrote the specs.\n\nBecause the request asks for them." || result.CostUSD != 0.25 || result.Turns != 2 {
		t.Errorf("result = %+v, want the last message of each turn, the cost of the session and the turns of both", result)
	}
}

func TestASessionThatEndedTakesNoPrompt(t *testing.T) {
	prompts := make(chan agent.Prompt, 1)
	ended := make(chan struct{})
	a := Agent{exec: func(_ context.Context, _ string, _ []string, _ string, stdin io.Reader, line func([]byte)) error {
		in := messages(stdin)
		<-in
		line([]byte(turnEnded("Done.", 0.10, 1)))
		// A person writes after the agent answered.
		prompts <- agent.Prompt{By: "ana", Text: "One more thing"}
		if late, open := <-in; open {
			t.Errorf("the session read %q after its turn ended", late)
		}
		close(ended)
		return nil
	}}
	tk := task()
	tk.Prompts = prompts
	var got prompted
	got.listen(&tk)

	if _, err := a.Run(context.Background(), tk); err != nil {
		t.Fatal(err)
	}

	<-ended
	if len(got.heard) != 0 {
		t.Errorf("heard %q, want nothing: the session did not take the prompt", got.heard)
	}
}

func TestASessionWithPromptsKeepsItsRulesAndItsLimits(t *testing.T) {
	plain, prompted := task(), task()
	plain.BudgetUSD, prompted.BudgetUSD = 2, 2
	prompted.Prompts = make(chan agent.Prompt)

	// A session that can be prompted starts as every session: the same
	// tools, the same refusals and the same cost limit (BR-0215, BR-0304).
	if a, b := Args(plain, "system.md"), Args(prompted, "system.md"); !slices.Equal(a, b) {
		t.Errorf("args differ:\n%q\n%q", a, b)
	}
	args := strings.Join(Args(prompted, "system.md"), " ")
	for _, want := range []string{"--max-budget-usd 2.00", "--disallowedTools Edit(apm_modules/**) Write(apm_modules/**)", "--permission-prompts none", "--allowedTools Read Edit Bash(go *)"} {
		if !strings.Contains(args, want) {
			t.Errorf("args = %q, want %q", args, want)
		}
	}
}

func TestASessionThatEndsAtItsLimitWhileItAnswersAPromptEndsWithAnError(t *testing.T) {
	prompts := make(chan agent.Prompt)
	a := Agent{exec: func(_ context.Context, _ string, _ []string, _ string, stdin io.Reader, line func([]byte)) error {
		in := messages(stdin)
		<-in
		line([]byte(calls("t1", "go test ./...")))
		prompts <- agent.Prompt{By: "ana", Text: "Also explain every test"}
		<-in
		line([]byte(gave("t1", "ok")))
		line([]byte(turnEnded("The tests pass.", 1.90, 2)))
		line([]byte(`{"type":"result","subtype":"error_max_budget_usd","is_error":true,"session_id":"s-1","total_cost_usd":2.04,"num_turns":1}`))
		return errors.New("exit status 1")
	}}
	tk := task()
	tk.Prompts, tk.BudgetUSD = prompts, 2

	result, err := a.Run(context.Background(), tk)

	if err == nil || !strings.Contains(err.Error(), "error_max_budget_usd") {
		t.Errorf("err = %v, want the session ended at its cost limit", err)
	}
	if result.CostUSD != 2.04 || result.Turns != 3 {
		t.Errorf("result = %+v, want the cost and the turns of the answer too", result)
	}
}
