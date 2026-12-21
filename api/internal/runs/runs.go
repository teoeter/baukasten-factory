// Package runs starts, stops and continues the runs of the workspace for the
// web API. A run that a person starts here runs inside this process, in a
// goroutine of its own. Each action is one operation of core/ops that a
// command runs too (ADR-0034), and each takes the name of the person
// (BR-0213).
package runs

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/ops"
	"github.com/teoeter/baukasten-factory/core/runner"
)

// ConflictError says the state of the workspace or of a run does not allow
// the action.
type ConflictError struct{ Message string }

func (e *ConflictError) Error() string { return e.Message }

// NotValidError says the factory or the request is not valid. Errors lists
// every error when there is more than one to repair.
type NotValidError struct {
	Message string
	Errors  []string
}

func (e *NotValidError) Error() string { return e.Message }

// ErrNotFound says the workspace has no run with that id.
var ErrNotFound = errors.New("no such run")

// Request is what a person gives to start a run.
type Request struct {
	// Intent is the path of an intent file of the workspace, Request is
	// the change request as text, and NewIntent is the text of an intent
	// that is not saved yet. One of them is set.
	Intent    string
	Request   string
	NewIntent string
	// From and Until narrow the run, each as loop/step. Empty means the
	// first and the last step.
	From, Until string
}

// Manager runs the runs that this process started.
type Manager struct {
	Workspace string
	// Engine is the backends that do the work. The zero value means the
	// Claude Code CLI.
	Engine ops.Engine
	// StopEvery is how often a run looks for a request to stop now. Zero
	// means once a second.
	StopEvery time.Duration
	// Log gets what a run could not record. Nil means the standard logger.
	Log *log.Logger

	mu     sync.Mutex
	active map[string]context.CancelFunc
	group  sync.WaitGroup
}

// Start records a new run and takes it through the factory in a goroutine.
// It returns the id of the run as soon as the record is written. A new
// intent is saved first, and only when nothing refuses the run (ADR-0049).
func (m *Manager) Start(req Request, by string) (string, error) {
	given := 0
	for _, way := range []string{req.Intent, req.Request, req.NewIntent} {
		if way != "" {
			given++
		}
	}
	if given > 1 {
		return "", &NotValidError{Message: "Give one of these, not more: the path of an intent, the request as text, or a new intent."}
	}
	sess, err := ops.Open(m.Workspace, "")
	if err != nil {
		return "", &NotValidError{Message: err.Error()}
	}
	from, err := sess.Address("from", req.From)
	if err != nil {
		return "", &NotValidError{Message: err.Error()}
	}
	until, err := sess.Address("until", req.Until)
	if err != nil {
		return "", &NotValidError{Message: err.Error()}
	}
	r, err := sess.Runner(m.Engine, "", nil)
	if err != nil {
		return "", &NotValidError{Message: err.Error()}
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if id := m.busy(); id != "" {
		return "", &ConflictError{Message: fmt.Sprintf("Run %s is at work in this workspace. Stop it, or wait until it ends, before you start another run.", id)}
	}
	var run *journal.Run
	switch {
	case req.NewIntent != "":
		// The engine looks for these changes too, but only after the
		// intent is saved.
		if _, changed := ops.Origin(m.Workspace); len(changed) > 0 {
			return "", &ConflictError{Message: (&ops.DirtyError{Changed: changed}).Error()}
		}
		var file string
		if file, err = sess.SaveIntent(req.NewIntent, "", time.Now()); err == nil {
			run, err = sess.StartIntent(file, false, time.Now())
		}
	case req.Intent != "":
		run, err = sess.StartIntent(req.Intent, false, time.Now())
	default:
		run, err = sess.Start(req.Request, false, time.Now())
	}
	var dirty *ops.DirtyError
	switch {
	case errors.As(err, &dirty):
		return "", &ConflictError{Message: err.Error()}
	case err != nil:
		return "", &NotValidError{Message: err.Error()}
	}
	m.launch(r, run, runner.Options{From: from, Until: until, By: by})
	return run.ID, nil
}

// Continue takes a run that is not completed on from where it stands. With
// work, a run that failed at a gate starts with the work of that step and
// the findings of the last gate, and no check runs first (ADR-0040).
func (m *Manager) Continue(id, by string, work bool) (string, error) {
	sess, err := ops.Open(m.Workspace, "")
	if err != nil {
		return "", &NotValidError{Message: err.Error()}
	}
	r, err := sess.Runner(m.Engine, "", nil)
	if err != nil {
		return "", &NotValidError{Message: err.Error()}
	}
	run, err := m.load(id)
	if err != nil {
		return "", err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	switch {
	case !ops.Resumable(run):
		return "", &ConflictError{Message: fmt.Sprintf("Run %s is completed: there is nothing to continue.", run.ID)}
	case run.Status == journal.Running:
		return "", &ConflictError{Message: fmt.Sprintf("The record says that run %s is at work. If its program ended without saying so, continue it with `factory produce --resume %s`.", run.ID, run.ID)}
	}
	if _, _, failed := ops.FailedGate(run); work && !failed {
		return "", &ConflictError{Message: fmt.Sprintf("Run %s did not fail at a gate, so there are no findings to give to the agent again. Continue it without the work.", run.ID)}
	}
	if at := m.busy(); at != "" {
		return "", &ConflictError{Message: fmt.Sprintf("Run %s is at work in this workspace. Stop it, or wait until it ends, before you continue another run.", at)}
	}
	m.launch(r, run, runner.Options{By: by, Work: work})
	return run.ID, nil
}

// Stop asks a run that is at work to stop: after its current step, or now.
// The run may belong to this process or to another program (ADR-0039).
func (m *Manager) Stop(id, by string, now bool) (string, error) {
	run, err := m.load(id)
	if err != nil {
		return "", err
	}
	err = ops.Stop(run, by, now, time.Now())
	var notAtWork *ops.NotAtWorkError
	if errors.As(err, &notAtWork) {
		return "", &ConflictError{Message: fmt.Sprintf("Run %s is not at work: it is %s. Only a run at work can be stopped.", run.ID, run.Status)}
	}
	return run.ID, err
}

// Prompted is a prompt that a session was asked to take.
type Prompted struct {
	Run string `json:"run"`
	// Seq is the number of the attempt whose session was asked.
	Seq  int    `json:"seq"`
	By   string `json:"by"`
	Text string `json:"text"`
}

// Prompt gives a prompt of a person to the agent session of the attempt seq
// of a run. The session may belong to this process or to another program,
// and its console keeps the prompt and the answer (ADR-0045).
func (m *Manager) Prompt(id string, seq int, by, text string) (*Prompted, error) {
	run, err := m.load(id)
	if err != nil {
		return nil, err
	}
	req, at, err := ops.Prompt(run, seq, by, text, time.Now())
	var notAtWork *ops.NotAtWorkError
	var noSession *ops.NoSessionError
	var notValid *ops.PromptError
	switch {
	case errors.As(err, &notAtWork):
		return nil, &ConflictError{Message: fmt.Sprintf("Run %s is not at work: it is %s. Only a session that runs takes a prompt.", run.ID, run.Status)}
	case errors.As(err, &noSession):
		return nil, &ConflictError{Message: strings.ToUpper(noSession.Message[:1]) + noSession.Message[1:] + ". Only a session that runs takes a prompt."}
	case errors.As(err, &notValid):
		return nil, &NotValidError{Message: notValid.Message}
	case err != nil:
		return nil, err
	}
	return &Prompted{Run: run.ID, Seq: at, By: req.By, Text: req.Text}, nil
}

// Wait returns when no run of this process is at work.
func (m *Manager) Wait() { m.group.Wait() }

// Close interrupts every run of this process and waits until each recorded
// that it stopped. A run can be continued later.
func (m *Manager) Close() {
	m.mu.Lock()
	for _, cancel := range m.active {
		cancel()
	}
	m.mu.Unlock()
	m.group.Wait()
}

// busy names a run of this process that is at work, or is empty. The caller
// holds the lock.
func (m *Manager) busy() string {
	for id := range m.active {
		return id
	}
	return ""
}

// launch takes run through the factory in a goroutine. The caller holds the
// lock.
func (m *Manager) launch(r *runner.Runner, run *journal.Run, opts runner.Options) {
	r.StopEvery = m.StopEvery
	ctx, cancel := context.WithCancel(context.Background())
	if m.active == nil {
		m.active = map[string]context.CancelFunc{}
	}
	m.active[run.ID] = cancel
	m.group.Add(1)
	go func() {
		defer m.group.Done()
		defer func() {
			m.mu.Lock()
			delete(m.active, run.ID)
			m.mu.Unlock()
			cancel()
		}()
		// The runner records how the run ended. An error is a problem of
		// the host, which the record cannot hold: it goes to the log.
		if err := r.Run(ctx, run, opts); err != nil {
			m.logf("run %s could not go on: %v", run.ID, err)
		}
	}()
}

func (m *Manager) load(id string) (*journal.Run, error) {
	run, err := ops.LoadRun(m.Workspace, id)
	if err == nil {
		return run, nil
	}
	// The engine says in words that a run is missing. Ask it for the runs
	// that are there to tell a missing run from a broken record.
	all, listErr := journal.All(m.Workspace)
	if listErr != nil {
		return nil, listErr
	}
	for _, r := range all {
		if r.ID == id {
			return nil, err
		}
	}
	return nil, ErrNotFound
}

func (m *Manager) logf(format string, args ...any) {
	if m.Log != nil {
		m.Log.Printf(format, args...)
		return
	}
	log.Printf(format, args...)
}
