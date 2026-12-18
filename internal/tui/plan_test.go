package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/teoeter/baukasten-factory/internal/factorytest"
)

// factoryScreen opens the workbench on the plan of the factory.
func factoryScreen(t *testing.T, ws string) *bench {
	t.Helper()
	b := open(t, ws)
	b.keys("down", "down", "enter")
	return b
}

func TestTheFactoryShowsItsStepsAndWhatThePackagesAddToTheOneSelected(t *testing.T) {
	b := factoryScreen(t, factorytest.Workspace(t, factorytest.Passing))

	b.has("factory › demo › Factory",
		"❯ specify",
		"build inner loop",
		"│ implement",
		"│ verify",
		"review",
		"outer/specify",
		"guidance",
		"skill demo/writer",
		"instruction demo/house-style",
		"gate",
		"no checks: the gate passes",
	)
	b.shows("↑↓ step · g run the gate · esc back · ? help · q quit")
	b.golden("factory-100")
}

func TestTheDetailFollowsTheCursor(t *testing.T) {
	b := factoryScreen(t, factorytest.Workspace(t, factorytest.Passing))

	b.keys("down")
	b.has("❯ build", "outer/build", "runs the inner loop before its own gate", "no package extends this step")

	b.keys("down", "down")
	b.has("❯ │ verify", "inner/verify", "validator demo/format block")

	b.keys("down")
	b.has("❯ review", "judge demo/wording block")
}

func TestANarrowTerminalPutsTheDetailUnderTheSteps(t *testing.T) {
	b := factoryScreen(t, factorytest.Workspace(t, factorytest.Passing))

	b.send(tea.WindowSizeMsg{Width: 60, Height: 30})

	b.has("❯ specify", "outer/specify", "skill demo/writer")
}

func TestAGateWithoutAJudgeRunsAtOnceAndShowsItsResult(t *testing.T) {
	b := factoryScreen(t, factorytest.Workspace(t, factorytest.Failing))
	b.keys("down", "down", "down")

	b.keys("g")

	b.has("› gate inner/verify", "✗ gate failed", "✗ demo/format validator", "line 2: Section missing.")
	b.keys("c")
	b.shows("pipeline factory gate --loop inner --step verify")

	b.keys("esc")
	b.has("❯ │ verify")
}

func TestAGateWithAJudgeAsksBeforeItSpendsMoney(t *testing.T) {
	b := factoryScreen(t, factorytest.Workspace(t, factorytest.Passing))
	b.keys("down", "down", "down", "down")

	b.keys("g")
	b.shows("? The gate of outer/review has 1 judge, which uses your Claude account. Run it?")
	b.lacks("› gate outer/review")

	b.keys("y")
	b.has("› gate outer/review", "✓ gate passed", "✓ demo/wording judge · 0.90, needs")
}

func TestTheCommandOfTheFactoryIsThePlan(t *testing.T) {
	b := factoryScreen(t, factorytest.Workspace(t, factorytest.Passing))

	b.keys("c")

	b.shows("pipeline factory plan")
}

func TestALowTerminalKeepsTheCursorAndTheDetailOfALongFactoryInSight(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	long := "apiVersion: fgc/v1alpha1\nkind: Factory\nname: long\nentry: outer\nloops:\n  outer:\n    steps:\n"
	for _, id := range []string{"s1", "s2", "s3", "s4", "s5", "s6", "s7", "s8", "s9", "s10", "s11", "s12"} {
		long += "      - id: " + id + "\n"
	}
	factorytest.Write(t, ws, "factory.yaml", long)
	b := factoryScreen(t, ws)

	for _, size := range []tea.WindowSizeMsg{{Width: 60, Height: 12}, {Width: 120, Height: 12}} {
		b.send(size)
		b.keys("G")
		b.has("❯ s12", "outer/s12", "no package extends this step")
		b.keys("home")
		b.has("❯ s1", "outer/s1")
	}
}
