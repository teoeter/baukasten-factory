package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"

	"github.com/teoeter/baukasten-factory/internal/intent"
	"github.com/teoeter/baukasten-factory/internal/ui"
)

// wizard takes a person through an intent one section at a time: a title
// first, then each section with its question and an example.
type wizard struct {
	in *intake
	// answers are the title and the text of every section.
	answers []string
	step    int
	area    textarea.Model
}

func newWizard(in *intake, _ *App) *wizard {
	return &wizard{in: in, answers: make([]string, len(intent.Sections)+1), area: newArea("")}
}

func (z *wizard) crumb() string       { return "Wizard" }
func (z *wizard) typing() bool        { return true }
func (z *wizard) command(*App) string { return `factory intent new "<title>"` }
func (z *wizard) enter(*App) tea.Cmd  { return z.area.Focus() }

func (z *wizard) last() bool { return z.step == len(z.answers)-1 }

func (z *wizard) hints(*App) []hint {
	next := "next"
	if z.last() {
		next = "review"
	}
	hints := []hint{{keys: "tab", long: "tab or ctrl+s", what: next}}
	if z.step > 0 {
		hints = append(hints, hint{keys: "shift+tab", what: "back"})
	}
	return append(hints, hint{keys: "ctrl+o", what: "editor"}, hint{keys: "esc", what: "leave"})
}

// doc is the intent as far as it is written.
func (z *wizard) doc(a *App) intent.Doc {
	doc := intent.Doc{Title: strings.TrimSpace(z.answers[0]), Author: a.opts.By, Body: map[string]string{}}
	if doc.Title == "" {
		doc.Title = intent.TitlePlaceholder
	}
	for i, s := range intent.Sections {
		doc.Body[s.Name] = z.answers[i+1]
	}
	return doc
}

// move keeps what is written and shows another step.
func (z *wizard) move(by int) {
	z.answers[z.step] = strings.TrimSpace(z.area.Value())
	z.step = min(max(z.step+by, 0), len(z.answers)-1)
	z.area.SetValue(z.answers[z.step])
}

func (z *wizard) update(a *App, msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case edited:
		if text, ok := msg.text(a, z); ok {
			z.area.SetValue(text)
		}
		return nil

	case tea.PasteMsg:
		var cmd tea.Cmd
		z.area, cmd = z.area.Update(msg)
		return cmd

	case tea.KeyPressMsg:
		switch name := msg.String(); {
		case name == "tab", name == "ctrl+s", name == "enter" && z.step == 0:
			if z.last() {
				z.move(0)
				return a.replace(z.in.review(a, z.doc(a).Markdown(), 0))
			}
			z.move(1)
			return nil
		case name == "shift+tab":
			z.move(-1)
			return nil
		case name == "ctrl+o":
			return editIn(a, z, z.area.Value())
		case name == "esc":
			z.move(0)
			if strings.TrimSpace(strings.Join(z.answers, "")) == "" {
				return a.pop()
			}
			a.confirm("Leave the wizard and drop what you wrote?", a.pop)
			return nil
		}
		var cmd tea.Cmd
		z.area, cmd = z.area.Update(msg)
		return cmd
	}
	return nil
}

func (z *wizard) view(a *App, w, h int) []string {
	st := a.st
	name, question, guide, example := "Title", "What do you call this change?", "A few words that name the change, as the people who asked for it would.", "claims status self-service"
	if z.step > 0 {
		s := intent.Sections[z.step-1]
		name, question, guide, example = s.Name, s.Question, s.Guide, s.Example
	}

	dots := strings.Repeat("●", z.step+1) + strings.Repeat("○", len(z.answers)-z.step-1)
	lines := []string{
		"  " + st.Dim().On(fmt.Sprintf("Step %d of %d · ", z.step+1, len(z.answers))) + st.Bold().On(name) + "  " + st.Accent().On(dots),
		"",
		st.Bold().On("  " + ui.Cut(question, w-2)),
	}
	for _, line := range ui.Wrap(guide, min(w-4, 96)) {
		lines = append(lines, "  "+line)
	}
	lines = append(lines, "")
	for _, line := range ui.Wrap("For example: "+example, min(w-4, 96)) {
		lines = append(lines, st.Dim().On("  "+line))
	}
	lines = append(lines, "")
	room := 2
	if z.step > 0 {
		room = min(h-len(lines), 10)
	}
	return append(lines, areaLines(&z.area, w, room)...)
}
