// Package runner runs a change through the factory. For every step it starts
// an agent with the step brief, runs the step's actions, runs the step's gate
// and, when the gate fails, sends the findings back to the work.
//
// One rule covers both levels of iteration: a failed gate sends its findings
// back to the work of its step, and the work is repeated up to the step's
// attempt limit. The work of a plain step is one agent session and then the
// step's actions. The work of a step that runs a loop is that loop.
//
// Where the runner settings allow it, a failed gate can also send its loop
// back to an earlier step, before the run fails and waits for a person
// (ADR-0061): see back.go.
package runner

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/teoeter/baukasten-factory/core/agent"
	"github.com/teoeter/baukasten-factory/core/check"
	"github.com/teoeter/baukasten-factory/core/gate"
	"github.com/teoeter/baukasten-factory/core/internal/action"
	"github.com/teoeter/baukasten-factory/core/internal/apm"
	"github.com/teoeter/baukasten-factory/core/internal/guard"
	"github.com/teoeter/baukasten-factory/core/internal/prompt"
	"github.com/teoeter/baukasten-factory/core/internal/runcfg"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/progress"
	"github.com/teoeter/baukasten-factory/core/report"
	"github.com/teoeter/baukasten-factory/core/step"
	"github.com/teoeter/baukasten-factory/fgc/factory"
)

// Runner holds what a run needs: the factory, its installed packages, the
// settings, and the programs that do the work and judge it.
type Runner struct {
	Workspace string
	Factory   *factory.Factory
	Packages  []apm.Package
	Config    *runcfg.Config
	Agent     agent.Agent
	Runners   gate.Runners
	// Actions runs the actions of a step after its agent. Nil means
	// action.Exec.
	Actions action.Runner
	// Protected are the workspace paths no agent may change. The settings of
	// a step can add paths for the agent of that step.
	Protected []string
	// Events receives what happens, for the person watching the run. Nil
	// means nobody watches.
	Events progress.Sink
	// Summarise writes the text of summary.md, which the runner keeps in
	// the run's directory each time a step passes its gate. Nil writes
	// nothing.
	Summarise func(*journal.Run) string
	// StopEvery is how often the runner looks for a request to stop the run
	// now (ADR-0039), and for a prompt of a person for the session that
	// runs (ADR-0045). Zero means once a second.
	StopEvery time.Duration
	// Admit is asked before a run starts or continues. It takes the lock of
	// the workspace for the run, or says why the run cannot work now: a run
	// is at work there, or the limit of the runs at once is reached
	// (ADR-0065). The runner calls release when the run ends, stops or
	// waits. Nil takes no lock.
	Admit func(runID string) (release func(), err error)
}

// Options narrow a run to a part of the factory.
type Options struct {
	// From starts a new run at this step. Earlier steps are skipped: their
	// work is not done and their gates do not run.
	From *factory.Address
	// Until stops the run after the gate of this step passed.
	Until *factory.Address
	// By is the name of the person who starts or continues the run. The
	// record keeps it (BR-0213). The runner does not check it.
	By string
	// Work continues a run that failed at a gate with the work of that step
	// and not with its gate: the findings of the last gate go to the work,
	// with a new count of attempts (ADR-0040). Any other run is refused.
	Work bool
}

// FailedGate names the step whose gate still failed after the last attempt,
// and the result of that gate. ok is false when the run did not fail at a
// gate, or its record holds no result of the gate.
func FailedGate(run *journal.Run) (addr factory.Address, result *gate.Result, ok bool) {
	if run.Status != journal.Failed || run.Reason != journal.ReasonGate {
		return factory.Address{}, nil, false
	}
	at := slices.IndexFunc(run.Steps, func(st *journal.Step) bool { return st.Status == journal.StepFailed })
	if at < 0 {
		return factory.Address{}, nil, false
	}
	addr = run.Steps[at].Address()
	for _, a := range slices.Backward(run.Attempts) {
		if a.Loop == addr.Loop && a.Step == addr.Step && a.Gate != nil {
			return addr, a.Gate, true
		}
	}
	return factory.Address{}, nil, false
}

// Run moves run through the factory until it completes, fails, waits for an
// approval or reaches Options.Until. The outcome is run.Status. The returned
// error is for problems of the host itself: a brief that cannot be resolved
// or a record that cannot be written.
//
// Run continues a run that was started before. Steps that passed are not
// repeated, and every other step gets a fresh attempt count. A step whose
// work was already done starts with its gate, because a person may have
// given an approval or repaired a file in the meantime.
func (r *Runner) Run(ctx context.Context, run *journal.Run, opts Options) error {
	if run.WorkspaceRemoved != nil {
		return fmt.Errorf("the run workspace of run %s was removed, so the files of the run are gone: start a new run from its request", run.ID)
	}
	// A run works in the workspace that holds its record. A run of a run
	// workspace must not be taken through the factory in another one.
	if held := filepath.Dir(filepath.Dir(filepath.Dir(run.Dir()))); !sameFolder(held, r.Workspace) {
		return fmt.Errorf("run %s works in %s, and this runner works in %s: continue the run in its own workspace", run.ID, held, r.Workspace)
	}
	if r.Admit != nil {
		release, err := r.Admit(run.ID)
		if err != nil {
			return err
		}
		defer release()
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	e := &execution{Runner: r, ctx: ctx, run: run, until: opts.Until, by: opts.By, returns: map[string]int{}}
	resumed := len(run.Attempts) > 0
	// A run that stopped after its loop went back goes on with the findings
	// that sent it back. A run that failed starts with its gate instead: a
	// person may have repaired the result.
	rework := ""
	if resumed && run.Status != journal.Failed {
		rework = e.reworkOf(r.Factory.Entry)
	}
	if opts.Work {
		addr, result, ok := FailedGate(run)
		if !ok {
			return fmt.Errorf("run %s did not fail at a gate, so there are no findings to give to the work: continue it without the work", run.ID)
		}
		var text strings.Builder
		report.Text(&text, *result)
		e.again = &again{addr: addr, findings: text.String()}
	}

	// A request to stop that is still there was meant for the program that
	// ran the run before. The same holds for a session it did not end.
	if err := run.ClearStop(); err != nil {
		return err
	}
	run.Working = nil
	what := journal.ActStarted
	if resumed || len(run.Acts) > 0 {
		what = journal.ActContinued
	}
	run.Acts = append(run.Acts, journal.Act{What: what, By: opts.By, At: time.Now().UTC(), Work: opts.Work})
	watched := make(chan struct{})
	go func() {
		defer close(watched)
		e.watch(cancel)
	}()
	defer func() {
		cancel()
		<-watched
		// A request that came too late has no effect: the run ended.
		_ = run.ClearStop()
	}()

	if opts.From != nil {
		if err := e.skipBefore(*opts.From); err != nil {
			return err
		}
	}
	for _, s := range run.Steps {
		if s.Status != journal.StepPassed && s.Status != journal.StepSkipped {
			s.Status, s.Attempts = journal.StepTodo, 0
		}
	}
	run.Status, run.Reason, run.Message = journal.Running, "", ""
	if err := e.save(); err != nil {
		return err
	}
	e.emit(progress.RunStarted{
		Run:       progress.Snapshot(run),
		Factory:   r.Factory.Name,
		Tree:      progress.Tree(r.Factory),
		BudgetUSD: e.limit(),
		Resumed:   resumed,
	})

	done, err := e.loop(r.Factory.Entry, rework)
	if err != nil {
		return err
	}
	if done {
		run.Status = journal.Completed
	}
	run.Working = nil
	if err := e.save(); err != nil {
		return err
	}
	e.emit(progress.RunFinished{Run: progress.Snapshot(run)})
	return nil
}

// execution is one call of Run.
type execution struct {
	*Runner
	ctx   context.Context
	run   *journal.Run
	until *factory.Address
	// by is the person who started or continued the run.
	by string
	// asked is the request to stop the run now, once the runner found one.
	asked atomic.Pointer[journal.StopRequest]
	// task is the task whose pass of the loop runs now. Nil outside one.
	task *taskRun
	// again is the step whose work a person asked to do again. Nil when the
	// run continues with its gates, and once that step was reached.
	again *again
	// back is the return that the gate of a step asked for, until the loop
	// of that step takes it. Nil otherwise.
	back *back
	// returns counts how often each loop went back, in each task, in this
	// call of Run.
	returns map[string]int
}

// again is a step whose work is done again before its gate runs, with the
// findings that the last result of its gate had.
type again struct {
	addr     factory.Address
	findings string
}

// watch looks for a request to stop the run now until the run ends. When it
// finds one it keeps it and cancels what runs, as an interrupt does.
func (e *execution) watch(cancel context.CancelFunc) {
	every := e.StopEvery
	if every <= 0 {
		every = time.Second
	}
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-e.ctx.Done():
			return
		case <-ticker.C:
			if req, err := e.run.StopRequested(); err == nil && req != nil && req.Now {
				e.asked.Store(req)
				cancel()
				return
			}
		}
	}
}

// halt records the run as stopped at where, because it was cut off: by a
// request to stop now, or by an interrupt.
func (e *execution) halt(where string, addr factory.Address) error {
	message, by := "interrupted at "+where, e.by
	if req := e.asked.Load(); req != nil {
		message, by = "stopped at "+where+", "+asAsked(req.By), req.By
	}
	e.run.Status, e.run.Message = journal.Stopped, message
	e.run.Working = nil
	e.note(journal.ActStopped, by, addr)
	return e.save()
}

// stopAfter reports whether a person asked the run to stop, now that the
// step at addr has passed its gate. When so, it records the run as stopped
// after that step (BR-0212). A request at the last step has no effect: the
// run is completed.
func (e *execution) stopAfter(addr factory.Address) (bool, error) {
	req, err := e.run.StopRequested()
	if err != nil || req == nil {
		return false, err
	}
	left := slices.ContainsFunc(e.run.Steps, func(st *journal.Step) bool {
		return st.Status != journal.StepPassed && st.Status != journal.StepSkipped
	})
	if !left {
		return false, nil
	}
	e.run.Status, e.run.Message = journal.Stopped, "stopped after step "+addr.String()+", "+asAsked(req.By)
	e.note(journal.ActStopped, req.By, addr)
	if err := e.run.ClearStop(); err != nil {
		return false, err
	}
	return true, nil
}

// note adds to the record what a person did to the run.
func (e *execution) note(what, by string, addr factory.Address) {
	e.run.Acts = append(e.run.Acts, journal.Act{What: what, By: by, At: time.Now().UTC(), Step: addr.String()})
}

// record adds an attempt that ended to the record.
func (e *execution) record(attempt journal.Attempt) {
	e.run.Attempts = append(e.run.Attempts, attempt)
	e.run.Working = nil
}

// changed lists the protected files that differ between two snapshots and
// that the host did not write itself meanwhile. The host writes three files
// below the protected paths while a session or an action runs: the console
// of the attempt in dir, which the runner writes again from what it heard
// when the session ended, the request to stop the run, which a person may
// give at any time (ADR-0039), and the prompts that people ask of the
// session (ADR-0045).
func (e *execution) changed(before, after guard.Snapshot, dir string) []string {
	root, err := filepath.Rel(e.Workspace, e.run.Dir())
	if err != nil {
		return guard.Diff(before, after)
	}
	root = filepath.ToSlash(root) + "/"
	own := []string{root + journal.StopFile, root + journal.StopFile + ".tmp"}
	if dir != "" {
		own = append(own, root+dir+"/"+journal.ConsoleFile, root+dir+"/"+journal.PromptsFile)
	}
	return slices.DeleteFunc(guard.Diff(before, after), func(path string) bool { return slices.Contains(own, path) })
}

// hand gives the prompts that people ask of the attempt in dir to its
// session, in the order in which they were asked, until ended is closed. It
// looks for new ones as often as the runner looks for a request to stop. A
// prompt reaches the session whatever program asked for it (ADR-0045).
func (e *execution) hand(dir string, to chan<- agent.Prompt, ended <-chan struct{}) {
	every := e.StopEvery
	if every <= 0 {
		every = time.Second
	}
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	given := 0
	for {
		select {
		case <-ended:
			return
		case <-ticker.C:
		}
		asked, err := e.run.PromptRequests(dir)
		if err != nil {
			continue
		}
		for given < len(asked) {
			req := asked[given]
			select {
			case to <- agent.Prompt{By: req.By, At: req.At, Text: req.Text}:
				given++
			case <-ended:
				return
			}
		}
	}
}

// maxSaid is how much of a prompt or an answer a line of the console shows
// before a person opens it.
const maxSaid = 200

// maxKept is how much of a prompt or an answer the console keeps.
const maxKept = 4000

// said makes the line of the console for a prompt of a person or for what
// the agent said after one.
func said(kind, by, text string, at time.Time) journal.ConsoleLine {
	line := journal.ConsoleLine{Kind: kind, By: by, At: at.UTC()}
	text = strings.TrimSpace(text)
	line.Detail = strings.Join(strings.Fields(text), " ")
	if len(line.Detail) > maxSaid {
		line.Detail = strings.ToValidUTF8(line.Detail[:maxSaid], "") + "..."
	}
	if text != line.Detail {
		line.Output = text
		if len(line.Output) > maxKept {
			line.Output, line.Cut = strings.ToValidUTF8(line.Output[:maxKept], ""), true
		}
	}
	return line
}

// asAsked says who asked for a stop.
func asAsked(by string) string {
	if by == "" {
		return "as asked"
	}
	return "as " + by + " asked"
}

// loop runs the steps of a loop in order. rework is the report of the gate
// that sent the loop back to work, or empty on its first pass. It reports
// whether every step passed; when not, the run's status says why.
//
// When the gate of a step sends the loop back, the loop goes on at the
// earlier step, with the report of that gate as the rework.
func (e *execution) loop(loopID, rework string) (bool, error) {
	steps := e.Factory.Loops[loopID].Steps
	for i := 0; i < len(steps); i++ {
		ok, err := e.step(factory.Address{Loop: loopID, Step: steps[i].ID}, steps[i], rework)
		if err != nil {
			return false, err
		}
		if ok {
			continue
		}
		b := e.back
		if b == nil {
			return false, nil
		}
		e.back = nil
		i = e.goBack(loopID, steps[:i+1], b.to) - 1
		rework = b.findings
		if err := e.save(); err != nil {
			return false, err
		}
	}
	return true, nil
}

// step does the work of one step and runs its gate, again and again until
// the gate passes or the attempts are used up.
func (e *execution) step(addr factory.Address, def factory.Step, rework string) (bool, error) {
	st := e.run.Step(addr)
	if st == nil {
		return false, fmt.Errorf("run %s has no record of step %s: it was started with a different factory", e.run.ID, addr)
	}
	if st.Status == journal.StepPassed || st.Status == journal.StepSkipped {
		return true, nil
	}

	settings := e.Config.For(addr)
	plan := gate.Resolve(addr, e.Packages)
	plan.Run = &check.RunInfo{ID: e.run.ID, Dir: e.run.Dir(), Rework: e.reworked(addr)}
	findings := "" // why the previous attempt did not pass
	hasWork := true
	// A person asked for the work of this step again: it starts with the
	// findings that the person read, and no check runs first (ADR-0040).
	redo := e.again != nil && e.again.addr == addr
	if redo {
		findings, st.WorkDone = e.again.findings, false
		e.again = nil
	}

	for {
		if e.ctx.Err() != nil {
			return false, e.halt("step "+addr.String(), addr)
		}

		started := time.Now()
		attempt := e.attempt(addr)

		if !st.WorkDone {
			if st.Attempts >= settings.MaxAttempts {
				// The work was done, only not well enough. A resumed run
				// starts with the gate, in case a person repaired the result.
				st.WorkDone = true
				return false, e.fail(st, journal.ReasonGate, fmt.Sprintf("step %s did not pass its gate in %d attempt(s)", addr, settings.MaxAttempts)+e.wentBack(addr.Loop))
			}

			if def.Loop != "" {
				tasks, ok, err := e.tasksOf(addr, def, st)
				if err != nil || !ok {
					return false, err
				}
				st.Attempts++
				e.emit(progress.LoopStarted{Addr: addr, Loop: def.Loop, Pass: st.Attempts, MaxPasses: settings.MaxAttempts})
				if len(tasks) > 0 && !e.run.Ledger.Done() {
					// The first pass works through the tasks, one pass of
					// the loop each. A pass after a failed gate of this
					// step repairs the whole change, without a task.
					ok, err = e.runTasks(addr, def, st, tasks, cmp.Or(findings, rework))
				} else {
					if st.Attempts > 1 || redo {
						e.restart(def.Loop)
					}
					ok, err = e.loop(def.Loop, cmp.Or(findings, rework))
				}
				if err != nil || !ok {
					return false, err
				}
				st.WorkDone = true
				// The loop's steps recorded their attempts in the meantime;
				// this step's gate comes after them, and its time starts now.
				attempt = e.attempt(addr)
				started = time.Now()
			} else {
				outcome, err := e.work(addr, def, st, settings, plan, &attempt, rework, findings)
				if err != nil {
					return false, err
				}
				switch outcome {
				case halted:
					return false, nil
				case retry:
					findings = "The previous agent session ended before it finished its work: " + attempt.Agent.Error
					continue
				case actionFailed:
					rec := attempt.Actions[len(attempt.Actions)-1]
					if st.Attempts >= settings.MaxAttempts {
						// The work is not done, so a resumed run does the
						// agent and the actions again.
						return false, e.fail(st, journal.ReasonGate, fmt.Sprintf("step %s: action %s/%s still failed after %d attempt(s)", addr, rec.Package, rec.Action, st.Attempts))
					}
					findings = actionFindings(rec)
					continue
				case nothing, acted:
					// Without an agent nothing can repair what the gate finds.
					hasWork = false
				}
				st.WorkDone = true
			}
		}
		attempt.Attempt = st.Attempts

		// The files change during a run, so the change is loaded anew for
		// every gate.
		change, err := gate.LoadChange(e.Workspace, e.run.Request, e.base())
		if err != nil {
			return false, err
		}
		plan.Change = change
		if plan.Task, err = e.gateTask(); err != nil {
			return false, err
		}

		e.emit(progress.GateStarted{Addr: addr, Checks: plan.Checks})
		result := gate.RunObserved(e.ctx, e.Workspace, plan, e.Runners, checkEvents{e, addr})
		if e.ctx.Err() != nil {
			// The checks were cut off, so their verdict says nothing.
			return false, e.halt("gate "+addr.String(), addr)
		}
		attempt.Gate = &result
		attempt.DurationMS = time.Since(started).Milliseconds()
		var text strings.Builder
		report.Text(&text, result)
		if raw, err := json.MarshalIndent(result, "", "  "); err == nil {
			if err := e.run.WriteFile(attempt.Dir+"/gate.json", string(raw)+"\n"); err != nil {
				return false, err
			}
		}
		e.record(attempt)

		// The work of the step is spent when no further attempt at it can
		// repair what the gate found.
		spent := !hasWork || st.Attempts >= settings.MaxAttempts
		var to factory.Address
		var why string
		goesBack := false
		if result.Status == gate.StatusFail {
			to, why, goesBack = e.backFrom(addr, settings, result, spent)
		}

		next := progress.NextRetry
		switch {
		case result.Status == gate.StatusPass:
			next = progress.NextStep
		case goesBack:
			next = progress.NextBack
		case result.Status == gate.StatusPending, spent:
			next = progress.NextEnd
		case def.Loop != "":
			next = progress.NextLoop
		}
		e.emit(progress.GateFinished{Addr: addr, Result: result, Attempt: st.Attempts, MaxAttempts: settings.MaxAttempts, Next: next, Back: to})

		switch result.Status {
		case gate.StatusPass:
			st.Status = journal.StepPassed
			if err := e.summarise(); err != nil {
				return false, err
			}
			if e.until != nil && *e.until == addr {
				e.run.Status, e.run.Message = journal.Stopped, "stopped after step "+addr.String()+", as asked"
				return false, e.save()
			}
			stop, err := e.stopAfter(addr)
			if err != nil {
				return false, err
			}
			return !stop, e.save()

		case gate.StatusPending:
			st.Status = journal.StepAwaiting
			e.run.Status = journal.Awaiting
			e.run.Message = fmt.Sprintf("gate %s waits for approval: run `factory approve`, then `factory produce --resume %s`", addr, e.run.ID)
			return false, e.save()
		}

		// The gate failed. Where the settings allow it, the loop goes back
		// to an earlier step first (ADR-0061).
		if goesBack {
			e.returns[e.pass(addr.Loop)]++
			e.run.Returns = append(e.run.Returns, journal.Return{
				Seq: attempt.Seq, From: addr.String(), To: to.String(), Why: why, Task: e.taskID(), At: time.Now().UTC(),
			})
			e.back = &back{to: to, findings: text.String()}
			return false, e.save()
		}
		// Else the findings go back to the work.
		if !hasWork {
			return false, e.fail(st, journal.ReasonGate, fmt.Sprintf("gate %s failed and no installed package gives guidance to this step, so no agent can repair it", addr)+e.wentBack(addr.Loop))
		}
		st.WorkDone, st.Report = false, ""
		findings = text.String()
		if err := e.save(); err != nil {
			return false, err
		}
	}
}

// attempt starts the record of the next thing that happens at addr. Records
// are numbered in the order they happen, across all steps. Inside a task
// the record names it.
func (e *execution) attempt(addr factory.Address) journal.Attempt {
	seq := len(e.run.Attempts) + 1
	return journal.Attempt{Seq: seq, Loop: addr.Loop, Step: addr.Step, Task: e.taskID(), Dir: fmt.Sprintf("%03d-%s-%s", seq, addr.Loop, addr.Step)}
}

// What an attempt at a plain step's work led to.
type workOutcome int

const (
	done         workOutcome = iota // the agent and the actions finished; run the gate
	nothing                         // the step has no guidance and no actions, so there is no work; run the gate
	acted                           // the step has actions and no guidance, and they finished; run the gate
	retry                           // the agent session failed; try again
	actionFailed                    // an action after the agent failed; its findings go back to the agent
	halted                          // the run cannot go on; its status says why
)

// work does the work of a plain step: one agent session, when the step has
// guidance, and then the step's actions. A step with neither has no work:
// the factory ships no features of its own, so nothing starts.
func (e *execution) work(addr factory.Address, def factory.Step, st *journal.Step, settings runcfg.Settings, plan gate.Plan, attempt *journal.Attempt, rework, findings string) (workOutcome, error) {
	brief, err := step.Resolve(e.Factory, e.Workspace, e.Packages, addr)
	if err != nil {
		return halted, err
	}
	hasGuidance := len(brief.Instructions)+len(brief.Skills) > 0
	if !hasGuidance {
		e.emit(progress.NoGuidance{Addr: addr})
		if len(brief.Actions) == 0 {
			return nothing, nil
		}
	}

	// The agent must keep the paths of the factory and the paths its step
	// protects, for example the specs in a step that writes code.
	protected := slices.Clone(e.Protected)
	for _, path := range settings.Protect {
		if !slices.Contains(protected, path) {
			protected = append(protected, path)
		}
	}
	// Inside a task, no agent and no action may change the task file: the
	// engine runs it.
	if e.task != nil && !slices.Contains(protected, e.run.Ledger.File) {
		protected = append(protected, e.run.Ledger.File)
	}

	if hasGuidance {
		outcome, err := e.session(addr, def, st, settings, plan, attempt, brief, protected, rework, findings)
		if err != nil || outcome != done {
			return outcome, err
		}
	} else {
		// No agent starts, but the actions are an attempt at the step.
		st.Attempts++
		attempt.Attempt = st.Attempts
	}
	return e.act(addr, brief.Actions, st, protected, attempt, hasGuidance)
}

// session starts one agent session for a plain step.
func (e *execution) session(addr factory.Address, def factory.Step, st *journal.Step, settings runcfg.Settings, plan gate.Plan, attempt *journal.Attempt, brief *step.Brief, protected []string, rework, findings string) (workOutcome, error) {
	budget := settings.BudgetUSD
	if limit := e.limit(); limit > 0 {
		left := limit - e.run.CostUSD
		if left <= 0 {
			return halted, e.fail(st, journal.ReasonBudget, fmt.Sprintf("the run's budget of $%.2f is used up ($%.2f spent) before step %s", limit, e.run.CostUSD, addr))
		}
		if budget == 0 || left < budget {
			budget = left
		}
	}

	// The agent gets the tools of its step and the tools that the step's
	// guidance needs. The runner settings can deny any of them.
	tools, refused := e.Config.Grant(settings.Tools, brief.Tools)
	if len(refused) > 0 {
		e.emit(progress.ToolsDenied{Addr: addr, Tools: refused})
	}

	taskBrief, err := e.promptTask()
	if err != nil {
		return halted, err
	}

	st.Attempts++
	in := prompt.Input{
		Addr:        addr,
		Description: def.Description,
		Request:     e.run.Request,
		Brief:       brief,
		Plan:        plan,
		Protected:   protected,
		Tools:       tools,
		Attempt:     st.Attempts,
		MaxAttempts: settings.MaxAttempts,
		Reports:     e.reports(addr),
		Findings:    findings,
		Rework:      rework,
		Task:        taskBrief,
	}
	task := agent.Task{
		Workspace: e.Workspace,
		System:    prompt.System(in),
		Prompt:    prompt.Task(in),
		Model:     settings.Model,
		Tools:     tools,
		DenyTools: e.Config.DenyTools,
		Protected: protected,
		BudgetUSD: budget,
		Timeout:   settings.Timeout,
		OnActivity: func(a agent.Activity) {
			e.emit(progress.AgentActivity{Addr: addr, Turns: a.Turns, Tool: a.Tool, Detail: a.Detail})
		},
	}
	// The console of the session: one line for each tool call that ended
	// (BR-0214), and one for each prompt of a person and its answer
	// (ADR-0045). A line that cannot be written does not end the session.
	var lines []journal.ConsoleLine
	var calls []string
	add := func(line journal.ConsoleLine, call string) {
		line.N = len(lines) + 1
		lines, calls = append(lines, line), append(calls, call)
		_ = e.run.AppendConsole(attempt.Dir, line)
		e.emit(progress.ConsoleLine{Addr: addr, Seq: attempt.Seq, Line: line})
	}
	task.OnCall = func(c agent.Call) {
		add(journal.ConsoleLine{
			At:         c.At.UTC(),
			Tool:       c.Tool,
			Detail:     c.Detail,
			Output:     c.Output,
			Cut:        c.Cut,
			Failed:     c.Failed,
			DurationMS: c.Duration.Milliseconds(),
		}, c.ID)
	}
	// taken counts the prompts that the session took. The session takes
	// them in the order in which they were asked.
	taken := 0
	prompts := make(chan agent.Prompt)
	task.Prompts = prompts
	task.OnPrompt = func(p agent.Prompt) {
		taken++
		add(said(journal.LinePrompt, p.By, p.Text, time.Now()), "")
	}
	task.OnAnswer = func(a agent.Answer) {
		add(said(journal.LineAnswer, "", a.Text, a.At), "")
	}
	if err := e.run.WriteConsole(attempt.Dir, nil); err != nil {
		return halted, err
	}
	attempt.Attempt = st.Attempts
	attempt.StartedAt = time.Now().UTC()
	working := *attempt
	e.run.Working = &working
	if err := e.run.WriteFile(attempt.Dir+"/system.md", task.System); err != nil {
		return halted, err
	}
	if err := e.run.WriteFile(attempt.Dir+"/task.md", task.Prompt); err != nil {
		return halted, err
	}
	if err := e.save(); err != nil {
		return halted, err
	}

	// Nothing of the host may write below the protected paths between the
	// two snapshots: a difference is then the agent's doing.
	before, err := guard.Take(e.Workspace, protected)
	if err != nil {
		return halted, err
	}
	e.emit(progress.AgentStarted{Addr: addr, Attempt: st.Attempts, MaxAttempts: settings.MaxAttempts})
	ended := make(chan struct{})
	var handing sync.WaitGroup
	handing.Go(func() { e.hand(attempt.Dir, prompts, ended) })
	result, agentErr := e.Agent.Run(e.ctx, task)
	close(ended)
	handing.Wait()
	after, err := guard.Take(e.Workspace, protected)
	if err != nil {
		return halted, err
	}

	// A prompt that the session did not take is kept too: the person asked,
	// and the console says that nobody heard it.
	if asked, err := e.run.PromptRequests(attempt.Dir); err == nil && taken < len(asked) {
		for _, req := range asked[taken:] {
			line := said(journal.LinePrompt, req.By, req.Text, req.At)
			line.Failed = true
			add(line, "")
		}
	}

	// The result names the calls that were refused only at the end. The
	// console is written again from what the runner heard, so that it holds
	// nothing that the agent wrote into it.
	for at, id := range calls {
		if id != "" && slices.Contains(result.Refused, id) {
			lines[at].Refused = true
		}
	}
	if err := e.run.WriteConsole(attempt.Dir, lines); err != nil {
		return halted, err
	}

	attempt.Agent = &journal.AgentRecord{
		SessionID:  result.SessionID,
		Model:      result.Model,
		CostUSD:    result.CostUSD,
		Turns:      result.Turns,
		Denied:     result.Denied,
		DurationMS: result.Duration.Milliseconds(),
	}
	// Until the gate ran, the attempt took as long as its session.
	attempt.DurationMS = result.Duration.Milliseconds()
	e.run.CostUSD += result.CostUSD
	if err := e.run.WriteFile(attempt.Dir+"/report.md", result.Report); err != nil {
		return halted, err
	}

	if changed := e.changed(before, after, attempt.Dir); len(changed) > 0 {
		e.record(*attempt)
		return halted, e.fail(st, journal.ReasonIntegrity, fmt.Sprintf("the agent of step %s changed protected files: %s. Restore them, for example with `apm install` or `git restore`, before you trust a gate again", addr, strings.Join(changed, ", ")))
	}

	finished := progress.AgentFinished{
		Addr:        addr,
		Attempt:     st.Attempts,
		MaxAttempts: settings.MaxAttempts,
		Turns:       result.Turns,
		CostUSD:     result.CostUSD,
		Duration:    result.Duration,
		Refused:     result.Denied,
		Err:         agentErr,
		Stopped:     agentErr != nil && e.ctx.Err() != nil,
	}
	if agentErr != nil {
		attempt.Agent.Error = agentErr.Error()
		e.record(*attempt)
		e.emit(finished)
		if e.ctx.Err() != nil {
			return halted, e.halt("step "+addr.String(), addr)
		}
		return retry, e.save()
	}

	e.emit(finished)
	st.Report = result.Report
	// The session ended and its gate has yet to run: the record says what
	// the session cost meanwhile.
	working = *attempt
	return done, e.save()
}

// act runs the actions of a step in order, after its agent. The first action
// that fails ends them. hasAgent says whether an agent worked at the step and
// can repair what the action found.
func (e *execution) act(addr factory.Address, actions []step.Action, st *journal.Step, protected []string, attempt *journal.Attempt, hasAgent bool) (workOutcome, error) {
	base := e.base()
	for _, a := range actions {
		rec, changed, err := e.runAction(addr, a, base, protected)
		if err != nil {
			return halted, err
		}
		attempt.Actions = append(attempt.Actions, rec)
		attempt.DurationMS += rec.DurationMS
		name := a.Package + "/" + a.Name

		if len(changed) > 0 {
			e.record(*attempt)
			return halted, e.fail(st, journal.ReasonIntegrity, fmt.Sprintf("the action %s of step %s changed protected files: %s. Restore them, for example with `apm install` or `git restore`, before you trust a gate again", name, addr, strings.Join(changed, ", ")))
		}
		if e.ctx.Err() != nil {
			e.record(*attempt)
			return halted, e.halt("step "+addr.String(), addr)
		}
		if rec.Status != journal.ActionFailed {
			continue
		}

		e.record(*attempt)
		if !hasAgent {
			// The work is not done, so a resumed run does the actions again.
			return halted, e.fail(st, journal.ReasonAction, fmt.Sprintf("the action %s of step %s failed: %s", name, addr, actionReason(rec)))
		}
		return actionFailed, e.save()
	}
	if hasAgent {
		return done, nil
	}
	return acted, nil
}

// runAction runs one action and reports how it ended and which protected
// files changed meanwhile. The action is not given the files the step
// protects: it may not change them. An action whose artifacts match no
// other file does not run.
func (e *execution) runAction(addr factory.Address, a step.Action, base string, protected []string) (journal.ActionRecord, []string, error) {
	rec := journal.ActionRecord{Package: a.Package, Action: a.Name}
	req := action.Request{
		Workspace: e.Workspace,
		Loop:      addr.Loop,
		Step:      addr.Step,
		Action:    a,
		Change:    check.ChangeContext{Request: e.run.Request, Base: base},
		RunID:     e.run.ID,
		RunDir:    e.run.Dir(),
	}
	if patterns := a.Component.Artifacts; len(patterns) > 0 {
		files, err := gate.Artifacts(e.Workspace, patterns)
		if err != nil {
			return e.ended(addr, rec, action.Outcome{Err: err}, 0), nil, nil
		}
		files = slices.DeleteFunc(files, func(f string) bool { return guard.Covers(protected, f) })
		if len(files) == 0 {
			return e.ended(addr, rec, action.Outcome{Skipped: true}, 0), nil, nil
		}
		req.Artifacts = files
		if base != "" {
			// The files change during a run, so the change is loaded anew.
			change, err := gate.LoadChange(e.Workspace, e.run.Request, base)
			if err != nil {
				return rec, nil, err
			}
			req.Change.Changed = change.Touched(files)
		}
	}

	if e.task != nil {
		task := e.task.context()
		scope, err := gate.LoadScope(e.Workspace, task.Base)
		if err != nil {
			return rec, nil, err
		}
		task.Changed = scope.Touched(req.Artifacts)
		req.Task = &task
	}

	runner := e.Actions
	if runner == nil {
		runner = action.Exec{}
	}
	// Nothing of the host may write below the protected paths between the
	// two snapshots: a difference is then the action's doing.
	before, err := guard.Take(e.Workspace, protected)
	if err != nil {
		return rec, nil, err
	}
	e.emit(progress.ActionStarted{Addr: addr, Package: a.Package, Action: a.Name})
	started := time.Now()
	outcome := runner.Run(e.ctx, req)
	took := time.Since(started)
	after, err := guard.Take(e.Workspace, protected)
	if err != nil {
		return rec, nil, err
	}
	return e.ended(addr, rec, outcome, took), e.changed(before, after, ""), nil
}

// ended completes the record of an action from its outcome and says how it
// ended.
func (e *execution) ended(addr factory.Address, rec journal.ActionRecord, outcome action.Outcome, took time.Duration) journal.ActionRecord {
	switch {
	case outcome.Skipped:
		rec.Status = journal.ActionSkipped
	case outcome.OK && outcome.Err == nil:
		rec.Status = journal.ActionDone
	default:
		rec.Status = journal.ActionFailed
	}
	rec.Findings = outcome.Findings
	if outcome.Err != nil {
		rec.Error = outcome.Err.Error()
	}
	rec.DurationMS = took.Milliseconds()
	e.emit(progress.ActionFinished{Addr: addr, Package: rec.Package, Action: rec.Action, Status: rec.Status, Err: outcome.Err})
	return rec
}

// actionFindings is what the agent of a step is told when an action failed
// after its work.
func actionFindings(rec journal.ActionRecord) string {
	var b strings.Builder
	fmt.Fprintf(&b, "The action %s/%s could not do its work after yours:\n", rec.Package, rec.Action)
	if rec.Error != "" {
		fmt.Fprintf(&b, "- %s\n", rec.Error)
	}
	for _, f := range rec.Findings {
		b.WriteString("- ")
		if f.Artifact != "" {
			b.WriteString(f.Artifact)
			if f.Line > 0 {
				fmt.Fprintf(&b, ":%d", f.Line)
			}
			b.WriteString(": ")
		}
		b.WriteString(f.Message + "\n")
	}
	return b.String()
}

// actionReason says in one line why an action failed: its error or its
// first finding.
func actionReason(rec journal.ActionRecord) string {
	switch {
	case rec.Error != "":
		return rec.Error
	case len(rec.Findings) > 0:
		return rec.Findings[0].Message
	}
	return "it gave no finding"
}

// reports collects the reports of the steps that passed, for the agent of
// the step at addr.
func (e *execution) reports(addr factory.Address) []prompt.Report {
	var reports []prompt.Report
	for _, s := range e.run.Steps {
		if s.Status == journal.StepPassed && s.Report != "" && s.Address() != addr {
			reports = append(reports, prompt.Report{Step: s.Address().String(), Text: s.Report})
		}
	}
	return reports
}

// restart puts every step of a loop, and of the loops it runs, back to the
// start, so the loop can run again. What happened stays in the run's
// attempts.
func (e *execution) restart(loopID string) {
	for _, def := range e.Factory.Loops[loopID].Steps {
		if def.Loop != "" {
			e.restart(def.Loop)
		}
		if st := e.run.Step(factory.Address{Loop: loopID, Step: def.ID}); st != nil {
			*st = journal.Step{Loop: st.Loop, Step: st.Step, Status: journal.StepTodo}
		}
	}
}

// skipBefore marks every step that comes before from as skipped. A step
// that runs a loop starts with that loop, so its loop's steps are kept.
func (e *execution) skipBefore(from factory.Address) error {
	walk := e.Factory.Walk()
	at := slices.Index(walk, from)
	if at < 0 {
		return fmt.Errorf("this factory has no step %s", from)
	}
	start := at - e.gatesInside(from)
	for _, addr := range walk[:start] {
		if st := e.run.Step(addr); st != nil {
			st.Status = journal.StepSkipped
		}
	}
	return nil
}

// gatesInside counts the gates of the loop the step at addr runs, nested
// loops included. They come right before the step's own gate in walk order.
func (e *execution) gatesInside(addr factory.Address) int {
	for _, def := range e.Factory.Loops[addr.Loop].Steps {
		if def.ID != addr.Step || def.Loop == "" {
			continue
		}
		n := 0
		for _, inner := range e.Factory.Loops[def.Loop].Steps {
			n += 1 + e.gatesInside(factory.Address{Loop: def.Loop, Step: inner.ID})
		}
		return n
	}
	return 0
}

// fail ends the run as failed at the step st. Inside a task, the message
// names the task, in the record and in the event alike.
func (e *execution) fail(st *journal.Step, reason, message string) error {
	if e.task != nil {
		message = fmt.Sprintf("task %s (%s) failed: %s", e.task.task.ID, e.task.task.Title, message)
	}
	st.Status = journal.StepFailed
	e.run.Status, e.run.Reason, e.run.Message = journal.Failed, reason, message
	e.emit(progress.RunFailed{Message: message})
	return e.save()
}

func (e *execution) save() error {
	e.run.UpdatedAt = time.Now().UTC()
	return e.run.Save()
}

// summarise keeps the summary of the run on disk, for an action of a later
// step to read.
func (e *execution) summarise() error {
	if e.Summarise == nil {
		return nil
	}
	return e.run.WriteFile("summary.md", e.Summarise(e.run))
}

func (e *execution) emit(event progress.Event) {
	if e.Events != nil {
		e.Events.Handle(event)
	}
}

// checkEvents reports the checks of one gate as events of the run.
type checkEvents struct {
	e    *execution
	addr factory.Address
}

func (c checkEvents) CheckStarted(index int) {
	c.e.emit(progress.CheckStarted{Addr: c.addr, Index: index})
}

func (c checkEvents) CheckFinished(index int, result gate.CheckResult) {
	c.e.emit(progress.CheckFinished{Addr: c.addr, Index: index, Result: result})
}

// sameFolder reports whether two paths name one folder, also when one of
// them goes through a link.
func sameFolder(a, b string) bool {
	if ra, err := filepath.EvalSymlinks(a); err == nil {
		a = ra
	}
	if rb, err := filepath.EvalSymlinks(b); err == nil {
		b = rb
	}
	if abs, err := filepath.Abs(a); err == nil {
		a = abs
	}
	if abs, err := filepath.Abs(b); err == nil {
		b = abs
	}
	return filepath.Clean(a) == filepath.Clean(b)
}
