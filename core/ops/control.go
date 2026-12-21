package ops

import (
	"fmt"
	"slices"
	"time"

	"github.com/teoeter/baukasten-factory/core/check"
	"github.com/teoeter/baukasten-factory/core/gate"
	"github.com/teoeter/baukasten-factory/core/journal"
)

// NotAtWorkError says a run was not asked to stop because it is not at work.
type NotAtWorkError struct {
	ID     string
	Status string
}

func (e *NotAtWorkError) Error() string {
	return fmt.Sprintf("run %s is not at work: it is %s", e.ID, e.Status)
}

// Stop asks the run to stop, under the name by. Without now the run stops
// when its current step has passed its gate (BR-0212). With now the session
// or the gate that runs is ended at once. The program that runs the run
// reads the request, whatever program that is (ADR-0039). A run that is not
// at work gives a NotAtWorkError.
func Stop(run *journal.Run, by string, now bool, at time.Time) error {
	if run.Status != journal.Running {
		return &NotAtWorkError{ID: run.ID, Status: run.Status}
	}
	return run.RequestStop(journal.StopRequest{By: by, At: at.UTC(), Now: now})
}

// AttemptOf finds the attempt of run with the number seq. Zero means the
// newest attempt that has an agent session. live says that the attempt is
// the one the run works on now, which its record lists only when it ended.
func AttemptOf(run *journal.Run, seq int) (attempt journal.Attempt, live bool, err error) {
	if w := run.Working; w != nil && (seq == 0 || seq == w.Seq) {
		return *w, true, nil
	}
	for _, a := range slices.Backward(run.Attempts) {
		if (seq == 0 && a.Agent != nil) || (seq != 0 && a.Seq == seq) {
			return a, false, nil
		}
	}
	if seq == 0 {
		return journal.Attempt{}, false, fmt.Errorf("run %s has no agent session yet", run.ID)
	}
	return journal.Attempt{}, false, fmt.Errorf("run %s has no attempt %d", run.ID, seq)
}

// Console reads the console of an attempt of run: one line for each tool
// call of its agent session (BR-0214). kept is false when the record of the
// attempt has no console: no session ran, or it ran before the factory kept
// the console.
func Console(run *journal.Run, attempt journal.Attempt) (lines []journal.ConsoleLine, kept bool, err error) {
	return run.Console(attempt.Dir)
}

// GateResult picks a gate result of run to show in full: the newest result
// of the gate that step names, as loop/step, or without a step the newest
// result that has findings. It is nil when no gate of the run has any.
func GateResult(run *journal.Run, step string) (*gate.Result, error) {
	for _, attempt := range slices.Backward(run.Attempts) {
		if attempt.Gate == nil {
			continue
		}
		if step != "" {
			if attempt.Loop+"/"+attempt.Step == step {
				return attempt.Gate, nil
			}
			continue
		}
		// What an approval check says while it waits is not a finding.
		for _, c := range attempt.Gate.Checks {
			if c.Status != check.StatusPending && (len(c.Findings) > 0 || c.Error != "") {
				return attempt.Gate, nil
			}
		}
	}
	if step != "" {
		return nil, fmt.Errorf("run %s has no result of a gate %s; write it as loop/step", run.ID, step)
	}
	return nil, nil
}
