package tui

import (
	"fmt"
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/teoeter/baukasten-factory/internal/journal"
	"github.com/teoeter/baukasten-factory/internal/ops"
	"github.com/teoeter/baukasten-factory/internal/ui"
)

// home is the first screen: how the factory of the workspace stands, and a
// menu of what a person can do with it. A run that needs the person is the
// first entry.
type home struct {
	loaded bool
	// session is nil when the workspace has no factory that can run: err
	// says why.
	session   *ops.Session
	err       error
	warnings  []string
	budgetUSD float64
	// runs are the recorded runs, newest first.
	runs    []*journal.Run
	runsErr error

	items  []item
	cursor int
}

// item is one entry of the menu.
type item struct {
	label  string
	detail string
	open   func(a *App) tea.Cmd
}

type homeLoaded struct {
	session   *ops.Session
	err       error
	warnings  []string
	budgetUSD float64
	runs      []*journal.Run
	runsErr   error
}

func (h *home) crumb() string {
	if h.session != nil {
		return h.session.Factory.Name
	}
	return ""
}

func (h *home) typing() bool { return false }

func (h *home) command(*App) string { return "factory validate" }

// enter reads the workspace: on the way in and on the way back, when a run
// may have changed what the menu says.
func (h *home) enter(a *App) tea.Cmd {
	opts := a.opts
	return func() tea.Msg {
		loaded := homeLoaded{}
		loaded.session, loaded.err = ops.Open(opts.Workspace, opts.FactoryFile)
		if loaded.err == nil {
			loaded.warnings = loaded.session.Warnings()
			if cfg, err := loaded.session.Config(opts.RunnerFile); err != nil {
				loaded.session, loaded.err = nil, err
			} else {
				loaded.budgetUSD = cfg.BudgetUSD
			}
		}
		workspace := opts.Workspace
		if loaded.session != nil {
			workspace = loaded.session.Workspace
		}
		loaded.runs, loaded.runsErr = journal.All(workspace)
		slices.Reverse(loaded.runs)
		return loaded
	}
}

func (h *home) update(a *App, msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case homeLoaded:
		h.loaded = true
		h.session, h.err, h.warnings, h.budgetUSD = msg.session, msg.err, msg.warnings, msg.budgetUSD
		h.runs, h.runsErr = msg.runs, msg.runsErr
		h.items = h.menu(a)
		h.cursor = min(h.cursor, len(h.items)-1)

	case tea.KeyPressMsg:
		switch msg.String() {
		case "up", "k":
			h.cursor = max(h.cursor-1, 0)
		case "down", "j":
			h.cursor = min(h.cursor+1, len(h.items)-1)
		case "home", "g":
			h.cursor = 0
		case "end", "G":
			h.cursor = len(h.items) - 1
		case "r":
			a.say("loaded again")
			return h.enter(a)
		case "enter", "right", "l":
			if h.cursor < len(h.items) {
				return h.items[h.cursor].open(a)
			}
		}
	}
	return nil
}

// menu is what a person can do now.
func (h *home) menu(a *App) []item {
	var items []item
	if h.session != nil {
		if len(h.runs) > 0 && ops.Resumable(h.runs[0]) {
			run := h.runs[0]
			label := "Continue the run"
			if run.Status == journal.Awaiting {
				label = "Review and approve"
			}
			items = append(items, item{label: label, detail: run.ID + " " + standing(run) + " · " + ago(a.now(), run.StartedAt), open: func(a *App) tea.Cmd {
				return a.push(showRun(h.session, run))
			}})
		}
		items = append(items, item{label: "New run", detail: "send a change request through the factory", open: func(a *App) tea.Cmd {
			return a.push(newRequest(a, h.session, h.budgetUSD))
		}})
	}

	runs := "no run yet"
	if n := len(h.runs); n > 0 {
		_, word, _ := ui.RunMark(h.runs[0].Status, a.st)
		runs = ui.Count(n, "run") + " · the newest " + word
	}
	if h.runsErr != nil {
		runs = "cannot be read: " + h.runsErr.Error()
	}
	items = append(items, item{label: "Runs", detail: runs, open: func(a *App) tea.Cmd {
		return a.push(&runList{session: h.session, budgetUSD: h.budgetUSD})
	}})

	if h.session != nil {
		steps := ui.Count(len(h.session.Factory.Walk()), "step")
		items = append(items, item{label: "Factory", detail: steps + " · what each package adds to them", open: func(a *App) tea.Cmd {
			return a.push(&plan{session: h.session})
		}})
	}
	return items
}

// standing says where a run stands that is not completed.
func standing(run *journal.Run) string {
	switch run.Status {
	case journal.Awaiting:
		if addr, ok := ops.Waiting(run); ok {
			return "waits at " + addr.String()
		}
		return "waits for approval"
	case journal.Failed:
		for _, s := range run.Steps {
			if s.Status == journal.StepFailed {
				return "failed at " + s.Address().String()
			}
		}
		return "failed"
	case journal.Stopped:
		return "stopped"
	}
	return "was interrupted"
}

func (h *home) hints(*App) []hint {
	return []hint{
		{keys: "↑↓", long: "↑↓ or j k", what: "move"},
		{keys: "enter", what: "open"},
		{keys: "r", what: "reload"},
	}
}

func (h *home) view(a *App, w, _ int) []string {
	if !h.loaded {
		return []string{a.st.Dim().On("  reading the workspace" + ui.Ellipsis)}
	}
	st := a.st
	var lines []string

	switch {
	case h.session == nil:
		lines = append(lines, st.Bad().On("  "+ui.GlyphFail+" this workspace has no factory that can run"))
		for _, line := range ui.Wrap(h.err.Error(), w-6) {
			lines = append(lines, "    "+line)
		}
		lines = append(lines, st.Dim().On("    Repair it, then press r to load the workspace again."))
	default:
		budget := "no budget limit"
		if h.budgetUSD > 0 {
			budget = "budget " + ui.Money(h.budgetUSD) + " per run"
		}
		valid := fmt.Sprintf("valid · %s · %s", ui.Count(len(h.session.Packages), "package"), budget)
		lines = append(lines, "  "+st.OK().On(ui.GlyphPass)+" "+ui.Cut(valid, w-4)+st.Dim().On(ui.Cut("   "+h.session.Assembly.Origin(), max(w-4-ui.Width(valid), 0))))
		for _, warning := range h.warnings {
			for i, line := range ui.Wrap(warning, w-6) {
				lead := "    "
				if i == 0 {
					lead = "  " + ui.GlyphWarn + " "
				}
				lines = append(lines, st.Warn().On(lead+line))
			}
		}
	}
	lines = append(lines, "")

	labelWidth := 0
	for _, it := range h.items {
		labelWidth = max(labelWidth, ui.Width(it.label))
	}
	for i, it := range h.items {
		lines = append(lines, menuLine(a, i == h.cursor, ui.Pad(it.label, labelWidth), it.detail, w))
	}
	return lines
}

// menuLine is one line of a list with a cursor: a label and what it is.
func menuLine(a *App, selected bool, label, detail string, w int) string {
	st := a.st
	lead, name := "    ", label
	if selected {
		lead, name = "  "+st.Accent().On(ui.GlyphCursor)+" ", st.Bold().On(label)
	}
	room := w - 4 - ui.Width(label) - 3
	return lead + name + "   " + st.Dim().On(ui.Cut(detail, room))
}
