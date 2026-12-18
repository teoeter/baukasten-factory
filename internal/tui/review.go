package tui

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/teoeter/baukasten-factory/internal/check"
	"github.com/teoeter/baukasten-factory/internal/intent"
	"github.com/teoeter/baukasten-factory/internal/ui"
)

// review shows an intent before the factory builds from it: what the rules
// say about each section, what Claude says on request, and the text. Every
// way to write an intent ends here.
type review struct {
	in   *intake
	text string
	// file is where the intent is saved, relative to the workspace, and
	// saved the text that is there. Both are empty until it is saved.
	file  string
	saved string
	// findings are what the rules say about the text.
	findings []intent.Finding
	// verdict is what Claude said about this text, when it was asked.
	verdict  *check.JudgeVerdict
	spentUSD float64

	top, page, total int
	call
}

// set takes a new text and checks it against the rules.
func (r *review) set(text string) {
	r.text = text
	r.findings = intent.Lint(text)
	r.verdict = nil
}

func (r *review) crumb() string      { return "Review" }
func (r *review) typing() bool       { return false }
func (r *review) enter(*App) tea.Cmd { return nil }

func (r *review) command(*App) string {
	file := r.file
	if file == "" {
		file = "<intent>"
	}
	return fmt.Sprintf("factory intent lint %s --review && factory produce --request-file %s", file, file)
}

func (r *review) hints(*App) []hint {
	if r.busy() {
		return []hint{{keys: "esc", what: "cancel"}}
	}
	return []hint{
		{keys: "e", what: "edit"},
		{keys: "r", what: "review by Claude"},
		{keys: "s", what: "save"},
		{keys: "enter", what: "go on to start"},
		{keys: "↑↓", long: "↑↓ or j k, pgup pgdn", what: "scroll", quiet: true},
		{keys: "esc", what: "back"},
	}
}

// save writes the intent into the workspace.
func (r *review) save(a *App) error {
	file, err := r.in.session.SaveIntent(r.text, r.file, a.now())
	if err != nil {
		return err
	}
	r.file, r.saved = file, r.text
	return nil
}

func (r *review) update(a *App, msg tea.Msg) tea.Cmd {
	if got, ok := r.answer(msg); ok {
		switch {
		case cancelled(got.err):
		case got.err != nil:
			a.fail(got.err)
		default:
			verdict := got.value.(check.JudgeVerdict)
			r.verdict = &verdict
			r.top = 0
		}
		return nil
	}
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	name := key.String()
	if r.busy() {
		if name == "esc" {
			r.halt()
			a.say("Cancelled.")
		}
		return nil
	}
	last := max(r.total-r.page, 0)
	switch name {
	case "e":
		c := newCompose("Edit", r.text)
		c.verb = "done"
		// The cursor waits where the rules first found something: below
		// the heading of a section, or on the line of the title.
		if len(r.findings) > 0 {
			f := r.findings[0]
			line := f.Line
			if f.Section != "" && f.Rule != "section-missing" {
				line++
			}
			c.goTo(line)
		}
		c.send = func(a *App, c *compose, text string) tea.Cmd {
			r.set(text)
			return a.pop()
		}
		return a.push(c)
	case "r":
		if len(r.findings) > 0 {
			a.say("Write what the rules miss first: Claude is asked about an intent that has all its sections.")
			return nil
		}
		a.confirm("Ask Claude to review the intent? One call on your Claude account, a few cents.", func() tea.Cmd {
			text := r.text
			return r.ask(a, "Claude reviews the intent", func(ctx context.Context) (any, error) {
				return a.opts.Engine.Review(ctx, text)
			})
		})
	case "s":
		if err := r.save(a); err != nil {
			a.fail(err)
			return nil
		}
		a.say("Saved " + r.file + ".")
	case "enter":
		return r.start(a)
	case "up", "k":
		r.top--
	case "down", "j":
		r.top++
	case "pgup", "b":
		r.top -= r.page
	case "pgdown", "space", "f":
		r.top += r.page
	case "home", "g":
		r.top = 0
	case "end", "G":
		r.top = last
	case "esc":
		if r.text == r.saved {
			return a.pop()
		}
		a.confirm("Leave the intent? It is not saved: s saves it.", a.pop)
	}
	r.top = max(min(r.top, last), 0)
	return nil
}

// start saves the intent and opens the screen that starts the run. An
// intent the rules find fault with asks first.
func (r *review) start(a *App) tea.Cmd {
	open := func() tea.Cmd {
		if err := r.save(a); err != nil {
			a.fail(err)
			return nil
		}
		return a.push(newStart(r.in.session, r.in.budgetUSD, r.file, intent.Title(r.text)))
	}
	if n := len(r.findings); n > 0 {
		a.confirm(fmt.Sprintf("The rules have %s. A factory that has to guess builds the wrong thing. Go on anyway?", ui.Count(n, "finding")), open)
		return nil
	}
	return open()
}

// state is the heading of the review: the title, and where the intent is.
func (r *review) state(a *App, w int) string {
	title := intent.Title(r.text)
	if title == "" {
		title = "An intent without a title"
	}
	where := "not saved"
	switch {
	case r.file != "" && r.text == r.saved:
		where = r.file
	case r.file != "":
		where = r.file + " · changed since it was saved"
	}
	if r.spentUSD > 0 {
		where += " · Claude cost " + ui.Money(r.spentUSD)
	}
	where = ui.CutLeft(where, max(w-8, 0))
	title = ui.Cut(title, max(w-6-ui.Width(where), 0))
	space := max(w-4-ui.Width(title)-ui.Width(where), 2)
	return "  " + a.st.Bold().On(title) + strings.Repeat(" ", space) + a.st.Dim().On(where)
}

// lines is the whole review at a width.
func (r *review) lines(a *App, w int) []string {
	st := a.st
	room := min(w-4, 96)
	lines := []string{r.state(a, w), ""}

	row := func(name string, findings []intent.Finding) {
		if len(findings) == 0 {
			lines = append(lines, "  "+st.OK().On(ui.GlyphPass)+" "+name)
			return
		}
		lines = append(lines, "  "+st.Bad().On(ui.GlyphFail)+" "+st.Bold().On(name))
		for _, f := range findings {
			for _, line := range ui.Wrap(f.Message, room-4) {
				lines = append(lines, "      "+line)
			}
		}
	}
	about := func(section string) []intent.Finding {
		var out []intent.Finding
		for _, f := range r.findings {
			if f.Section == section {
				out = append(out, f)
			}
		}
		return out
	}
	row("Title and author", about(""))
	for _, s := range intent.Sections {
		row(s.Name, about(s.Name))
	}
	lines = append(lines, "")

	switch n := len(r.findings); {
	case n > 0:
		lines = append(lines, "  "+st.Bad().On(ui.GlyphFail+" the rules have "+ui.Count(n, "finding"))+st.Dim().On(" · e to write what is missing"))
	case r.busy():
		lines = append(lines, "  "+st.OK().On(ui.GlyphPass+" meets the rules of an intent"), r.line(a))
	case r.verdict == nil:
		lines = append(lines, "  "+st.OK().On(ui.GlyphPass+" meets the rules of an intent"))
		for _, line := range ui.Wrap("r asks Claude what rules cannot see: is the problem a problem and not a solution, can the outcome be observed.", room-2) {
			lines = append(lines, st.Dim().On("    "+line))
		}
	default:
		lines = append(lines, "  "+st.OK().On(ui.GlyphPass+" meets the rules of an intent"))
		if v := r.verdict; v.Score >= intent.PassScore {
			lines = append(lines, "  "+st.OK().On(fmt.Sprintf("%s Claude scores it %.2f: good to build from", ui.GlyphPass, v.Score)))
		} else {
			lines = append(lines, "  "+st.Warn().On(fmt.Sprintf("%s Claude scores it %.2f, below %.2f", ui.GlyphWarn, v.Score, intent.PassScore)))
		}
		for _, f := range r.verdict.Findings {
			for i, line := range ui.Wrap(f.Criterion+": "+f.Message, room-4) {
				lead := "      "
				if i == 0 {
					lead = "    " + st.Warn().On("·") + " "
				}
				lines = append(lines, lead+line)
			}
		}
	}

	lines = append(lines, "", st.Dim().On("  "+ui.Pad("── the intent ", min(room, 60))))
	return append(lines, prose(intent.Clean(r.text), room)...)
}

// prose breaks a text between its words into lines of at most w cells and
// keeps its own line breaks. Like text, it leaves out what a terminal would
// take as a command.
func prose(content string, w int) []string {
	var lines []string
	for _, line := range text(content, 1<<20) {
		wrapped := ui.Wrap(strings.TrimPrefix(line, "  "), w)
		if len(wrapped) == 0 {
			wrapped = []string{""}
		}
		for _, part := range wrapped {
			lines = append(lines, "  "+part)
		}
	}
	return lines
}

func (r *review) view(a *App, w, h int) []string {
	lines := r.lines(a, w)
	r.total = len(lines)
	if r.total <= h {
		r.page, r.top = h, 0
		return lines
	}
	r.page = max(h-1, 1)
	r.top = max(min(r.top, r.total-r.page), 0)
	shown := append([]string(nil), lines[r.top:r.top+r.page]...)
	return append(shown, a.st.Dim().On(fmt.Sprintf("  lines %d to %d of %d", r.top+1, r.top+r.page, r.total)))
}
