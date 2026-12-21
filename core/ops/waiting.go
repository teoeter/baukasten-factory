package ops

import (
	"fmt"
	"time"

	"github.com/teoeter/baukasten-factory/core/gate"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/runner"
	"github.com/teoeter/baukasten-factory/fgc/factory"
)

// Why a run waits for a person (BR-0216).
const (
	// WaitApproval says a gate waits for an approval.
	WaitApproval = "approval"
	// WaitGate says a step still failed its gate after the last attempt.
	WaitGate = "gate"
	// WaitBudget says the run stopped at its cost limit.
	WaitBudget = "budget"
)

// Wait is a run that waits for a person.
type Wait struct {
	Run  *journal.Run
	Kind string
	// Addr is the step that the run waits at.
	Addr factory.Address
	// Since is when the run began to wait: when its record was last written.
	Since time.Time
}

// WaitOf says whether run waits for a person, and why. A run waits when a
// gate waits for an approval, when a step failed its gate after the last
// attempt, or when the run stopped at its cost limit. It no longer waits
// when a person left it (ADR-0040).
func WaitOf(run *journal.Run) (Wait, bool) {
	if n := len(run.Acts); n > 0 && run.Acts[n-1].What == journal.ActLeft {
		return Wait{}, false
	}
	wait := Wait{Run: run, Since: run.UpdatedAt}
	switch {
	case run.Status == journal.Awaiting:
		addr, ok := Waiting(run)
		if !ok {
			return Wait{}, false
		}
		wait.Kind, wait.Addr = WaitApproval, addr
	case run.Status == journal.Failed && run.Reason == journal.ReasonGate:
		addr, _, ok := runner.FailedGate(run)
		if !ok {
			return Wait{}, false
		}
		wait.Kind, wait.Addr = WaitGate, addr
	case run.Status == journal.Failed && run.Reason == journal.ReasonBudget:
		wait.Kind = WaitBudget
		for _, st := range run.Steps {
			if st.Status == journal.StepFailed {
				wait.Addr = st.Address()
			}
		}
	default:
		return Wait{}, false
	}
	return wait, true
}

// Waits lists the runs of the workspace that wait for a person, the oldest
// run first.
func Waits(workspace string) ([]Wait, error) {
	runs, err := journal.All(workspace)
	if err != nil {
		return nil, err
	}
	waits := []Wait{}
	for _, run := range runs {
		if wait, ok := WaitOf(run); ok {
			waits = append(waits, wait)
		}
	}
	return waits, nil
}

// FailedGate names the step whose gate still failed after the last attempt
// of run, and the newest result of that gate. ok is false when the run did
// not fail at a gate.
func FailedGate(run *journal.Run) (factory.Address, *gate.Result, bool) {
	return runner.FailedGate(run)
}

// NotWaitingError says a run was not left because it does not wait for a
// person to take it over.
type NotWaitingError struct {
	ID     string
	Status string
}

func (e *NotWaitingError) Error() string {
	return fmt.Sprintf("run %s is %s and does not wait for a person to take it over: only a run that failed its gate or stopped at its cost limit can be left", e.ID, e.Status)
}

// Leave records that the person by leaves run as it is: failed at its gate,
// or stopped at its cost limit. The status of the run does not change. The
// run no longer waits for a person, and it can still be continued later
// (ADR-0040). A run that does not wait in one of these two ways gives a
// NotWaitingError.
func Leave(run *journal.Run, by string, at time.Time) error {
	wait, ok := WaitOf(run)
	if !ok || wait.Kind == WaitApproval {
		return &NotWaitingError{ID: run.ID, Status: run.Status}
	}
	run.Acts = append(run.Acts, journal.Act{What: journal.ActLeft, By: by, At: at.UTC(), Step: wait.Addr.String()})
	return run.Save()
}
