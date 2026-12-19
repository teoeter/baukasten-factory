package tui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/teoeter/baukasten-factory/cli/internal/ui"
)

// call is one question to Claude that a screen waits for. A screen that
// asks Claude has one, and is a worker through it: the workbench does not
// close while Claude is asked, and a person can cancel the question.
type call struct {
	what   string
	since  time.Time
	cancel context.CancelFunc
	// token tells the answer of this question from the answer of one that
	// was cancelled before.
	token *int
}

// answered carries back what Claude said.
type answered struct {
	token *int
	value any
	err   error
}

// ask starts a question. what says what Claude does, for the line that
// shows it.
func (c *call) ask(a *App, what string, work func(ctx context.Context) (any, error)) tea.Cmd {
	c.halt()
	ctx, cancel := context.WithCancel(context.Background())
	token := new(int)
	c.what, c.since, c.cancel, c.token = what, a.now(), cancel, token
	return func() tea.Msg {
		value, err := work(ctx)
		return answered{token: token, value: value, err: err}
	}
}

func (c *call) busy() bool { return c.cancel != nil }

// halt cancels the question. Its answer is not waited for.
func (c *call) halt() {
	if c.cancel != nil {
		c.cancel()
	}
	c.cancel, c.token = nil, nil
}

// answer reports whether a message is the answer to the question that is
// open, and closes the question if so.
func (c *call) answer(msg tea.Msg) (answered, bool) {
	got, ok := msg.(answered)
	if !ok || c.token == nil || got.token != c.token {
		return answered{}, false
	}
	c.cancel()
	c.cancel, c.token = nil, nil
	return got, true
}

// line says what Claude does and for how long.
func (c *call) line(a *App) string {
	waited := a.now().Sub(c.since).Round(time.Second)
	return "  " + a.st.Accent().On(ui.Spinner(a.now())+" "+c.what) + a.st.Dim().On(fmt.Sprintf(" · %s · esc cancels", ui.Clock(waited)))
}

// cancelled says an error is only that the person cancelled the question.
func cancelled(err error) bool { return errors.Is(err, context.Canceled) }

// newArea builds a text field of several lines. Its cursor does not blink:
// a screen that changes only when something happens is easier to read and
// to test.
func newArea(placeholder string) textarea.Model {
	area := textarea.New()
	area.Placeholder = placeholder
	area.ShowLineNumbers = false
	area.Prompt = "┃ "
	area.CharLimit = 0
	plain := lipgloss.NewStyle()
	styles := area.Styles()
	styles.Focused = textarea.StyleState{Base: plain, Text: plain, CursorLine: plain, Placeholder: plain.Faint(true), Prompt: plain.Foreground(lipgloss.Cyan), EndOfBuffer: plain, LineNumber: plain.Faint(true), CursorLineNumber: plain.Faint(true), Selection: plain.Reverse(true)}
	styles.Blurred = textarea.StyleState{Base: plain, Text: plain, CursorLine: plain, Placeholder: plain.Faint(true), Prompt: plain.Faint(true), EndOfBuffer: plain, LineNumber: plain.Faint(true), CursorLineNumber: plain.Faint(true), Selection: plain.Reverse(true)}
	styles.Cursor.Blink = false
	area.SetStyles(styles)
	return area
}

// areaLines are the lines of a text field of this size, indented as the
// rest of a screen.
func areaLines(area *textarea.Model, w, h int) []string {
	area.SetWidth(max(min(w-4, 96), 10))
	area.SetHeight(max(h, 2))
	var lines []string
	for _, line := range strings.Split(area.View(), "\n") {
		lines = append(lines, "  "+line)
	}
	return lines
}

// edited carries back what a person wrote in their editor, to the screen
// that opened it.
type edited struct {
	to   screen
	path string
	err  error
}

// editIn opens a text in the editor of the person. What they wrote comes
// back to the screen as an edited message.
func editIn(a *App, to screen, text string) tea.Cmd {
	editor := strings.Fields(a.opts.Getenv("VISUAL"))
	if len(editor) == 0 {
		editor = strings.Fields(a.opts.Getenv("EDITOR"))
	}
	if len(editor) == 0 {
		a.say("Set EDITOR to write the request in your editor.")
		return nil
	}
	file, err := os.CreateTemp("", "factory-request-*.md")
	if err != nil {
		a.fail(err)
		return nil
	}
	path := file.Name()
	_, err = file.WriteString(text)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		a.fail(err)
		return nil
	}
	return tea.ExecProcess(exec.Command(editor[0], append(slices.Clone(editor[1:]), path)...), func(err error) tea.Msg {
		return edited{to: to, path: path, err: err}
	})
}

// text reads what the editor left, and removes its file. It reports false
// when the message is for another screen or the editor failed.
func (e edited) text(a *App, to screen) (string, bool) {
	if e.to != to {
		return "", false
	}
	defer os.Remove(e.path)
	if e.err != nil {
		a.fail(fmt.Errorf("the editor ended with an error: %w", e.err))
		return "", false
	}
	content, err := os.ReadFile(e.path)
	if err != nil {
		a.fail(err)
		return "", false
	}
	return strings.TrimRight(string(content), "\n"), true
}
