package ops

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/core/factorytest"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/runner"
)

// through takes a new run of s through the factory and returns its record.
func through(t *testing.T, s *Session, at time.Time) *journal.Run {
	t.Helper()
	run, err := s.Start("Customers can cancel an order.", true, at)
	if err != nil {
		t.Fatal(err)
	}
	r, err := s.Runner(engine(&factorytest.Agent{}), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Run(context.Background(), run, runner.Options{}); err != nil {
		t.Fatal(err)
	}
	return run
}

// ownOf makes a run workspace of the home workspace.
func ownOf(t *testing.T, home *Session, at time.Time) *Session {
	t.Helper()
	own, err := home.RunWorkspace(t.TempDir(), at)
	if err != nil {
		t.Fatal(err)
	}
	return own
}

func TestTheRunsOfAHomeWorkspaceIncludeThoseOfItsRunWorkspaces(t *testing.T) {
	ws := homeRepo(t)
	home := open(t, ws)
	first := through(t, home, now)
	own := ownOf(t, home, now.Add(time.Minute))
	second := through(t, own, now.Add(time.Minute))

	runs, missing, err := Runs(ws)
	if err != nil {
		t.Fatal(err)
	}

	if len(missing) != 0 {
		t.Errorf("missing run workspaces: %+v", missing)
	}
	if len(runs) != 2 {
		t.Fatalf("%d runs listed, want the run of the home workspace and the run of its run workspace", len(runs))
	}
	if runs[0].Run.ID != second.ID || !runs[0].Own || !sameFolder(runs[0].Workspace, own.Workspace) {
		t.Errorf("the first is %s (own %v) in %s, want the newer run %s in its run workspace", runs[0].Run.ID, runs[0].Own, runs[0].Workspace, second.ID)
	}
	if runs[1].Run.ID != first.ID || runs[1].Own || !sameFolder(runs[1].Workspace, ws) {
		t.Errorf("the second is %s (own %v), want the run %s of the home workspace", runs[1].Run.ID, runs[1].Own, first.ID)
	}

	all, err := AllRuns(ws)
	if err != nil || len(all) != 2 || all[0].ID != first.ID {
		t.Errorf("AllRuns = %d runs, %v; want both, the oldest first", len(all), err)
	}
	// A run workspace is no home of the other runs.
	if inOwn, _, _ := Runs(own.Workspace); len(inOwn) != 1 {
		t.Errorf("the run workspace lists %d runs, want its own", len(inOwn))
	}
}

func TestARunWhoseProgramEndedIsNotAtWork(t *testing.T) {
	needsLocks(t)
	ws := homeRepo(t)
	home := open(t, ws)
	// A record that says running, and no program that holds it.
	dead, err := home.Start("Customers can cancel an order.", true, now)
	if err != nil {
		t.Fatal(err)
	}
	live, _ := atWork(t, ownOf(t, home, now.Add(time.Minute)))

	runs, _, err := Runs(ws)
	if err != nil {
		t.Fatal(err)
	}

	for _, listed := range runs {
		switch listed.Run.ID {
		case dead.ID:
			if listed.AtWork || !listed.Interrupted {
				t.Errorf("the run without a program: at work %v, interrupted %v; want interrupted", listed.AtWork, listed.Interrupted)
			}
		case live.ID:
			if !listed.AtWork || listed.Interrupted {
				t.Errorf("the run with a program: at work %v, interrupted %v; want at work", listed.AtWork, listed.Interrupted)
			}
		}
	}
}

func TestARunIsFoundByItsIdInItsRunWorkspace(t *testing.T) {
	ws := homeRepo(t)
	home := open(t, ws)
	first := through(t, home, now)
	own := ownOf(t, home, now.Add(time.Minute))
	second := through(t, own, now.Add(time.Minute))

	found, err := LoadRun(ws, second.ID)
	if err != nil {
		t.Fatalf("the run of the run workspace, asked for in the home workspace: %v", err)
	}
	if !sameFolder(WorkspaceOf(found), own.Workspace) {
		t.Errorf("the run was found in %s, want its run workspace %s", WorkspaceOf(found), own.Workspace)
	}
	if latest, err := LoadRun(ws, Latest); err != nil || latest.ID != second.ID {
		t.Errorf("the newest run is %v, %v; want %s of the run workspace", latest, err, second.ID)
	}
	if inHome, err := LoadRun(ws, first.ID); err != nil || !sameFolder(WorkspaceOf(inHome), ws) {
		t.Errorf("the run of the home workspace: %v", err)
	}
	if _, err := LoadRun(ws, "20200101-000000-ffff"); err == nil {
		t.Error("an id that no run has was found")
	}
}

func TestAMissingRunWorkspaceIsNamedAndTheOtherRunsAreListed(t *testing.T) {
	ws := homeRepo(t)
	home := open(t, ws)
	first := through(t, home, now)
	own := ownOf(t, home, now.Add(time.Minute))
	gone := through(t, own, now.Add(time.Minute))
	// A person deletes the folder without the factory.
	if err := os.RemoveAll(own.Workspace); err != nil {
		t.Fatal(err)
	}

	runs, missing, err := Runs(ws)
	if err != nil {
		t.Fatal(err)
	}

	if len(runs) != 1 || runs[0].Run.ID != first.ID {
		t.Errorf("%d runs listed, want the run of the home workspace", len(runs))
	}
	if len(missing) != 1 || !missing[0].Missing || missing[0].RunID != gone.ID {
		t.Errorf("missing = %+v, want the run workspace of %s", missing, gone.ID)
	}
}

func TestWhatWaitsIncludesTheRunWorkspaces(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Install(t, ws, factorytest.WithSignOff)
	factorytest.Write(t, ws, ".gitignore", "apm_modules/\n.factory/\n")
	repository(t, ws)
	home := open(t, ws)
	own := ownOf(t, home, now)
	waiting := through(t, own, now)
	if waiting.Status != journal.Awaiting {
		t.Fatalf("the run is %s, want a run that waits for an approval", waiting.Status)
	}

	waits, err := Waits(ws)
	if err != nil {
		t.Fatal(err)
	}

	if len(waits) != 1 || waits[0].Run.ID != waiting.ID || waits[0].Kind != WaitApproval {
		t.Fatalf("waits = %+v, want the run of the run workspace at its approval", waits)
	}
	if !sameFolder(WorkspaceOf(waits[0].Run), own.Workspace) {
		t.Errorf("the run that waits is in %s, want its run workspace", WorkspaceOf(waits[0].Run))
	}
}

func TestTheCostsCountTheRunWorkspaces(t *testing.T) {
	ws := homeRepo(t)
	home := open(t, ws)
	through(t, home, now)
	own := ownOf(t, home, now.Add(time.Minute))
	through(t, own, now.Add(time.Minute))

	totals, err := Costs(ws)
	if err != nil {
		t.Fatal(err)
	}

	if len(totals.Runs) != 2 || totals.CostUSD != 0.5 {
		t.Errorf("costs = %v for %d runs, want 0.5 for the two runs", totals.CostUSD, len(totals.Runs))
	}
	if inOwn, _ := Costs(own.Workspace); len(inOwn.Runs) != 1 {
		t.Errorf("the run workspace counts %d runs, want its own", len(inOwn.Runs))
	}
	if got := filepath.Base(own.Workspace); totals.Runs[0].Run.ID != got {
		t.Errorf("the first is %s, want the newest run %s", totals.Runs[0].Run.ID, got)
	}
}

func TestTheDecisionsIncludeThoseOfTheRunWorkspaces(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Install(t, ws, factorytest.WithSignOff)
	factorytest.Write(t, ws, ".gitignore", "apm_modules/\n.factory/\n")
	repository(t, ws)
	home := open(t, ws)
	own := ownOf(t, home, now)
	through(t, own, now)
	if _, err := own.Approve(Decision{Addr: review, By: "ana", At: now}); err != nil {
		t.Fatal(err)
	}

	decided, err := Decisions(ws)

	if err != nil || len(decided) != 1 || decided[0].By != "ana" {
		t.Errorf("decisions = %+v, %v; want the approval that ana gave in the run workspace", decided, err)
	}
}
