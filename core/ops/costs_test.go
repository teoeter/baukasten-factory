package ops_test

import (
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/core/factorytest"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/ops"
	"github.com/teoeter/baukasten-factory/fgc/factory"
)

// session is one attempt of a step with an agent session that cost usd.
func session(seq int, loop, step string, usd float64) journal.Attempt {
	return journal.Attempt{Seq: seq, Loop: loop, Step: step, Attempt: 1, Dir: "x", Agent: &journal.AgentRecord{CostUSD: usd}}
}

func TestCostOfSumsTheSessionsOfEachStepAlsoTheOneThatRunsNow(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	run := recorded(t, ws, time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC), func(run *journal.Run) {
		run.Attempts = []journal.Attempt{
			session(1, "outer", "specify", 0.25),
			session(2, "inner", "implement", 0.5),
			// An attempt without a session costs nothing: only its gate ran.
			{Seq: 3, Loop: "inner", Step: "implement", Attempt: 2, Dir: "x"},
			session(4, "inner", "implement", 0.75),
		}
		working := session(5, "inner", "verify", 0.125)
		run.Working = &working
		run.CostUSD = 1.625
	})

	cost := ops.CostOf(run)
	if cost.CostUSD != 1.625 || cost.Sessions != 4 {
		t.Errorf("the run cost %v in %d sessions, want 1.625 in 4", cost.CostUSD, cost.Sessions)
	}
	if len(cost.Steps) != len(run.Steps) {
		t.Fatalf("%d steps, want one for each of the %d steps of the run", len(cost.Steps), len(run.Steps))
	}
	want := map[factory.Address]ops.StepCost{
		{Loop: "outer", Step: "specify"}:   {CostUSD: 0.25, Sessions: 1},
		{Loop: "inner", Step: "implement"}: {CostUSD: 1.25, Sessions: 2},
		{Loop: "inner", Step: "verify"}:    {CostUSD: 0.125, Sessions: 1},
	}
	for i, step := range cost.Steps {
		if step.Addr != run.Steps[i].Address() {
			t.Errorf("step %d is %v, want the order of the run", i, step.Addr)
		}
		w := want[step.Addr]
		if step.CostUSD != w.CostUSD || step.Sessions != w.Sessions {
			t.Errorf("%v cost %v in %d sessions, want %v in %d", step.Addr, step.CostUSD, step.Sessions, w.CostUSD, w.Sessions)
		}
	}
}

func TestCostsSumsEveryRunTheNewestFirst(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	old := recorded(t, ws, time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC), func(run *journal.Run) {
		run.Attempts = []journal.Attempt{session(1, "outer", "specify", 0.25), session(2, "outer", "specify", 0.25)}
		run.CostUSD = 0.5
	})
	newer := recorded(t, ws, time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC), func(run *journal.Run) {
		run.Attempts = []journal.Attempt{session(1, "outer", "specify", 1)}
		run.CostUSD = 1
	})

	all, err := ops.Costs(ws)
	if err != nil {
		t.Fatal(err)
	}
	if all.CostUSD != 1.5 || all.Sessions != 3 {
		t.Errorf("all runs cost %v in %d sessions, want 1.5 in 3", all.CostUSD, all.Sessions)
	}
	if len(all.Runs) != 2 || all.Runs[0].Run.ID != newer.ID || all.Runs[1].Run.ID != old.ID {
		t.Errorf("the runs are not the newest first")
	}

	none, err := ops.Costs(factorytest.Workspace(t, factorytest.Passing))
	if err != nil || none.CostUSD != 0 || len(none.Runs) != 0 {
		t.Errorf("a workspace without runs costs %+v, %v", none, err)
	}
}
