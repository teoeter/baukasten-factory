// Package journal records a run of the factory on disk, under
// .factory/runs/<id>/ in the workspace. The record is what makes a run
// resumable and what a person reads to see what every agent was told and did.
package journal

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/teoeter/baukasten-factory/core/check"
	"github.com/teoeter/baukasten-factory/core/gate"
	"github.com/teoeter/baukasten-factory/fgc/factory"
)

// Statuses of a run.
const (
	Running   = "running"
	Completed = "completed"
	Stopped   = "stopped"           // ended on request before the last step; resumable
	Awaiting  = "awaiting-approval" // a gate waits for a person; resumable
	Failed    = "failed"
)

// Statuses of a step within a run.
const (
	StepTodo     = "todo"
	StepPassed   = "passed"
	StepFailed   = "failed"
	StepAwaiting = "awaiting-approval"
	StepSkipped  = "skipped" // left out on request; its gate did not run
)

// Reasons a run failed.
const (
	ReasonGate      = "gate"      // a gate still failed after the last attempt
	ReasonIntegrity = "integrity" // an agent changed a protected file
	ReasonBudget    = "budget"    // the run's budget is used up
	ReasonAction    = "action"    // an action failed at a step that has no agent
	ReasonTasks     = "tasks"     // the task file of a step is not valid, or git failed on a snapshot of a task
)

// Statuses of a task of a ledger.
const (
	TaskTodo    = "todo"
	TaskRunning = "running"
	TaskPassed  = "passed"
	TaskFailed  = "failed"
)

var runsDir = filepath.Join(".factory", "runs")

// Run is the record of one change going through the factory.
type Run struct {
	ID      string `json:"id"`
	Request string `json:"request"`
	// RequestFile is the file the request was read from, relative to the
	// workspace: an intent, as a rule. Empty when the request was given as
	// text, or the file is outside the workspace.
	RequestFile string `json:"request_file,omitempty"`
	Status      string `json:"status"`
	// Reason and Message say why a run failed or stopped.
	Reason    string    `json:"reason,omitempty"`
	Message   string    `json:"message,omitempty"`
	StartedAt time.Time `json:"started_at"`
	UpdatedAt time.Time `json:"updated_at"`
	CostUSD   float64   `json:"cost_usd"`
	// WorkspaceRemoved is when the run workspace of the run was removed
	// and its record moved to the home workspace (ADR-0067). The files of
	// the run are gone then, so it cannot be continued.
	WorkspaceRemoved *time.Time `json:"workspace_removed,omitempty"`
	// Origin says what the run started from. A run that was recorded before
	// the factory kept it has none.
	Origin *Origin `json:"origin,omitempty"`
	// Ledger is the task file that a step works through, and where each of
	// its tasks stands. Nil when no step found a task file.
	Ledger *Ledger `json:"ledger,omitempty"`
	// Steps is the current state of every step, in the order the factory
	// reaches its gates.
	Steps []*Step `json:"steps"`
	// Attempts is everything that happened, oldest first. It only grows.
	Attempts []Attempt `json:"attempts"`
	// Working is the attempt whose agent session runs now. It joins Attempts
	// when it ends. Nil when no session runs.
	Working *Attempt `json:"working,omitempty"`
	// Acts names who started, stopped, continued and left the run, oldest
	// first (BR-0213). A run that was recorded before the factory kept them has
	// none.
	Acts []Act `json:"acts,omitempty"`
	// Returns names each time a failed gate sent the run back to an earlier
	// step of its loop, oldest first (ADR-0061).
	Returns []Return `json:"returns,omitempty"`

	dir string
}

// Why a failed gate sent the run back.
const (
	ReturnCheck    = "check"    // a check failed that the settings name an earlier step for
	ReturnAttempts = "attempts" // the step could not repair its findings: no attempt left, or no agent
)

// Return says a failed gate sent the run back to an earlier step of its
// loop. The steps from To up to From started over, with the findings of
// that gate.
type Return struct {
	// Seq is the number of the attempt whose gate failed.
	Seq int `json:"seq"`
	// From is the step whose gate failed, and To the step the run went back
	// to, each as loop/step.
	From string `json:"from"`
	To   string `json:"to"`
	// Why is ReturnCheck or ReturnAttempts.
	Why string `json:"why"`
	// Task is the id of the task whose pass of the loop went back. Empty
	// outside a task.
	Task string    `json:"task,omitempty"`
	At   time.Time `json:"at"`
}

// Origin says what a run started from, so that a person can tell later
// which code, which packages and which engine a change came from.
type Origin struct {
	// Commit is the git commit the workspace was at. Empty when the
	// workspace is not in a git repository, or the repository has no commit.
	Commit string `json:"commit,omitempty"`
	// Dirty says that files of the workspace differed from Commit.
	Dirty bool `json:"dirty,omitempty"`
	// Lock is the SHA-256 of apm.lock.yaml: which packages, in which versions.
	Lock string `json:"lock,omitempty"`
	// Engine is the version of the factory command.
	Engine string `json:"engine,omitempty"`
}

// What a person did to a run.
const (
	ActStarted   = "started"
	ActStopped   = "stopped"
	ActContinued = "continued"
	// ActLeft says a person left a run that waited for them as it is
	// (ADR-0040). The status of the run does not change.
	ActLeft = "left"
)

// Act is one thing a person did to a run. By is the name that the face gave:
// the factory does not check it (BR-0402). It is empty when no name came.
type Act struct {
	What string    `json:"what"`
	By   string    `json:"by,omitempty"`
	At   time.Time `json:"at"`
	// Step is where the run stood, as loop/step, for a stop and for a run
	// that was left.
	Step string `json:"step,omitempty"`
	// Work says that a continuation started with the work of the step that
	// the run failed at, and not with its gate (ADR-0040).
	Work bool `json:"work,omitempty"`
}

// Step is where one step stands. When a loop is run again, its steps start
// over and this state is reset; the history stays in Run.Attempts.
type Step struct {
	Loop   string `json:"loop"`
	Step   string `json:"step"`
	Status string `json:"status"`
	// Attempts counts how often the step's work was done since it last
	// started over.
	Attempts int `json:"attempts"`
	// WorkDone says the work was done at least once, so a resumed run starts
	// with the step's gate.
	WorkDone bool `json:"work_done"`
	// Report is the last message of the agent whose work passed the gate.
	Report string `json:"report,omitempty"`
}

// Address is the step's address in the factory.
func (s *Step) Address() factory.Address { return factory.Address{Loop: s.Loop, Step: s.Step} }

// Attempt is one pass through a step: the agent session, when one ran, the
// actions, when the step has any, and the gate result, when the gate ran.
type Attempt struct {
	Seq     int    `json:"seq"`
	Loop    string `json:"loop"`
	Step    string `json:"step"`
	Attempt int    `json:"attempt"`
	// Task is the id of the task whose pass of the loop the attempt belongs
	// to. Empty outside a task.
	Task string `json:"task,omitempty"`
	// StartedAt is when the agent session of the attempt started. Zero when
	// no session ran, or the run was recorded before the factory kept it.
	StartedAt time.Time    `json:"started_at,omitzero"`
	Agent     *AgentRecord `json:"agent,omitempty"`
	// Actions are the actions that ran after the agent, in order. An action
	// that failed is the last one.
	Actions []ActionRecord `json:"actions,omitempty"`
	Gate    *gate.Result   `json:"gate,omitempty"`
	// DurationMS is how long the attempt took: the agent session, the
	// actions and the gate.
	DurationMS int64 `json:"duration_ms,omitempty"`
	// Dir holds the attempt's prompt, report and gate result, relative to
	// the run's directory.
	Dir string `json:"dir"`
}

// AgentRecord is what one agent session cost and how it ended.
type AgentRecord struct {
	SessionID string `json:"session_id,omitempty"`
	// Model names the model, or the models, that the session used.
	Model      string  `json:"model,omitempty"`
	CostUSD    float64 `json:"cost_usd"`
	Turns      int     `json:"turns"`
	DurationMS int64   `json:"duration_ms"`
	// Denied names the tool calls the step's permission rules refused.
	Denied []string `json:"denied,omitempty"`
	Error  string   `json:"error,omitempty"`
}

// Statuses of an action.
const (
	ActionDone    = "done"
	ActionFailed  = "failed"
	ActionSkipped = "skipped" // no file matched its artifacts
)

// ActionRecord is how one action of a step ended.
type ActionRecord struct {
	Package    string          `json:"package"`
	Action     string          `json:"action"`
	Status     string          `json:"status"` // done, failed or skipped
	Findings   []check.Finding `json:"findings,omitempty"`
	Error      string          `json:"error,omitempty"`
	DurationMS int64           `json:"duration_ms"`
}

// Ledger is the task file a step works through, one pass of its loop per
// task, and where each task stands. The engine writes it; no agent does.
type Ledger struct {
	// Step is the step that runs its loop once per task, as loop/step.
	Step string `json:"step"`
	// File is the task file, relative to the workspace, and SHA256 the hash
	// of its content when the run read it. The run keeps a copy in
	// tasks.yaml in its directory and reads only that copy afterwards.
	File   string `json:"file"`
	SHA256 string `json:"sha256"`
	// Tasks are in the order the engine runs them.
	Tasks []LedgerTask `json:"tasks"`
}

// LedgerTask is where one task stands. Base and Head are snapshots of the
// workspace when the task started and when it passed: commits that hidden
// refs keep. Both are empty without git.
type LedgerTask struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"` // todo, running, passed or failed
	Base   string `json:"base,omitempty"`
	Head   string `json:"head,omitempty"`
}

// Task returns the entry of the task with id, or nil.
func (l *Ledger) Task(id string) *LedgerTask {
	for i := range l.Tasks {
		if l.Tasks[i].ID == id {
			return &l.Tasks[i]
		}
	}
	return nil
}

// Passed is the set of the ids of the tasks that passed.
func (l *Ledger) Passed() map[string]bool {
	passed := map[string]bool{}
	for _, t := range l.Tasks {
		if t.Status == TaskPassed {
			passed[t.ID] = true
		}
	}
	return passed
}

// Done reports whether every task passed.
func (l *Ledger) Done() bool {
	return len(l.Passed()) == len(l.Tasks)
}

// Create starts the record of a new run with one step per address of walk.
// The id is the start time followed by four random hex digits, so ids sort
// by age.
func Create(workspace, request string, walk []factory.Address, now time.Time) (*Run, error) {
	id, err := NewID(now)
	if err != nil {
		return nil, err
	}
	return CreateAs(workspace, id, request, walk, now)
}

// NewID draws the id of a run that starts now: the start time followed by
// four random hex digits.
func NewID(now time.Time) (string, error) {
	suffix := make([]byte, 2)
	if _, err := rand.Read(suffix); err != nil {
		return "", err
	}
	return now.UTC().Format("20060102-150405") + "-" + hex.EncodeToString(suffix), nil
}

// CreateAs starts the record of a new run under an id that was drawn
// before, as for a run workspace, whose folder has the id of its run
// (ADR-0064). An id that has a record already is refused.
func CreateAs(workspace, id, request string, walk []factory.Address, now time.Time) (*Run, error) {
	if id == "" || !filepath.IsLocal(id) || filepath.Base(id) != id {
		return nil, fmt.Errorf("%q is not a run id", id)
	}
	if _, err := os.Stat(filepath.Join(workspace, runsDir, id)); err == nil {
		return nil, fmt.Errorf("run %s has a record already", id)
	}
	run := &Run{
		ID:        id,
		Request:   request,
		Status:    Running,
		StartedAt: now.UTC(),
		UpdatedAt: now.UTC(),
		Steps:     make([]*Step, 0, len(walk)),
		Attempts:  []Attempt{},
	}
	for _, addr := range walk {
		run.Steps = append(run.Steps, &Step{Loop: addr.Loop, Step: addr.Step, Status: StepTodo})
	}
	run.dir = filepath.Join(workspace, runsDir, run.ID)
	if err := os.MkdirAll(run.dir, 0o755); err != nil {
		return nil, err
	}
	return run, run.Save()
}

// Load reads the record of run id.
func Load(workspace, id string) (*Run, error) {
	if id == "" || !filepath.IsLocal(id) || filepath.Base(id) != id {
		return nil, fmt.Errorf("%q is not a run id", id)
	}
	dir := filepath.Join(workspace, runsDir, id)
	raw, err := os.ReadFile(filepath.Join(dir, "run.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("no run %s in %s", id, filepath.Join(workspace, runsDir))
	}
	if err != nil {
		return nil, err
	}
	var run Run
	if err := json.Unmarshal(raw, &run); err != nil {
		return nil, fmt.Errorf("run %s: %w", id, err)
	}
	run.dir = dir
	return &run, nil
}

// Latest reads the record of the newest run in the workspace.
func Latest(workspace string) (*Run, error) {
	entries, err := os.ReadDir(filepath.Join(workspace, runsDir))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	var ids []string
	for _, e := range entries {
		if e.IsDir() {
			ids = append(ids, e.Name())
		}
	}
	if len(ids) == 0 {
		return nil, fmt.Errorf("no runs in %s: start one with `factory produce`", workspace)
	}
	return Load(workspace, slices.Max(ids))
}

// All reads the record of every run in the workspace, oldest first.
func All(workspace string) ([]*Run, error) {
	entries, err := os.ReadDir(filepath.Join(workspace, runsDir))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	runs := []*Run{}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		run, err := Load(workspace, e.Name())
		if err != nil {
			return nil, err
		}
		runs = append(runs, run)
	}
	return runs, nil
}

// Save writes the record. It replaces the file in one step, so a reader
// never sees half a record.
func (r *Run) Save() error {
	raw, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(r.dir, "run.json.tmp")
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(r.dir, "run.json"))
}

// Dir is the directory that holds the run's record.
func (r *Run) Dir() string { return r.dir }

// Step returns the state of the step at addr, or nil when the run has none.
func (r *Run) Step(addr factory.Address) *Step {
	for _, s := range r.Steps {
		if s.Loop == addr.Loop && s.Step == addr.Step {
			return s
		}
	}
	return nil
}

// ReadFile reads the file at rel inside the run's directory.
func (r *Run) ReadFile(rel string) ([]byte, error) {
	if !filepath.IsLocal(rel) {
		return nil, fmt.Errorf("%q is not a path inside the run", rel)
	}
	return os.ReadFile(filepath.Join(r.dir, rel))
}

// WriteFile stores content at rel inside the run's directory.
func (r *Run) WriteFile(rel, content string) error {
	if !filepath.IsLocal(rel) {
		return fmt.Errorf("%q is not a path inside the run", rel)
	}
	path := filepath.Join(r.dir, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}
