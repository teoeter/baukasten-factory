package runner

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/internal/agent"
	"github.com/teoeter/baukasten-factory/internal/factory"
	"github.com/teoeter/baukasten-factory/internal/factorytest"
	"github.com/teoeter/baukasten-factory/internal/journal"
	"github.com/teoeter/baukasten-factory/internal/runcfg"
)

// tasksFactoryYAML is factoryYAML whose step outer/build runs its loop once
// for each task of a task file under plans/.
var tasksFactoryYAML = strings.Replace(factoryYAML, "        loop: inner\n", "        loop: inner\n        tasks: \"plans/*.tasks.yaml\"\n", 1)

const taskFilePath = "plans/PLAN-001-demo.tasks.yaml"

// twoTasks lists T2 before T1, which T2 needs: the engine runs T1 first.
const twoTasks = `apiVersion: fgc/v1alpha1
kind: Tasks
tasks:
  - id: T2
    title: Mark a task as done
    covers: [UC-002]
    files: [app/code.txt]
    needs: [T1]
  - id: T1
    title: Add a task
    covers: [UC-001]
    files: [app/code.txt]
`

// setupTasks is setup with tasksFactoryYAML. It writes taskFile to
// taskFilePath unless taskFile is empty.
func setupTasks(t *testing.T, contractSrc string, v validators, taskFile string) *fixture {
	t.Helper()
	fx := setup(t, contractSrc, v)
	f, err := factory.Parse([]byte(tasksFactoryYAML))
	if err != nil {
		t.Fatal(err)
	}
	fx.runner.Factory = f
	write(t, fx.ws, "factory.yaml", tasksFactoryYAML)
	if taskFile != "" {
		write(t, fx.ws, taskFilePath, taskFile)
	}
	return fx
}

// commitTasks makes the workspace of fx a git repository, lets the run start
// from its commit, and only then writes the task file, so that the change
// touched it. It returns the commit.
func commitTasks(t *testing.T, fx *fixture, taskFile string) string {
	t.Helper()
	factorytest.Commit(t, fx.ws)
	head := gitIn(t, fx.ws, "rev-parse", "HEAD")
	fx.run.Origin = &journal.Origin{Commit: head}
	write(t, fx.ws, taskFilePath, taskFile)
	return head
}

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// tagged lists every attempt of run as loop/step@task.
func tagged(run *journal.Run) string {
	var out []string
	for _, a := range run.Attempts {
		out = append(out, a.Loop+"/"+a.Step+"@"+a.Task)
	}
	return strings.Join(out, " ")
}

// inOrder fails the test unless every want is in text, each after the one
// before it.
func inOrder(t *testing.T, text string, wants ...string) {
	t.Helper()
	at := 0
	for _, want := range wants {
		i := strings.Index(text[at:], want)
		if i < 0 {
			t.Fatalf("%q is missing, or comes too early, in:\n%s", want, text)
		}
		at += i + len(want)
	}
}

func readRunFile(t *testing.T, run *journal.Run, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(run.Dir(), filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestEachTaskRunsTheInnerLoopOnceInTheOrderOfItsNeeds(t *testing.T) {
	fx := setupTasks(t, contractYAML, passing, twoTasks)

	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
	}
	want := "outer/specify@ inner/implement@T1 inner/verify@T1 inner/implement@T2 inner/verify@T2 outer/build@ outer/review@"
	if got := tagged(fx.run); got != want {
		t.Errorf("attempts = %s\nwant       %s", got, want)
	}
	for _, a := range fx.run.Attempts {
		if a.Step == "implement" && a.Attempt != 1 {
			t.Errorf("implement of %s is attempt %d, want 1: each task counts its own attempts", a.Task, a.Attempt)
		}
	}
	l := fx.run.Ledger
	if l == nil || l.Step != "outer/build" || l.File != taskFilePath || len(l.SHA256) != 64 || len(l.Tasks) != 2 ||
		l.Tasks[0].ID != "T1" || l.Tasks[0].Status != journal.TaskPassed || l.Tasks[1].ID != "T2" || l.Tasks[1].Status != journal.TaskPassed {
		t.Errorf("ledger = %+v, want T1 and T2 passed, in that order", l)
	}
	if got := readRunFile(t, fx.run, "tasks.yaml"); got != twoTasks {
		t.Errorf("the run keeps no copy of the task file: %q", got)
	}
	handoff := readRunFile(t, fx.run, "tasks/T1/handoff.md")
	for _, want := range []string{"# Handoff of task T1: Add a task", "Not known: the run did not start from a git commit.", "## Report of inner/implement\n\nWrote app/code.txt."} {
		if !strings.Contains(handoff, want) {
			t.Errorf("handoff of T1 lacks %q:\n%s", want, handoff)
		}
	}
}

func TestWithoutATaskFileTheLoopRunsOnceAsBefore(t *testing.T) {
	fx := setupTasks(t, contractYAML, passing, "")

	fx.start(Options{})

	if fx.run.Status != journal.Completed || fx.run.Ledger != nil {
		t.Fatalf("status = %s, ledger = %+v; want completed without a ledger", fx.run.Status, fx.run.Ledger)
	}
	if got := tagged(fx.run); got != "outer/specify@ inner/implement@ inner/verify@ outer/build@ outer/review@" {
		t.Errorf("attempts = %s, want one pass of the loop without a task", got)
	}
}

func TestAFailedTaskFailsTheRunAndAResumeContinuesAtIt(t *testing.T) {
	fx := setupTasks(t, contractYAML, passing, twoTasks)
	implements := 0
	fx.agent.do = func(_ int, task agent.Task) (agent.Result, error) {
		if strings.Contains(task.System, "step outer/specify") {
			write(t, fx.ws, "specs/a.md", "ok")
			return agent.Result{Report: "Wrote specs/a.md."}, nil
		}
		implements++
		content := "v2"
		if implements == 2 {
			content = "bad" // the code of T2 fails the tests of inner/verify
		}
		write(t, fx.ws, "app/code.txt", content)
		return agent.Result{Report: "Wrote app/code.txt."}, nil
	}

	fx.start(Options{})

	if fx.run.Status != journal.Failed || !strings.HasPrefix(fx.run.Message, "task T2 (Mark a task as done) failed: ") {
		t.Fatalf("status = %s, message = %q; want a failure that names T2", fx.run.Status, fx.run.Message)
	}
	if got := fx.run.Ledger.Task("T1").Status + " " + fx.run.Ledger.Task("T2").Status; got != "passed failed" {
		t.Errorf("tasks are %s, want T1 passed and T2 failed", got)
	}

	// A person repairs the file by hand and resumes.
	write(t, fx.ws, "app/code.txt", "v2")
	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
	}
	if implements != 2 {
		t.Errorf("%d implement sessions, want 2: T1 does not run again and T2 starts with its gate", implements)
	}
	if strings.Count(tagged(fx.run), "@T1") != 2 {
		t.Errorf("attempts = %s, want the two of T1 from the first run only", tagged(fx.run))
	}
}

func TestAResumedRunClosesATaskWhoseLoopHadPassedAndGoesOn(t *testing.T) {
	fx := setupTasks(t, contractYAML, passing, twoTasks)

	fx.start(Options{Until: &verify})

	if fx.run.Status != journal.Stopped || fx.run.Ledger.Task("T1").Status != journal.TaskRunning {
		t.Fatalf("status = %s, T1 = %s; want stopped with T1 still running", fx.run.Status, fx.run.Ledger.Task("T1").Status)
	}

	fx.start(Options{})

	if fx.run.Status != journal.Completed || fx.run.Ledger.Task("T1").Status != journal.TaskPassed {
		t.Fatalf("status = %s, T1 = %s; want completed and T1 passed", fx.run.Status, fx.run.Ledger.Task("T1").Status)
	}
	if got := fx.agent.steps(); got != "outer/specify inner/implement inner/implement" {
		t.Errorf("agents worked on %q, want one implement session per task", got)
	}
}

func TestAnInvalidTaskFileFailsTheRunAtTheStep(t *testing.T) {
	cycle := `apiVersion: fgc/v1alpha1
kind: Tasks
tasks:
  - id: T1
    title: One
    needs: [T2]
  - id: T2
    title: Two
    needs: [T1]
`
	fx := setupTasks(t, contractYAML, passing, cycle)

	fx.start(Options{})

	if fx.run.Status != journal.Failed || fx.run.Reason != journal.ReasonTasks || fx.status(build) != journal.StepFailed {
		t.Fatalf("status = %s, reason = %s, build = %s; want build failed for its tasks", fx.run.Status, fx.run.Reason, fx.status(build))
	}
	if !strings.Contains(fx.run.Message, taskFilePath) || !strings.Contains(fx.run.Message, "cycle") {
		t.Errorf("message = %q, want the file and the rule it broke", fx.run.Message)
	}
	if got := fx.agent.steps(); got != "outer/specify" {
		t.Errorf("agents worked on %q, want no session in the loop", got)
	}
}

func TestMoreThanOneTaskFileThatTheChangeTouchedFailsTheRun(t *testing.T) {
	fx := setupTasks(t, contractYAML, passing, "")
	commitTasks(t, fx, twoTasks)
	write(t, fx.ws, "plans/PLAN-002-more.tasks.yaml", twoTasks)

	fx.start(Options{})

	if fx.run.Status != journal.Failed || fx.run.Reason != journal.ReasonTasks {
		t.Fatalf("status = %s, reason = %s; want failed for its tasks", fx.run.Status, fx.run.Reason)
	}
	if !strings.Contains(fx.run.Message, taskFilePath) || !strings.Contains(fx.run.Message, "plans/PLAN-002-more.tasks.yaml") {
		t.Errorf("message = %q, want both files named", fx.run.Message)
	}
}

func TestWithoutACommitTheLastTaskFileCounts(t *testing.T) {
	fx := setupTasks(t, contractYAML, passing, twoTasks)
	write(t, fx.ws, "plans/PLAN-002-more.tasks.yaml", "apiVersion: fgc/v1alpha1\nkind: Tasks\ntasks:\n  - id: T9\n    title: The last one\n")

	fx.start(Options{})

	if l := fx.run.Ledger; l == nil || l.File != "plans/PLAN-002-more.tasks.yaml" || len(l.Tasks) != 1 {
		t.Errorf("ledger = %+v, want the last task file in the order of names", l)
	}
}

func TestTasksKeepSnapshotsInHiddenRefsAndLeaveHeadAlone(t *testing.T) {
	fx := setupTasks(t, contractYAML, passing, "")
	start := commitTasks(t, fx, twoTasks)

	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
	}
	t1, t2 := fx.run.Ledger.Task("T1"), fx.run.Ledger.Task("T2")
	if t1.Base == "" || t1.Head == "" || t2.Base == "" || t2.Head == "" {
		t.Fatalf("T1 = %+v, T2 = %+v; want a base and a head for each", t1, t2)
	}
	if got := gitIn(t, fx.ws, "rev-parse", "refs/factory/"+fx.run.ID+"/T2/head"); got != t2.Head {
		t.Errorf("the ref of the head of T2 is %s, want %s", got, t2.Head)
	}
	if gitIn(t, fx.ws, "rev-parse", t1.Base+"^") != start || gitIn(t, fx.ws, "rev-parse", t2.Base+"^") != t1.Head {
		t.Error("the snapshots do not follow each other: T1 starts from the run's commit, T2 from the end of T1")
	}
	if gitIn(t, fx.ws, "rev-parse", "HEAD") != start {
		t.Error("the run moved HEAD")
	}
	if got := readRunFile(t, fx.run, "tasks/T1/handoff.md"); !strings.Contains(got, "## Files changed\n\n- `app/code.txt`\n") {
		t.Errorf("handoff of T1:\n%s\nwant app/code.txt, which T1 created", got)
	}
	if got := readRunFile(t, fx.run, "tasks/T2/handoff.md"); !strings.Contains(got, "## Files changed\n\nNone.\n") {
		t.Errorf("handoff of T2:\n%s\nwant no file: T2 wrote what T1 had written", got)
	}
}

func TestAFailedGateAfterTheTasksRunsTheLoopOnceMoreWithoutATask(t *testing.T) {
	v := validators{"format": passing["format"], "tests": passing["tests"], "built": fileHas("app/code.txt", "v3")}
	fx := setupTasks(t, contractYAML, v, twoTasks)
	good := fx.agent.do
	fx.agent.do = func(n int, task agent.Task) (agent.Result, error) {
		if strings.Contains(task.Prompt, "sent this loop back") {
			write(t, fx.ws, "app/code.txt", "v3")
			return agent.Result{Report: "Repaired."}, nil
		}
		return good(n, task)
	}

	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
	}
	if !strings.Contains(tagged(fx.run), "inner/verify@T2 outer/build@ inner/implement@ inner/verify@ outer/build@") {
		t.Errorf("attempts = %s, want a pass of the loop without a task after the failed gate", tagged(fx.run))
	}
	if got := fx.run.Step(build).Attempts; got != 2 {
		t.Errorf("build attempts = %d, want 2", got)
	}
}

func TestEachTaskAddsToTheBudgetOfTheRun(t *testing.T) {
	fx := setupTasks(t, contractYAML, passing, twoTasks)
	cfg, err := runcfg.Parse([]byte("apiVersion: factory-runner/v1alpha1\nkind: Runner\nbudget_usd: 1\nbudget_usd_per_task: 0.5\n"), fx.runner.Factory)
	if err != nil {
		t.Fatal(err)
	}
	fx.runner.Config = cfg

	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed: two tasks raise the limit to $2", fx.run.Status, fx.run.Message)
	}
	if got := fx.agent.tasks[2].BudgetUSD; got < 0.99 || got > 1.01 {
		t.Errorf("budget of the session of T2 = %v, want what is left of $2", got)
	}
}

func TestATaskReportsItsStartAndItsEndAsEvents(t *testing.T) {
	fx := setupTasks(t, contractYAML, passing, twoTasks)
	rec := &recorder{}
	fx.runner.Events = rec

	fx.start(Options{})

	inOrder(t, strings.Join(rec.lines, "\n"),
		"loop inner at outer/build: pass 1 of 3",
		"task started outer/build: T1 1 of 2",
		"agent started inner/implement: 1 of 3",
		"gate finished inner/verify: pass",
		"task finished outer/build: T1 passed",
		"task started outer/build: T2 2 of 2",
		"agent started inner/implement: 1 of 3",
		"task finished outer/build: T2 passed",
		"gate started outer/build",
	)
}

// failingT2 lets the second implement session of fx write code that fails
// the tests of inner/verify. That session belongs to T2. It returns the
// number of implement sessions so far.
func failingT2(t *testing.T, fx *fixture) *int {
	t.Helper()
	implements := 0
	fx.agent.do = func(_ int, task agent.Task) (agent.Result, error) {
		if strings.Contains(task.System, "step outer/specify") {
			write(t, fx.ws, "specs/a.md", "ok")
			return agent.Result{Report: "Wrote specs/a.md."}, nil
		}
		implements++
		content := "v2"
		if implements == 2 {
			content = "bad"
		}
		write(t, fx.ws, "app/code.txt", content)
		return agent.Result{Report: "Wrote app/code.txt."}, nil
	}
	return &implements
}

func TestAFailedTaskThatAResumeContinuesIsRunningAgainUntilItEnds(t *testing.T) {
	fx := setupTasks(t, contractYAML, passing, twoTasks)
	failingT2(t, fx)
	fx.start(Options{})
	if got := fx.run.Ledger.Task("T2").Status; got != journal.TaskFailed {
		t.Fatalf("T2 = %s after the first run, want failed", got)
	}
	base := fx.run.Ledger.Task("T2").Base

	// A person repairs the file by hand and resumes, up to the gate of
	// inner/verify only.
	write(t, fx.ws, "app/code.txt", "v2")
	fx.start(Options{Until: &verify})

	if fx.run.Status != journal.Stopped {
		t.Fatalf("status = %s (%s), want stopped", fx.run.Status, fx.run.Message)
	}
	t2 := fx.run.Ledger.Task("T2")
	if t2.Status != journal.TaskRunning || t2.Base != base {
		t.Errorf("T2 = %+v, want running again with the base it had", t2)
	}
	if got := fx.status(implement); got != journal.StepPassed {
		t.Errorf("implement = %s, want passed: the task goes on where it stopped", got)
	}
}

func TestOnlyATaskThatStartsAnewSaysItStartsAnew(t *testing.T) {
	fx := setupTasks(t, contractYAML, passing, twoTasks)
	rec := &recorder{}
	fx.runner.Events = rec

	fx.start(Options{Until: &verify})
	fx.start(Options{})

	inOrder(t, strings.Join(rec.lines, "\n"),
		"task started outer/build: T1 1 of 2, resumed false",
		"run started: demo",
		"task started outer/build: T1 1 of 2, resumed true",
		"task finished outer/build: T1 passed",
		"task started outer/build: T2 2 of 2, resumed false",
	)
}

func TestTheFailureOfATaskNamesItInTheEventAndInTheRecordOnce(t *testing.T) {
	fx := setupTasks(t, contractYAML, passing, twoTasks)
	failingT2(t, fx)
	rec := &recorder{}
	fx.runner.Events = rec

	fx.start(Options{})
	// The resume fails at the same task again: nobody repaired the file.
	fx.start(Options{})

	if fx.run.Status != journal.Failed || strings.Count(fx.run.Message, "task T2") != 1 ||
		!strings.HasPrefix(fx.run.Message, "task T2 (Mark a task as done) failed: ") {
		t.Fatalf("status = %s, message = %q; want a failure that names T2 once", fx.run.Status, fx.run.Message)
	}
	var failed []string
	for _, line := range rec.lines {
		if strings.HasPrefix(line, "run failed: ") {
			failed = append(failed, strings.TrimPrefix(line, "run failed: "))
		}
	}
	if len(failed) != 2 || failed[0] != fx.run.Message || failed[1] != fx.run.Message {
		t.Errorf("run failed events = %q, want twice the message of the record %q", failed, fx.run.Message)
	}
}

func TestALoopThatRanWithoutATaskFileDoesNotTakeOneThatAppearsLater(t *testing.T) {
	fx := setupTasks(t, contractYAML, passing, "")
	fx.start(Options{Until: &verify})

	write(t, fx.ws, taskFilePath, twoTasks)
	fx.start(Options{})

	if fx.run.Status != journal.Completed || fx.run.Ledger != nil {
		t.Fatalf("status = %s (%s), ledger = %+v; want completed without a ledger", fx.run.Status, fx.run.Message, fx.run.Ledger)
	}
	if got := tagged(fx.run); got != "outer/specify@ inner/implement@ inner/verify@ outer/build@ outer/review@" {
		t.Errorf("attempts = %s, want one pass of the loop without a task", got)
	}
}

func TestAResumeBeforeTheFirstSnapshotOfATaskStartsThatTask(t *testing.T) {
	fx := setupTasks(t, contractYAML, passing, "")
	start := commitTasks(t, fx, twoTasks)
	// A ref where the base of T1 would go makes its snapshot fail, after
	// the ledger was saved.
	blocker := "refs/factory/" + fx.run.ID + "/T1"
	gitIn(t, fx.ws, "update-ref", blocker, start)

	fx.start(Options{})

	if fx.run.Status != journal.Failed || fx.run.Reason != journal.ReasonTasks {
		t.Fatalf("status = %s, reason = %s (%s); want failed at the snapshot", fx.run.Status, fx.run.Reason, fx.run.Message)
	}
	if t1 := fx.run.Ledger.Task("T1"); t1.Status != journal.TaskTodo || t1.Base != "" {
		t.Fatalf("T1 = %+v, want todo without a base", t1)
	}

	gitIn(t, fx.ws, "update-ref", "-d", blocker)
	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
	}
	t1 := fx.run.Ledger.Task("T1")
	if t1.Status != journal.TaskPassed || t1.Base == "" || gitIn(t, fx.ws, "rev-parse", t1.Base+"^") != start {
		t.Errorf("T1 = %+v, want passed with a base that follows the run's commit", t1)
	}
	want := "outer/specify@ inner/implement@T1 inner/verify@T1 inner/implement@T2 inner/verify@T2 outer/build@ outer/review@"
	if got := tagged(fx.run); got != want {
		t.Errorf("attempts = %s\nwant       %s", got, want)
	}
}
