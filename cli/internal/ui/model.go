// Package ui is the live view of a run: the factory as a tree that fills in
// while agents work and gates run. A Model holds what the view shows, built
// from the events of the run. The functions in view.go turn it into text, and
// Live repaints that text in a terminal.
package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/teoeter/baukasten-factory/core/check"
	"github.com/teoeter/baukasten-factory/core/gate"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/progress"
	"github.com/teoeter/baukasten-factory/fgc/factory"
)

// Phase is where a step stands in the view.
type Phase int

const (
	Todo        Phase = iota // not started, or started over
	Agent                    // an agent session is running, or about to
	Gate                     // the gate is running
	Loop                     // the loop the step runs is running
	Passed                   // the gate passed
	Failed                   // the run failed here
	Awaiting                 // the gate waits for a person
	Skipped                  // left out with --from
	Interrupted              // the run was stopped while the step worked
)

func (p Phase) String() string {
	return [...]string{"todo", "agent", "gate", "loop", "passed", "failed", "awaiting", "skipped", "interrupted"}[p]
}

// Check is one check of the gate that is running.
type Check struct {
	// Name is the check as package/check.
	Name string
	Type string
	// Status is empty until the check ended.
	Status  check.Status
	Running bool
}

// Row is one step of the factory.
type Row struct {
	Addr factory.Address
	// Depth is how many loops the step is nested in below the entry loop.
	Depth int
	// Runs is the loop the step runs, when it runs one.
	Runs string
	// Task is the task the loop of the step works on, as "task 2 of 7 · T2".
	// Empty when the loop runs without a task.
	Task  string
	Phase Phase

	// Attempt is the attempt of the agent that works now, or the pass of the
	// loop that runs now, and MaxAttempts its limit.
	Attempt     int
	MaxAttempts int
	// Tries is how often the work was done when the gate last ran.
	Tries int

	// Turns, CostUSD and Sessions add up every agent session of the step.
	// Turns includes the turns of the session that is running.
	Turns    int
	CostUSD  float64
	Sessions int
	// Elapsed is the time of the attempts that ended. Since is when the
	// attempt that is running started.
	Elapsed time.Duration
	Since   time.Time

	// Tool and Detail are the newest action of the running agent.
	Tool   string
	Detail string
	// Checks are the checks of the running gate.
	Checks []Check

	// ChecksPassed and Warnings count the checks of the last gate result.
	ChecksPassed int
	Warnings     int
	// Reason says in short why the step failed.
	Reason string

	doneTurns int // turns of the sessions that ended
}

// Time is how long the step took up to now.
func (r *Row) Time(now time.Time) time.Duration {
	if r.Since.IsZero() {
		return r.Elapsed
	}
	return r.Elapsed + now.Sub(r.Since)
}

// active reports whether the step is working.
func (r *Row) active() bool { return r.Phase == Agent || r.Phase == Gate || r.Phase == Loop }

// Model is the state of the view.
type Model struct {
	Factory string
	RunID   string
	// Request is the first line of the change request.
	Request string
	Resumed bool
	// BudgetUSD is the limit of the run. Zero means no limit.
	BudgetUSD float64
	// CostUSD and Sessions add up every agent session of the run.
	CostUSD  float64
	Sessions int
	Rows     []Row
	// Started is when this command started to watch the run.
	Started time.Time
	// Stopping says the person asked the run to stop and it has not ended yet.
	Stopping bool
	// Final is the record of the run when it ended. Nil while it runs.
	Final *progress.RunState
	// Base is the directory that paths are shown relative to. Empty means
	// they are shown as they are.
	Base string
	// Selected is the step that the cursor of a person is on. Nil means the
	// view has no cursor.
	Selected *factory.Address
	// Gates is every gate result of the run, oldest first.
	Gates []GateRun

	reports map[factory.Address]string // the last message of the agent of a step
	halted  bool                       // the view was closed before the run ended
}

// GateRun is one result of a gate of the run.
type GateRun struct {
	Addr factory.Address
	// Attempt counts how often the work of the step was done when the gate
	// ran, and MaxAttempts is its limit. Both are zero where the record
	// does not say.
	Attempt     int
	MaxAttempts int
	Result      gate.Result
}

// LastGate is the newest gate result of the step at addr, or nil.
func (m *Model) LastGate(addr factory.Address) *GateRun {
	for i := len(m.Gates) - 1; i >= 0; i-- {
		if m.Gates[i].Addr == addr {
			return &m.Gates[i]
		}
	}
	return nil
}

// Over reports whether the run came to an end, or the view of it did.
func (m *Model) Over() bool { return m.over() }

// load takes the gate results and the reports of a record of the run.
func (m *Model) load(run progress.RunState) {
	m.Gates, m.reports = nil, map[factory.Address]string{}
	for _, a := range run.Attempts {
		if a.Gate != nil {
			m.Gates = append(m.Gates, GateRun{Addr: factory.Address{Loop: a.Loop, Step: a.Step}, Attempt: a.Attempt, Result: *a.Gate})
		}
	}
	for _, s := range run.Steps {
		if s.Report != "" {
			m.reports[s.Address()] = s.Report
		}
	}
}

// Halt stops the view of a run that did not come to an end: the runner
// returned an error of its own. The tree stays as it stands.
func (m *Model) Halt(now time.Time) {
	for i := range m.Rows {
		m.Rows[i].end(now)
	}
	m.halted = true
}

// over reports whether nothing moves in the view any more.
func (m *Model) over() bool { return m.Final != nil || m.halted }

// Row returns the row of the step at addr, or nil.
func (m *Model) Row(addr factory.Address) *Row {
	for i := range m.Rows {
		if m.Rows[i].Addr == addr {
			return &m.Rows[i]
		}
	}
	return nil
}

// Progress counts the steps that are done, passed or skipped, and all steps.
func (m *Model) Progress() (done, total int) {
	for _, r := range m.Rows {
		if r.Phase == Passed || r.Phase == Skipped {
			done++
		}
	}
	return done, len(m.Rows)
}

// Apply takes in one event of the run. now is when it happened.
func (m *Model) Apply(event progress.Event, now time.Time) {
	switch e := event.(type) {
	case progress.RunStarted:
		m.start(e, now)

	case progress.LoopStarted:
		row := m.Row(e.Addr)
		if row == nil {
			return
		}
		row.Phase, row.Attempt, row.MaxAttempts = Loop, e.Pass, e.MaxPasses
		if e.Pass > 1 {
			m.restart(e.Addr)
		}

	case progress.TaskStarted:
		if row := m.Row(e.Addr); row != nil {
			// A new task starts the steps of the loop over. A resumed task
			// goes on where it stopped, so its steps keep their rows.
			if !e.Resumed {
				m.restart(e.Addr)
			}
			row.Phase = Loop
			row.Task = fmt.Sprintf("task %d of %d · %s", e.Index, e.Total, e.ID)
		}
		if e.BudgetUSD > 0 {
			m.BudgetUSD = e.BudgetUSD
		}

	case progress.TaskFinished:
		if row := m.Row(e.Addr); row != nil && e.Status == journal.TaskPassed {
			row.Task = ""
		}

	case progress.AgentStarted:
		if row := m.Row(e.Addr); row != nil {
			row.Phase, row.Attempt, row.MaxAttempts = Agent, e.Attempt, e.MaxAttempts
			row.Tool, row.Detail, row.Checks = "", "", nil
			row.begin(now)
		}

	case progress.AgentActivity:
		if row := m.Row(e.Addr); row != nil {
			row.Turns = row.doneTurns + e.Turns
			row.Tool, row.Detail = e.Tool, e.Detail
		}

	case progress.AgentFinished:
		m.CostUSD += e.CostUSD
		m.Sessions++
		if row := m.Row(e.Addr); row != nil {
			row.doneTurns += e.Turns
			row.Turns = row.doneTurns
			row.CostUSD += e.CostUSD
			row.Sessions++
			if e.Err != nil {
				// The attempt is over: no gate runs after a failed session.
				row.end(now)
			}
		}

	case progress.ActionStarted:
		// An action is work of the step, like its agent: the row shows it
		// as the newest activity.
		if row := m.Row(e.Addr); row != nil {
			row.Phase, row.Checks = Agent, nil
			row.Tool, row.Detail = "action", e.Package+"/"+e.Action
			row.begin(now)
		}

	case progress.ActionFinished:
		if row := m.Row(e.Addr); row != nil && e.Status == journal.ActionFailed {
			// The attempt is over: no gate runs after a failed action.
			row.end(now)
		}

	case progress.GateStarted:
		if row := m.Row(e.Addr); row != nil {
			row.Phase, row.Checks = Gate, make([]Check, 0, len(e.Checks))
			for _, pc := range e.Checks {
				row.Checks = append(row.Checks, Check{Name: pc.Package + "/" + pc.ID, Type: pc.Check.Type})
			}
			row.begin(now)
		}

	case progress.CheckStarted:
		if row := m.Row(e.Addr); row != nil && e.Index < len(row.Checks) {
			row.Checks[e.Index].Running = true
		}

	case progress.CheckFinished:
		if row := m.Row(e.Addr); row != nil && e.Index < len(row.Checks) {
			row.Checks[e.Index].Running = false
			row.Checks[e.Index].Status = e.Result.Status
		}

	case progress.GateFinished:
		row := m.Row(e.Addr)
		if row == nil {
			return
		}
		row.end(now)
		row.Checks = nil
		row.Tries, row.MaxAttempts = e.Attempt, e.MaxAttempts
		row.count(e.Result)
		m.Gates = append(m.Gates, GateRun{Addr: e.Addr, Attempt: e.Attempt, MaxAttempts: e.MaxAttempts, Result: e.Result})
		switch {
		case e.Result.Status == gate.StatusPass:
			row.Phase = Passed
		case e.Result.Status == gate.StatusPending:
			row.Phase = Awaiting
		case e.Next == progress.NextBack:
			m.goBack(e.Back, e.Addr)
		case e.Next == progress.NextLoop:
			row.Phase = Loop
		case e.Next == progress.NextRetry:
			row.Phase, row.Tool, row.Detail = Agent, "", ""
		default:
			row.Phase, row.Reason = Failed, gateFailed(row)
		}

	case progress.RunFinished:
		m.finish(e.Run, now)
	}
}

// begin starts the clock of an attempt, unless it runs already.
func (r *Row) begin(now time.Time) {
	if r.Since.IsZero() {
		r.Since = now
	}
}

// end stops the clock of the attempt.
func (r *Row) end(now time.Time) {
	if !r.Since.IsZero() {
		r.Elapsed += now.Sub(r.Since)
		r.Since = time.Time{}
	}
}

// count takes the numbers of a gate result.
func (r *Row) count(result gate.Result) {
	r.ChecksPassed, r.Warnings = 0, 0
	for _, c := range result.Checks {
		switch c.Status {
		case check.StatusPass:
			r.ChecksPassed++
		case check.StatusWarn:
			r.Warnings++
		}
	}
}

func gateFailed(r *Row) string {
	if r.Tries > 0 && r.MaxAttempts > 0 {
		return fmt.Sprintf("gate failed · %d of %d attempts", r.Tries, r.MaxAttempts)
	}
	return "gate failed"
}

// start lays out the rows of the factory and fills them from what the run
// recorded before.
func (m *Model) start(e progress.RunStarted, now time.Time) {
	request, _, _ := strings.Cut(e.Run.Request, "\n")
	*m = Model{
		Factory:   e.Factory,
		RunID:     e.Run.ID,
		Request:   strings.TrimSpace(request),
		Resumed:   e.Resumed,
		BudgetUSD: e.BudgetUSD,
		CostUSD:   e.Run.CostUSD,
		Started:   now,
		Base:      m.Base,
		Selected:  m.Selected,
	}
	m.layout(e.Tree, 0)
	m.load(e.Run)

	for _, a := range e.Run.Attempts {
		row := m.Row(factory.Address{Loop: a.Loop, Step: a.Step})
		if row == nil {
			continue
		}
		took := a.DurationMS
		if a.Agent != nil {
			row.doneTurns += a.Agent.Turns
			row.Turns = row.doneTurns
			row.CostUSD += a.Agent.CostUSD
			row.Sessions++
			m.Sessions++
			if took == 0 {
				took = a.Agent.DurationMS
			}
		}
		row.Elapsed += time.Duration(took) * time.Millisecond
		if a.Gate != nil {
			row.count(*a.Gate)
		}
	}
	m.settle(e.Run)
}

func (m *Model) layout(nodes []progress.Node, depth int) {
	for _, n := range nodes {
		m.Rows = append(m.Rows, Row{Addr: n.Addr, Depth: depth, Runs: n.Loop})
		m.layout(n.Children, depth+1)
	}
}

// goBack puts the steps from the step at to up to the step at from back to
// the start, with the steps of the loops they run: the gate of from sent the
// run back to to (ADR-0061). What they cost stays. A step that was skipped
// stays skipped.
func (m *Model) goBack(to, from factory.Address) {
	inside, after := false, false
	depth := 0
	for i := range m.Rows {
		row := &m.Rows[i]
		switch {
		case row.Addr == to:
			inside = true
		case after && row.Depth <= depth:
			return
		}
		if !inside {
			continue
		}
		if row.Phase != Skipped {
			row.Phase, row.Checks, row.Tool, row.Detail, row.Task, row.Reason = Todo, nil, "", "", "", ""
			row.Attempt, row.Tries, row.ChecksPassed, row.Warnings = 0, 0, 0, 0
		}
		if row.Addr == from {
			// The steps of the loop that from runs follow it, one level deeper.
			after, depth = true, row.Depth
		}
	}
}

// restart puts the steps of the loop that the step at addr runs back to the
// start. What they cost stays.
func (m *Model) restart(addr factory.Address) {
	inside := false
	depth := 0
	for i := range m.Rows {
		row := &m.Rows[i]
		switch {
		case row.Addr == addr:
			inside, depth = true, row.Depth
		case inside && row.Depth > depth:
			row.Phase, row.Checks, row.Tool, row.Detail = Todo, nil, "", ""
			row.Attempt, row.Tries, row.ChecksPassed, row.Warnings = 0, 0, 0, 0
		case inside:
			return
		}
	}
}

// finish takes the record of the run as it ended. The record decides how
// every row ends.
func (m *Model) finish(run progress.RunState, now time.Time) {
	m.Final, m.CostUSD, m.Stopping = &run, run.CostUSD, false
	if m.reports == nil {
		m.reports = map[factory.Address]string{}
	}
	for _, step := range run.Steps {
		if step.Report != "" {
			m.reports[step.Address()] = step.Report
		}
	}
	for i := range m.Rows {
		m.Rows[i].end(now)
		m.Rows[i].Checks = nil
	}
	stopped := run.Status == journal.Stopped
	for i := range m.Rows {
		if row := &m.Rows[i]; stopped && (row.Phase == Agent || row.Phase == Gate) {
			row.Phase = Interrupted
		}
	}
	m.settle(run)
}

// settle sets the phase of every row from the state of its step in the
// record. A step that is still to do keeps a phase that says more.
func (m *Model) settle(run progress.RunState) {
	for _, s := range run.Steps {
		row := m.Row(factory.Address{Loop: s.Loop, Step: s.Step})
		if row == nil {
			continue
		}
		if s.Attempts > 0 && row.Tries == 0 {
			row.Tries = s.Attempts
		}
		switch s.Status {
		case journal.StepPassed:
			row.Phase = Passed
		case journal.StepSkipped:
			row.Phase = Skipped
		case journal.StepAwaiting:
			row.Phase = Awaiting
		case journal.StepFailed:
			row.Phase = Failed
			switch run.Reason {
			case journal.ReasonIntegrity:
				row.Reason = "changed protected files"
			case journal.ReasonBudget:
				row.Reason = "budget used up"
			case journal.ReasonTasks:
				row.Reason = "the tasks could not run"
			default:
				row.Reason = gateFailed(row)
			}
		default:
			if m.Final != nil && row.Phase != Interrupted {
				row.Phase = Todo
			}
		}
	}
}
