package tui

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"

	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/teoeter/baukasten-factory/internal/factory"
	"github.com/teoeter/baukasten-factory/internal/ops"
	"github.com/teoeter/baukasten-factory/internal/runner"
	"github.com/teoeter/baukasten-factory/internal/ui"
)

// The fields of the request screen, in the order of the tab key.
const (
	fieldRequest = iota
	fieldFrom
	fieldUntil
	fieldStart
	fieldCount
)

// request is the screen that starts a run: a person writes what the factory
// should build, may narrow the run to a part of the factory, and starts it.
type request struct {
	session   *ops.Session
	budgetUSD float64
	area      textarea.Model
	focus     int
	// steps are the steps of the factory in the order it reaches their
	// gates. from and until are positions in it, counted from one: zero
	// means the run is not narrowed.
	steps       []factory.Address
	from, until int
	problem     string
}

// edited carries back what a person wrote in their editor.
type edited struct {
	path string
	err  error
}

func newRequest(_ *App, session *ops.Session, budgetUSD float64) *request {
	area := textarea.New()
	area.Placeholder = "Customers can cancel an order before it is dispatched."
	area.ShowLineNumbers = false
	area.Prompt = "┃ "
	area.CharLimit = 0
	plain := lipgloss.NewStyle()
	styles := area.Styles()
	styles.Focused = textarea.StyleState{Base: plain, Text: plain, CursorLine: plain, Placeholder: plain.Faint(true), Prompt: plain.Foreground(lipgloss.Cyan), EndOfBuffer: plain, LineNumber: plain.Faint(true), CursorLineNumber: plain.Faint(true), Selection: plain.Reverse(true)}
	styles.Blurred = textarea.StyleState{Base: plain, Text: plain, CursorLine: plain, Placeholder: plain.Faint(true), Prompt: plain.Faint(true), EndOfBuffer: plain, LineNumber: plain.Faint(true), CursorLineNumber: plain.Faint(true), Selection: plain.Reverse(true)}
	styles.Cursor.Blink = false
	area.SetStyles(styles)
	return &request{session: session, budgetUSD: budgetUSD, area: area, steps: session.Factory.Walk()}
}

func (r *request) crumb() string { return "New run" }
func (r *request) typing() bool  { return r.focus == fieldRequest }

func (r *request) enter(*App) tea.Cmd {
	if r.focus == fieldRequest {
		return r.area.Focus()
	}
	return nil
}

// options are how the run is narrowed.
func (r *request) options() runner.Options {
	var opts runner.Options
	if r.from > 0 {
		opts.From = &r.steps[r.from-1]
	}
	if r.until > 0 {
		opts.Until = &r.steps[r.until-1]
	}
	return opts
}

func (r *request) command(*App) string {
	text := oneLine(r.area.Value())
	if text == "" {
		text = "<what to build>"
	}
	command := fmt.Sprintf("factory produce %q", text)
	if opts := r.options(); opts.From != nil {
		command += " --from " + opts.From.String()
	}
	if opts := r.options(); opts.Until != nil {
		command += " --until " + opts.Until.String()
	}
	return command
}

// move puts the keyboard on another field.
func (r *request) move(by int) tea.Cmd {
	r.focus = (r.focus + by + fieldCount) % fieldCount
	if r.focus == fieldRequest {
		return r.area.Focus()
	}
	r.area.Blur()
	return nil
}

func (r *request) update(a *App, msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case edited:
		defer os.Remove(msg.path)
		if msg.err != nil {
			a.fail(fmt.Errorf("the editor ended with an error: %w", msg.err))
			return nil
		}
		content, err := os.ReadFile(msg.path)
		if err != nil {
			a.fail(err)
			return nil
		}
		r.area.SetValue(strings.TrimRight(string(content), "\n"))
		return nil

	case tea.PasteMsg:
		if r.focus == fieldRequest {
			var cmd tea.Cmd
			r.area, cmd = r.area.Update(msg)
			return cmd
		}
		return nil

	case tea.KeyPressMsg:
		r.problem = ""
		name := msg.String()
		switch name {
		case "tab":
			return r.move(1)
		case "shift+tab":
			return r.move(-1)
		case "ctrl+s":
			return r.start(a, false)
		case "ctrl+o":
			return r.edit(a)
		case "esc":
			if strings.TrimSpace(r.area.Value()) == "" {
				return a.pop()
			}
			a.confirm("Drop the request you wrote?", a.pop)
			return nil
		}
		if r.focus == fieldRequest {
			var cmd tea.Cmd
			r.area, cmd = r.area.Update(msg)
			return cmd
		}
		switch name {
		case "up", "k":
			return r.move(-1)
		case "down", "j":
			return r.move(1)
		case "left", "h":
			r.turn(-1)
		case "right", "l", "space":
			r.turn(1)
		case "enter":
			if r.focus == fieldStart {
				return r.start(a, false)
			}
			return r.move(1)
		}
	}
	return nil
}

// turn chooses the step before or after the one a field names.
func (r *request) turn(by int) {
	n := len(r.steps) + 1
	switch r.focus {
	case fieldFrom:
		r.from = (r.from + by + n) % n
	case fieldUntil:
		r.until = (r.until + by + n) % n
	}
}

// start records the run and opens it. A workspace with changes that are
// not committed asks first.
func (r *request) start(a *App, allowDirty bool) tea.Cmd {
	if strings.TrimSpace(r.area.Value()) == "" {
		r.problem = "Write what the factory should build."
		return r.move(fieldRequest - r.focus)
	}
	if r.from > 0 && r.until > 0 && r.until < r.from {
		r.problem = fmt.Sprintf("The run would stop at %s before it starts at %s.", r.steps[r.until-1], r.steps[r.from-1])
		return nil
	}
	run, err := r.session.Start(r.area.Value(), allowDirty, a.now())
	var dirty *ops.DirtyError
	switch {
	case errors.As(err, &dirty):
		verb := "has"
		if len(dirty.Changed) > 1 {
			verb = "have"
		}
		a.confirm(fmt.Sprintf("%s %s changes that are not committed, for example %s. The run could not tell its own changes from these. Start anyway?",
			ui.Count(len(dirty.Changed), "file"), verb, dirty.Changed[0]), func() tea.Cmd { return r.start(a, true) })
		return nil
	case err != nil:
		a.fail(err)
		return nil
	}
	return a.replace(startRun(r.session, run, r.options()))
}

// edit opens the request in the editor of the person.
func (r *request) edit(a *App) tea.Cmd {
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
	_, err = file.WriteString(r.area.Value())
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		a.fail(err)
		return nil
	}
	return tea.ExecProcess(exec.Command(editor[0], append(slices.Clone(editor[1:]), path)...), func(err error) tea.Msg {
		return edited{path: path, err: err}
	})
}

func (r *request) hints(*App) []hint {
	hints := []hint{{keys: "tab", long: "tab or shift+tab", what: "next field"}}
	switch r.focus {
	case fieldFrom, fieldUntil:
		hints = append(hints, hint{keys: "←→", what: "choose the step"})
	case fieldStart:
		hints = append(hints, hint{keys: "enter", what: "start"})
	}
	return append(hints,
		hint{keys: "ctrl+s", what: "start"},
		hint{keys: "ctrl+o", what: "editor"},
		hint{keys: "esc", what: "back"},
	)
}

func (r *request) view(a *App, w, h int) []string {
	st := a.st
	// The request gets the lines that the rest of the screen leaves.
	r.area.SetWidth(max(min(w-4, 96), 10))
	r.area.SetHeight(max(min(h-9, 12), 2))

	mark := func(field int) string {
		if r.focus == field {
			return "  " + st.Accent().On(ui.GlyphCursor) + " "
		}
		return "    "
	}
	choice := func(field, at int, none string) string {
		value := none
		if at > 0 {
			value = r.steps[at-1].String()
		}
		label := map[int]string{fieldFrom: "Start at    ", fieldUntil: "Stop after  "}[field]
		if r.focus == field {
			return mark(field) + st.Bold().On(label) + value + st.Dim().On("   ← → to choose")
		}
		return mark(field) + label + st.Dim().On(value)
	}

	lines := []string{st.Bold().On("  What should the factory build?")}
	for _, line := range strings.Split(r.area.View(), "\n") {
		lines = append(lines, "  "+line)
	}
	lines = append(lines, "", choice(fieldFrom, r.from, "the first step"), choice(fieldUntil, r.until, "the last step"), "")

	budget := "no budget limit"
	if r.budgetUSD > 0 {
		budget = "budget " + ui.Money(r.budgetUSD)
	}
	takes := fmt.Sprintf("%s · %s · the agents use your Claude account", ui.Count(len(r.steps), "step"), budget)
	button := "[ Start the run ]"
	if r.focus == fieldStart {
		button = st.Bold().On(button)
	}
	lines = append(lines, mark(fieldStart)+button+st.Dim().On(ui.Cut("   "+takes, max(w-22, 0))))
	if r.problem != "" {
		lines = append(lines, "", st.Bad().On("  "+ui.Cut(r.problem, w-2)))
	}
	return lines
}
