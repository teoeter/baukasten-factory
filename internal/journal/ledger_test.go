package journal

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestALedgerAndTheTaskOfAnAttemptSurviveSaveAndLoad(t *testing.T) {
	ws := t.TempDir()
	run, err := Create(ws, "Add a loyalty programme.", walk, at(21))
	if err != nil {
		t.Fatal(err)
	}
	run.Ledger = &Ledger{Step: "outer/build", File: "plans/PLAN-002-points.tasks.yaml", SHA256: "ab12", Tasks: []LedgerTask{
		{ID: "T1", Title: "Earn points", Status: TaskPassed, Base: "c1", Head: "c2"},
		{ID: "T2", Title: "Spend points", Status: TaskRunning, Base: "c2"},
	}}
	run.Attempts = append(run.Attempts, Attempt{Seq: 1, Loop: "inner", Step: "implement", Task: "T2", Dir: "001-inner-implement"})
	if err := run.Save(); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load(ws, run.ID)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(loaded.Ledger, run.Ledger) || loaded.Attempts[0].Task != "T2" {
		t.Errorf("ledger = %+v, task = %q; want what was saved", loaded.Ledger, loaded.Attempts[0].Task)
	}
}

func TestALedgerSaysWhereItsTasksStand(t *testing.T) {
	l := &Ledger{Tasks: []LedgerTask{{ID: "T1", Status: TaskPassed}, {ID: "T2", Status: TaskFailed}}}

	if got := l.Passed(); len(got) != 1 || !got["T1"] {
		t.Errorf("Passed = %v, want T1 only", got)
	}
	if l.Done() {
		t.Error("Done = true with a failed task")
	}
	l.Task("T2").Status = TaskPassed
	if !l.Done() || l.Task("T9") != nil {
		t.Errorf("Done = %v, Task(T9) = %v; want done and no T9", l.Done(), l.Task("T9"))
	}
}

func TestARunWithoutTasksKeepsItsRecordAsBefore(t *testing.T) {
	run, err := Create(t.TempDir(), "Add a loyalty programme.", walk, at(21))
	if err != nil {
		t.Fatal(err)
	}
	run.Attempts = append(run.Attempts, Attempt{Seq: 1, Loop: "outer", Step: "specify", Dir: "001-outer-specify"})
	if err := run.Save(); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(filepath.Join(run.Dir(), "run.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"ledger"`) || strings.Contains(string(raw), `"task"`) {
		t.Errorf("run.json has a ledger or a task key:\n%s", raw)
	}
}

func TestReadFileReadsAFileOfTheRunOnly(t *testing.T) {
	run, err := Create(t.TempDir(), "Add a loyalty programme.", walk, at(21))
	if err != nil {
		t.Fatal(err)
	}
	if err := run.WriteFile("tasks.yaml", "kind: Tasks\n"); err != nil {
		t.Fatal(err)
	}

	got, err := run.ReadFile("tasks.yaml")
	if err != nil || string(got) != "kind: Tasks\n" {
		t.Errorf("ReadFile = %q, %v; want the file", got, err)
	}
	if _, err := run.ReadFile("../x"); err == nil {
		t.Error("ReadFile read outside the run")
	}
}
