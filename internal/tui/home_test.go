package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/teoeter/baukasten-factory/internal/factorytest"
)

func TestHomeShowsTheFactoryAndWhatAPersonCanDo(t *testing.T) {
	b := open(t, factorytest.Workspace(t, factorytest.Passing))

	b.shows(
		"✓ valid · 1 package · no budget limit factory.yaml",
		"❯ New run send a change request through the factory",
		"Runs no run yet",
		"Factory 5 steps · what each package adds to them",
		"↑↓ move · enter open · r reload · ? help · q quit",
	)
	b.has("factory › demo")
	b.golden("home-100")
}

func TestHomeNamesTheBudgetOfTheRunnerSettings(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Write(t, ws, "runner.yaml", "apiVersion: factory-runner/v1alpha1\nkind: Runner\nbudget_usd: 10\n")

	open(t, ws).shows("✓ valid · 1 package · budget $10.00 per run factory.yaml")
}

func TestHomePutsARunThatNeedsAPersonFirst(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Install(t, ws, factorytest.WithSignOff)
	run := recorded(t, ws, "Customers can cancel an order.", noon.Add(-2*time.Hour))

	b := open(t, ws)

	b.shows(
		"❯ Review and approve "+run.ID+" waits at outer/review · 2h ago",
		"New run send a change request through the factory",
		"Runs 1 run · the newest waits for approval",
	)
}

func TestHomeOffersToContinueARunThatFailed(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Failing)
	run := recorded(t, ws, "Customers can cancel an order.", noon.Add(-5*time.Minute))

	open(t, ws).shows("❯ Continue the run " + run.ID + " failed at inner/verify · 5m ago")
}

func TestHomeSaysWhatIsWrongWithAWorkspaceAndHowToGoOn(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	if err := os.Remove(filepath.Join(ws, "apm.lock.yaml")); err != nil {
		t.Fatal(err)
	}

	b := open(t, ws)

	b.has("✗ this workspace has no factory that can run", "apm.lock.yaml", "apm install", "press r")
	b.shows("❯ Runs no run yet")
	b.lacks("New run")

	factorytest.Write(t, ws, "apm.lock.yaml", "lockfile_version: '1'\ndependencies:\n- repo_url: _local/demo\n  source: local\n")
	b.keys("r")
	b.shows("✓ valid · 1 package · no budget limit factory.yaml", "❯ New run send a change request through the factory")
}

func TestHomeShowsTheWarningsOfTheInstalledContracts(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Install(t, ws, strings.Replace(factorytest.ContractYAML, "step: review", "step: audit", 1))

	b := open(t, ws)

	b.has("⚠", "outer/audit")
}

func TestTheCursorMovesThroughTheMenuAndStopsAtItsEnds(t *testing.T) {
	b := open(t, factorytest.Workspace(t, factorytest.Passing))

	b.keys("down")
	b.shows("❯ Runs no run yet")
	b.keys("j", "j", "j")
	b.shows("❯ Factory 5 steps · what each package adds to them")
	b.keys("up", "k", "k")
	b.shows("❯ New run send a change request through the factory")
}

func TestQuitLeavesTheWorkbench(t *testing.T) {
	for _, name := range []string{"q", "ctrl+c"} {
		b := open(t, factorytest.Workspace(t, factorytest.Passing))

		b.keys(name)

		if !b.quit {
			t.Errorf("%s did not quit", name)
		}
	}
}

func TestHelpListsTheKeysOfTheScreenAndClosesOnAnyKey(t *testing.T) {
	b := open(t, factorytest.Workspace(t, factorytest.Passing))

	b.keys("?")
	b.shows("↑↓ or j k move", "enter open", "r reload", "c show the command for a pipeline", "? help", "q or ctrl+c quit")
	b.lacks("New run")

	b.keys("x")
	b.shows("❯ New run send a change request through the factory")
}

func TestTheCommandForAPipelineIsShownOnRequest(t *testing.T) {
	b := open(t, factorytest.Workspace(t, factorytest.Passing))

	b.keys("c")
	b.shows("pipeline factory validate")

	b.keys("c")
	b.lacks("pipeline")
}

func TestATerminalThatIsTooSmallSaysSo(t *testing.T) {
	b := open(t, factorytest.Workspace(t, factorytest.Passing))

	b.send(tea.WindowSizeMsg{Width: 30, Height: 8})

	b.has("too small", "40 × 12")
	b.lacks("New run")
}

func TestNoLineIsWiderThanTheTerminalAndTheScreenIsAsHighAsIt(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Install(t, ws, factorytest.WithSignOff)
	recorded(t, ws, "Customers can cancel an order, and the shop tells them so in a long sentence that does not end soon.", noon.Add(-time.Hour))
	b := open(t, ws)

	for _, path := range [][]string{{}, {"enter"}, {"esc", "down", "down", "enter"}, {"esc", "down", "enter"}, {"?"}} {
		b.keys(path...)
		for w := 40; w <= 140; w += 9 {
			for _, h := range []int{12, 20, 41} {
				b.send(tea.WindowSizeMsg{Width: w, Height: h})
				lines := strings.Split(b.screen(), "\n")
				if len(lines) != h {
					t.Fatalf("after %v at %d×%d: %d lines:\n%s", path, w, h, len(lines), b.screen())
				}
				for _, line := range lines {
					if n := len([]rune(line)); n > w {
						t.Fatalf("after %v at %d×%d: a line of %d cells: %q", path, w, h, n, line)
					}
				}
			}
		}
		b.send(tea.WindowSizeMsg{Width: 100, Height: 30})
	}
}
