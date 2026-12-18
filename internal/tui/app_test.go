package tui

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/teoeter/baukasten-factory/internal/factorytest"
	"github.com/teoeter/baukasten-factory/internal/ui"
)

// working is a screen that has work going on until it is halted.
type working struct {
	pager
	on bool
}

func (w *working) busy() bool { return w.on }
func (w *working) halt()      { w.on = false }

func TestTheScreenIsPaintedAnewOnlyWhileSomethingWorks(t *testing.T) {
	app := New(Options{Workspace: factorytest.Workspace(t, factorytest.Passing), Styles: ui.Plain(), Tick: time.Millisecond})
	if app.tick() != nil {
		t.Fatal("a workbench with nothing to do asks to be painted anew")
	}

	work := &working{on: true, pager: pager{lines: func(*App, int) []string { return nil }}}
	app.push(work)
	first := app.tick()
	if first == nil {
		t.Fatal("a workbench with work going on does not ask to be painted anew")
	}
	if app.tick() != nil {
		t.Error("a second timer was started while the first runs")
	}

	_, next := app.Update(first())
	if next == nil {
		t.Error("the timer did not start again while the work goes on")
	}

	work.on = false
	if _, cmd := app.Update(tickMsg{}); cmd != nil {
		if msg := cmd(); msg != nil {
			if _, batch := msg.(tea.BatchMsg); !batch {
				t.Errorf("the timer goes on after the work ended: %T", msg)
			}
		}
	}
	if app.tick() != nil {
		t.Error("the timer goes on after the work ended")
	}
}
