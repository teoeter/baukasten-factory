package tui

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/teoeter/baukasten-factory/internal/intent"
	"github.com/teoeter/baukasten-factory/internal/ops"
	"github.com/teoeter/baukasten-factory/internal/ui"
)

// way is one way to say what the factory should build.
type way struct {
	name string
	what string
	// more says what happens and what it costs, for the way the cursor is on.
	more string
	// pipeline is the command a pipeline would use in its place.
	pipeline string
	open     func(a *App) tea.Cmd
}

// intake is the first screen of a new run: a person chooses how to give the
// intent. Every way but the last ends on the review of an intent.
type intake struct {
	session   *ops.Session
	budgetUSD float64
	ways      []way
	cursor    int
}

func newIntake(session *ops.Session, budgetUSD float64) *intake {
	in := &intake{session: session, budgetUSD: budgetUSD}
	in.ways = []way{
		{
			name:     "Write or paste",
			what:     "the template of an intent, with a line of guidance per section",
			more:     "You get the five headings with a line of guidance under each. Write below them, or paste an intent you have: it takes the place of the template. ctrl+o opens your editor. This costs nothing.",
			pipeline: `factory intent new "<title>"`,
			open:     func(a *App) tea.Cmd { return a.push(in.write(a)) },
		},
		{
			name:     "From a ticket",
			what:     "paste a Jira ticket · Claude sorts it and shows what it lacks",
			more:     "Paste the ticket as it is: title, description, acceptance criteria, comments. Claude sorts it into the five sections and makes nothing up, so the review shows what the ticket does not say. One call on your Claude account, a few cents.",
			pipeline: "factory intent draft <file with the ticket>",
			open:     func(a *App) tea.Cmd { return a.push(in.ticket()) },
		},
		{
			name:     "Wizard",
			what:     "one section at a time, each with a question and an example",
			more:     "Six short steps: a title and the five sections. Each asks one question and shows how an answer could read. This costs nothing.",
			pipeline: `factory intent new "<title>"`,
			open:     func(a *App) tea.Cmd { return a.push(newWizard(in, a)) },
		},
		{
			name: "Grill me",
			what: "Claude asks one question at a time until the intent is clear",
			more: fmt.Sprintf("Say in a sentence what you want. Claude then asks what an analyst would ask, one question at a time, and suggests an answer to each. Stop when you like and get the intent from what was said. One call per question on your Claude account, at most %d.", intent.MaxQuestions),
			open: func(a *App) tea.Cmd { return a.push(newGrill(in)) },
		},
		{
			name:     "Just a sentence",
			what:     "a short request without an intent, for a small change",
			more:     "For a change that needs no explaining. The factory gets your sentence as it is, and nothing is saved below intents/.",
			pipeline: `factory produce "<what to build>"`,
			open:     func(a *App) tea.Cmd { return a.push(newRequest(a, in.session, in.budgetUSD)) },
		},
	}
	return in
}

func (in *intake) crumb() string      { return "New run" }
func (in *intake) enter(*App) tea.Cmd { return nil }
func (in *intake) typing() bool       { return false }

func (in *intake) command(*App) string { return in.ways[in.cursor].pipeline }

func (in *intake) hints(*App) []hint {
	return []hint{
		{keys: "↑↓", long: "↑↓ or j k", what: "move"},
		{keys: "enter", long: fmt.Sprintf("enter or 1 to %d", len(in.ways)), what: "choose"},
		{keys: "esc", what: "back"},
	}
}

func (in *intake) update(a *App, msg tea.Msg) tea.Cmd {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	switch name := key.String(); name {
	case "up", "k":
		in.cursor = max(in.cursor-1, 0)
	case "down", "j":
		in.cursor = min(in.cursor+1, len(in.ways)-1)
	case "home", "g":
		in.cursor = 0
	case "end", "G":
		in.cursor = len(in.ways) - 1
	case "enter", "right", "l":
		return in.ways[in.cursor].open(a)
	case "esc", "left", "h", "backspace":
		return a.pop()
	default:
		if len(name) == 1 && name[0] >= '1' && int(name[0]-'1') < len(in.ways) {
			in.cursor = int(name[0] - '1')
			return in.ways[in.cursor].open(a)
		}
	}
	return nil
}

func (in *intake) view(a *App, w, h int) []string {
	st := a.st
	names := 0
	for _, way := range in.ways {
		names = max(names, ui.Width(way.name))
	}
	lines := []string{st.Bold().On("  How do you want to say what the factory should build?"), ""}
	for i, way := range in.ways {
		lead, name := "    ", ui.Pad(way.name, names)
		if i == in.cursor {
			lead, name = "  "+st.Accent().On(ui.GlyphCursor)+" ", st.Bold().On(name)
		}
		lines = append(lines, lead+st.Dim().On(fmt.Sprintf("%d  ", i+1))+name+"   "+st.Dim().On(ui.Cut(way.what, max(w-names-11, 0))))
	}
	lines = append(lines, "")
	for _, line := range ui.Wrap(in.ways[in.cursor].more, min(w-4, 96)) {
		lines = append(lines, "  "+line)
	}

	about := []string{""}
	about = append(about, st.Bold().On("  What an intent is"))
	var names5 []string
	for _, s := range intent.Sections {
		names5 = append(names5, s.Name)
	}
	prose := "An intent says what should change and why, before anyone decides how. It has five sections: " +
		strings.Join(names5, ", ") + ". You own it: it is saved below " + intent.Dir +
		"/, no agent may change it, and the first step of the factory writes the specification from it."
	for _, line := range ui.Wrap(prose, min(w-4, 96)) {
		about = append(about, st.Dim().On("  "+line))
	}
	// On a low terminal the menu matters more than the explanation, and
	// both more than an empty line.
	switch {
	case len(lines)+len(about) <= h:
		lines = append(lines, about...)
	case len(lines) > h:
		lines = append(lines[:1], lines[2:]...)
	}
	return lines
}

// dim is a text as the faint lines of a screen.
func dim(a *App, text string, w int) []string {
	var lines []string
	for _, line := range ui.Wrap(text, min(w-4, 96)) {
		lines = append(lines, a.st.Dim().On("  "+line))
	}
	return lines
}

// write is the screen that opens the template for a person to fill in.
func (in *intake) write(a *App) *compose {
	c := newCompose("Write", intent.Template(a.opts.By))
	c.placeholder = true
	c.verb = "review"
	c.goTo(1)
	c.lead = func(a *App, w int) []string {
		return dim(a, "Write below each heading, or paste an intent you have. The lines in <!-- --> are guidance and are not saved.", w)
	}
	c.send = func(a *App, c *compose, text string) tea.Cmd {
		return a.replace(in.review(a, text, 0))
	}
	return c
}

// ticket is the screen that takes a ticket and has Claude sort it into an
// intent.
func (in *intake) ticket() *compose {
	c := newCompose("Ticket", "")
	c.area.Placeholder = "SHOP-412 Cancel an order\nAs a customer I want to cancel my order, so that …"
	c.verb = "sort into an intent"
	c.pipeline = "factory intent draft <file with the ticket>"
	c.lead = func(a *App, w int) []string {
		return dim(a, "Paste the ticket as it is: title, description, acceptance criteria, comments. Claude sorts it into the five sections of an intent and makes nothing up, so the review shows what the ticket does not say.", w)
	}
	c.send = func(a *App, c *compose, text string) tea.Cmd {
		if strings.TrimSpace(text) == "" {
			c.problem = "Paste the ticket first."
			return nil
		}
		a.confirm("Send this text to Claude? One call on your Claude account, a few cents.", func() tea.Cmd {
			return c.ask(a, "Claude sorts the ticket into an intent", func(ctx context.Context) (any, error) {
				return a.opts.Engine.Draft(ctx, text)
			})
		})
		return nil
	}
	c.got = func(a *App, c *compose, got answered) tea.Cmd {
		if got.err != nil {
			a.fail(got.err)
			return nil
		}
		draft := got.value.(intent.Draft)
		draft.Doc.Author = a.opts.By
		return a.replace(in.review(a, draft.Doc.Markdown(), draft.CostUSD))
	}
	return c
}

// review opens the review of an intent.
func (in *intake) review(a *App, text string, spentUSD float64) *review {
	r := &review{in: in, spentUSD: spentUSD}
	r.set(text)
	return r
}
