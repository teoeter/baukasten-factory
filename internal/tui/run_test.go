package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/teoeter/baukasten-factory/internal/check"
	"github.com/teoeter/baukasten-factory/internal/factorytest"
	"github.com/teoeter/baukasten-factory/internal/journal"
)

// waiting opens the workbench on a run that waits for approval at
// outer/review.
func waiting(t *testing.T) (*bench, *journal.Run) {
	t.Helper()
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Install(t, ws, factorytest.WithSignOff)
	run := recorded(t, ws, "Customers can cancel an order.", noon.Add(-time.Hour))
	b := open(t, ws)
	b.keys("enter")
	return b, run
}

func TestARecordedRunShowsItsStepsItsOutcomeAndTheStepThatNeedsAPerson(t *testing.T) {
	b, run := waiting(t)

	b.has("factory › demo › "+run.ID,
		"✓ specify",
		"❯ ⏸ review waits for approval",
		"outer/review",
		"⏸ gate waits for approval",
		"files that the approval covers",
		"specs/a.md",
		"specs/b.md",
		"⏸ waits for approval at outer/review · $0.25 so far",
	)
	b.shows("↑↓ step · enter details · a approve · x reject · o files · esc back · ? help · q quit")
	// The header of the workbench names the factory and the run already.
	b.lacks("factory · demo", "run "+run.ID)
	b.shows("Customers can cancel an order.")
	b.golden("run-awaiting-100")
}

func TestTheCursorChoosesTheStepWhoseDetailIsShown(t *testing.T) {
	b, _ := waiting(t)

	b.keys("up", "up", "up", "up", "up", "up")

	b.has("❯ ✓ specify", "outer/specify", "report", "Wrote specs/b.md.")
	b.lacks("files that the approval covers")
}

func TestANarrowTerminalShowsTheStepsAndLeavesTheDetailToEnter(t *testing.T) {
	b, _ := waiting(t)

	b.send(tea.WindowSizeMsg{Width: 80, Height: 30})
	b.has("❯ ⏸ review waits for approval")
	b.lacks("files that the approval covers")

	b.keys("enter")
	b.has("› outer/review", "⏸ gate waits for approval", "files that the approval covers", "specs/b.md")
	b.shows("↑↓ scroll · esc back · ? help · q quit")

	b.keys("esc")
	b.has("❯ ⏸ review waits for approval")
}

func TestApproveAsksFirstAndThenTheRunGoesOnToItsEnd(t *testing.T) {
	b, run := waiting(t)

	b.keys("a")
	b.shows("? Approve demo/sign at outer/review for 2 files, as ana?", "y yes · n no")
	if saved, _ := check.LoadApproval(b.ws, "outer", "review", "demo", "sign"); saved != nil {
		t.Fatalf("an approval was recorded before the answer: %+v", saved)
	}

	b.keys("y")

	saved, err := check.LoadApproval(b.ws, "outer", "review", "demo", "sign")
	if err != nil || saved == nil || saved.Decision != check.Approved || saved.By != "ana" {
		t.Errorf("saved %+v, err %v; want an approval by ana", saved, err)
	}
	b.has("✓ completed", "✓ review")
	b.shows("↑↓ step · enter details · esc back · ? help · q quit")
	if got := b.runs()[0]; got.ID != run.ID || got.Status != journal.Completed {
		t.Errorf("run %s is %q, want %s completed", got.ID, got.Status, run.ID)
	}
	if !strings.Contains(b.app.Farewell(), "run "+run.ID+" completed") {
		t.Errorf("farewell %q, want it to say the run completed", b.app.Farewell())
	}
}

func TestAnyAnswerButYesApprovesNothing(t *testing.T) {
	for _, answer := range []string{"n", "esc", "enter"} {
		b, _ := waiting(t)

		b.keys("a", answer)

		if saved, _ := check.LoadApproval(b.ws, "outer", "review", "demo", "sign"); saved != nil {
			t.Errorf("after %q an approval was recorded: %+v", answer, saved)
		}
		b.has("⏸ waits for approval at outer/review")
		b.lacks("? Approve")
	}
}

func TestARejectionAsksForItsReasonAndSendsTheRunBack(t *testing.T) {
	b, run := waiting(t)

	b.keys("x")
	b.has("Why do you reject?")
	b.shows("enter reject · esc cancel · ctrl+c quit")

	b.keys("enter")
	b.has("A rejection needs a reason")
	if saved, _ := check.LoadApproval(b.ws, "outer", "review", "demo", "sign"); saved != nil {
		t.Fatalf("a rejection without a reason was recorded: %+v", saved)
	}

	b.typed("UC-002 misses the refund.")
	b.keys("enter")

	saved, err := check.LoadApproval(b.ws, "outer", "review", "demo", "sign")
	if err != nil || saved == nil || saved.Decision != check.Rejected || saved.Reason != "UC-002 misses the refund." {
		t.Errorf("saved %+v, err %v; want a rejection with its reason", saved, err)
	}
	b.has("✗ failed at outer/review", "UC-002 misses the refund.")
	b.lacks("Why do you reject?")
	if got := b.runs()[0]; got.ID != run.ID || got.Status != journal.Failed {
		t.Errorf("run is %q, want failed: no package tells an agent how to repair outer/review", got.Status)
	}
}

func TestEscClosesTheQuestionForAReason(t *testing.T) {
	b, _ := waiting(t)

	b.keys("x")
	b.typed("q")
	b.keys("esc")

	b.lacks("Why do you reject?")
	b.has("⏸ waits for approval at outer/review")
	if b.quit {
		t.Error("a q typed into the reason closed the workbench")
	}
}

func TestTheFilesOfAnApprovalCanBeRead(t *testing.T) {
	b, _ := waiting(t)

	b.keys("o")
	b.has("› files", "❯ specs/a.md", "specs/b.md")

	b.keys("down", "enter")
	b.has("› specs/b.md", "# B")

	b.keys("esc", "esc")
	b.has("⏸ waits for approval at outer/review")
}

func TestTheDetailOfAStepScrolls(t *testing.T) {
	b, _ := waiting(t)
	b.send(tea.WindowSizeMsg{Width: 60, Height: 12})

	b.keys("enter")
	b.has("outer/review", "lines 1 to 7 of")
	b.lacks("specs/b.md")

	b.keys("G")
	b.has("specs/b.md")

	b.keys("g")
	b.has("outer/review")
}

func TestTheCommandOfARunThatWaitsIsWhatAPipelineWouldRun(t *testing.T) {
	b, run := waiting(t)

	b.keys("c")

	b.shows("pipeline factory approve && factory produce --resume " + run.ID)
}

// started opens the workbench with an agent that is held and starts a run.
func started(t *testing.T, verdict string) *bench {
	t.Helper()
	b := openHeld(t, factorytest.Workspace(t, verdict))
	b.keys("enter", "5")
	b.typed("Customers can cancel an order.")
	b.keys("ctrl+s")
	return b
}

func TestARunIsWatchedWhileItGoesOn(t *testing.T) {
	b := started(t, factorytest.Passing)

	b.has("❯ ⠋ specify agent", "⎿ Write specs/b.md", "outer/specify", "0 of 5 steps")
	b.shows("↑↓ step · enter details · s stop · esc back · ? help · q quit")

	b.release()

	b.has("✓ completed", "✓ specify")
	if b.worker.Sessions() != 1 {
		t.Errorf("%d agent sessions, want 1", b.worker.Sessions())
	}
}

func TestStopAsksFirstAndTheRunCanGoOnLater(t *testing.T) {
	b := started(t, factorytest.Passing)

	b.keys("s")
	b.shows("? Stop the run? It can be continued later.")
	b.keys("n")
	b.has("❯ ⠋ specify agent")

	b.keys("s", "y")
	b.resume()

	b.has("■ specify interrupted", "■ interrupted at step outer/specify")
	b.shows("↑↓ step · enter details · r continue · esc back · ? help · q quit")
	if got := b.runs()[0]; got.Status != journal.Stopped {
		t.Fatalf("the run is %q, want stopped", got.Status)
	}

	close(b.worker.Hold)
	b.keys("r")

	b.has("✓ completed")
	if got := b.runs()[0]; got.Status != journal.Completed || len(b.runs()) != 1 {
		t.Errorf("the run is %q in %d record(s), want the same run completed", got.Status, len(b.runs()))
	}
}

func TestLeavingARunThatGoesOnStopsItOnlyWhenThePersonSaysSo(t *testing.T) {
	b := started(t, factorytest.Passing)

	b.keys("esc")
	b.shows("? Stop the run and go back? It can be continued later.")
	b.keys("enter")
	b.has("❯ ⠋ specify agent")

	b.keys("esc", "y")
	b.resume()

	b.has("Continue the run")
	b.lacks("⠋")
	if got := b.runs()[0]; got.Status != journal.Stopped {
		t.Errorf("the run is %q, want stopped", got.Status)
	}
}

func TestQuitWhileARunGoesOnStopsTheRunBeforeTheWorkbenchCloses(t *testing.T) {
	for _, keys := range [][]string{{"q", "y"}, {"ctrl+c", "ctrl+c"}} {
		b := started(t, factorytest.Passing)

		b.keys(keys[0])
		b.shows("? Work is going on. Stop it and quit? A run can be continued later.")
		if b.quit {
			t.Fatalf("%v: the workbench closed before the answer", keys)
		}

		b.keys(keys[1])
		b.resume()

		run := b.runs()[0]
		if !b.quit || run.Status != journal.Stopped {
			t.Errorf("%v: quit=%v, run %q; want the workbench closed and the run stopped", keys, b.quit, run.Status)
		}
		if want := "factory produce --resume " + run.ID; !strings.Contains(b.app.Farewell(), want) {
			t.Errorf("%v: farewell %q lacks %q", keys, b.app.Farewell(), want)
		}
	}
}

func TestARunThatFailsShowsTheFindingsOfItsGate(t *testing.T) {
	b := open(t, factorytest.Workspace(t, factorytest.Failing))
	b.keys("enter", "5")
	b.typed("Customers can cancel an order.")

	b.keys("ctrl+s")

	b.has("❯ │ ✗ verify gate failed",
		"✗ gate failed",
		"✗ demo/format validator",
		"specs/a.md",
		"line 2: Section missing.",
		"✗ failed at inner/verify",
	)
	b.shows("↑↓ step · enter details · r continue · esc back · ? help · q quit")
	b.golden("run-failed-100")
}

func TestASignalStopsTheRunAndClosesTheWorkbenchWithoutAQuestion(t *testing.T) {
	b := started(t, factorytest.Passing)

	b.send(Shutdown{})
	b.resume()

	run := b.runs()[0]
	if !b.quit || run.Status != journal.Stopped {
		t.Errorf("quit=%v, run %q; want the workbench closed and the run stopped", b.quit, run.Status)
	}
}

func TestASignalClosesAWorkbenchThatHasNothingToStop(t *testing.T) {
	b := open(t, factorytest.Workspace(t, factorytest.Passing))

	b.send(Shutdown{})

	if !b.quit {
		t.Error("the workbench stayed open")
	}
}

func TestTheBudgetOfARecordedRunWithTasksCountsItsTasks(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Install(t, ws, factorytest.WithSignOff)
	run := recorded(t, ws, "Customers can cancel an order.", noon.Add(-time.Hour))
	run.Ledger = &journal.Ledger{Step: "outer/build", File: "plans/PLAN-001-demo.tasks.yaml", Tasks: []journal.LedgerTask{
		{ID: "T1", Title: "Add a task", Status: journal.TaskPassed},
		{ID: "T2", Title: "Mark a task as done", Status: journal.TaskPassed},
	}}
	if err := run.Save(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ws, "runner.yaml"), []byte("apiVersion: factory-runner/v1alpha1\nkind: Runner\nbudget_usd: 1\nbudget_usd_per_task: 0.5\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	b := open(t, ws)
	b.keys("enter")

	v, ok := b.app.stack[len(b.app.stack)-1].(*runView)
	if !ok {
		t.Fatalf("the workbench shows %T, want the run", b.app.stack[len(b.app.stack)-1])
	}
	if got := v.model.BudgetUSD; got != 2 {
		t.Errorf("budget = %v, want $2: $1 and $0.50 for each of two tasks", got)
	}
}

func TestTheBudgetOfARecordedRunWithoutTasksIsTheBudgetOfTheSettings(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Install(t, ws, factorytest.WithSignOff)
	recorded(t, ws, "Customers can cancel an order.", noon.Add(-time.Hour))
	if err := os.WriteFile(filepath.Join(ws, "runner.yaml"), []byte("apiVersion: factory-runner/v1alpha1\nkind: Runner\nbudget_usd: 1\nbudget_usd_per_task: 0.5\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	b := open(t, ws)
	b.keys("enter")

	if got := b.app.stack[len(b.app.stack)-1].(*runView).model.BudgetUSD; got != 1 {
		t.Errorf("budget = %v, want $1", got)
	}
}
