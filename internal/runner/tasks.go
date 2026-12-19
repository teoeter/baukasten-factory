package runner

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/teoeter/baukasten-factory/internal/check"
	"github.com/teoeter/baukasten-factory/internal/factory"
	"github.com/teoeter/baukasten-factory/internal/gate"
	"github.com/teoeter/baukasten-factory/internal/journal"
	"github.com/teoeter/baukasten-factory/internal/ledger"
	"github.com/teoeter/baukasten-factory/internal/progress"
	"github.com/teoeter/baukasten-factory/internal/prompt"
)

// ledgerCopy is the copy of the task file in the run's directory. Once a
// run found its tasks, it reads them from there only, so a change to the
// task file in the workspace does not change the run.
const ledgerCopy = "tasks.yaml"

// handoffFile is where the handoff of a task that passed is kept, inside
// the run's directory.
func handoffFile(id string) string { return "tasks/" + id + "/handoff.md" }

// taskRun is the task whose pass of the loop runs now.
type taskRun struct {
	task  ledger.Task
	entry *journal.LedgerTask
	// index counts from 1; total is the number of tasks.
	index, total int
	due, pending []string
}

// context is what checks and actions are told about the task. Changed is
// left to each of them: it depends on their artifacts.
func (t *taskRun) context() check.TaskContext {
	return check.TaskContext{
		ID:      t.task.ID,
		Title:   t.task.Title,
		Covers:  t.task.Covers,
		Files:   t.task.Files,
		Needs:   t.task.Needs,
		Index:   t.index,
		Total:   t.total,
		Base:    t.entry.Base,
		Due:     t.due,
		Pending: t.pending,
	}
}

// gateTask is the task that a gate inside a task checks, with what changed
// since the task started. Nil outside a task.
func (e *execution) gateTask() (*gate.Task, error) {
	if e.task == nil {
		return nil, nil
	}
	scope, err := gate.LoadScope(e.Workspace, e.task.entry.Base)
	if err != nil {
		return nil, err
	}
	return &gate.Task{Info: e.task.context(), Scope: scope}, nil
}

// promptTask is what a session inside a task is told about it, with the
// handoffs of the tasks it needs. Nil outside a task.
func (e *execution) promptTask() (*prompt.TaskBrief, error) {
	if e.task == nil {
		return nil, nil
	}
	t := e.task
	brief := &prompt.TaskBrief{
		ID: t.task.ID, Title: t.task.Title, Index: t.index, Total: t.total,
		Covers: t.task.Covers, Files: t.task.Files, Due: t.due, Pending: t.pending,
	}
	for _, id := range t.task.Needs {
		text, err := e.run.ReadFile(handoffFile(id))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		brief.Handoffs = append(brief.Handoffs, prompt.Handoff{Task: id, Text: string(text)})
	}
	return brief, nil
}

// tasksOf returns the tasks of the step at addr, in the order the engine
// runs them. It returns none when the step runs its loop without tasks.
// The first time the step starts its work in a run, it looks for the task
// file and records it. ok is false when the run cannot go on: then err is a
// problem of the host, or nil when the run failed and its status says why.
func (e *execution) tasksOf(addr factory.Address, def factory.Step, st *journal.Step) (tasks []ledger.Task, ok bool, err error) {
	if def.Tasks == "" {
		return nil, true, nil
	}
	if l := e.run.Ledger; l != nil {
		if l.Step != addr.String() {
			return nil, true, nil
		}
		src, err := e.run.ReadFile(ledgerCopy)
		if err != nil {
			return nil, false, err
		}
		tasks, err := ledger.Parse(src)
		if err != nil {
			return nil, false, e.fail(st, journal.ReasonTasks, fmt.Sprintf("step %s: the copy of the task file %s in the run's record is not valid: %v", addr, l.File, err))
		}
		return tasks, true, nil
	}
	if e.loopStarted(def.Loop) {
		// The loop ran before in this run without a task file. It goes on
		// without one.
		return nil, true, nil
	}

	files, err := gate.Artifacts(e.Workspace, []string{def.Tasks})
	if err != nil {
		return nil, false, err
	}
	if base := e.base(); base != "" {
		change, err := gate.LoadChange(e.Workspace, e.run.Request, base)
		if err != nil {
			return nil, false, err
		}
		files = change.Touched(files)
	}
	switch {
	case len(files) == 0:
		return nil, true, nil
	case len(files) > 1 && e.base() != "":
		return nil, false, e.fail(st, journal.ReasonTasks, fmt.Sprintf("step %s found more than one task file that this change touched: %s. The step runs one: take the others out of the change", addr, strings.Join(files, ", ")))
	}
	// Without a commit every task file counts, and the newest plan is the
	// last in the order of names.
	file := files[len(files)-1]
	src, err := os.ReadFile(filepath.Join(e.Workspace, filepath.FromSlash(file)))
	if err != nil {
		return nil, false, err
	}
	tasks, err = ledger.Parse(src)
	if err != nil {
		return nil, false, e.fail(st, journal.ReasonTasks, fmt.Sprintf("step %s: the task file %s is not valid: %v", addr, file, err))
	}
	if err := e.run.WriteFile(ledgerCopy, string(src)); err != nil {
		return nil, false, err
	}
	sum := sha256.Sum256(src)
	l := &journal.Ledger{Step: addr.String(), File: file, SHA256: hex.EncodeToString(sum[:])}
	for _, t := range tasks {
		l.Tasks = append(l.Tasks, journal.LedgerTask{ID: t.ID, Title: t.Title, Status: journal.TaskTodo})
	}
	e.run.Ledger = l
	return tasks, true, e.save()
}

// runTasks runs the loop of the step at addr once for each task that has
// not passed, in order. It reports whether every task passed; when not,
// the run's status says why.
func (e *execution) runTasks(addr factory.Address, def factory.Step, st *journal.Step, tasks []ledger.Task, rework string) (bool, error) {
	defer func() { e.task = nil }()
	l := e.run.Ledger
	for i, t := range tasks {
		entry := l.Task(t.ID)
		if entry == nil {
			return false, fmt.Errorf("run %s has no record of task %s: its ledger does not match its task file", e.run.ID, t.ID)
		}
		if entry.Status == journal.TaskPassed {
			continue
		}
		resumed := entry.Status != journal.TaskTodo
		switch entry.Status {
		case journal.TaskTodo:
			// A new task starts the steps of the loop from the beginning,
			// with new attempts. A task that ran before goes on where it
			// stopped: the first step that did not pass starts with its gate.
			e.restart(def.Loop)
			base, err := e.snapshot(t.ID, "base", e.parent(tasks[:i]))
			if err != nil {
				return false, e.fail(st, journal.ReasonTasks, fmt.Sprintf("task %s of step %s: %v", t.ID, addr, err))
			}
			entry.Base, entry.Status = base, journal.TaskRunning
			if err := e.save(); err != nil {
				return false, err
			}
		case journal.TaskFailed:
			// A task that failed runs again from where it stopped, with the
			// base it had.
			entry.Status = journal.TaskRunning
			if err := e.save(); err != nil {
				return false, err
			}
		}
		due, pending := ledger.Due(tasks, t.ID, l.Passed())
		e.task = &taskRun{task: t, entry: entry, index: i + 1, total: len(tasks), due: due, pending: pending}
		e.emit(progress.TaskStarted{Addr: addr, ID: t.ID, Title: t.Title, Index: i + 1, Total: len(tasks), BudgetUSD: e.limit(), Resumed: resumed})

		ok, err := e.loop(def.Loop, rework)
		// The pass of the loop is over: what fails from here on is not a
		// failure inside the task.
		e.task = nil
		if err != nil {
			return false, err
		}
		if !ok {
			// A run that stops, or waits for a person, keeps the task
			// running, and a resumed run goes on with it. A failure inside
			// the task already named it in the run's message.
			if e.run.Status == journal.Failed {
				entry.Status = journal.TaskFailed
				e.emit(progress.TaskFinished{Addr: addr, ID: t.ID, Title: t.Title, Index: i + 1, Total: len(tasks), Status: journal.TaskFailed})
			}
			return false, e.save()
		}

		head, files, err := e.end(t, entry)
		if err != nil {
			return false, e.fail(st, journal.ReasonTasks, fmt.Sprintf("task %s of step %s: %v", t.ID, addr, err))
		}
		if err := e.writeHandoff(def, t, files); err != nil {
			return false, err
		}
		entry.Head, entry.Status = head, journal.TaskPassed
		e.emit(progress.TaskFinished{Addr: addr, ID: t.ID, Title: t.Title, Index: i + 1, Total: len(tasks), Status: journal.TaskPassed})
		if err := e.save(); err != nil {
			return false, err
		}
	}
	return true, nil
}

// end takes the snapshot of a task whose loop passed and lists the files
// the task changed. files is nil when they are not known, because the run
// has no snapshots.
func (e *execution) end(t ledger.Task, entry *journal.LedgerTask) (head string, files []string, err error) {
	if head, err = e.snapshot(t.ID, "head", entry.Base); err != nil {
		return "", nil, err
	}
	if entry.Base == "" || head == "" {
		return head, nil, nil
	}
	files, err = gate.ChangedBetween(e.Workspace, entry.Base, head)
	return head, files, err
}

// writeHandoff keeps what a task that passed leaves to the tasks that need
// it: the files it changed and the report of each step of its loop.
func (e *execution) writeHandoff(def factory.Step, t ledger.Task, files []string) error {
	var reports []prompt.Report
	for _, s := range e.Factory.Loops[def.Loop].Steps {
		addr := factory.Address{Loop: def.Loop, Step: s.ID}
		if st := e.run.Step(addr); st != nil && st.Report != "" {
			reports = append(reports, prompt.Report{Step: addr.String(), Text: st.Report})
		}
	}
	return e.run.WriteFile(handoffFile(t.ID), prompt.HandoffText(t.ID, t.Title, files, reports))
}

// snapshot keeps the files of the workspace as a commit under
// refs/factory/<run id>/<task id>/<kind>. A run that did not start from a
// commit has no snapshots: the result is empty.
func (e *execution) snapshot(id, kind, parent string) (string, error) {
	if e.base() == "" {
		return "", nil
	}
	return gate.Snapshot(e.Workspace, parent, fmt.Sprintf("refs/factory/%s/%s/%s", e.run.ID, id, kind))
}

// parent is the commit the first snapshot of a task follows: the end of
// the newest task before it that passed, else the commit the run started
// from.
func (e *execution) parent(before []ledger.Task) string {
	parent := e.base()
	for _, t := range before {
		if entry := e.run.Ledger.Task(t.ID); entry != nil && entry.Head != "" {
			parent = entry.Head
		}
	}
	return parent
}

// loopStarted reports whether a step of the loop has a record in this run.
func (e *execution) loopStarted(loopID string) bool {
	return slices.ContainsFunc(e.run.Attempts, func(a journal.Attempt) bool { return a.Loop == loopID })
}

// base is the commit the run started from, or empty.
func (e *execution) base() string {
	if e.run.Origin != nil {
		return e.run.Origin.Commit
	}
	return ""
}

// limit is the budget of the run: budget_usd, and budget_usd_per_task for
// each task of its ledger. Zero means no limit.
func (e *execution) limit() float64 {
	tasks := 0
	if e.run.Ledger != nil {
		tasks = len(e.run.Ledger.Tasks)
	}
	return e.Config.RunBudget(tasks)
}

// taskID is the id of the task whose loop runs now, or empty.
func (e *execution) taskID() string {
	if e.task == nil {
		return ""
	}
	return e.task.task.ID
}
