package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/teoeter/baukasten-factory/cli/internal/ui"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/ops"
	"github.com/teoeter/baukasten-factory/core/progress"
	"github.com/teoeter/baukasten-factory/core/runner"
	"github.com/teoeter/baukasten-factory/fgc/factory"
)

// sideFrom is the width of the terminal from which the detail of the
// selected step stands beside the steps.
const sideFrom = 100

// runView is one run: its steps as a tree, the detail of the step under the
// cursor, and what a person can do with the run now. It shows a run of the
// record, and it takes a run through the factory and shows it while it goes
// on.
type runView struct {
	session *ops.Session
	// run is the record. While the run goes on the runner owns it, and the
	// screen reads only what the events carry.
	run   *journal.Run
	model *ui.Model
	// opts narrow the first pass through the factory. They are spent when
	// the run started.
	opts runner.Options
	// autostart says the screen was opened to take the run through the
	// factory, not to look at it.
	autostart bool

	running bool
	cancel  context.CancelFunc
	events  chan tea.Msg
	// leave says the screen closes when the run it stopped has ended.
	leave bool

	cursor int
	// follow keeps the cursor on the step that works, until the person
	// moves it.
	follow bool

	pending []ops.PendingApproval
	// reason is the text field of a rejection, and asking says it is open.
	reason  textinput.Model
	asking  bool
	problem string
}

// runEvent is one event of the run, on its way from the runner.
type runEvent struct{ event progress.Event }

// runDone says the runner returned.
type runDone struct{ err error }

// sink passes the events of a run to the screen. The runner calls it from
// its own goroutine.
type sink chan tea.Msg

func (s sink) Handle(event progress.Event) { s <- runEvent{event: event} }

// showRun opens a run of the record.
func showRun(session *ops.Session, run *journal.Run) *runView {
	return &runView{session: session, run: run}
}

// startRun opens a run and takes it through the factory.
func startRun(session *ops.Session, run *journal.Run, opts runner.Options) *runView {
	return &runView{session: session, run: run, opts: opts, autostart: true}
}

func (v *runView) crumb() string { return v.run.ID }
func (v *runView) typing() bool  { return v.asking }
func (v *runView) busy() bool    { return v.running }

func (v *runView) halt() {
	if v.running {
		v.model.Stopping = true
		v.cancel()
	}
}

// status is how the run stands for the person. A record that says the run
// goes on while nobody takes it through the factory was left by a command
// that ended without saying so.
func (v *runView) status() string {
	if v.running {
		return journal.Running
	}
	if v.model.Final != nil {
		return v.model.Final.Status
	}
	return v.run.Status
}

func (v *runView) command(*App) string {
	resume := "factory produce --resume " + v.run.ID
	switch {
	case v.running, v.status() == journal.Completed:
		return "factory status " + v.run.ID
	case v.status() == journal.Awaiting:
		return "factory approve && " + resume
	}
	return resume
}

func (v *runView) enter(a *App) tea.Cmd {
	if v.model == nil {
		v.load(a)
		if v.autostart {
			return v.begin(a)
		}
	}
	return v.readPending(a)
}

// load builds the view from the record.
func (v *runView) load(a *App) {
	v.model = &ui.Model{Base: v.session.Workspace}
	state := progress.Snapshot(v.run)
	if state.Status == journal.Running && !v.autostart {
		state.Status = journal.Stopped
		state.Message = "interrupted: the command that took the run through the factory ended"
	}
	budget := 0.0
	if cfg, err := v.session.Config(a.opts.RunnerFile); err == nil {
		// A run with tasks has a budget for each task as well.
		tasks := 0
		if v.run.Ledger != nil {
			tasks = len(v.run.Ledger.Tasks)
		}
		budget = cfg.RunBudget(tasks)
	}
	now := a.now()
	v.model.Apply(progress.RunStarted{Run: state, Factory: v.session.Factory.Name, Tree: progress.Tree(v.session.Factory), BudgetUSD: budget}, now)
	v.model.Apply(progress.RunFinished{Run: state}, now)
	v.attend()
}

// attend puts the cursor on the step that needs the person: the one that
// waits or failed, else the first.
func (v *runView) attend() {
	v.cursor = 0
	for i, row := range v.model.Rows {
		if row.Phase == ui.Awaiting || row.Phase == ui.Failed || row.Phase == ui.Interrupted {
			v.cursor = i
			return
		}
	}
}

// begin takes the run through the factory, from where it stands.
func (v *runView) begin(a *App) tea.Cmd {
	events := make(sink, 256)
	r, err := v.session.Runner(a.opts.Engine, a.opts.RunnerFile, events)
	if err != nil {
		a.fail(err)
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	run, opts := v.run, v.opts
	// The record of the run keeps who started or continued it (BR-0213).
	opts.By = a.opts.By
	v.opts = runner.Options{}
	v.running, v.cancel, v.events, v.follow, v.leave = true, cancel, events, true, false
	v.pending, v.problem = nil, ""
	go func() {
		// A panic of the engine must not take the terminal with it: the
		// screen says what happened, and the person can leave in order.
		defer func() {
			if p := recover(); p != nil {
				events <- runDone{err: fmt.Errorf("the engine failed: %v", p)}
			}
			close(events)
		}()
		events <- runDone{err: r.Run(ctx, run, opts)}
	}()
	return v.listen()
}

// listen waits for the next thing the run reports.
func (v *runView) listen() tea.Cmd {
	events := v.events
	return func() tea.Msg { return <-events }
}

// readPending reads which files the approval covers that the run waits for.
func (v *runView) readPending(*App) tea.Cmd {
	v.pending = nil
	if v.running || v.status() != journal.Awaiting {
		return nil
	}
	if addr, ok := ops.Waiting(v.run); ok {
		v.pending, _ = v.session.Pending(addr)
	}
	return nil
}

func (v *runView) update(a *App, msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case runEvent:
		v.model.Apply(msg.event, a.now())
		if v.follow {
			for i, row := range v.model.Rows {
				if row.Phase == ui.Agent || row.Phase == ui.Gate {
					v.cursor = i
					break
				}
			}
		}
		return v.listen()

	case runDone:
		v.running = false
		v.cancel()
		if msg.err != nil {
			// The host itself failed: the record could not be written, or a
			// brief could not be resolved. The tree stays as it stands.
			v.model.Halt(a.now())
			a.fail(msg.err)
		}
		v.attend()
		a.farewell = farewell(v.run)
		if v.leave && a.top() == screen(v) {
			return a.pop()
		}
		return v.readPending(a)

	case tea.PasteMsg:
		if v.asking {
			var cmd tea.Cmd
			v.reason, cmd = v.reason.Update(msg)
			return cmd
		}

	case tea.KeyPressMsg:
		if v.asking {
			return v.answer(a, msg)
		}
		return v.key(a, msg.String())
	}
	return nil
}

func (v *runView) key(a *App, name string) tea.Cmd {
	status := v.status()
	switch name {
	case "up", "k":
		v.cursor, v.follow = max(v.cursor-1, 0), false
	case "down", "j":
		v.cursor, v.follow = min(v.cursor+1, len(v.model.Rows)-1), false
	case "home", "g":
		v.cursor, v.follow = 0, false
	case "end", "G":
		v.cursor, v.follow = len(v.model.Rows)-1, false

	case "enter", "right", "l":
		addr := v.model.Rows[v.cursor].Addr
		return a.push(&pager{title: addr.String(), pipeline: "factory status " + v.run.ID + " --gate " + addr.String(), lines: func(a *App, w int) []string {
			return v.detail(a, addr, w)
		}})

	case "s":
		if v.running {
			a.confirm("Stop the run? It can be continued later.", func() tea.Cmd {
				v.halt()
				return nil
			})
		}

	case "esc", "left", "h", "backspace":
		if !v.running {
			return a.pop()
		}
		a.confirm("Stop the run and go back? It can be continued later.", func() tea.Cmd {
			v.leave = true
			v.halt()
			return nil
		})

	case "a":
		if status == journal.Awaiting {
			return v.approve(a)
		}

	case "x":
		if status == journal.Awaiting {
			v.reason = field(a, "> ", "what the agent of the step must repair")
			v.asking, v.problem = true, ""
			return v.reason.Focus()
		}

	case "o":
		if files := v.files(); len(files) > 0 {
			return a.push(&picker{title: "files", items: files, open: v.read})
		}

	case "r":
		switch {
		case v.running, status == journal.Completed, status == journal.Awaiting:
		case v.run.Status == journal.Running:
			a.confirm("The record says this run goes on. Continue it here only when no other command runs it. Continue?", func() tea.Cmd {
				return v.begin(a)
			})
		default:
			return v.begin(a)
		}
	}
	return nil
}

// files are the files that the approvals cover which the run waits for.
func (v *runView) files() []string {
	var files []string
	seen := map[string]bool{}
	for _, p := range v.pending {
		for _, file := range p.Files {
			if !seen[file] {
				seen[file] = true
				files = append(files, file)
			}
		}
	}
	return files
}

// read shows one file of the workspace.
func (v *runView) read(a *App, file string) tea.Cmd {
	content, err := os.ReadFile(filepath.Join(v.session.Workspace, filepath.FromSlash(file)))
	if err != nil {
		a.fail(err)
		return nil
	}
	return a.push(&pager{title: file, lines: func(_ *App, w int) []string { return text(string(content), w) }})
}

// approve asks whether the person approves, and then records it and lets
// the run go on.
func (v *runView) approve(a *App) tea.Cmd {
	addr, ok := ops.Waiting(v.run)
	if !ok || len(v.pending) == 0 {
		a.say("Nothing waits for an approval here.")
		return nil
	}
	var names []string
	for _, p := range v.pending {
		names = append(names, p.Check)
	}
	text := fmt.Sprintf("Approve %s at %s for %s, as %s?", strings.Join(names, ", "), addr, ui.Count(len(v.files()), "file"), a.opts.By)
	a.confirm(text, func() tea.Cmd {
		if _, err := v.session.Approve(ops.Decision{Addr: addr, By: a.opts.By, At: a.now(), Run: v.run.ID}); err != nil {
			a.fail(err)
			return v.readPending(a)
		}
		a.say("Approved as " + a.opts.By + ". The run goes on.")
		return v.begin(a)
	})
	return nil
}

// answer takes a key while the reason of a rejection is asked for.
func (v *runView) answer(a *App, msg tea.KeyPressMsg) tea.Cmd {
	switch msg.String() {
	case "esc":
		v.asking, v.problem = false, ""
		return nil
	case "enter":
		reason := strings.TrimSpace(v.reason.Value())
		if reason == "" {
			v.problem = "A rejection needs a reason: it is what the agent of the step is told to repair."
			return nil
		}
		addr, _ := ops.Waiting(v.run)
		if _, err := v.session.Approve(ops.Decision{Addr: addr, Reject: true, Reason: reason, By: a.opts.By, At: a.now(), Run: v.run.ID}); err != nil {
			v.problem = err.Error()
			return nil
		}
		v.asking, v.problem = false, ""
		a.say("Rejected as " + a.opts.By + ". The run goes on with your reason as a finding.")
		return v.begin(a)
	}
	var cmd tea.Cmd
	v.reason, cmd = v.reason.Update(msg)
	return cmd
}

func (v *runView) hints(*App) []hint {
	if v.asking {
		return []hint{{keys: "enter", what: "reject"}, {keys: "esc", what: "cancel"}}
	}
	hints := []hint{
		{keys: "↑↓", long: "↑↓ or j k", what: "step"},
		{keys: "enter", what: "details"},
	}
	switch status := v.status(); {
	case v.running:
		hints = append(hints, hint{keys: "s", what: "stop"})
	case status == journal.Awaiting:
		hints = append(hints, hint{keys: "a", what: "approve"}, hint{keys: "x", what: "reject"})
		if len(v.files()) > 0 {
			hints = append(hints, hint{keys: "o", what: "files"})
		}
	case status != journal.Completed:
		hints = append(hints, hint{keys: "r", what: "continue"})
	}
	return append(hints, hint{keys: "esc", what: "back"})
}

// detail is the detail of a step, with the files of the approval it waits
// for.
func (v *runView) detail(a *App, addr factory.Address, w int) []string {
	lines := v.model.Detail(addr, w, a.now(), a.st)
	waits, ok := ops.Waiting(v.run)
	if v.running || !ok || waits != addr || len(v.files()) == 0 {
		return lines
	}
	lines = append(lines, "", a.st.Dim().On("  files that the approval covers"))
	for _, file := range v.files() {
		lines = append(lines, "    "+ui.CutLeft(file, w-4))
	}
	return lines
}

func (v *runView) view(a *App, w, h int) []string {
	if v.model == nil {
		return nil
	}
	st, now := a.st, a.now()
	addr := v.model.Rows[v.cursor].Addr
	v.model.Selected = &addr

	// The header of the workbench names the factory and the run. What is
	// left of the head of the view is the request.
	var head []string
	if lines := v.model.Head(w, st); len(lines) > 1 {
		head = append(lines[1:], "")
	}

	// What stands under the steps: where the run is, how it ended, or the
	// question for the reason of a rejection.
	var foot []string
	switch {
	case v.asking:
		foot = []string{st.Bold().On("  Why do you reject?") + st.Dim().On(ui.Cut("  The agent of the step gets your reason as a finding.", max(w-20, 0)))}
		v.reason.SetWidth(max(w-8, 10))
		foot = append(foot, "  "+v.reason.View())
		if v.problem != "" {
			foot = append(foot, st.Bad().On("  "+ui.Cut(v.problem, w-2)))
		}
	case v.model.Over():
		foot = v.model.Outcome(w, st)
		if room := h - len(head) - 4; len(foot) > room {
			foot = foot[:max(room, 1)]
		}
	default:
		foot = []string{v.model.Foot(w, now, st)}
	}

	room := max(h-len(head)-len(foot)-1, 1)
	var panes []string
	if w < sideFrom {
		steps := v.model.Steps(w, now, st)
		from, to := window(len(steps), cursorLine(steps), room)
		panes = steps[from:to]
	} else {
		// The steps get the width at which a line says how its step stands
		// without being cut; the detail gets the rest.
		left := 55
		if w >= 120 {
			left = 60
		}
		right := w - left - 3
		steps := v.model.Steps(left, now, st)
		from, to := window(len(steps), cursorLine(steps), room)
		steps = steps[from:to]
		detail := v.detail(a, addr, right)
		if len(detail) > room {
			more := len(detail) - room + 1
			detail = append(detail[:room-1:room-1], st.Dim().On(fmt.Sprintf("  %s %s more: enter shows all", ui.Ellipsis, ui.Count(more, "line"))))
		}
		for i := 0; i < max(len(steps), len(detail)); i++ {
			l, r := "", ""
			if i < len(steps) {
				l = steps[i]
			}
			if i < len(detail) {
				r = detail[i]
			}
			panes = append(panes, ui.Pad(l, left)+st.Dim().On(" │ ")+r)
		}
	}

	lines := append(head, panes...)
	for len(lines) < h-len(foot) {
		lines = append(lines, "")
	}
	return append(lines[:max(h-len(foot), 0)], foot...)
}

// cursorLine finds the line of the tree that has the cursor.
func cursorLine(lines []string) int {
	for i, line := range lines {
		if strings.Contains(line, ui.GlyphCursor) {
			return i
		}
	}
	return 0
}

// farewell is what stays in the terminal about a run when the workbench
// closed: how it stands and the command that continues it.
func farewell(run *journal.Run) string {
	resume := "factory produce --resume " + run.ID
	switch run.Status {
	case journal.Completed:
		return fmt.Sprintf("run %s completed · %s", run.ID, ui.Money(run.CostUSD))
	case journal.Awaiting:
		return fmt.Sprintf("run %s waits for approval · factory approve, then %s", run.ID, resume)
	case journal.Failed:
		return fmt.Sprintf("run %s failed · repair the findings, then %s", run.ID, resume)
	}
	return fmt.Sprintf("run %s stopped · continue with %s", run.ID, resume)
}
