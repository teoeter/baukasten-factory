package runner

import (
	"fmt"
	"slices"
	"strings"

	"github.com/teoeter/baukasten-factory/core/check"
	"github.com/teoeter/baukasten-factory/core/gate"
	"github.com/teoeter/baukasten-factory/core/internal/runcfg"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/report"
	"github.com/teoeter/baukasten-factory/fgc/contract"
	"github.com/teoeter/baukasten-factory/fgc/factory"
)

// A loop can go back (ADR-0061). When the gate of a step fails, the run can
// start again at an earlier step of the same loop, before it fails and waits
// for a person. It does so in two cases: a check failed that the runner
// settings name an earlier step for, or the step cannot repair what its gate
// found. The steps from the earlier step up to the failed gate start over,
// and each of their agents gets the report of that gate.

// back is the return that a failed gate asked for: the step the loop goes on
// at, and the report of the gate for the agents of the steps that run again.
type back struct {
	to       factory.Address
	findings string
}

// pass names one run of a loop, for the count of its returns: the loop, and
// the task whose pass it is.
func (e *execution) pass(loopID string) string {
	return loopID + "@" + e.taskID()
}

// backFrom says whether the loop of the step at addr goes back, now that the
// gate of that step failed with result, and to which step. spent says that
// no further attempt at the step can repair the findings: its attempts are
// used up, or it has no agent.
//
// A failed blocking check that the settings name a step for sends the run to
// that step, and to the earliest one when several checks do (BR-0219). Else
// a spent step sends the loop back to its first step (BR-0220). The run goes
// back only to a step that passed: a step that was skipped stays skipped.
// ok is false when the loop has no return left (BR-0221).
func (e *execution) backFrom(addr factory.Address, settings runcfg.Settings, result gate.Result, spent bool) (to factory.Address, why string, ok bool) {
	if e.returns[e.pass(addr.Loop)] >= e.Config.MaxReturns {
		return factory.Address{}, "", false
	}
	steps := e.Factory.Loops[addr.Loop].Steps
	at := slices.IndexFunc(steps, func(s factory.Step) bool { return s.ID == addr.Step })
	if at < 0 {
		return factory.Address{}, "", false
	}
	passed := func(i int) bool {
		st := e.run.Step(factory.Address{Loop: addr.Loop, Step: steps[i].ID})
		return st != nil && st.Status == journal.StepPassed
	}

	first, why := -1, journal.ReturnCheck
	for _, c := range result.Checks {
		if c.Status != check.StatusFail || c.OnFail != contract.OnFailBlock {
			continue
		}
		id, named := settings.BackTo[c.Package+"/"+c.Check]
		if !named {
			continue
		}
		i := slices.IndexFunc(steps[:at], func(s factory.Step) bool { return s.ID == id })
		if i >= 0 && passed(i) && (first < 0 || i < first) {
			first = i
		}
	}
	if first < 0 && spent {
		why = journal.ReturnAttempts
		for i := range at {
			if passed(i) {
				first = i
				break
			}
		}
	}
	if first < 0 {
		return factory.Address{}, "", false
	}
	return factory.Address{Loop: addr.Loop, Step: steps[first].ID}, why, true
}

// goBack puts the steps from the step at to up to the last of steps back to
// the start, with the loops they run, and returns the position of to. What
// happened stays in the run's attempts. A step that was skipped stays
// skipped. The ledger of a step that worked through tasks stays as it is,
// so that step runs its loop once without a task (BR-0220).
func (e *execution) goBack(loopID string, steps []factory.Step, to factory.Address) int {
	at := max(0, slices.IndexFunc(steps, func(s factory.Step) bool { return s.ID == to.Step }))
	for _, def := range steps[at:] {
		st := e.run.Step(factory.Address{Loop: loopID, Step: def.ID})
		if st == nil || st.Status == journal.StepSkipped {
			continue
		}
		if def.Loop != "" {
			e.restart(def.Loop)
		}
		*st = journal.Step{Loop: st.Loop, Step: st.Step, Status: journal.StepTodo}
	}
	return at
}

// reworked says the step at addr runs again because a later gate of its
// loop sent the run back to it, or to a step before it. The checks of its
// gate are told so: the workspace holds what the steps after it wrote in
// the earlier pass. The record keeps the returns, so this holds for a
// continued run too.
func (e *execution) reworked(addr factory.Address) bool {
	steps := e.Factory.Loops[addr.Loop].Steps
	index := func(name string) int {
		loop, step, _ := strings.Cut(name, "/")
		if loop != addr.Loop {
			return -1
		}
		return slices.IndexFunc(steps, func(s factory.Step) bool { return s.ID == step })
	}
	at := index(addr.String())
	for _, r := range e.run.Returns {
		from, to := index(r.From), index(r.To)
		if r.Task == e.taskID() && to >= 0 && to <= at && at < from {
			return true
		}
	}
	return false
}

// reworkOf gives a continued run the report of the gate that last sent the
// loop back, for the steps that have yet to run again. It is empty when the
// run did not go back last in this loop, or the step of that gate passed
// since: then the return is over.
func (e *execution) reworkOf(loopID string) string {
	if len(e.run.Returns) == 0 {
		return ""
	}
	last := e.run.Returns[len(e.run.Returns)-1]
	loop, step, _ := strings.Cut(last.From, "/")
	if loop != loopID || last.Task != "" || last.Seq < 1 || last.Seq > len(e.run.Attempts) {
		return ""
	}
	st := e.run.Step(factory.Address{Loop: loop, Step: step})
	result := e.run.Attempts[last.Seq-1].Gate
	if st == nil || st.Status == journal.StepPassed || result == nil {
		return ""
	}
	var text strings.Builder
	report.Text(&text, *result)
	return text.String()
}

// wentBack says, for the message of a run that fails at a gate, how often
// the loop went back before. Empty when it did not.
func (e *execution) wentBack(loopID string) string {
	n := e.returns[e.pass(loopID)]
	if n == 0 {
		return ""
	}
	return fmt.Sprintf(", after loop %s went back %d time(s)", loopID, n)
}
