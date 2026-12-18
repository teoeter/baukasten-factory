package claudecli

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/internal/agent"
)

const success = `{"type":"result","subtype":"success","is_error":false,"result":"Wrote specs/a.md.",` +
	`"session_id":"s-1","total_cost_usd":0.25,"num_turns":7,"permission_denials":[{"tool_name":"Bash","tool_input":{"command":"mkdir -p plans &&\n  cat > plans/a.md"}},{"tool_name":"WebFetch"}]}`

type call struct {
	bin, dir, stdin, system string
	args                    []string
}

// stub returns an Agent whose CLI prints out and fails with err, and records
// how it was called.
func stub(out string, err error) (Agent, *call) {
	got := &call{}
	return Agent{exec: func(_ context.Context, bin string, args []string, dir, stdin string, line func([]byte)) error {
		got.bin, got.args, got.dir, got.stdin = bin, args, dir, stdin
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
		t.Errorf("call = %+v, want claude in /ws with the prompt on stdin and the system prompt in a file", got)
	}
	want := []string{
		"-p", "--safe-mode", "--disable-slash-commands",
		"--output-format", "stream-json", "--verbose",
		"--permission-mode", "acceptEdits",
		"--permission-prompts", "none",
		"--append-system-prompt-file", got.args[11],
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
	a := Agent{exec: func(ctx context.Context, _ string, _ []string, _, _ string, _ func([]byte)) error {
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
