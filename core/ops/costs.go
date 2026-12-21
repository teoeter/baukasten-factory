package ops

import (
	"math"
	"slices"

	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/fgc/factory"
)

// StepCost is what the agent sessions of one step cost in a run. The calls
// of the judges are not in it: the record keeps no cost for them.
type StepCost struct {
	Addr     factory.Address
	CostUSD  float64
	Sessions int
}

// RunCost is what one run cost.
type RunCost struct {
	Run *journal.Run
	// CostUSD is the cost that the record of the run holds.
	CostUSD float64
	// Sessions counts the agent sessions, also the one that runs now.
	Sessions int
	// Steps has one entry for each step of the run, in the order of the run.
	Steps []StepCost
}

// Totals is what the runs of a workspace cost together.
type Totals struct {
	CostUSD  float64
	Sessions int
	// Runs is each run, the newest first.
	Runs []RunCost
}

// CostOf sums the agent sessions of a run by step.
func CostOf(run *journal.Run) RunCost {
	out := RunCost{Run: run, CostUSD: run.CostUSD, Steps: make([]StepCost, len(run.Steps))}
	where := map[factory.Address]int{}
	for i, step := range run.Steps {
		out.Steps[i].Addr = step.Address()
		where[step.Address()] = i
	}
	add := func(a *journal.Attempt) {
		out.Sessions++
		if i, ok := where[factory.Address{Loop: a.Loop, Step: a.Step}]; ok {
			out.Steps[i].Sessions++
			if a.Agent != nil {
				out.Steps[i].CostUSD += a.Agent.CostUSD
			}
		}
	}
	for i := range run.Attempts {
		if run.Attempts[i].Agent != nil {
			add(&run.Attempts[i])
		}
	}
	// The session that runs now joins the attempts when it ends.
	if run.Working != nil {
		add(run.Working)
	}
	for i := range out.Steps {
		out.Steps[i].CostUSD = sum(out.Steps[i].CostUSD)
	}
	return out
}

// Costs sums every run of the workspace, the newest first.
func Costs(workspace string) (Totals, error) {
	runs, err := journal.All(workspace)
	if err != nil {
		return Totals{}, err
	}
	slices.Reverse(runs)
	out := Totals{Runs: make([]RunCost, 0, len(runs))}
	for _, run := range runs {
		cost := CostOf(run)
		out.CostUSD = sum(out.CostUSD + cost.CostUSD)
		out.Sessions += cost.Sessions
		out.Runs = append(out.Runs, cost)
	}
	return out, nil
}

// sum rounds a sum of costs to a millionth of a dollar, so that adding the
// numbers of the records leaves no noise of the arithmetic behind.
func sum(usd float64) float64 { return math.Round(usd*1e6) / 1e6 }
