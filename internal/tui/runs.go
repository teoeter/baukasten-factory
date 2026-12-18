package tui

import (
	"fmt"
	"slices"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/teoeter/baukasten-factory/internal/journal"
	"github.com/teoeter/baukasten-factory/internal/ops"
	"github.com/teoeter/baukasten-factory/internal/ui"
)

// runList is every recorded run of the workspace, newest first.
type runList struct {
	// session is nil when the factory of the workspace does not load. The
	// records can still be listed then, but not opened.
	session   *ops.Session
	budgetUSD float64

	loaded bool
	err    error
	runs   []*journal.Run

	filter    textinput.Model
	filtering bool
	cursor    int
}

type runsLoaded struct {
	runs []*journal.Run
	err  error
}

func (l *runList) crumb() string { return "Runs" }
func (l *runList) typing() bool  { return l.filtering }

func (l *runList) command(*App) string {
	if run := l.selected(); run != nil {
		return "factory status " + run.ID
	}
	return "factory status"
}

func (l *runList) enter(a *App) tea.Cmd {
	if l.filter.Prompt == "" {
		l.filter = field(a, "/ ", "")
	}
	workspace := a.opts.Workspace
	if l.session != nil {
		workspace = l.session.Workspace
	}
	return func() tea.Msg {
		runs, err := journal.All(workspace)
		slices.Reverse(runs)
		return runsLoaded{runs: runs, err: err}
	}
}

// shown is the runs that match the filter: its words are looked for in the
// id, the status and the request of a run, whatever their case.
func (l *runList) shown() []*journal.Run {
	words := strings.Fields(strings.ToLower(l.filter.Value()))
	if len(words) == 0 {
		return l.runs
	}
	var out []*journal.Run
	for _, run := range l.runs {
		_, word, _ := ui.RunMark(run.Status, ui.Plain())
		hay := strings.ToLower(run.ID + " " + word + " " + run.Request)
		if !slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(hay, w) }) {
			out = append(out, run)
		}
	}
	return out
}

func (l *runList) selected() *journal.Run {
	shown := l.shown()
	if l.cursor < len(shown) {
		return shown[l.cursor]
	}
	return nil
}

func (l *runList) update(a *App, msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case runsLoaded:
		l.loaded, l.runs, l.err = true, msg.runs, msg.err
		l.cursor = max(min(l.cursor, len(l.shown())-1), 0)

	case tea.PasteMsg:
		if l.filtering {
			var cmd tea.Cmd
			l.filter, cmd = l.filter.Update(msg)
			l.cursor = 0
			return cmd
		}

	case tea.KeyPressMsg:
		name := msg.String()
		switch {
		case name == "up", name == "k" && !l.filtering:
			l.cursor = max(l.cursor-1, 0)
		case name == "down", name == "j" && !l.filtering:
			l.cursor = max(min(l.cursor+1, len(l.shown())-1), 0)
		case name == "enter":
			l.filtering = false
			l.filter.Blur()
			return l.open(a)
		case name == "esc":
			switch {
			case l.filtering || l.filter.Value() != "":
				l.filtering = false
				l.filter.Blur()
				l.filter.SetValue("")
				l.cursor = 0
			default:
				return a.pop()
			}
		case l.filtering:
			var cmd tea.Cmd
			l.filter, cmd = l.filter.Update(msg)
			l.cursor = 0
			return cmd
		case name == "/":
			l.filtering = true
			return l.filter.Focus()
		case name == "home", name == "g":
			l.cursor = 0
		case name == "end", name == "G":
			l.cursor = max(len(l.shown())-1, 0)
		case name == "right", name == "l":
			return l.open(a)
		case name == "left", name == "h", name == "backspace":
			return a.pop()
		case name == "n":
			if l.session == nil {
				a.say("The factory of this workspace does not load: the home screen says why.")
				return nil
			}
			return a.push(newRequest(a, l.session, l.budgetUSD))
		}
	}
	return nil
}

// open shows the run under the cursor.
func (l *runList) open(a *App) tea.Cmd {
	run := l.selected()
	switch {
	case run == nil:
		return nil
	case l.session == nil:
		a.say("The factory of this workspace does not load, so the steps of a run cannot be shown. `factory status " + run.ID + "` prints the record.")
		return nil
	}
	return a.push(showRun(l.session, run))
}

func (l *runList) hints(*App) []hint {
	if l.filtering {
		return []hint{
			{keys: "↑↓", what: "move"},
			{keys: "enter", what: "open"},
			{keys: "esc", what: "all runs"},
		}
	}
	return []hint{
		{keys: "↑↓", long: "↑↓ or j k", what: "move"},
		{keys: "enter", what: "open"},
		{keys: "/", what: "filter"},
		{keys: "n", what: "new run"},
		{keys: "esc", what: "back"},
	}
}

func (l *runList) view(a *App, w, h int) []string {
	st := a.st
	switch {
	case !l.loaded:
		return []string{st.Dim().On("  reading the runs" + ui.Ellipsis)}
	case l.err != nil:
		lines := []string{st.Bad().On("  " + ui.GlyphFail + " the runs cannot be read")}
		for _, line := range ui.Wrap(l.err.Error(), w-6) {
			lines = append(lines, "    "+line)
		}
		return lines
	case len(l.runs) == 0:
		return []string{"  No run yet. Press n to start one."}
	}

	shown := l.shown()
	var lines []string
	if l.filtering || l.filter.Value() != "" {
		l.filter.SetWidth(max(min(w-30, 40), 10))
		count := st.Dim().On(fmt.Sprintf("   %d of %s", len(shown), ui.Count(len(l.runs), "run")))
		lines = append(lines, "  "+l.filter.View()+count, "")
	}
	if len(shown) == 0 {
		return append(lines, "  No run matches. Press esc to see all.")
	}

	from, to := window(len(shown), l.cursor, h-len(lines))
	for i := from; i < to; i++ {
		lines = append(lines, l.row(a, shown[i], i == l.cursor, w))
	}
	return lines
}

// row is one run: how it stands, when it started, what it cost and what it
// was asked for.
func (l *runList) row(a *App, run *journal.Run, selected bool, w int) string {
	st := a.st
	glyph, word, p := ui.RunMark(run.Status, st)
	request, _, _ := strings.Cut(run.Request, "\n")
	lead, id := "    ", run.ID
	if selected {
		lead, id = "  "+st.Accent().On(ui.GlyphCursor)+" ", st.Bold().On(run.ID)
	}
	line := lead + p.On(glyph) + " " + id
	room := w - 4 - 2 - ui.Width(run.ID)
	// A narrow terminal drops columns before it cuts the request short.
	if room >= 60 {
		line += "  " + st.Dim().On(ui.Pad(word, 18))
		room -= 20
	}
	if room >= 34 {
		line += " " + st.Dim().On(ui.PadLeft(ago(a.now(), run.StartedAt), 8))
		room -= 9
	}
	if room >= 24 {
		line += " " + st.Dim().On(ui.PadLeft(ui.Money(run.CostUSD), 7))
		room -= 8
	}
	if room > 4 {
		line += "  " + ui.Cut(strings.TrimSpace(request), room-2)
	}
	return line
}
