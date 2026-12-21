package view

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/ops"
)

// ErrNotFound says the workspace has no run with that id.
var ErrNotFound = errors.New("no such run")

// Where a step stands in a run. The record of the engine knows todo, passed,
// failed, awaiting-approval and skipped. The other two are read from it:
// a run at work has one step at work and, around it, the steps whose loop
// holds it.
const (
	StateTodo     = "todo"
	StateWorks    = "works"
	StateLoop     = "loop"
	StatePassed   = "passed"
	StateFailed   = "failed"
	StateAwaiting = "awaiting-approval"
	StateSkipped  = "skipped"
)

// Kinds of an event.
const (
	EventGate         = "gate"
	EventRefused      = "refused"
	EventAgentFailed  = "agent-failed"
	EventActionFailed = "action-failed"
	// What a person did to the run: the kinds are the acts of the record.
	EventStarted   = journal.ActStarted
	EventStopped   = journal.ActStopped
	EventContinued = journal.ActContinued
)

// maxEvents is how many events of a run the view gives.
const maxEvents = 12

// RunSummary is one run in the list of runs.
type RunSummary struct {
	ID string `json:"id"`
	// Title is the first line of the request, without the marks of a heading.
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	Reason    string    `json:"reason"`
	StartedAt time.Time `json:"started_at"`
	UpdatedAt time.Time `json:"updated_at"`
	CostUSD   float64   `json:"cost_usd"`
	// LimitUSD is the cost limit of the run. Zero means no limit.
	LimitUSD    float64 `json:"limit_usd"`
	StepsPassed int     `json:"steps_passed"`
	StepsTotal  int     `json:"steps_total"`
	// RunWorkspace says the run works in a run workspace: a worktree that
	// the factory made for it (ADR-0064). It is false again when that run
	// workspace was removed.
	RunWorkspace bool `json:"run_workspace"`
	// AtWork says a program holds the run now. Interrupted says the record
	// says running and no program holds the run (ADR-0065).
	AtWork      bool `json:"at_work"`
	Interrupted bool `json:"interrupted"`
}

// Run is one run as the map shows it.
type Run struct {
	RunSummary
	Request     string `json:"request"`
	RequestFile string `json:"request_file"`
	Message     string `json:"message"`
	DurationMS  int64  `json:"duration_ms"`
	// Task is the task whose pass of the loop is at work. Nil when none is.
	Task *Task `json:"task"`
	// Stop is the request to stop that the run has not acted on yet. Nil
	// when nobody asked.
	Stop   *StopRequest `json:"stop"`
	Steps  []RunStep    `json:"steps"`
	Events []Event      `json:"events"`
}

// StopRequest is what a person asked a run at work to do.
type StopRequest struct {
	By string    `json:"by"`
	At time.Time `json:"at"`
	// Now asks to end the session that runs at once. Without it the run
	// stops when its current step has passed its gate.
	Now bool `json:"now"`
}

// Task is one task of the plan of a run.
type Task struct {
	// Step is the step that runs its loop for the task, as loop/step.
	Step  string `json:"step"`
	ID    string `json:"id"`
	Title string `json:"title"`
	Index int    `json:"index"`
	Total int    `json:"total"`
}

// RunStep is where one step stands in a run, and what it cost.
type RunStep struct {
	Loop  string `json:"loop"`
	Step  string `json:"step"`
	State string `json:"state"`
	// Attempts counts how often the work was done since the step last
	// started over.
	Attempts    int `json:"attempts"`
	MaxAttempts int `json:"max_attempts"`
	// Passes counts how often the step started over because its loop ran
	// again. Zero for a step of the entry loop that runs no loop.
	Passes     int     `json:"passes"`
	CostUSD    float64 `json:"cost_usd"`
	DurationMS int64   `json:"duration_ms"`
	Turns      int     `json:"turns"`
	Sessions   int     `json:"sessions"`
	// LastAttempt is the number of the newest attempt of the step that has
	// an agent session, also one that runs now. Zero when it has none.
	LastAttempt int `json:"last_attempt"`
	// Report is the last message of the agent whose work passed the gate.
	Report string `json:"report"`
	// Refused are the tool calls that the settings of the runner refused.
	Refused []string     `json:"refused"`
	Checks  []CheckState `json:"checks"`
}

// CheckState is a check of a gate with the result of its last run. Status is
// empty when the check did not run yet.
type CheckState struct {
	Package string `json:"package"`
	Check   string `json:"check"`
	Type    string `json:"type"`
	Status  string `json:"status"`
}

// Event is one thing that happened in a run, read from its record.
type Event struct {
	At          time.Time `json:"at"`
	Kind        string    `json:"kind"`
	Loop        string    `json:"loop"`
	Step        string    `json:"step"`
	Attempt     int       `json:"attempt"`
	MaxAttempts int       `json:"max_attempts"`
	// Status is the verdict of a gate: pass, fail or pending.
	Status string `json:"status"`
	// Detail is the tool call that was refused, why a session or an action
	// failed, or the name of the person who started, stopped or continued
	// the run.
	Detail string `json:"detail"`
}

// Runs lists every run of the workspace, the newest first.
// It lists the runs of the run workspaces of the workspace too (UC-0312).
func (w Workspace) Runs() ([]RunSummary, error) {
	records, err := ops.AllRuns(w.Dir)
	if err != nil {
		return nil, err
	}
	_, lim := w.open()
	out := []RunSummary{}
	for _, rec := range slices.Backward(records) {
		out = append(out, summary(rec, lim))
	}
	return out, nil
}

// Run gives the run with this id, or the newest run when id is "latest".
func (w Workspace) Run(id string) (*Run, error) {
	rec, err := w.record(id)
	if err != nil {
		return nil, err
	}
	f, lim := w.open()
	return runOf(rec, f, lim), nil
}

// Stamp names the state of a run: it changes when the engine writes the
// record again. It costs one read of the record, so a route that follows a
// run can ask for it often and build the run only when it changed.
func (w Workspace) Stamp(id string) (string, error) {
	rec, err := w.record(id)
	if err != nil {
		return "", err
	}
	// A run that a person leaves keeps its time: the number of its acts says
	// that the record changed.
	stamp := fmt.Sprintf("%s %s %s %d", rec.ID, rec.UpdatedAt.Format(time.RFC3339Nano), rec.Status, len(rec.Acts))
	// A request to stop is a file beside the record.
	if req, err := rec.StopRequested(); err == nil && req != nil {
		stamp += " stop " + req.At.Format(time.RFC3339Nano)
	}
	return stamp, nil
}

// record reads the record of a run. A run that is not there gives
// ErrNotFound, and a record that cannot be read gives its own error.
func (w Workspace) record(id string) (*journal.Run, error) {
	rec, err := ops.LoadRun(w.Dir, id)
	if err == nil {
		return rec, nil
	}
	// The engine says in words that a run is missing. Ask it for the runs
	// that are there to tell a missing run from a broken record.
	records, listErr := ops.AllRuns(w.Dir)
	if listErr != nil {
		return nil, listErr
	}
	for _, r := range records {
		if r.ID == id {
			return nil, err
		}
	}
	return nil, ErrNotFound
}

func summary(rec *journal.Run, lim limits) RunSummary {
	s := RunSummary{
		ID:         rec.ID,
		Title:      title(rec.Request),
		Status:     rec.Status,
		Reason:     rec.Reason,
		StartedAt:  rec.StartedAt,
		UpdatedAt:  rec.UpdatedAt,
		CostUSD:    rec.CostUSD,
		StepsTotal: len(rec.Steps),
	}
	at := ops.WorkspaceOf(rec)
	_, s.RunWorkspace = ops.Home(at)
	holder, held := journal.AtWork(at)
	s.AtWork = held && holder == rec.ID
	s.Interrupted = rec.Status == journal.Running && !s.AtWork && journal.Locks
	for _, st := range rec.Steps {
		if st.Status == journal.StepPassed {
			s.StepsPassed++
		}
	}
	if lim.run != nil {
		tasks := 0
		if rec.Ledger != nil {
			tasks = len(rec.Ledger.Tasks)
		}
		s.LimitUSD = lim.run(tasks)
	}
	return s
}

// runOf builds the view of a record. f is the factory of the workspace as it
// is now: when it is not valid, the run still shows, without what only the
// factory knows.
func runOf(rec *journal.Run, f Factory, lim limits) *Run {
	out := &Run{
		RunSummary:  summary(rec, lim),
		Request:     rec.Request,
		RequestFile: rec.RequestFile,
		Message:     rec.Message,
		DurationMS:  rec.UpdatedAt.Sub(rec.StartedAt).Milliseconds(),
		Steps:       []RunStep{},
		Events:      []Event{},
	}
	plan := map[string]FactoryStep{}
	parent := map[string]string{}
	var index func(steps []FactoryStep, above string)
	index = func(steps []FactoryStep, above string) {
		for _, s := range steps {
			key := s.Loop + "/" + s.Step
			plan[key] = s
			if above != "" {
				parent[key] = above
			}
			index(s.Steps, key)
		}
	}
	index(f.Steps, "")

	where := map[string]int{}
	for _, st := range rec.Steps {
		key := st.Loop + "/" + st.Step
		s := RunStep{
			Loop:        st.Loop,
			Step:        st.Step,
			State:       st.Status,
			Attempts:    st.Attempts,
			MaxAttempts: plan[key].MaxAttempts,
			Report:      st.Report,
			Refused:     []string{},
			Checks:      []CheckState{},
		}
		for _, c := range plan[key].Checks {
			s.Checks = append(s.Checks, CheckState{Package: c.Package, Check: c.Check, Type: c.Type})
		}
		where[key] = len(out.Steps)
		out.Steps = append(out.Steps, s)
	}

	last := map[string]int{}
	for _, a := range rec.Attempts {
		key := a.Loop + "/" + a.Step
		i, ok := where[key]
		if !ok {
			continue
		}
		s := &out.Steps[i]
		s.DurationMS += a.DurationMS
		if a.Agent != nil {
			s.Sessions++
			s.LastAttempt = a.Seq
			s.Turns += a.Agent.Turns
			s.CostUSD += a.Agent.CostUSD
			for _, d := range a.Agent.Denied {
				if !slices.Contains(s.Refused, d) {
					s.Refused = append(s.Refused, d)
				}
			}
		}
		// A step in a loop starts over each time the loop runs again: its
		// attempts then count from the start.
		if _, inLoop := parent[key]; inLoop {
			if prev, seen := last[key]; !seen || a.Attempt <= prev {
				s.Passes++
			}
			last[key] = a.Attempt
		}
		if a.Gate != nil {
			s.Checks = results(s.Checks, a)
		}
	}

	if rec.Status == journal.Running {
		for i := range out.Steps {
			if out.Steps[i].State != StateTodo {
				continue
			}
			at := &out.Steps[i]
			at.State = StateWorks
			key := at.Loop + "/" + at.Step
			// The record gets an attempt when it ends. Until the first
			// attempt of a pass ended, the pass at work is not counted yet.
			if _, inLoop := parent[key]; inLoop && rec.Steps[i].Attempts <= 1 {
				at.Passes++
			}
			for above, ok := parent[key]; ok; above, ok = parent[above] {
				if up := &out.Steps[where[above]]; up.State == StateTodo {
					up.State = StateLoop
				}
			}
			break
		}
	}

	// The step that runs a loop: the passes of its loop and the time its
	// loop took. The record lists the steps of a loop before the step that
	// runs it, so one pass from the start is enough.
	for _, st := range rec.Steps {
		key := st.Loop + "/" + st.Step
		above, ok := parent[key]
		if !ok {
			continue
		}
		child, up := out.Steps[where[key]], &out.Steps[where[above]]
		up.Passes = max(up.Passes, child.Passes)
		up.DurationMS += child.DurationMS
	}

	// The session that runs now, or that ended and whose gate runs.
	if w := rec.Working; w != nil {
		if i, ok := where[w.Loop+"/"+w.Step]; ok {
			s := &out.Steps[i]
			s.LastAttempt = w.Seq
			s.Sessions++
			if w.Agent != nil {
				s.Turns += w.Agent.Turns
				s.CostUSD += w.Agent.CostUSD
			}
		}
	}
	if req, err := rec.StopRequested(); err == nil && req != nil && rec.Status == journal.Running {
		out.Stop = &StopRequest{By: req.By, At: req.At, Now: req.Now}
	}

	if l := rec.Ledger; l != nil {
		for i, t := range l.Tasks {
			if t.Status == journal.TaskRunning {
				out.Task = &Task{Step: l.Step, ID: t.ID, Title: t.Title, Index: i + 1, Total: len(l.Tasks)}
			}
		}
	}
	out.Events = events(rec, plan)
	return out
}

// results puts the results of the gate of attempt a on the checks of a step.
// A check that the factory no longer plans is added: the record is what
// happened.
func results(checks []CheckState, a journal.Attempt) []CheckState {
	for _, r := range a.Gate.Checks {
		found := false
		for i := range checks {
			if checks[i].Package == r.Package && checks[i].Check == r.Check {
				checks[i].Status, found = string(r.Status), true
			}
		}
		if !found {
			checks = append(checks, CheckState{Package: r.Package, Check: r.Check, Type: r.Type, Status: string(r.Status)})
		}
	}
	return checks
}

// events reads what happened from the attempts of a record, the newest
// first. An attempt ended when its folder was last written.
func events(rec *journal.Run, plan map[string]FactoryStep) []Event {
	out := []Event{}
	for _, a := range slices.Backward(rec.Attempts) {
		at := rec.UpdatedAt
		if info, err := os.Stat(filepath.Join(rec.Dir(), a.Dir)); err == nil && a.Dir != "" {
			at = info.ModTime().UTC()
		}
		e := Event{At: at, Loop: a.Loop, Step: a.Step, Attempt: a.Attempt, MaxAttempts: plan[a.Loop+"/"+a.Step].MaxAttempts}
		if a.Gate != nil {
			gate := e
			gate.Kind, gate.Status = EventGate, a.Gate.Status
			out = append(out, gate)
		}
		for _, act := range a.Actions {
			if act.Status == journal.ActionFailed {
				failed := e
				failed.Kind, failed.Detail = EventActionFailed, act.Package+"/"+act.Action
				out = append(out, failed)
			}
		}
		if a.Agent != nil {
			if a.Agent.Error != "" {
				failed := e
				failed.Kind, failed.Detail = EventAgentFailed, a.Agent.Error
				out = append(out, failed)
			}
			for _, d := range a.Agent.Denied {
				refused := e
				refused.Kind, refused.Detail = EventRefused, d
				out = append(out, refused)
			}
		}
		if len(out) >= maxEvents {
			break
		}
	}
	for _, act := range rec.Acts {
		loop, step, _ := strings.Cut(act.Step, "/")
		if act.Step == "" {
			loop = ""
		}
		out = append(out, Event{At: act.At, Kind: act.What, Loop: loop, Step: step, Detail: act.By})
	}
	// The newest first. Events of the same moment keep their order.
	slices.SortStableFunc(out, func(a, b Event) int { return b.At.Compare(a.At) })
	if len(out) > maxEvents {
		out = out[:maxEvents]
	}
	return out
}

// title is the first line of a request that says something, without the
// marks of a heading and without the word that opens an intent.
func title(request string) string {
	for _, line := range strings.Split(request, "\n") {
		line = strings.TrimSpace(strings.TrimLeft(line, "# "))
		line = strings.TrimSpace(strings.TrimPrefix(line, "Intent:"))
		if line != "" {
			return line
		}
	}
	return ""
}
