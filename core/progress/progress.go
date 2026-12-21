// Package progress defines what a run of the factory reports while it
// happens, and who receives it. The runner emits events; a sink turns them
// into lines for a log or into a live view.
package progress

import (
	"time"

	"github.com/teoeter/baukasten-factory/core/gate"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/fgc/factory"
)

// Sink receives the events of one run, in the order they happen. The runner
// calls it from one goroutine.
type Sink interface {
	Handle(Event)
}

// Event is one thing that happened in a run.
type Event interface{ event() }

// Node is one step in the tree of a factory. Children are the steps of the
// loop the step runs, when it runs one.
type Node struct {
	Addr     factory.Address
	Loop     string
	Children []Node
}

// Tree lays out the steps of f as they nest: the steps of the entry loop,
// each with the steps of the loop it runs.
func Tree(f *factory.Factory) []Node {
	return nodes(f, f.Entry)
}

func nodes(f *factory.Factory, loop string) []Node {
	var out []Node
	for _, def := range f.Loops[loop].Steps {
		n := Node{Addr: factory.Address{Loop: loop, Step: def.ID}, Loop: def.Loop}
		if def.Loop != "" {
			n.Children = nodes(f, def.Loop)
		}
		out = append(out, n)
	}
	return out
}

// RunState is a copy of a run's record at one moment. A sink may keep it:
// the runner does not change it afterwards.
type RunState struct {
	ID      string
	Request string
	Status  string
	Reason  string
	Message string
	CostUSD float64
	// Dir is the directory of the run's record.
	Dir      string
	Steps    []journal.Step
	Attempts []journal.Attempt
}

// Snapshot copies the state of run.
func Snapshot(run *journal.Run) RunState {
	state := RunState{
		ID:       run.ID,
		Request:  run.Request,
		Status:   run.Status,
		Reason:   run.Reason,
		Message:  run.Message,
		CostUSD:  run.CostUSD,
		Dir:      run.Dir(),
		Steps:    make([]journal.Step, 0, len(run.Steps)),
		Attempts: append([]journal.Attempt(nil), run.Attempts...),
	}
	for _, s := range run.Steps {
		state.Steps = append(state.Steps, *s)
	}
	return state
}

// RunStarted opens a run. Run holds what was recorded before: nothing for a
// new run, the earlier steps and attempts for a resumed one.
type RunStarted struct {
	Run     RunState
	Factory string
	Tree    []Node
	// BudgetUSD is the limit for all agent sessions of the run. Zero means
	// no limit.
	BudgetUSD float64
	Resumed   bool
}

// LoopStarted says the step at Addr starts a pass of the loop it runs. From
// the second pass on, the step's own gate sent the loop back.
type LoopStarted struct {
	Addr      factory.Address
	Loop      string
	Pass      int
	MaxPasses int
}

// TaskStarted says the step at Addr starts a pass of its loop for one task
// of its task file. Index counts from 1. BudgetUSD is the limit of the run
// with its tasks; zero means no limit. Resumed is true when the task ran
// before and goes on where it stopped: then the steps of its loop that
// passed are not done again.
type TaskStarted struct {
	Addr      factory.Address
	ID        string
	Title     string
	Index     int
	Total     int
	BudgetUSD float64
	Resumed   bool
}

// TaskFinished says how the pass of the loop for a task ended: Status is
// journal.TaskPassed or journal.TaskFailed. A run that stops or waits for
// a person inside a task sends none.
type TaskFinished struct {
	Addr   factory.Address
	ID     string
	Title  string
	Index  int
	Total  int
	Status string
}

// NoGuidance says no installed package gives guidance to the step, so no
// agent starts.
type NoGuidance struct{ Addr factory.Address }

// ToolsDenied says the runner settings deny tools that the guidance of the
// step needs.
type ToolsDenied struct {
	Addr  factory.Address
	Tools []string
}

// AgentStarted says an agent session starts for the step.
type AgentStarted struct {
	Addr        factory.Address
	Attempt     int
	MaxAttempts int
}

// AgentActivity is the newest action of the running agent: the tool it
// calls and a short form of what it asks the tool to do.
type AgentActivity struct {
	Addr   factory.Address
	Turns  int
	Tool   string
	Detail string
}

// ConsoleLine is one tool call of the running agent that ended, with what
// came back. The runner writes the same line to the console of the attempt
// (ADR-0038). Seq is the number of the attempt.
type ConsoleLine struct {
	Addr factory.Address
	Seq  int
	Line journal.ConsoleLine
}

// AgentFinished says the session ended. A non-nil Err means it did not
// finish its work.
type AgentFinished struct {
	Addr        factory.Address
	Attempt     int
	MaxAttempts int
	Turns       int
	CostUSD     float64
	Duration    time.Duration
	// Refused names the tool calls the step's permission rules refused.
	Refused []string
	Err     error
	// Stopped says the session ended because the run was stopped, not
	// because the agent failed: no attempt follows.
	Stopped bool
}

// ActionStarted says an action of the step starts.
type ActionStarted struct {
	Addr    factory.Address
	Package string
	Action  string
}

// ActionFinished says how an action of the step ended. Status is done,
// failed or skipped. A non-nil Err means the action broke.
type ActionFinished struct {
	Addr    factory.Address
	Package string
	Action  string
	Status  string
	Err     error
}

// GateStarted says the gate of the step starts, with the checks it plans.
type GateStarted struct {
	Addr   factory.Address
	Checks []gate.PlannedCheck
}

// CheckStarted says the check at Index of the gate's plan starts.
type CheckStarted struct {
	Addr  factory.Address
	Index int
}

// CheckFinished says the check at Index ended, or was skipped.
type CheckFinished struct {
	Addr   factory.Address
	Index  int
	Result gate.CheckResult
}

// Next is what follows a gate's verdict.
type Next int

const (
	// NextStep: the gate passed and the run goes on.
	NextStep Next = iota
	// NextRetry: the findings go back to the agent of the step.
	NextRetry
	// NextLoop: the loop the step runs is done again.
	NextLoop
	// NextEnd: the run ends here: it failed, or it waits for a person.
	NextEnd
	// NextBack: the run goes back to an earlier step of the loop, and the
	// steps from there on run again (ADR-0061).
	NextBack
)

// GateFinished carries the verdict of a gate. Attempt counts how often the
// work of the step was done when the gate ran.
type GateFinished struct {
	Addr        factory.Address
	Result      gate.Result
	Attempt     int
	MaxAttempts int
	Next        Next
	// Back is the step the run goes back to, when Next is NextBack.
	Back factory.Address
}

// RunFailed says why the run failed.
type RunFailed struct{ Message string }

// RunFinished closes a run that the runner brought to an end, whatever the
// end is: completed, failed, stopped or waiting for an approval.
type RunFinished struct{ Run RunState }

func (RunStarted) event()     {}
func (LoopStarted) event()    {}
func (TaskStarted) event()    {}
func (TaskFinished) event()   {}
func (NoGuidance) event()     {}
func (ToolsDenied) event()    {}
func (AgentStarted) event()   {}
func (AgentActivity) event()  {}
func (ConsoleLine) event()    {}
func (AgentFinished) event()  {}
func (ActionStarted) event()  {}
func (ActionFinished) event() {}
func (GateStarted) event()    {}
func (CheckStarted) event()   {}
func (CheckFinished) event()  {}
func (GateFinished) event()   {}
func (RunFailed) event()      {}
func (RunFinished) event()    {}
