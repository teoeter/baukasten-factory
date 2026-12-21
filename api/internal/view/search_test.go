package view_test

import (
	"slices"
	"testing"

	"github.com/teoeter/baukasten-factory/api/internal/fixture"
	"github.com/teoeter/baukasten-factory/api/internal/view"
)

func kindsOf(actions []view.FoundAction) []string {
	out := []string{}
	for _, a := range actions {
		out = append(out, a.Kind)
	}
	return out
}

func TestSearchWithoutATextGivesWhatCanBeDoneNowTheNewestRunsAndTheStepsOfTheNewestRun(t *testing.T) {
	found, err := view.Workspace{Dir: fixture.Inbox(t)}.Search("  ")
	if err != nil {
		t.Fatal(err)
	}
	// Three runs wait for a person. No run is at work, so none can be stopped.
	if got := kindsOf(found.Actions); !slices.Equal(got, []string{"decide", "decide", "decide", "start", "pack"}) {
		t.Errorf("the actions are %v", got)
	}
	first := found.Actions[0]
	if first.Run != fixture.ApprovalRunID || first.Wait != "approval" || first.Step != "review" || first.Title != "Cancel an order" {
		t.Errorf("the first action is %+v, want the approval that waits", first)
	}
	if len(found.Runs) != 5 || found.Runs[0].ID != fixture.ApprovalRunID || found.Runs[0].Wait != "approval" {
		t.Errorf("the runs are %+v", found.Runs)
	}
	// The steps of the newest run, with their state and the checks of each gate.
	if len(found.Steps) != 5 || found.Steps[0].Run != fixture.ApprovalRunID {
		t.Fatalf("the steps are %+v", found.Steps)
	}
	review := found.Steps[slices.IndexFunc(found.Steps, func(s view.FoundStep) bool { return s.Step == "review" })]
	if review.State != "awaiting-approval" || review.Checks != 2 || review.Loop != "outer" {
		t.Errorf("review is %+v", review)
	}
	// Without a text no package is listed.
	if len(found.Packages) != 0 || found.Q != "" {
		t.Errorf("the packages are %+v, q=%q", found.Packages, found.Q)
	}
}

func TestSearchFindsARunByAPartOfItsRequestWhateverTheCase(t *testing.T) {
	ws := view.Workspace{Dir: fixture.Inbox(t)}
	found, err := ws.Search("REFUND order")
	if err != nil {
		t.Fatal(err)
	}
	if len(found.Runs) != 1 || found.Runs[0].ID != fixture.FailedRunID || found.Runs[0].Title != "Refund a cancelled order" {
		t.Errorf("the runs are %+v, want the one whose request holds both words", found.Runs)
	}
	// The decision of that run matches too, and nothing else that can be done.
	if got := kindsOf(found.Actions); !slices.Equal(got, []string{"decide"}) || found.Actions[0].Run != fixture.FailedRunID {
		t.Errorf("the actions are %+v", found.Actions)
	}
	if len(found.Steps) != 0 {
		t.Errorf("the steps are %+v", found.Steps)
	}

	// A step, a package and an action are found by their names.
	if found, _ := ws.Search("verify"); len(found.Steps) != 1 || found.Steps[0].Loop != "inner" {
		t.Errorf("verify gives the steps %+v", found.Steps)
	}
	if found, _ := ws.Search("demo"); len(found.Packages) != 1 || found.Packages[0].Name != "demo" {
		t.Errorf("demo gives the packages %+v", found.Packages)
	}
	if found, _ := ws.Search("new run"); !slices.Equal(kindsOf(found.Actions), []string{"start"}) {
		t.Errorf("new run gives the actions %+v", found.Actions)
	}
	if found, _ := ws.Search("skill"); !slices.Equal(kindsOf(found.Actions), []string{"pack"}) {
		t.Errorf("skill gives the actions %+v", found.Actions)
	}
}

func TestSearchThatMatchesNothingGivesEmptyLists(t *testing.T) {
	found, err := view.Workspace{Dir: fixture.Inbox(t)}.Search("zeppelin")
	if err != nil {
		t.Fatal(err)
	}
	if len(found.Actions)+len(found.Runs)+len(found.Steps)+len(found.Packages) != 0 || found.Actions == nil || found.Runs == nil || found.Steps == nil || found.Packages == nil {
		t.Errorf("found %+v, want four empty lists", found)
	}
}

func TestSearchOffersToStopTheNewestRunWhileItIsAtWork(t *testing.T) {
	// The newest run of this workspace is at work.
	found, err := view.Workspace{Dir: fixture.Workspace(t)}.Search("")
	if err != nil {
		t.Fatal(err)
	}
	stop := slices.IndexFunc(found.Actions, func(a view.FoundAction) bool { return a.Kind == "stop" })
	if stop < 0 || found.Actions[stop].Run != fixture.RunID {
		t.Fatalf("the actions are %+v, want one that stops the run at work", found.Actions)
	}
	if slices.Contains(kindsOf(found.Actions), "decide") {
		t.Error("a decision is offered, and no run waits")
	}

	// A workspace without a run gives the steps of the factory.
	empty, err := view.Workspace{Dir: fixture.Empty(t)}.Search("")
	if err != nil {
		t.Fatal(err)
	}
	if len(empty.Runs) != 0 || len(empty.Steps) != 5 || empty.Steps[0].Run != "" || empty.Steps[0].State != "todo" {
		t.Errorf("a workspace without a run: %+v", empty)
	}
}
