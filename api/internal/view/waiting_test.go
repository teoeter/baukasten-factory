package view

import (
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/api/internal/fixture"
)

func TestWaitingListsEachKindOfWaitAndNoRunThatWasLeft(t *testing.T) {
	waits, err := Workspace{Dir: fixture.Inbox(t)}.Waiting()
	if err != nil {
		t.Fatal(err)
	}

	// The approval first, then the failed gate, then the cost limit. The
	// run that ana left and the completed run are not listed.
	if len(waits) != 3 || waits[0].ID != fixture.ApprovalRunID || waits[1].ID != fixture.FailedRunID || waits[2].ID != fixture.LimitRunID {
		t.Fatalf("waits: %+v", waits)
	}

	approval := waits[0]
	if approval.Kind != WaitApproval || approval.Loop != "outer" || approval.Step != "review" || approval.Title != "Cancel an order" {
		t.Errorf("approval: %+v", approval)
	}
	if !approval.Since.Equal(time.Date(2026, 12, 19, 12, 17, 0, 0, time.UTC)) || approval.CostUSD != 0.58 || approval.LimitUSD != 10 {
		t.Errorf("approval: since %v, %v of %v", approval.Since, approval.CostUSD, approval.LimitUSD)
	}
	if approval.Files != 4 || approval.AsksAgain || !approval.Agent || approval.StepsPassed != 4 || approval.StepsTotal != 5 || approval.Sessions != 4 {
		t.Errorf("approval: %d files, asks again %v, agent %v, %d of %d steps, %d sessions", approval.Files, approval.AsksAgain, approval.Agent, approval.StepsPassed, approval.StepsTotal, approval.Sessions)
	}
	want := []string{StatePassed, StatePassed, StatePassed, StatePassed, StateAwaiting}
	for i, state := range approval.States {
		if state != want[i] {
			t.Errorf("approval: state %d is %q, want %q", i, state, want[i])
		}
	}

	failed := waits[1]
	if failed.Kind != WaitGate || failed.Step != "review" || failed.Check != "demo/wording" || failed.Score == nil || *failed.Score != 0.52 || failed.Threshold == nil || *failed.Threshold != 0.8 {
		t.Errorf("failed gate: %+v", failed)
	}
	if failed.Findings != 8 || failed.Attempts != 3 || failed.MaxAttempts != 3 {
		t.Errorf("failed gate: %d findings, attempt %d of %d", failed.Findings, failed.Attempts, failed.MaxAttempts)
	}

	limit := waits[2]
	if limit.Kind != WaitBudget || limit.Loop != "inner" || limit.Step != "verify" || limit.CostUSD != 10 || limit.LimitUSD != 10 || limit.Sessions != 4 {
		t.Errorf("cost limit: %+v", limit)
	}
}

func TestWaitingOfAWorkspaceWhoseRunsWaitForNobodyIsAnEmptyList(t *testing.T) {
	// The run of this workspace is at work, and the older one completed.
	waits, err := Workspace{Dir: fixture.Workspace(t)}.Waiting()

	if err != nil || waits == nil || len(waits) != 0 {
		t.Fatalf("waits: %#v, err %v", waits, err)
	}
}

func TestWaitingSaysThatAGateAsksAgain(t *testing.T) {
	waits, err := Workspace{Dir: fixture.InboxAgain(t)}.Waiting()
	if err != nil {
		t.Fatal(err)
	}

	if len(waits) != 3 || waits[0].ID != fixture.ApprovalRunID || !waits[0].AsksAgain {
		t.Fatalf("waits: %+v", waits)
	}
}
