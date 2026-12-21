package ops_test

import (
	"errors"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/core/factorytest"
	"github.com/teoeter/baukasten-factory/core/gate"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/ops"
	"github.com/teoeter/baukasten-factory/fgc/factory"
)

// recorded starts the record of a run in ws and lets shape change it.
func recorded(t *testing.T, ws string, at time.Time, shape func(*journal.Run)) *journal.Run {
	t.Helper()
	s, err := ops.Open(ws, "")
	if err != nil {
		t.Fatal(err)
	}
	run, err := journal.Create(ws, "Customers can cancel an order.", s.Factory.Walk(), at)
	if err != nil {
		t.Fatal(err)
	}
	shape(run)
	if err := run.Save(); err != nil {
		t.Fatal(err)
	}
	return run
}

func failedAt(loop, step, reason string) func(*journal.Run) {
	return func(run *journal.Run) {
		run.Status, run.Reason = journal.Failed, reason
		run.Step(factory.Address{Loop: loop, Step: step}).Status = journal.StepFailed
		run.Attempts = append(run.Attempts, journal.Attempt{Seq: 1, Loop: loop, Step: step, Attempt: 3, Dir: "001",
			Gate: &gate.Result{Loop: loop, Step: step, Status: gate.StatusFail}})
	}
}

func TestARunWaitsForAPersonInThreeCases(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	day := time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC)
	approval := recorded(t, ws, day, func(run *journal.Run) {
		run.Status = journal.Awaiting
		run.Step(factory.Address{Loop: "outer", Step: "review"}).Status = journal.StepAwaiting
	})
	escalation := recorded(t, ws, day.Add(time.Hour), failedAt("outer", "review", journal.ReasonGate))
	limit := recorded(t, ws, day.Add(2*time.Hour), failedAt("inner", "verify", journal.ReasonBudget))
	// These wait for nobody: a run at work, a completed run, a run that a
	// person stopped, and a run that failed for another reason.
	recorded(t, ws, day.Add(3*time.Hour), func(*journal.Run) {})
	recorded(t, ws, day.Add(4*time.Hour), func(run *journal.Run) { run.Status = journal.Completed })
	recorded(t, ws, day.Add(5*time.Hour), func(run *journal.Run) { run.Status = journal.Stopped })
	recorded(t, ws, day.Add(6*time.Hour), failedAt("outer", "specify", journal.ReasonIntegrity))

	waits, err := ops.Waits(ws)
	if err != nil {
		t.Fatal(err)
	}

	type row struct{ id, kind, at string }
	var got []row
	for _, w := range waits {
		got = append(got, row{w.Run.ID, w.Kind, w.Addr.String()})
	}
	want := []row{
		{approval.ID, ops.WaitApproval, "outer/review"},
		{escalation.ID, ops.WaitGate, "outer/review"},
		{limit.ID, ops.WaitBudget, "inner/verify"},
	}
	if len(got) != len(want) {
		t.Fatalf("waits = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("wait %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestARunThatAPersonLeftWaitsForNobodyAndKeepsItsStatus(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	run := recorded(t, ws, time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC), failedAt("outer", "review", journal.ReasonGate))
	at := time.Date(2026, 12, 20, 8, 0, 0, 0, time.UTC)

	if err := ops.Leave(run, "ana", at); err != nil {
		t.Fatal(err)
	}

	saved, err := ops.LoadRun(ws, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Status != journal.Failed || saved.Reason != journal.ReasonGate {
		t.Errorf("status = %s, reason = %s: to leave a run must not change them", saved.Status, saved.Reason)
	}
	last := saved.Acts[len(saved.Acts)-1]
	if last.What != journal.ActLeft || last.By != "ana" || !last.At.Equal(at) || last.Step != "outer/review" {
		t.Errorf("the newest act = %+v, want that ana left the run at outer/review", last)
	}
	if _, waits := ops.WaitOf(saved); waits {
		t.Error("the run still waits for a person")
	}
	if !ops.Resumable(saved) {
		t.Error("a run that was left can no longer be continued")
	}
	// Nobody can leave it a second time.
	var notWaiting *ops.NotWaitingError
	if err := ops.Leave(saved, "ben", at); !errors.As(err, &notWaiting) {
		t.Errorf("a second leave: %v, want a NotWaitingError", err)
	}
}

func TestOnlyARunThatFailedItsGateOrStoppedAtItsLimitCanBeLeft(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	day := time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC)
	awaiting := recorded(t, ws, day, func(run *journal.Run) {
		run.Status = journal.Awaiting
		run.Step(factory.Address{Loop: "outer", Step: "review"}).Status = journal.StepAwaiting
	})
	working := recorded(t, ws, day.Add(time.Hour), func(*journal.Run) {})
	limit := recorded(t, ws, day.Add(2*time.Hour), failedAt("inner", "verify", journal.ReasonBudget))

	var notWaiting *ops.NotWaitingError
	for _, run := range []*journal.Run{awaiting, working} {
		if err := ops.Leave(run, "ana", day); !errors.As(err, &notWaiting) {
			t.Errorf("leave a run that is %s: %v, want a NotWaitingError", run.Status, err)
		}
		if len(run.Acts) != 0 {
			t.Errorf("the refusal recorded an act for the run that is %s", run.Status)
		}
	}
	if err := ops.Leave(limit, "ana", day); err != nil {
		t.Errorf("leave a run at its cost limit: %v", err)
	}
}
