package runs

import (
	"errors"
	"fmt"

	"github.com/teoeter/baukasten-factory/core/ops"
)

// Limits is the three cost limits that a person saves, in US dollars. Zero
// means no limit.
type Limits struct {
	RunUSD     float64
	TaskUSD    float64
	SessionUSD float64
}

// ToolError says a tool that the factory starts failed: version control.
type ToolError struct{ Message string }

func (e *ToolError) Error() string { return e.Message }

// SetLimits writes the three cost limits to the runner settings of the
// workspace for the person by. It is the one operation that `factory limits`
// runs too: the engine writes the file and commits it alone, with the person
// as author (ADR-0048). It gives the commit, which is empty when none was
// made.
func (m *Manager) SetLimits(by string, l Limits) (commit string, err error) {
	// No run of this program starts while the settings are written.
	m.mu.Lock()
	defer m.mu.Unlock()
	if id := m.busy(); id != "" {
		return "", atWork(id)
	}
	sess, err := ops.Open(m.Workspace, "")
	if err != nil {
		return "", &NotValidError{Message: err.Error()}
	}
	saved, err := sess.SetLimits(ops.Limits{RunUSD: l.RunUSD, TaskUSD: l.TaskUSD, SessionUSD: l.SessionUSD}, by)
	var (
		notValid    *ops.LimitsError
		uncommitted *ops.UncommittedError
		working     *ops.AtWorkError
		refused     *ops.CommitError
	)
	switch {
	case err == nil:
		return saved.Commit, nil
	case errors.As(err, &notValid):
		out := &NotValidError{Message: "A limit is not valid. Nothing was written."}
		for _, one := range notValid.Errors {
			out.Errors = append(out.Errors, one.Message)
		}
		return "", out
	case errors.As(err, &uncommitted):
		return "", &ConflictError{Message: fmt.Sprintf("%s has changes that are not committed. Commit or discard them, then save the limits again. Nothing was written.", uncommitted.File)}
	case errors.As(err, &working):
		return "", atWork(working.Run)
	case errors.As(err, &refused):
		return "", &ToolError{Message: fmt.Sprintf("Version control did not take the commit of %s, so the file is as it was before. It said: %s", refused.File, refused.Output)}
	default:
		// The settings in force do not load, or cannot be changed line by line.
		return "", &NotValidError{Message: err.Error()}
	}
}

// Idle runs do while no run of this program is at work, and lets none start
// until do has ended. A change of the packages needs that: the installed
// packages are a protected path, and a session ends its run when they change
// under it.
func (m *Manager) Idle(do func() error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if id := m.busy(); id != "" {
		return &ConflictError{Message: fmt.Sprintf("Run %s is at work. The installed packages are a protected path: a session ends its run when they change under it. Change the packages when the run has stopped or ended.", id)}
	}
	return do()
}

func atWork(run string) *ConflictError {
	return &ConflictError{Message: fmt.Sprintf("Run %s is at work. The runner settings are a protected path: a session ends its run when they change under it. Save the limits when the run has stopped or ended.", run)}
}
