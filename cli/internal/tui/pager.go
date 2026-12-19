package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/teoeter/baukasten-factory/cli/internal/ui"
)

// pager shows a text that can be longer than the screen: the detail of a
// step, the result of a gate, a file.
type pager struct {
	title string
	// lines gives the text at a width. It is asked each time the screen is
	// painted, so that the detail of a step follows the run.
	lines func(a *App, w int) []string
	// pipeline is the command a pipeline would use to get the same.
	pipeline string

	top int
	// page and total are what the last painting showed, for the keys that
	// move by a page or to the end.
	page, total int
}

func (p *pager) crumb() string       { return p.title }
func (p *pager) enter(*App) tea.Cmd  { return nil }
func (p *pager) typing() bool        { return false }
func (p *pager) command(*App) string { return p.pipeline }
func (p *pager) hints(*App) []hint {
	return []hint{
		{keys: "↑↓", long: "↑↓ or j k", what: "scroll"},
		{keys: "pgup pgdn", long: "pgup pgdn or space", what: "scroll by a page", quiet: true},
		{keys: "g G", what: "go to the start or the end", quiet: true},
		{keys: "esc", what: "back"},
	}
}

func (p *pager) update(a *App, msg tea.Msg) tea.Cmd {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	last := max(p.total-p.page, 0)
	switch key.String() {
	case "up", "k":
		p.top--
	case "down", "j":
		p.top++
	case "pgup", "b":
		p.top -= p.page
	case "pgdown", "space", "f":
		p.top += p.page
	case "home", "g":
		p.top = 0
	case "end", "G":
		p.top = last
	case "esc", "left", "h", "backspace":
		return a.pop()
	}
	p.top = max(min(p.top, last), 0)
	return nil
}

func (p *pager) view(a *App, w, h int) []string {
	lines := p.lines(a, w)
	p.total = len(lines)
	if p.total <= h {
		p.page, p.top = h, 0
		return lines
	}
	// The last line says where in the text the screen is.
	p.page = max(h-1, 1)
	p.top = max(min(p.top, p.total-p.page), 0)
	shown := append([]string(nil), lines[p.top:p.top+p.page]...)
	return append(shown, a.st.Dim().On(fmt.Sprintf("  lines %d to %d of %d", p.top+1, p.top+p.page, p.total)))
}

// picker is a list of names to choose one from.
type picker struct {
	title string
	items []string
	open  func(a *App, item string) tea.Cmd

	cursor int
}

func (p *picker) crumb() string       { return p.title }
func (p *picker) enter(*App) tea.Cmd  { return nil }
func (p *picker) typing() bool        { return false }
func (p *picker) command(*App) string { return "" }
func (p *picker) hints(*App) []hint {
	return []hint{
		{keys: "↑↓", long: "↑↓ or j k", what: "move"},
		{keys: "enter", what: "read"},
		{keys: "esc", what: "back"},
	}
}

func (p *picker) update(a *App, msg tea.Msg) tea.Cmd {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	switch key.String() {
	case "up", "k":
		p.cursor = max(p.cursor-1, 0)
	case "down", "j":
		p.cursor = min(p.cursor+1, len(p.items)-1)
	case "home", "g":
		p.cursor = 0
	case "end", "G":
		p.cursor = len(p.items) - 1
	case "enter", "right", "l":
		if p.cursor < len(p.items) {
			return p.open(a, p.items[p.cursor])
		}
	case "esc", "left", "h", "backspace":
		return a.pop()
	}
	return nil
}

func (p *picker) view(a *App, w, h int) []string {
	var lines []string
	from, to := window(len(p.items), p.cursor, h)
	for i := from; i < to; i++ {
		lead, name := "    ", ui.CutLeft(p.items[i], w-4)
		if i == p.cursor {
			lead, name = "  "+a.st.Accent().On(ui.GlyphCursor)+" ", a.st.Bold().On(name)
		}
		lines = append(lines, lead+name)
	}
	return lines
}

// window is the part of a list of n lines that a screen of h lines shows,
// so that the line of the cursor is in it.
func window(n, cursor, h int) (from, to int) {
	if h <= 0 {
		return 0, 0
	}
	if n <= h {
		return 0, n
	}
	from = max(min(cursor-h/2, n-h), 0)
	return from, from + h
}

// text breaks a text into lines of at most w cells and keeps its own line
// breaks, as for a file. What a terminal would take as a command is left
// out: a file must not be able to change the screen.
func text(content string, w int) []string {
	room := max(w-2, 1)
	var lines []string
	for _, line := range strings.Split(strings.TrimRight(ansi.Strip(content), "\n"), "\n") {
		line = strings.Map(func(r rune) rune {
			if r < 0x20 || r == 0x7f {
				return -1
			}
			return r
		}, strings.ReplaceAll(line, "\t", "    "))
		for ui.Width(line) > room {
			head := ansi.Truncate(line, room, "")
			if head == "" {
				break
			}
			lines = append(lines, "  "+head)
			line = strings.TrimPrefix(line, head)
		}
		lines = append(lines, "  "+line)
	}
	return lines
}

// field builds a text field of one line. Its cursor does not blink: a
// screen that changes only when something happens is easier to read and to
// test.
func field(a *App, prompt, placeholder string) textinput.Model {
	input := textinput.New()
	input.Prompt = prompt
	input.Placeholder = placeholder
	plain := lipgloss.NewStyle()
	styles := input.Styles()
	styles.Focused = textinput.StyleState{Text: plain, Placeholder: plain.Faint(true), Suggestion: plain.Faint(true), Prompt: plain.Foreground(lipgloss.Cyan)}
	styles.Blurred = textinput.StyleState{Text: plain, Placeholder: plain.Faint(true), Suggestion: plain.Faint(true), Prompt: plain.Faint(true)}
	styles.Cursor.Blink = false
	input.SetStyles(styles)
	return input
}
