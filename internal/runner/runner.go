// Package runner runs a change through the factory. For every step it starts
// an agent with the step brief, runs the step's actions, runs the step's gate
// and, when the gate fails, sends the findings back to the work.
//
// One rule covers both levels of iteration: a failed gate sends its findings
// back to the work of its step, and the work is repeated up to the step's
// attempt limit. The work of a plain step is one agent session and then the
// step's actions. The work of a step that runs a loop is that loop.
package runner

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/teoeter/baukasten-factory/internal/action"
	"github.com/teoeter/baukasten-factory/internal/agent"
	"github.com/teoeter/baukasten-factory/internal/apm"
	"github.com/teoeter/baukasten-factory/internal/check"
	"github.com/teoeter/baukasten-factory/internal/factory"
	"github.com/teoeter/baukasten-factory/internal/gate"
	"github.com/teoeter/baukasten-factory/internal/guard"
	"github.com/teoeter/baukasten-factory/internal/journal"
	"github.com/teoeter/baukasten-factory/internal/progress"
	"github.com/teoeter/baukasten-factory/internal/prompt"
	"github.com/teoeter/baukasten-factory/internal/report"
	"github.com/teoeter/baukasten-factory/internal/runcfg"
	"github.com/teoeter/baukasten-factory/internal/step"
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
}

// Options narrow a run to a part of the factory.
type Options struct {
	// From starts a new run at this step. Earlier steps are skipped: their
	// work is not done and their gates do not run.
	From *factory.Address
	// Until stops the run after the gate of this step passed.
	Until *factory.Address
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
	e := &execution{Runner: r, ctx: ctx, run: run, until: opts.Until}
	resumed := len(run.Attempts) > 0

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

	done, err := e.loop(r.Factory.Entry, "")
	if err != nil {
		return err
	}
	if done {
		run.Status = journal.Completed
	}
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
	// task is the task whose pass of the loop runs now. Nil outside one.
	task *taskRun
}

// loop runs the steps of a loop in order. rework is the report of the gate
// that sent the loop back to work, or empty on its first pass. It reports
// whether every step passed; when not, the run's status says why.
func (e *execution) loop(loopID, rework string) (bool, error) {
	for _, def := range e.Factory.Loops[loopID].Steps {
		ok, err := e.step(factory.Address{Loop: loopID, Step: def.ID}, def, rework)
		if err != nil || !ok {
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
	plan.Run = &check.RunInfo{ID: e.run.ID, Dir: e.run.Dir()}
	findings := "" // why the previous attempt did not pass
	hasWork := true

	for {
		if e.ctx.Err() != nil {
			e.run.Status, e.run.Message = journal.Stopped, "interrupted at step "+addr.String()
			return false, e.save()
		}

		started := time.Now()
		attempt := e.attempt(addr)

		if !st.WorkDone {
			if st.Attempts >= settings.MaxAttempts {
				// The work was done, only not well enough. A resumed run
				// starts with the gate, in case a person repaired the result.
				st.WorkDone = true
				return false, e.fail(st, journal.ReasonGate, fmt.Sprintf("step %s did not pass its gate in %d attempt(s)", addr, settings.MaxAttempts))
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
					if st.Attempts > 1 {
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
			e.run.Status, e.run.Message = journal.Stopped, "interrupted at gate "+addr.String()
			return false, e.save()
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
		e.run.Attempts = append(e.run.Attempts, attempt)

		next := progress.NextRetry
		switch {
		case result.Status == gate.StatusPass:
			next = progress.NextStep
		case result.Status == gate.StatusPending, !hasWork, st.Attempts >= settings.MaxAttempts:
			next = progress.NextEnd
		case def.Loop != "":
			next = progress.NextLoop
		}
		e.emit(progress.GateFinished{Addr: addr, Result: result, Attempt: st.Attempts, MaxAttempts: settings.MaxAttempts, Next: next})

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
			return true, e.save()

		case gate.StatusPending:
			st.Status = journal.StepAwaiting
			e.run.Status = journal.Awaiting
			e.run.Message = fmt.Sprintf("gate %s waits for approval: run `factory approve`, then `factory produce --resume %s`", addr, e.run.ID)
			return false, e.save()
		}

		// The gate failed: the findings go back to the work.
		if !hasWork {
			return false, e.fail(st, journal.ReasonGate, fmt.Sprintf("gate %s failed and no installed package gives guidance to this step, so no agent can repair it", addr))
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
	result, agentErr := e.Agent.Run(e.ctx, task)
	after, err := guard.Take(e.Workspace, protected)
	if err != nil {
		return halted, err
	}

	attempt.Attempt = st.Attempts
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

	if changed := guard.Diff(before, after); len(changed) > 0 {
		e.run.Attempts = append(e.run.Attempts, *attempt)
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
		e.run.Attempts = append(e.run.Attempts, *attempt)
		e.emit(finished)
		if e.ctx.Err() != nil {
			e.run.Status, e.run.Message = journal.Stopped, "interrupted at step "+addr.String()
			return halted, e.save()
		}
		return retry, e.save()
	}

	e.emit(finished)
	st.Report = result.Report
	return done, nil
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
			e.run.Attempts = append(e.run.Attempts, *attempt)
			return halted, e.fail(st, journal.ReasonIntegrity, fmt.Sprintf("the action %s of step %s changed protected files: %s. Restore them, for example with `apm install` or `git restore`, before you trust a gate again", name, addr, strings.Join(changed, ", ")))
		}
		if e.ctx.Err() != nil {
			e.run.Attempts = append(e.run.Attempts, *attempt)
			e.run.Status, e.run.Message = journal.Stopped, "interrupted at step "+addr.String()
			return halted, e.save()
		}
		if rec.Status != journal.ActionFailed {
			continue
		}

		e.run.Attempts = append(e.run.Attempts, *attempt)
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
	return e.ended(addr, rec, outcome, took), guard.Diff(before, after), nil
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
