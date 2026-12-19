package tui

import (
	"strings"

	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"

	"github.com/teoeter/baukasten-factory/cli/internal/ui"
)

// compose is a screen with one large text field: a person writes or pastes
// a text and sends it on.
type compose struct {
	title string
	// lead are the instructions above the field.
	lead func(a *App, w int) []string
	area textarea.Model
	// opened is the text the field opened with.
	opened string
	// placeholder says the text the field opened with is a template: a
	// document that is pasted while nothing was written takes its place.
	placeholder bool
	// verb names what ctrl+s does, for the keys.
	verb string
	// send takes the text on. got hears the answer when send asked Claude.
	send     func(a *App, c *compose, text string) tea.Cmd
	got      func(a *App, c *compose, got answered) tea.Cmd
	pipeline string
	problem  string
	call
}

func newCompose(title, text string) *compose {
	c := &compose{title: title, opened: text, area: newArea("")}
	c.area.SetValue(text)
	c.area.MoveToBegin()
	return c
}

// goTo puts the cursor at the end of a line of the text, counted from one.
func (c *compose) goTo(line int) {
	c.area.MoveToBegin()
	row := min(line, c.area.LineCount()) - 1
	// A line that is broken on the screen takes one step per part.
	for steps := c.area.Length() + c.area.LineCount(); c.area.Line() < row && steps > 0; steps-- {
		c.area.CursorDown()
	}
	c.area.CursorEnd()
}

func (c *compose) crumb() string       { return c.title }
func (c *compose) typing() bool        { return true }
func (c *compose) command(*App) string { return c.pipeline }
func (c *compose) enter(*App) tea.Cmd  { return c.area.Focus() }

func (c *compose) hints(*App) []hint {
	if c.busy() {
		return []hint{{keys: "esc", what: "cancel"}}
	}
	return []hint{
		{keys: "ctrl+s", what: c.verb},
		{keys: "ctrl+o", what: "editor"},
		{keys: "esc", what: "back"},
	}
}

func (c *compose) update(a *App, msg tea.Msg) tea.Cmd {
	if got, ok := c.answer(msg); ok {
		if cancelled(got.err) {
			return nil
		}
		return c.got(a, c, got)
	}
	switch msg := msg.(type) {
	case edited:
		if text, ok := msg.text(a, c); ok {
			c.area.SetValue(text)
		}
		return nil

	case tea.PasteMsg:
		if c.busy() {
			return nil
		}
		// A whole document takes the place of a template nobody wrote in.
		if c.placeholder && c.area.Value() == c.opened && strings.HasPrefix(strings.TrimSpace(msg.Content), "#") {
			c.area.SetValue(strings.TrimRight(msg.Content, "\n"))
			return nil
		}
		var cmd tea.Cmd
		c.area, cmd = c.area.Update(msg)
		return cmd

	case tea.KeyPressMsg:
		c.problem = ""
		name := msg.String()
		if c.busy() {
			if name == "esc" {
				c.halt()
				a.say("Cancelled. Your text is still here.")
			}
			return nil
		}
		switch name {
		case "ctrl+s":
			return c.send(a, c, c.area.Value())
		case "ctrl+o":
			return editIn(a, c, c.area.Value())
		case "esc":
			if text := c.area.Value(); strings.TrimSpace(text) == "" || text == c.opened {
				return a.pop()
			}
			a.confirm("Drop what you wrote?", a.pop)
			return nil
		}
		var cmd tea.Cmd
		c.area, cmd = c.area.Update(msg)
		return cmd
	}
	return nil
}

func (c *compose) view(a *App, w, h int) []string {
	var lines []string
	if c.lead != nil {
		lines = append(c.lead(a, w), "")
	}
	// The field takes what the instructions and the line below it leave.
	lines = append(lines, areaLines(&c.area, w, h-len(lines)-2)...)
	switch {
	case c.busy():
		lines = append(lines, "", c.line(a))
	case c.problem != "":
		lines = append(lines, "", a.st.Bad().On("  "+ui.Cut(c.problem, w-2)))
	}
	return lines
}
