package tui

import (
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/internal/factorytest"
)

// twoRuns records a completed run and, after a sign-off was installed, one
// that waits for approval.
func twoRuns(t *testing.T) (ws, first, second string) {
	t.Helper()
	ws = factorytest.Workspace(t, factorytest.Passing)
	done := recorded(t, ws, "Customers can cancel an order.", noon.Add(-3*time.Hour))
	factorytest.Install(t, ws, factorytest.WithSignOff)
	waiting := recorded(t, ws, "A refund goes back to the card.\nWithin five days.", noon.Add(-time.Hour))
	return ws, done.ID, waiting.ID
}

func TestRunsListsEveryRunNewestFirst(t *testing.T) {
	ws, first, second := twoRuns(t)
	b := open(t, ws)

	b.keys("down", "down", "enter")

	b.has("factory › demo › Runs")
	b.shows(
		"❯ ⏸ "+second+" waits for approval 1h ago $0.25 A refund goes back to the card.",
		"✓ "+first+" completed 3h ago $0.25 Customers can cancel an order.",
		"↑↓ move · enter open · / filter · n new run · esc back · ? help · q quit",
	)
	b.golden("runs-100")
}

func TestRunsSaysWhenThereIsNoneAndOffersToStartOne(t *testing.T) {
	b := open(t, factorytest.Workspace(t, factorytest.Passing))

	b.keys("down", "enter")
	b.has("No run yet. Press n to start one.")

	b.keys("n")
	b.has("factory › demo › Runs › New run")
}

func TestAFilterNarrowsTheRunsToTheOnesThatMatch(t *testing.T) {
	ws, first, second := twoRuns(t)
	b := open(t, ws)
	b.keys("down", "down", "enter")

	b.keys("/")
	b.typed("CANCEL")

	b.has("/ CANCEL", "1 of 2 runs")
	b.shows("❯ ✓ " + first + " completed 3h ago $0.25 Customers can cancel an order.")
	b.lacks(second)

	b.keys("enter")
	b.has("factory › demo › Runs › " + first)

	b.keys("esc", "esc")
	b.has(second)
	b.lacks("/ CANCEL")
}

func TestAFilterThatMatchesNothingSaysSo(t *testing.T) {
	ws, _, _ := twoRuns(t)
	b := open(t, ws)
	b.keys("down", "down", "enter", "/")

	b.typed("zebra")

	b.has("No run matches. Press esc to see all.")
}

func TestEscLeavesTheRunsForHome(t *testing.T) {
	ws, _, _ := twoRuns(t)
	b := open(t, ws)
	b.keys("down", "down", "enter")

	b.keys("esc")

	b.has("Review and approve")
	b.lacks("› Runs")
}
