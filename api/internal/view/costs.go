package view

import (
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/ops"
)

// Costs is what the runs of the workspace spent on agent sessions. The
// calls of the judges are not in it: the record keeps no cost for them.
type Costs struct {
	CostUSD  float64 `json:"cost_usd"`
	Sessions int     `json:"sessions"`
	// AtLimit counts the runs that stopped at their cost limit and wait for
	// a person.
	AtLimit int `json:"at_limit"`
	// Runs is each run, the newest first.
	Runs []RunCost `json:"runs"`
}

// RunCost is one run in the list of the costs.
type RunCost struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
	Reason string `json:"reason"`
	// CostUSD is what the run spent, and LimitUSD its cost limit. Zero means
	// no limit.
	CostUSD  float64 `json:"cost_usd"`
	LimitUSD float64 `json:"limit_usd"`
	Sessions int     `json:"sessions"`
	// Loop and Step name the step that the run stands at: the first that did
	// not pass. Empty for a run that completed.
	Loop string `json:"loop"`
	Step string `json:"step"`
	// Wait says why the run waits for a person: approval, gate or budget.
	// Empty when it does not wait (BR-0216).
	Wait string `json:"wait"`
}

// Costs sums what every run of the workspace spent, the newest run first.
func (w Workspace) Costs() (Costs, error) {
	all, err := ops.Costs(w.Dir)
	if err != nil {
		return Costs{}, err
	}
	_, lim := w.open()
	out := Costs{CostUSD: all.CostUSD, Sessions: all.Sessions, Runs: []RunCost{}}
	for _, cost := range all.Runs {
		rec := cost.Run
		sum := summary(rec, lim)
		run := RunCost{
			ID:       rec.ID,
			Title:    sum.Title,
			Status:   rec.Status,
			Reason:   rec.Reason,
			CostUSD:  cost.CostUSD,
			LimitUSD: sum.LimitUSD,
			Sessions: cost.Sessions,
		}
		for _, st := range rec.Steps {
			if st.Status != journal.StepPassed && st.Status != journal.StepSkipped {
				run.Loop, run.Step = st.Loop, st.Step
				break
			}
		}
		if wait, ok := ops.WaitOf(rec); ok {
			run.Wait, run.Loop, run.Step = wait.Kind, wait.Addr.Loop, wait.Addr.Step
			if wait.Kind == WaitBudget {
				out.AtLimit++
			}
		}
		if rec.Status == journal.Completed {
			run.Loop, run.Step = "", ""
		}
		out.Runs = append(out.Runs, run)
	}
	return out, nil
}

// Limits is the three cost limits of the runner settings in force, in US
// dollars. Zero means no limit.
type Limits struct {
	// RunUSD limits one run, and TaskUSD is what each task of a plan adds.
	RunUSD  float64 `json:"run_usd"`
	TaskUSD float64 `json:"task_usd"`
	// SessionUSD limits one agent session of a step that sets no limit of
	// its own.
	SessionUSD float64 `json:"session_usd"`
	// From says where the settings are read from: workspace, package or
	// none.
	From string `json:"from"`
	// File is the file that saving the limits writes, relative to the
	// workspace.
	File string `json:"file"`
}

// Limits reads the three cost limits. An error says the factory or the
// runner settings of the workspace are not valid.
func (w Workspace) Limits() (Limits, error) {
	sess, err := ops.Open(w.Dir, "")
	if err != nil {
		return Limits{}, err
	}
	l, from, err := sess.Limits()
	if err != nil {
		return Limits{}, err
	}
	return Limits{RunUSD: l.RunUSD, TaskUSD: l.TaskUSD, SessionUSD: l.SessionUSD, From: from, File: ops.DefaultRunnerFile}, nil
}
