package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/core/journal"
)

// formatAtSpecify puts the validator at the gate of the step where the
// agent works, so that a failing verdict uses up the attempts of that step.
var formatAtSpecify = strings.Replace(contractYAML, "with: [writer, house-style]", "with: [writer, house-style, format]", 1)

// failedAtSpecify runs a change until specify failed its gate after the
// last attempt.
func failedAtSpecify(t *testing.T) (ws string, worker *writingAgent) {
	t.Helper()
	ws = workspace(t, failing)
	install(t, ws, formatAtSpecify)
	worker = &writingAgent{}
	if code, stdout, _ := produce(ws, worker, "produce", "Customers can cancel an order.", "--by", "ben"); code != 1 || !strings.Contains(stdout, ": failed") {
		t.Fatalf("code=%d, want a run that failed at the gate of specify:\n%s", code, stdout)
	}
	return ws, worker
}

func setVerdict(t *testing.T, ws, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(ws, "apm_modules/_local/demo/verdict.json"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestWaitingListsARunThatWaitsForAnApproval(t *testing.T) {
	ws := workspace(t, passing)
	if code, stdout, _ := command(ws, "waiting"); code != 0 || !strings.Contains(stdout, "no run waits for a person") {
		t.Fatalf("a workspace without a run: code=%d stdout=%q", code, stdout)
	}
	install(t, ws, withSignOff)
	produce(ws, &writingAgent{}, "produce", "Customers can cancel an order.")
	rec, err := journal.Latest(ws)
	if err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := command(ws, "waiting")

	if code != 0 || !strings.Contains(stdout, "1 run(s) wait for a person") || !strings.Contains(stdout, rec.ID+"  waits for an approval at outer/review") || !strings.Contains(stdout, "Customers can cancel an order.") {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "an approval: factory approve, then factory produce --resume <run-id>") {
		t.Errorf("the output does not say how to decide:\n%s", stdout)
	}

	_, stdout, _ = command(ws, "waiting", "--json")
	var rows []map[string]any
	if err := json.Unmarshal([]byte(stdout), &rows); err != nil || len(rows) != 1 || rows[0]["kind"] != "approval" || rows[0]["step"] != "outer/review" || rows[0]["run"] != rec.ID {
		t.Errorf("json = %s (%v), want one approval at outer/review", stdout, err)
	}

	// A run that waits for an approval cannot be left: a person decides it.
	if code, _, stderr := command(ws, "leave"); code != 2 || !strings.Contains(stderr, "does not wait for a person to take it over") {
		t.Errorf("leave: code=%d stderr=%q", code, stderr)
	}
}

func TestAFailedRunContinuesWithItsWorkWhenAsked(t *testing.T) {
	ws, worker := failedAtSpecify(t)
	if _, stdout, _ := command(ws, "waiting"); !strings.Contains(stdout, "failed its gate at outer/specify") || !strings.Contains(stdout, "add --work") {
		t.Fatalf("waiting does not list the failed run:\n%s", stdout)
	}
	sessions := worker.sessions

	// The gate would pass now. With the work first, the agent still works.
	setVerdict(t, ws, passing)
	code, stdout, stderr := produce(ws, worker, "produce", "--resume", "latest", "--work", "--by", "ana")

	if code != 0 || !strings.Contains(stdout, ": completed") {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if worker.sessions != sessions+1 {
		t.Errorf("%d new session(s), want one: the agent of specify works again before its gate", worker.sessions-sessions)
	}
	rec, err := journal.Latest(ws)
	if err != nil {
		t.Fatal(err)
	}
	if last := rec.Acts[len(rec.Acts)-1]; last.What != journal.ActContinued || last.By != "ana" || !last.Work {
		t.Errorf("the newest act = %+v, want the continuation of ana with the work", last)
	}
	// Three attempts failed. The fourth is the session of the continuation.
	if len(rec.Attempts) < 4 || rec.Attempts[3].Step != "specify" || rec.Attempts[3].Attempt != 1 {
		t.Fatalf("attempts = %+v, want a fourth at specify that counts from 1", rec.Attempts)
	}
	task, err := os.ReadFile(filepath.Join(rec.Dir(), rec.Attempts[3].Dir, "task.md"))
	if err != nil || !strings.Contains(string(task), "Section missing.") {
		t.Errorf("the new session was not given the findings of the last gate (%v):\n%s", err, task)
	}
}

func TestWorkIsRefusedForARunThatDidNotFailAtAGate(t *testing.T) {
	ws := workspace(t, passing)
	produce(ws, &writingAgent{}, "produce", "Customers can cancel an order.", "--until", "outer/specify")

	code, _, stderr := produce(ws, &writingAgent{}, "produce", "--resume", "latest", "--work")
	if code != 2 || !strings.Contains(stderr, "did not fail at a gate") {
		t.Errorf("code=%d stderr=%q", code, stderr)
	}
	code, _, stderr = produce(ws, &writingAgent{}, "produce", "A new request.", "--work")
	if code != 2 || !strings.Contains(stderr, "give it with --resume") {
		t.Errorf("--work without --resume: code=%d stderr=%q", code, stderr)
	}
}

func TestARunThatIsLeftNoLongerWaits(t *testing.T) {
	ws, worker := failedAtSpecify(t)
	sessions := worker.sessions

	code, stdout, stderr := command(ws, "leave", "--by", "ana")

	if code != 0 || !strings.Contains(stdout, "was left failed by ana") {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	rec, err := journal.Latest(ws)
	if err != nil {
		t.Fatal(err)
	}
	if last := rec.Acts[len(rec.Acts)-1]; rec.Status != journal.Failed || last.What != journal.ActLeft || last.By != "ana" || last.Step != "outer/specify" {
		t.Errorf("status = %s, newest act = %+v: want a failed run that ana left at outer/specify", rec.Status, last)
	}
	if _, stdout, _ := command(ws, "waiting"); !strings.Contains(stdout, "no run waits for a person") {
		t.Errorf("the run still waits:\n%s", stdout)
	}
	if worker.sessions != sessions {
		t.Errorf("to leave a run started %d session(s)", worker.sessions-sessions)
	}
}

func TestDecisionsPrintsEveryDecisionTheNewestFirst(t *testing.T) {
	ws := workspace(t, passing)
	if code, stdout, _ := command(ws, "decisions"); code != 0 || !strings.Contains(stdout, "no decision was recorded") {
		t.Fatalf("a workspace without a decision: code=%d stdout=%q", code, stdout)
	}
	install(t, ws, withSignOff)
	worker := &writingAgent{}
	produce(ws, worker, "produce", "Customers can cancel an order.")
	rec, err := journal.Latest(ws)
	if err != nil {
		t.Fatal(err)
	}
	produce(ws, worker, "approve", "--by", "ben")
	// A file changes after the approval, and ana rejects the new content.
	if err := os.WriteFile(filepath.Join(ws, "specs", "a.md"), []byte("# A, changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	produce(ws, worker, "approve", "--reject", "--reason", "UC-002 misses the refund.", "--by", "ana")

	code, stdout, stderr := command(ws, "decisions")

	if code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	rejected := strings.Index(stdout, "ana rejected demo/sign at gate outer/review, run "+rec.ID+": 2 file(s), sha256:")
	approved := strings.Index(stdout, "ben approved demo/sign at gate outer/review, run "+rec.ID+": 2 file(s), sha256:")
	if rejected < 0 || approved < rejected || !strings.Contains(stdout, "reason: UC-002 misses the refund.") {
		t.Errorf("want both decisions, the rejection of ana first, with its reason:\n%s", stdout)
	}

	_, stdout, _ = command(ws, "decisions", "--json")
	var log []map[string]any
	if err := json.Unmarshal([]byte(stdout), &log); err != nil || len(log) != 2 || log[0]["by"] != "ana" || log[1]["by"] != "ben" || log[0]["digest"] == log[1]["digest"] {
		t.Errorf("json = %s (%v), want two decisions with two digests", stdout, err)
	}
}

func TestChangesPrintsWhatARunChangedInOneFile(t *testing.T) {
	ws := workspace(t, passing)
	for _, args := range [][]string{
		{"init", "--quiet"},
		{"add", "--all"},
		{"-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "--quiet", "--message", "start"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = ws
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	produce(ws, &writingAgent{}, "produce", "Customers can cancel an order.")
	if err := os.WriteFile(filepath.Join(ws, "specs", "a.md"), []byte("# A\nA new line.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := command(ws, "changes", "--file", "specs/a.md")
	if code != 0 || !strings.Contains(stdout, "specs/a.md: changed, +1 -0 since run ") || !strings.Contains(stdout, "+A new line.") {
		t.Errorf("a changed file: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	// The agent wrote specs/b.md: the commit does not have it.
	_, stdout, _ = command(ws, "changes", "--file", "specs/b.md")
	if !strings.Contains(stdout, "specs/b.md: new, +1 -0") || !strings.Contains(stdout, "+# B") {
		t.Errorf("a new file:\n%s", stdout)
	}
	_, stdout, _ = command(ws, "changes", "--file", "factory.yaml")
	if !strings.Contains(stdout, "factory.yaml did not change since run ") {
		t.Errorf("an unchanged file:\n%s", stdout)
	}
	_, stdout, _ = command(ws, "changes", "--file", "specs/a.md", "--whole")
	if stdout != "# A\nA new line.\n" {
		t.Errorf("the whole file: %q", stdout)
	}
	if code, _, stderr := command(ws, "changes", "--file", "../outside"); code != 2 || !strings.Contains(stderr, "not a file inside the workspace") {
		t.Errorf("a path outside the workspace: code=%d stderr=%q", code, stderr)
	}
}
