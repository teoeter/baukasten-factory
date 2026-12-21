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
	// RunWorkspace asks for a run workspace: a worktree that the engine
	// makes for the run, so that the workspace stays as it is and several
	// runs work at once (UC-0311).
	RunWorkspace bool
}

// Manager runs the runs that this process started.
type Manager struct {
	// Workspace is the home workspace: a run works in it, or in one of its
	// run workspaces.
	Workspace string
	// RunsFolder is where run workspaces are made. Empty means beside the
	// root of the repository.
	RunsFolder string
	// Engine is the backends that do the work. The zero value means the
	// Claude Code CLI.
	Engine ops.Engine
	// StopEvery is how often a run looks for a request to stop now. Zero
	// means once a second.
	StopEvery time.Duration
	// Log gets what a run could not record. Nil means the standard logger.
	Log *log.Logger

	mu     sync.Mutex
	active map[string]working
	group  sync.WaitGroup
}

// working is a run of this process that is at work.
type working struct {
	cancel context.CancelFunc
	// workspace is where the run works.
	workspace string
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

	m.mu.Lock()
	defer m.mu.Unlock()
	var run *journal.Run
	if req.RunWorkspace {
		home := sess
		own, err := home.RunWorkspace(m.RunsFolder, time.Now())
		if err != nil {
			return "", refusal(err)
		}
		// A run workspace whose run does not start goes again.
		defer func() {
			if run == nil {
				_ = ops.DropRunWorkspace(own)
			}
		}()
		sess = own
		if req.Intent, err = own.CarryIntent(home, req.Intent); err != nil {
			return "", &NotValidError{Message: err.Error()}
		}
	} else if id := m.busy(); id != "" {
		return "", atWorkHere(id)
	}
	r, err := sess.Runner(m.Engine, "", nil)
	if err != nil {
		return "", &NotValidError{Message: err.Error()}
	}
	switch {
	case req.NewIntent != "":
		// The engine looks for these changes too, but only after the
		// intent is saved.
		if _, changed := ops.Origin(sess.Workspace); len(changed) > 0 {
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
	if err != nil {
		run = nil
		return "", refusal(err)
	}
	if err := m.launch(r, run, runner.Options{From: from, Until: until, By: by}); err != nil {
		// Another program took the workspace or the last place below the
		// limit in the same moment. The record says that the run did not
		// work.
		run.Status, run.Message = journal.Stopped, "the run did not start: "+err.Error()
		_ = run.Save()
		return "", refusal(err)
	}
	return run.ID, nil
}

// refusal turns what the engine said about a run that cannot work now into
// the error of an answer.
func refusal(err error) error {
	var (
		busy  *ops.AtWorkError
		limit *ops.RunsLimitError
		none  *ops.NoRunWorkspaceError
		dirty *ops.DirtyError
	)
	switch {
	case errors.As(err, &busy):
		return atWorkHere(busy.Run)
	case errors.As(err, &limit):
		runs := fmt.Sprintf("%d runs are at work", limit.AtWork)
		if limit.AtWork == 1 {
			runs = "1 run is at work"
		}
		return &ConflictError{Message: fmt.Sprintf("%s, and the limit of the runs at once is %d. Wait until a run has ended, or raise max_runs in the runner settings.", strings.ToUpper(runs[:1])+runs[1:], limit.Limit)}
	case errors.As(err, &none):
		return &ConflictError{Message: "No run workspace was made: " + none.Why + "."}
	case errors.As(err, &dirty):
		return &ConflictError{Message: err.Error()}
	}
	return &NotValidError{Message: err.Error()}
}

func atWorkHere(id string) *ConflictError {
	return &ConflictError{Message: fmt.Sprintf("Run %s is at work in this workspace. Stop it, or wait until it ends, before you start another run. Or start the run in a run workspace.", id)}
}

// Continue takes a run that is not completed on from where it stands. With
// work, a run that failed at a gate starts with the work of that step and
// the findings of the last gate, and no check runs first (ADR-0040).
func (m *Manager) Continue(id, by string, work bool) (string, error) {
	run, err := m.load(id)
	if err != nil {
		return "", err
	}
	// A run continues in the workspace that it works in, which may be a
	// run workspace.
	at := ops.WorkspaceOf(run)
	sess, err := ops.Open(at, "")
	if err != nil {
		return "", &NotValidError{Message: err.Error()}
	}
	r, err := sess.Runner(m.Engine, "", nil)
	if err != nil {
		return "", &NotValidError{Message: err.Error()}
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if !ops.Resumable(run) {
		return "", &ConflictError{Message: fmt.Sprintf("Run %s is completed: there is nothing to continue.", run.ID)}
	}
	if err := ops.Continuable(run); err != nil {
		return "", &ConflictError{Message: fmt.Sprintf("The run workspace of run %s was removed, so the files of the run are gone. Start a new run from its request.", run.ID)}
	}
	if run.Status == journal.Running {
		// A record that says running and that no program holds is a run
		// that was interrupted: it can go on (ADR-0065).
		holder, held := journal.AtWork(at)
		if !journal.Locks || (held && holder == run.ID) || m.runs(run.ID) {
			return "", &ConflictError{Message: fmt.Sprintf("The record says that run %s is at work. If its program ended without saying so, continue it with `factory produce --resume %s`.", run.ID, run.ID)}
		}
	}
	if _, _, failed := ops.FailedGate(run); work && !failed {
		return "", &ConflictError{Message: fmt.Sprintf("Run %s did not fail at a gate, so there are no findings to give to the agent again. Continue it without the work.", run.ID)}
	}
	if other := m.busyIn(at); other != "" {
		return "", &ConflictError{Message: fmt.Sprintf("Run %s is at work in this workspace. Stop it, or wait until it ends, before you continue another run.", other)}
	}
	if err := m.launch(r, run, runner.Options{By: by, Work: work}); err != nil {
		return "", refusal(err)
	}
	return run.ID, nil
}

// Removed is the answer to the removal of a run workspace.
type Removed struct {
	ID string `json:"id"`
	// Branch is the branch of the run, which stays. Empty when the run made
	// none.
	Branch string `json:"branch"`
}

// RemoveWorkspace removes the run workspace of a run for the person by, and
// keeps the record of the run (UC-0313). It is the one operation that
// `factory workspaces remove` runs too. It gives the branch of the run,
// which stays, or nothing when the run made none.
func (m *Manager) RemoveWorkspace(id string, discard bool) (branch string, err error) {
	run, err := m.load(id)
	if err != nil {
		return "", err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.runs(run.ID) {
		return "", &ConflictError{Message: fmt.Sprintf("Run %s is at work in its run workspace. Remove it when the run has stopped or ended.", run.ID)}
	}
	branch, err = ops.RemoveRunWorkspace(m.Workspace, run.ID, discard, time.Now())
	var (
		busy *ops.AtWorkError
		kept *ops.UnreleasedError
		none *ops.NoRunWorkspaceError
	)
	switch {
	case err == nil:
		return branch, nil
	case errors.As(err, &busy):
		return "", &ConflictError{Message: fmt.Sprintf("Run %s is at work in its run workspace. Remove it when the run has stopped or ended.", busy.Run)}
	case errors.As(err, &kept):
		return "", &ConflictError{Message: fmt.Sprintf("The run workspace of run %s holds changes that are not committed, and removing it would lose them: %s. Continue the run so that it releases its change, or remove the run workspace with its changes.", kept.Run, strings.Join(kept.Changed, ", "))}
	case errors.As(err, &none):
		return "", &ConflictError{Message: "Nothing was removed: " + none.Why + "."}
	}
	return "", err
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
	for _, run := range m.active {
		run.cancel()
	}
	m.mu.Unlock()
	m.group.Wait()
}

// busy names a run that is at work in the home workspace itself, or is
// empty: a run of this process, or of another program that holds the lock
// (ADR-0065). A run in a run workspace does not count. The caller holds the
// lock.
func (m *Manager) busy() string { return m.busyIn(m.Workspace) }

// busyIn names a run that is at work in a workspace, or is empty. The
// caller holds the lock.
func (m *Manager) busyIn(workspace string) string {
	for id, run := range m.active {
		if ops.SameWorkspace(run.workspace, workspace) {
			return id
		}
	}
	if id, held := journal.AtWork(workspace); held {
		return id
	}
	return ""
}

// runs says a run of this process is at work. The caller holds the lock.
func (m *Manager) runs(id string) bool {
	_, ok := m.active[id]
	return ok
}

// launch takes run through the factory in a goroutine. It returns when the
// engine let the run in or refused it: a workspace holds one run at work,
// and the runs at once have a limit (ADR-0065). The caller holds the lock,
// so no second run of this process is let in between.
func (m *Manager) launch(r *runner.Runner, run *journal.Run, opts runner.Options) error {
	r.StopEvery = m.StopEvery
	admitted := make(chan error, 1)
	var once sync.Once
	said := func(err error) { once.Do(func() { admitted <- err }) }
	if admit := r.Admit; admit != nil {
		r.Admit = func(id string) (func(), error) {
			release, err := admit(id)
			said(err)
			return release, err
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	if m.active == nil {
		m.active = map[string]working{}
	}
	m.active[run.ID] = working{cancel: cancel, workspace: ops.WorkspaceOf(run)}
	m.group.Add(1)
	go func() {
		defer m.group.Done()
		// The runner records how the run ended. An error is a problem of
		// the host, which the record cannot hold: it goes to the log.
		err := r.Run(ctx, run, opts)
		refused := false
		once.Do(func() { admitted <- err; refused = err != nil })
		if err != nil && !refused {
			var busy *ops.AtWorkError
			var limit *ops.RunsLimitError
			if !errors.As(err, &busy) && !errors.As(err, &limit) {
				m.logf("run %s could not go on: %v", run.ID, err)
			}
		}
		m.mu.Lock()
		delete(m.active, run.ID)
		m.mu.Unlock()
		cancel()
	}()
	if r.Admit == nil {
		return nil
	}
	if err := <-admitted; err != nil {
		// The goroutine waits for the lock that the caller holds, and then
		// takes the run off the list.
		delete(m.active, run.ID)
		return err
	}
	return nil
}

func (m *Manager) load(id string) (*journal.Run, error) {
	run, err := ops.LoadRun(m.Workspace, id)
	if err == nil {
		return run, nil
	}
	// The engine says in words that a run is missing. Ask it for the runs
	// that are there to tell a missing run from a broken record.
	all, listErr := ops.AllRuns(m.Workspace)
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
