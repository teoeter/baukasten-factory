package ui

import (
	"testing"

	"github.com/teoeter/baukasten-factory/internal/journal"
	"github.com/teoeter/baukasten-factory/internal/progress"
)

func TestTheRowOfAStepShowsTheTaskItsLoopWorksOn(t *testing.T) {
	m := started()
	m.Apply(progress.LoopStarted{Addr: build, Loop: "inner", Pass: 1, MaxPasses: 3}, at(1))
	m.Apply(progress.AgentStarted{Addr: implement, Attempt: 1, MaxAttempts: 3}, at(2))

	m.Apply(progress.TaskStarted{Addr: build, ID: "T2", Title: "Mark a task as done", Index: 2, Total: 3, BudgetUSD: 34}, at(3))

	if got := m.state(m.Row(build)); got != "inner loop · task 2 of 3 · T2" {
		t.Errorf("state = %q, want the loop and its task", got)
	}
	if m.Row(implement).Phase != Todo {
		t.Errorf("implement is %s, want todo: a new task starts the loop over", m.Row(implement).Phase)
	}
	if m.BudgetUSD != 34 {
		t.Errorf("budget = %v, want the budget of the run with its tasks", m.BudgetUSD)
	}

	m.Apply(progress.TaskFinished{Addr: build, ID: "T2", Index: 2, Total: 3, Status: journal.TaskPassed}, at(4))

	if got := m.state(m.Row(build)); got != "inner loop" {
		t.Errorf("state = %q after the task passed, want the loop alone", got)
	}
}

func TestARunWhoseTasksCouldNotRunSaysSoInTheRowOfTheStep(t *testing.T) {
	m := started()
	state := newRun()
	state.Status, state.Reason = journal.Failed, journal.ReasonTasks
	for i := range state.Steps {
		if state.Steps[i].Step == "build" {
			state.Steps[i].Status = journal.StepFailed
		}
	}

	m.Apply(progress.RunFinished{Run: state}, at(5))

	if got := m.Row(build).Reason; got != "the tasks could not run" {
		t.Errorf("reason = %q, want that the tasks could not run", got)
	}
}

func TestAResumedTaskKeepsTheRowsOfTheStepsItPassedBefore(t *testing.T) {
	m := started()
	m.Apply(progress.LoopStarted{Addr: build, Loop: "inner", Pass: 1, MaxPasses: 3}, at(1))
	m.Row(implement).Phase = Passed

	m.Apply(progress.TaskStarted{Addr: build, ID: "T2", Title: "Mark a task as done", Index: 2, Total: 3, Resumed: true}, at(2))

	if m.Row(implement).Phase != Passed {
		t.Errorf("implement is %s, want passed: a resumed task goes on where it stopped", m.Row(implement).Phase)
	}
	if got := m.state(m.Row(build)); got != "inner loop · task 2 of 3 · T2" {
		t.Errorf("state = %q, want the loop and its task", got)
	}
}
