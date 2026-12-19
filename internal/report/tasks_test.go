package report

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/internal/factory"
	"github.com/teoeter/baukasten-factory/internal/journal"
	"github.com/teoeter/baukasten-factory/internal/progress"
)

var build = factory.Address{Loop: "outer", Step: "build"}

func runWithTasks() *journal.Run {
	return &journal.Run{
		ID: "20261219-101500-a1b2", Request: "Customers can cancel an order.", Status: journal.Failed,
		Steps: []*journal.Step{{Loop: "outer", Step: "build", Status: journal.StepTodo}},
		Ledger: &journal.Ledger{Step: "outer/build", File: "plans/PLAN-002-cancel.tasks.yaml", Tasks: []journal.LedgerTask{
			{ID: "T1", Title: "Cancel an order", Status: journal.TaskPassed},
			{ID: "T2", Title: "Refund the order | in part", Status: journal.TaskFailed},
		}},
	}
}

func TestThePlainLinesSayWhenATaskStartsAndEnds(t *testing.T) {
	var out bytes.Buffer
	lines := Lines{W: &out}

	lines.Handle(progress.TaskStarted{Addr: build, ID: "T2", Title: "Mark a task as done", Index: 2, Total: 3})
	lines.Handle(progress.TaskFinished{Addr: build, ID: "T2", Title: "Mark a task as done", Index: 2, Total: 3, Status: journal.TaskPassed})

	want := "task T2 (2 of 3): started: Mark a task as done\ntask T2 (2 of 3): passed\n"
	if out.String() != want {
		t.Errorf("lines = %q, want %q", out.String(), want)
	}
}

func TestThePlainLineOfAResumedTaskSaysItContinues(t *testing.T) {
	var out bytes.Buffer

	Lines{W: &out}.Handle(progress.TaskStarted{Addr: build, ID: "T2", Title: "Mark a task as done", Index: 2, Total: 3, Resumed: true})

	if want := "task T2 (2 of 3): continues: Mark a task as done\n"; out.String() != want {
		t.Errorf("line = %q, want %q", out.String(), want)
	}
}

func TestTheStatusOfARunListsItsTasks(t *testing.T) {
	var out bytes.Buffer

	Run(&out, runWithTasks())

	for _, want := range []string{
		"\n  tasks of outer/build, from plans/PLAN-002-cancel.tasks.yaml:\n",
		fmt.Sprintf("  %-17s %s  %s\n", "passed", "T1", "Cancel an order"),
		fmt.Sprintf("  %-17s %s  %s\n", "failed", "T2", "Refund the order | in part"),
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("status lacks %q:\n%s", want, out.String())
		}
	}
}

func TestTheStatusOfARunWithoutTasksHasNoTaskList(t *testing.T) {
	var out bytes.Buffer
	run := runWithTasks()
	run.Ledger = nil

	Run(&out, run)

	if strings.Contains(out.String(), "tasks of") {
		t.Errorf("status lists tasks:\n%s", out.String())
	}
}

func TestTheSummaryListsTheTasksAfterWhatChanged(t *testing.T) {
	var out bytes.Buffer

	Summary(&out, SummaryInput{Run: runWithTasks()})

	text := out.String()
	want := "## Tasks\n\nThe step outer/build worked through `plans/PLAN-002-cancel.tasks.yaml`, one task after the other.\n\n" +
		"| Task | Title | Status |\n|---|---|---|\n" +
		"| T1 | Cancel an order | passed |\n" +
		"| T2 | Refund the order \\| in part | failed |\n\n"
	if !strings.Contains(text, want) {
		t.Fatalf("summary lacks the tasks:\n%s", text)
	}
	if strings.Index(text, "## What changed") > strings.Index(text, "## Tasks") {
		t.Error("the tasks come before what changed")
	}
}
