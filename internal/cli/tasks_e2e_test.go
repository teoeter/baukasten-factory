package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/teoeter/baukasten-factory/internal/agent"
	"github.com/teoeter/baukasten-factory/internal/journal"
)

// taskAgent stands in for the agents of the shipped factory. At
// inner/implement it adds a comment to app/list.go that names the task in
// its prompt; at every other step it changes nothing. It keeps every task
// it was given.
type taskAgent struct {
	mu    sync.Mutex
	tasks []agent.Task
}

func (a *taskAgent) Run(_ context.Context, task agent.Task) (agent.Result, error) {
	a.mu.Lock()
	a.tasks = append(a.tasks, task)
	a.mu.Unlock()
	if !strings.Contains(task.System, "step inner/implement") {
		return agent.Result{SessionID: "s", Report: "Nothing to change.", CostUSD: 0.01, Turns: 1}, nil
	}
	id := "none"
	if _, rest, ok := strings.Cut(task.Prompt, "# Your task\n\nTask "); ok {
		if _, after, ok := strings.Cut(rest, "`"); ok {
			id, _, _ = strings.Cut(after, "`")
		}
	}
	path := filepath.Join(task.Workspace, "app", "list.go")
	src, err := os.ReadFile(path)
	if err != nil {
		return agent.Result{}, err
	}
	if err := os.WriteFile(path, append(src, []byte("\n// Task "+id+" was here.\n")...), 0o644); err != nil {
		return agent.Result{}, err
	}
	return agent.Result{SessionID: "s", Report: "Added a comment for " + id + " to app/list.go.", CostUSD: 0.01, Turns: 1}, nil
}

// implementPrompts are the prompts of the sessions at inner/implement.
func (a *taskAgent) implementPrompts() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []string
	for _, task := range a.tasks {
		if strings.Contains(task.System, "step inner/implement") {
			out = append(out, task.Prompt)
		}
	}
	return out
}

// commentTasks lists T2 before T1, which T2 needs.
const commentTasks = `apiVersion: fgc/v1alpha1
kind: Tasks
tasks:
  - id: T2
    title: Say in a comment that task T2 was here
    covers: [UC-002, UC-003]
    files: [app/list.go]
    needs: [T1]
  - id: T1
    title: Say in a comment that task T1 was here
    covers: [UC-001]
    files: [app/list.go]
`

func TestTheShippedFactoryBuildsAChangeTaskByTask(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the tests of the shop many times")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	ws := shopWorkspace(t)
	git(t, ws, "init", "--quiet", "--initial-branch", "main")
	git(t, ws, "add", "--all")
	git(t, ws, "commit", "--quiet", "--message", "start")
	start := git(t, ws, "rev-parse", "HEAD")
	// The plan step of this change wrote a task file.
	if err := os.WriteFile(filepath.Join(ws, "plans", "PLAN-002-comments.tasks.yaml"), []byte(commentTasks), 0o644); err != nil {
		t.Fatal(err)
	}
	worker := &taskAgent{}

	code, stdout, stderr := produce(ws, worker, "produce", "--allow-dirty", "--from", "outer/build", "--until", "outer/build", "Say in comments which task changed the list.")

	if code != 0 {
		t.Fatalf("code = %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	for _, want := range []string{
		"task T1 (1 of 2): started: Say in a comment that task T1 was here",
		"task T1 (1 of 2): passed",
		"task T2 (2 of 2): started: Say in a comment that task T2 was here",
		"task T2 (2 of 2): passed",
		"gate outer/build: PASS",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout lacks %q:\n%s", want, stdout)
		}
	}

	rec, err := journal.Latest(ws)
	if err != nil {
		t.Fatal(err)
	}
	l := rec.Ledger
	if l == nil || l.File != "plans/PLAN-002-comments.tasks.yaml" || len(l.Tasks) != 2 || l.Tasks[0].ID != "T1" ||
		l.Tasks[0].Status != journal.TaskPassed || l.Tasks[1].Status != journal.TaskPassed || l.Tasks[1].Head == "" {
		t.Fatalf("ledger = %+v, want T1 and T2 passed with their snapshots", l)
	}
	if got := git(t, ws, "rev-parse", "refs/factory/"+rec.ID+"/T2/head"); got != l.Tasks[1].Head {
		t.Errorf("the ref of the head of T2 is %s, want %s", got, l.Tasks[1].Head)
	}
	if git(t, ws, "rev-parse", "HEAD") != start || git(t, ws, "diff", "--cached", "--name-only") != "" {
		t.Error("the run moved HEAD or changed the index")
	}

	prompts := worker.implementPrompts()
	if len(prompts) != 2 {
		t.Fatalf("%d session(s) at inner/implement, want one per task", len(prompts))
	}
	for _, want := range []string{"Task 2 of 2: `T2` Say in a comment that task T2 was here", "### Handoff of task T1: Say in a comment that task T1 was here", "- `app/list.go`"} {
		if !strings.Contains(prompts[1], want) {
			t.Errorf("the session of T2 lacks %q:\n%s", want, prompts[1])
		}
	}
	handoff, err := os.ReadFile(filepath.Join(rec.Dir(), "tasks", "T1", "handoff.md"))
	if err != nil || !strings.Contains(string(handoff), "- `app/list.go`") {
		t.Errorf("handoff of T1 = %q, %v; want app/list.go listed", handoff, err)
	}
	list, err := os.ReadFile(filepath.Join(ws, "app", "list.go"))
	if err != nil || !strings.Contains(string(list), "// Task T1 was here.\n\n// Task T2 was here.\n") {
		t.Errorf("app/list.go does not end with the comments of T1 and T2 in that order:\n%s", list)
	}

	_, status, _ := run(ws, nil, "status")
	if !strings.Contains(status, "tasks of outer/build, from plans/PLAN-002-comments.tasks.yaml:") {
		t.Errorf("status lacks the tasks:\n%s", status)
	}
}
