package main

import (
	"slices"
	"strings"
	"testing"

	"tasks/internal/fixture"
	"tasks/internal/protocol"
)

const (
	useCase1 = "specs/use-cases/UC-001-add-task.md"
	useCase2 = "specs/use-cases/UC-002-mark-done.md"
	plan     = "plans/PLAN-002-tasks.md"
	taskFile = "plans/PLAN-002-tasks.tasks.yaml"
)

const goodTasks = `apiVersion: fgc/v1alpha1
kind: Tasks
tasks:
  - id: T1
    title: Add a task
    covers: [UC-001]
    files: [app/list.go, app/list_test.go]
  - id: T2
    title: Mark a task as done
    covers: [UC-002]
    files: [app/list.go]
    needs: [T1]
`

// workspace holds two use cases, a plan and, unless tasks is empty, its
// task file.
func workspace(t *testing.T, tasks string, more map[string]string) protocol.Request {
	t.Helper()
	files := map[string]string{useCase1: "# UC-001", useCase2: "# UC-002", plan: "# PLAN-002"}
	if tasks != "" {
		files[taskFile] = tasks
	}
	for name, content := range more {
		files[name] = content
	}
	return fixture.Request(t, files)
}

// changed gives req a base and the files the change touched.
func changed(req protocol.Request, files ...string) protocol.Request {
	req.Base = "abc123"
	req.Changed = files
	return req
}

func run(t *testing.T, req protocol.Request) []protocol.Finding {
	t.Helper()
	findings, err := check(req)
	if err != nil {
		t.Fatal(err)
	}
	return findings
}

func TestATaskFileThatCoversEveryChangedUseCasePasses(t *testing.T) {
	findings := run(t, changed(workspace(t, goodTasks, nil), useCase1, useCase2, plan, taskFile))

	if len(findings) != 0 {
		t.Errorf("findings = %+v, want none", findings)
	}
}

func TestAChangedUseCaseThatNoTaskCoversIsReported(t *testing.T) {
	tasks := strings.Replace(goodTasks, "covers: [UC-002]", "covers: []", 1)

	findings := run(t, changed(workspace(t, tasks, nil), useCase1, useCase2, plan, taskFile))

	if !slices.Equal(fixture.Rules(findings), []string{"uncovered-use-case"}) || findings[0].Artifact != useCase2 {
		t.Errorf("findings = %+v, want UC-002 reported", findings)
	}
}

func TestAUseCaseTheChangeDidNotTouchNeedsNoTask(t *testing.T) {
	tasks := strings.Replace(goodTasks, "covers: [UC-002]", "covers: []", 1)

	findings := run(t, changed(workspace(t, tasks, nil), useCase1, plan, taskFile))

	if len(findings) != 0 {
		t.Errorf("findings = %+v, want none", findings)
	}
}

func TestACoveredIDThatIsNoUseCaseIsReported(t *testing.T) {
	tasks := strings.Replace(goodTasks, "covers: [UC-002]", "covers: [UC-002, UC-009]", 1)

	findings := run(t, changed(workspace(t, tasks, nil), useCase1, useCase2, plan, taskFile))

	if !slices.Equal(fixture.Rules(findings), []string{"unknown-use-case"}) || !strings.Contains(findings[0].Message, "UC-009") {
		t.Errorf("findings = %+v, want UC-009 reported", findings)
	}
}

func TestATaskWithMoreThanFiveFilesThatAreNotTestsIsReported(t *testing.T) {
	six := strings.Replace(goodTasks, "files: [app/list.go]\n", "files: [app/a.go, app/b.go, app/c.go, app/d.go, app/e.go, app/f.go, app/a_test.go]\n", 1)
	five := strings.Replace(goodTasks, "files: [app/list.go]\n", "files: [app/a.go, app/b.go, app/c.go, app/d.go, app/e.go, app/a_test.go, app/b_test.go]\n", 1)

	if got := fixture.Rules(run(t, changed(workspace(t, six, nil), useCase1, useCase2, plan, taskFile))); !slices.Equal(got, []string{"task-too-big"}) {
		t.Errorf("rules = %v for six files, want task-too-big", got)
	}
	if got := run(t, changed(workspace(t, five, nil), useCase1, useCase2, plan, taskFile)); len(got) != 0 {
		t.Errorf("findings = %+v for five files and two tests, want none", got)
	}
}

func TestATaskFileThatBreaksARuleOfTheEngineIsReported(t *testing.T) {
	tasks := strings.Replace(goodTasks, "needs: [T1]", "needs: [T3]", 1)

	findings := run(t, changed(workspace(t, tasks, nil), useCase1, useCase2, plan, taskFile))

	if !slices.Contains(fixture.Rules(findings), "unknown-need") {
		t.Errorf("findings = %+v, want the unknown need", findings)
	}
}

func TestATaskFileInAnotherFormIsReportedAtItsLine(t *testing.T) {
	tasks := strings.Replace(goodTasks, "    title: Add a task\n", "    title: Add: a task\n", 1)

	findings := run(t, changed(workspace(t, tasks, nil), useCase1, useCase2, plan, taskFile))

	if !slices.Equal(fixture.Rules(findings), []string{"task-file-form"}) || findings[0].Line != 5 || findings[0].Artifact != taskFile {
		t.Errorf("findings = %+v, want the form reported at line 5", findings)
	}
}

func TestAPlanWithoutATaskFileIsReported(t *testing.T) {
	findings := run(t, changed(workspace(t, "", nil), useCase1, plan))

	if !slices.Equal(fixture.Rules(findings), []string{"no-task-file"}) || !strings.Contains(findings[0].Message, taskFile) {
		t.Errorf("findings = %+v, want the missing task file named", findings)
	}
}

func TestAChangedPlanWhoseTaskFileExistsNeedsNoNewOne(t *testing.T) {
	findings := run(t, changed(workspace(t, goodTasks, nil), useCase1, plan))

	if len(findings) != 0 {
		t.Errorf("findings = %+v, want none: the plan already has its task file", findings)
	}
}

func TestOfSeveralChangedPlansOnlyTheOneWithoutATaskFileIsReported(t *testing.T) {
	older := "plans/PLAN-001-older.md"
	more := map[string]string{older: "# PLAN-001", "plans/PLAN-001-older.tasks.yaml": goodTasks}

	findings := run(t, changed(workspace(t, "", more), useCase1, older, plan))

	if !slices.Equal(fixture.Rules(findings), []string{"no-task-file"}) || findings[0].Artifact != plan || !strings.Contains(findings[0].Message, taskFile) {
		t.Errorf("findings = %+v, want only %s reported", findings, plan)
	}
}

func TestAChangedOlderPlanWithoutATaskFileIsToldToBeUndoneWhenTheChangeHasATaskFile(t *testing.T) {
	older := "plans/PLAN-001-older.md"
	more := map[string]string{older: "# PLAN-001"}

	findings := run(t, changed(workspace(t, goodTasks, more), useCase1, older, plan, taskFile))

	if !slices.Equal(fixture.Rules(findings), []string{"no-task-file"}) || findings[0].Artifact != older {
		t.Fatalf("findings = %+v, want only %s reported", findings, older)
	}
	// Writing a second task file would only lead to one-task-file, so the
	// way out is to undo the change to the older plan.
	if !strings.Contains(findings[0].Message, "undo the change to "+older) {
		t.Errorf("message = %q, want it to say to undo the change to %s", findings[0].Message, older)
	}
}

func TestTwoTaskFilesInOneChangeAreReported(t *testing.T) {
	other := "plans/PLAN-003-more.tasks.yaml"

	findings := run(t, changed(workspace(t, goodTasks, map[string]string{other: goodTasks}), useCase1, plan, taskFile, other))

	if !slices.Equal(fixture.Rules(findings), []string{"one-task-file", "one-task-file"}) {
		t.Errorf("findings = %+v, want both files reported", findings)
	}
}

func TestWithoutABaseEveryTaskFileCountsAndTogetherTheyCoverEveryUseCase(t *testing.T) {
	first := strings.Replace(goodTasks, "covers: [UC-002]", "covers: []", 1)
	second := "apiVersion: fgc/v1alpha1\nkind: Tasks\ntasks:\n  - id: T1\n    title: Mark a task as done\n    covers: [UC-002]\n"

	if got := run(t, workspace(t, first, map[string]string{"plans/PLAN-003-more.tasks.yaml": second})); len(got) != 0 {
		t.Errorf("findings = %+v, want none: the two files cover both use cases", got)
	}
	if got := fixture.Rules(run(t, workspace(t, first, nil))); !slices.Equal(got, []string{"uncovered-use-case"}) {
		t.Errorf("rules = %v, want UC-002 reported", got)
	}
}

func TestAChangeWithoutAPlanOrATaskFilePasses(t *testing.T) {
	if got := run(t, changed(workspace(t, "", nil))); len(got) != 0 {
		t.Errorf("findings = %+v, want none", got)
	}
	if got := run(t, workspace(t, "", nil)); len(got) != 0 {
		t.Errorf("findings = %+v without a base and without a task file, want none", got)
	}
}

func TestANewPlanWithoutATaskFileIsReportedEvenWhenTheChangeTouchedTheTaskFileOfAnOlderPlan(t *testing.T) {
	olderTasks := "plans/PLAN-001-older.tasks.yaml"
	more := map[string]string{"plans/PLAN-001-older.md": "# PLAN-001", olderTasks: goodTasks}

	findings := run(t, changed(workspace(t, "", more), useCase1, plan, olderTasks))

	if !slices.Equal(fixture.Rules(findings), []string{"no-task-file"}) || findings[0].Artifact != plan || !strings.Contains(findings[0].Message, taskFile) {
		t.Errorf("findings = %+v, want %s reported for its missing task file", findings, plan)
	}
}

func TestAMissingTaskFileIsReportedBesideTheFindingsOfTheTouchedTaskFile(t *testing.T) {
	olderTasks := "plans/PLAN-001-older.tasks.yaml"
	more := map[string]string{"plans/PLAN-001-older.md": "# PLAN-001", olderTasks: strings.Replace(goodTasks, "covers: [UC-002]", "covers: [UC-009]", 1)}

	findings := run(t, changed(workspace(t, "", more), useCase1, plan, olderTasks))

	if got := fixture.Rules(findings); !slices.Equal(got, []string{"no-task-file", "unknown-use-case"}) {
		t.Errorf("rules = %v, want the missing task file and the unknown use case", got)
	}
}
