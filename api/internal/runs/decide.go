package runs

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/teoeter/baukasten-factory/core/ops"
)

// Decision is what a person decides at the gate that a run waits at.
type Decision struct {
	// Reject records a rejection. It needs a Reason.
	Reject bool
	Reason string
	// Digests is the digest of the files that the person had in view, by
	// check as package/check. Nothing is recorded for a check whose files
	// have another digest now.
	Digests map[string]string
}

// Decided is what was recorded for a decision, and whether the run went on.
type Decided struct {
	ID       string     `json:"id"`
	Recorded []Recorded `json:"recorded"`
	// Continued says the run went on with the decision. When it could not,
	// Message says why: the decision is recorded all the same.
	Continued bool   `json:"continued"`
	Message   string `json:"message"`
}

// Recorded is one approval check that a decision was recorded for.
type Recorded struct {
	// Check is the check as package/check.
	Check  string `json:"check"`
	Files  int    `json:"files"`
	Digest string `json:"digest"`
}

// Decide records the decision of the person by at the approval checks of
// the gate that the run waits at, and then continues the run, as the
// workbench does (UC-0401). The decision is the one operation that `factory
// approve` runs too. Only a person decides: the route asks for one first
// (BR-0402).
func (m *Manager) Decide(id, by string, d Decision) (*Decided, error) {
	run, err := m.load(id)
	if err != nil {
		return nil, err
	}
	addr, waits := ops.Waiting(run)
	if !waits {
		return nil, &ConflictError{Message: fmt.Sprintf("Run %s does not wait for an approval: it is %s.", run.ID, run.Status)}
	}
	if d.Reject && strings.TrimSpace(d.Reason) == "" {
		return nil, &NotValidError{Message: "A rejection needs a reason. Nothing was recorded."}
	}
	// The decision covers the files of the workspace that the run works in.
	sess, err := ops.Open(ops.WorkspaceOf(run), "")
	if err != nil {
		return nil, &NotValidError{Message: err.Error()}
	}
	recorded, err := sess.Approve(ops.Decision{Addr: addr, Reject: d.Reject, Reason: d.Reason, By: by, At: time.Now(), Run: run.ID, Expect: d.Digests})
	var stale *ops.StaleError
	switch {
	case errors.As(err, &stale):
		return nil, &ConflictError{Message: fmt.Sprintf("The files of %s changed after you opened them, so nothing was recorded for it. Read the files as they are now, then decide.", stale.Check)}
	case err != nil:
		return nil, &NotValidError{Message: err.Error()}
	}
	out := &Decided{ID: run.ID, Recorded: []Recorded{}}
	for _, r := range recorded {
		out.Recorded = append(out.Recorded, Recorded{Check: r.Check, Files: r.Files, Digest: r.Digest})
	}

	// The decision is recorded. A run that cannot go on now keeps waiting
	// with it: a person continues it later.
	_, err = m.Continue(run.ID, by, false)
	var conflict *ConflictError
	var notValid *NotValidError
	switch {
	case err == nil:
		out.Continued = true
	case errors.As(err, &conflict):
		out.Message = conflict.Message
	case errors.As(err, &notValid):
		out.Message = notValid.Message
	default:
		return nil, err
	}
	return out, nil
}

// Leave records that the person by leaves a run as it is: failed at its
// gate, or stopped at its cost limit (ADR-0040). Nothing starts.
func (m *Manager) Leave(id, by string) (string, error) {
	run, err := m.load(id)
	if err != nil {
		return "", err
	}
	err = ops.Leave(run, by, time.Now())
	var notWaiting *ops.NotWaitingError
	if errors.As(err, &notWaiting) {
		return "", &ConflictError{Message: fmt.Sprintf("Run %s is %s and does not wait for a person to take it over. Only a run that failed its gate or stopped at its cost limit can be left.", run.ID, run.Status)}
	}
	return run.ID, err
}
