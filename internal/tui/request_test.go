package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/teoeter/baukasten-factory/internal/factorytest"
	"github.com/teoeter/baukasten-factory/internal/journal"
)

func TestNewRunAsksForTheRequestAndSaysWhatARunTakes(t *testing.T) {
	b := open(t, factorytest.Workspace(t, factorytest.Passing))

	b.keys("enter", "5")

	b.has("factory › demo › New run › A sentence",
		"What should the factory build?",
		"Start at the first step",
		"Stop after the last step",
		"Start the run",
		"5 steps · no budget limit · the agents use your Claude account",
	)
	b.shows("tab next field · ctrl+s start · ctrl+o editor · esc back · ctrl+c quit")
	b.golden("request-100")
}

func TestLettersAreTextWhileTheRequestIsWritten(t *testing.T) {
	b := open(t, factorytest.Workspace(t, factorytest.Passing))
	b.keys("enter", "5")

	b.typed("quick? jc")

	b.has("quick? jc")
	if b.quit {
		t.Error("a q in the request closed the workbench")
	}
	b.lacks("Keys of this screen", "pipeline")
}

func TestStartNeedsARequest(t *testing.T) {
	b := open(t, factorytest.Workspace(t, factorytest.Passing))
	b.keys("enter", "5")

	b.keys("ctrl+s")

	b.has("Write what the factory should build.")
	if len(b.runs()) != 0 {
		t.Errorf("%d run(s) recorded for an empty request", len(b.runs()))
	}
}

func TestTheStartButtonStartsTheRunAndShowsIt(t *testing.T) {
	b := open(t, factorytest.Workspace(t, factorytest.Passing))
	b.keys("enter", "5")
	b.typed("Customers can cancel an order.")

	b.keys("tab", "tab", "tab")
	b.has("❯ [ Start the run ]")
	b.keys("enter")

	runs := b.runs()
	if len(runs) != 1 || runs[0].Request != "Customers can cancel an order." || runs[0].Status != journal.Completed {
		t.Fatalf("runs %+v, want one completed run with the request", runs)
	}
	b.has("factory › demo › "+runs[0].ID, "✓ completed")
	b.lacks("New run")

	b.keys("esc")
	b.has("Runs 1 run · the newest completed")
}

func TestARunCanStopAfterAStepAndStartAtALaterOne(t *testing.T) {
	b := open(t, factorytest.Workspace(t, factorytest.Passing))
	b.keys("enter", "5")
	b.typed("Customers can cancel an order.")

	b.keys("tab", "right", "right")
	b.has("❯ Start at inner/implement")
	b.keys("tab", "left")
	b.has("❯ Stop after outer/review")
	b.keys("left", "left")
	b.has("❯ Stop after inner/verify")
	b.keys("c")
	b.has(`pipeline factory produce "Customers can cancel an order." --from inner/implement --until inner/verify`)

	b.keys("ctrl+s")

	run := b.runs()[0]
	states := map[string]string{}
	for _, s := range run.Steps {
		states[s.Address().String()] = s.Status
	}
	if run.Status != journal.Stopped || states["outer/specify"] != journal.StepSkipped || states["inner/verify"] != journal.StepPassed || states["outer/review"] != journal.StepTodo {
		t.Errorf("run %q with steps %v; want specify skipped, verify passed, review to do", run.Status, states)
	}
	if b.worker.Sessions() != 0 {
		t.Errorf("%d agent session(s), want none: only outer/specify has guidance", b.worker.Sessions())
	}
}

func TestARunCannotStopBeforeItStarts(t *testing.T) {
	b := open(t, factorytest.Workspace(t, factorytest.Passing))
	b.keys("enter", "5")
	b.typed("x")

	b.keys("tab", "left", "tab", "right", "ctrl+s")

	b.has("❯ Stop after outer/specify", "The run would stop at outer/specify before it starts at outer/review.")
	if len(b.runs()) != 0 {
		t.Errorf("%d run(s) recorded", len(b.runs()))
	}
}

func TestAWorkspaceWithChangesAsksBeforeARunStarts(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Commit(t, ws)
	factorytest.Write(t, ws, "specs/a.md", "# A, changed\n")
	b := open(t, ws)
	b.keys("enter", "5")
	b.typed("Customers can cancel an order.")

	b.keys("ctrl+s")

	b.has("? 1 file has changes that are not committed, for example specs/a.md.", "Start anyway?")
	if len(b.runs()) != 0 {
		t.Fatalf("%d run(s) recorded before the answer", len(b.runs()))
	}

	b.keys("n")
	b.has("What should the factory build?", "Customers can cancel an order.")

	b.keys("ctrl+s", "y")
	if runs := b.runs(); len(runs) != 1 || runs[0].Origin == nil || !runs[0].Origin.Dirty {
		t.Errorf("runs %+v, want one run that records the changes", runs)
	}
}

func TestEscAsksBeforeItDropsARequestThatWasWritten(t *testing.T) {
	b := open(t, factorytest.Workspace(t, factorytest.Passing))
	b.keys("enter", "5", "esc", "esc")
	b.lacks("› New run")

	b.keys("enter", "5")
	b.typed("Customers can cancel an order.")
	b.keys("esc")
	b.shows("? Drop the request you wrote?")

	b.keys("n")
	b.has("Customers can cancel an order.")

	b.keys("esc", "y")
	b.has("How do you want to say what the factory should build?")
	b.keys("esc")
	b.lacks("› New run")
}

func TestAPastedRequestKeepsItsLines(t *testing.T) {
	b := open(t, factorytest.Workspace(t, factorytest.Passing))
	b.keys("enter", "5")

	b.send(tea.PasteMsg{Content: "Customers can cancel an order.\nBefore dispatch only."})
	b.keys("ctrl+s")

	if runs := b.runs(); len(runs) != 1 || !strings.Contains(runs[0].Request, "order.\nBefore dispatch only.") {
		t.Errorf("runs %+v, want the request with both lines", runs)
	}
}

func TestTheEditorIsOfferedOnlyWhenOneIsSet(t *testing.T) {
	b := open(t, factorytest.Workspace(t, factorytest.Passing))
	b.keys("enter", "5")

	b.keys("ctrl+o")

	b.has("Set EDITOR to write the request in your editor.")
}
