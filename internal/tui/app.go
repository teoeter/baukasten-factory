// Package tui is the workbench: the factory as a full-screen program for a
// person at a terminal. It has a home screen with a menu and one screen for
// each thing a person does with the factory: start a run, watch it, decide
// an approval, read the findings of a gate, look at earlier runs, and see
// what each package adds to each step.
//
// The workbench does nothing that the command line cannot do. Both call
// package ops, and every screen can show the command a pipeline would use.
package tui

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/teoeter/baukasten-factory/internal/ops"
	"github.com/teoeter/baukasten-factory/internal/ui"
)

// Options say which workspace the workbench opens and what does the work.
type Options struct {
	// Workspace is the project root. FactoryFile and RunnerFile override
	// where the factory definition and the runner settings are read from,
	// as the flags of the command line do.
	Workspace   string
	FactoryFile string
	RunnerFile  string
	// Engine is the backends of the runs.
	Engine ops.Engine
	// By names the person who decides approvals.
	By string
	// Styles colours the screens.
	Styles ui.Styles
	// Now is the clock. Nil means the clock of the machine.
	Now func() time.Time
	// Tick is how often the screen is painted anew while something works.
	// Zero means it is painted only when something happens.
	Tick time.Duration
	// Getenv reads the environment, for the editor and the pager of the
	// person. Nil means the environment of the process.
	Getenv func(string) string
}

// The smallest terminal the workbench shows itself in.
const (
	minWidth  = 40
	minHeight = 12
)

// hint is one key of a screen and what it does.
type hint struct {
	// keys is how the footer names the key, and long how the help does
	// when it names more ways to press it.
	keys string
	long string
	what string
	// quiet keeps the hint out of the footer: it is in the help only.
	quiet bool
}

// screen is one screen of the workbench.
type screen interface {
	// crumb names the screen in the header.
	crumb() string
	// enter is called when the screen comes to the top: when it is opened,
	// and again when the screen above it closed.
	enter(a *App) tea.Cmd
	// update takes a key when the screen is on top, and every other message
	// wherever the screen is: what a screen started reports back to it also
	// while another screen is shown.
	update(a *App, msg tea.Msg) tea.Cmd
	// view is the lines of the screen, at most h of them and none wider
	// than w.
	view(a *App, w, h int) []string
	// hints are the keys that do something now.
	hints(a *App) []hint
	// command is what a pipeline would run to do what the screen does.
	command(a *App) string
	// typing says a text field has the keyboard: letters are text, not keys.
	typing() bool
}

// worker is a screen that can have work going on: a run, or a gate.
type worker interface {
	// busy says work is going on.
	busy() bool
	// halt asks the work to stop. The screen reports when it has.
	halt()
}

// question is something the workbench asks before it does what cannot be
// taken back, or what costs money.
type question struct {
	text string
	yes  func() tea.Cmd
	// quit says the question was asked because the person wants to leave:
	// asking to leave again answers it.
	quit bool
}

// App is the workbench as a Bubble Tea program.
type App struct {
	opts  Options
	st    ui.Styles
	stack []screen

	width, height int
	help          bool
	showCommand   bool
	ask           *question
	note          string
	noteBad       bool
	quitting      bool
	ticking       bool
	farewell      string
}

// New builds the workbench. It opens on the home screen.
func New(opts Options) *App {
	if opts.Getenv == nil {
		opts.Getenv = os.Getenv
	}
	a := &App{opts: opts, st: opts.Styles}
	a.stack = []screen{&home{}}
	return a
}

// Farewell is what stays in the terminal when the workbench closed: how the
// run that a person last worked with stands, and the command that continues
// it. It is empty when there was no such run.
func (a *App) Farewell() string { return a.farewell }

func (a *App) now() time.Time {
	if a.opts.Now != nil {
		return a.opts.Now()
	}
	return time.Now()
}

func (a *App) top() screen { return a.stack[len(a.stack)-1] }

// push opens a screen above the others.
func (a *App) push(s screen) tea.Cmd {
	a.stack = append(a.stack, s)
	return s.enter(a)
}

// pop closes the screen on top. The home screen stays.
func (a *App) pop() tea.Cmd {
	if len(a.stack) == 1 {
		return nil
	}
	a.stack = a.stack[:len(a.stack)-1]
	return a.top().enter(a)
}

// replace puts a screen in the place of the one on top.
func (a *App) replace(s screen) tea.Cmd {
	a.stack[len(a.stack)-1] = s
	return s.enter(a)
}

// reset closes every screen above the home screen and opens one in their
// place: a run that was started has nothing to go back to but home.
func (a *App) reset(s screen) tea.Cmd {
	a.stack = a.stack[:1]
	return a.push(s)
}

// say shows a line above the footer until the next key.
func (a *App) say(text string) { a.note, a.noteBad = text, false }

// fail shows what went wrong above the footer until the next key.
func (a *App) fail(err error) { a.note, a.noteBad = err.Error(), true }

// confirm asks a question. yes runs when the person answers y.
func (a *App) confirm(text string, yes func() tea.Cmd) {
	a.ask = &question{text: text, yes: yes}
}

// busy says a screen has work going on.
func (a *App) busy() bool {
	for _, s := range a.stack {
		if w, ok := s.(worker); ok && w.busy() {
			return true
		}
	}
	return false
}

type tickMsg struct{}

// Shutdown asks the workbench to close at once, as a signal from outside
// does. Work that goes on is stopped first, so that its record says where
// it stands.
type Shutdown struct{}

// tick keeps the clocks and the spinners moving while something works.
func (a *App) tick() tea.Cmd {
	if a.opts.Tick <= 0 || a.ticking || !a.busy() {
		return nil
	}
	a.ticking = true
	return tea.Tick(a.opts.Tick, func(time.Time) tea.Msg { return tickMsg{} })
}

func (a *App) Init() tea.Cmd { return a.top().enter(a) }

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width, a.height = msg.Width, msg.Height

	case tickMsg:
		a.ticking = false

	case Shutdown:
		a.ask = nil
		a.stop()

	case tea.KeyPressMsg:
		cmd = a.key(msg)

	case tea.PasteMsg:
		if a.ask == nil && !a.help {
			cmd = a.top().update(a, msg)
		}

	default:
		var cmds []tea.Cmd
		for _, s := range append([]screen(nil), a.stack...) {
			cmds = append(cmds, s.update(a, msg))
		}
		cmd = tea.Batch(cmds...)
	}

	if a.quitting && !a.busy() {
		return a, tea.Quit
	}
	return a, tea.Batch(cmd, a.tick())
}

// key takes a key: an answer to a question, a key of the workbench, or a
// key of the screen on top.
func (a *App) key(msg tea.KeyPressMsg) tea.Cmd {
	name := msg.String()
	if a.quitting {
		return nil
	}
	if a.ask != nil {
		ask := a.ask
		switch {
		case name == "y", name == "ctrl+c" && ask.quit:
			a.ask = nil
			return ask.yes()
		case name == "n", name == "esc", name == "enter", name == "q", name == "ctrl+c":
			a.ask = nil
		}
		return nil
	}
	if a.help {
		a.help = false
		return nil
	}
	a.note = ""

	if name == "ctrl+c" {
		return a.leave()
	}
	if !a.top().typing() {
		switch name {
		case "?":
			a.help = true
			return nil
		case "q":
			return a.leave()
		case "c":
			a.showCommand = !a.showCommand
			return nil
		}
	}
	return a.top().update(a, msg)
}

// leave closes the workbench. Work that goes on is stopped first, and only
// when the person says so.
func (a *App) leave() tea.Cmd {
	if !a.busy() {
		return tea.Quit
	}
	a.ask = &question{
		text: "Work is going on. Stop it and quit? A run can be continued later.",
		quit: true,
		yes: func() tea.Cmd {
			a.stop()
			return nil
		},
	}
	return nil
}

// stop asks all work to stop. The workbench closes when it has.
func (a *App) stop() {
	a.quitting = true
	for _, s := range a.stack {
		if w, ok := s.(worker); ok && w.busy() {
			w.halt()
		}
	}
}

// Run shows the workbench in a terminal until the person leaves it. It
// returns what the workbench has to say when it closed: see Farewell.
func Run(opts Options, in io.Reader, out io.Writer) (string, error) {
	app := New(opts)
	// The workbench takes the signals itself: a run must be stopped, and
	// its record written, before the program ends.
	program := tea.NewProgram(app, tea.WithInput(in), tea.WithOutput(out), tea.WithoutSignalHandler())
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	go func() {
		if _, ok := <-signals; ok {
			program.Send(Shutdown{})
		}
	}()
	_, err := program.Run()
	signal.Stop(signals)
	close(signals)
	return app.Farewell(), err
}

func (a *App) View() tea.View {
	v := tea.NewView(a.render())
	v.AltScreen = true
	v.WindowTitle = "factory"
	return v
}

// render is the screen as text: a header, the screen on top, a line for
// what the workbench has to say, and the keys.
func (a *App) render() string {
	w, h := a.width, a.height
	if w <= 0 || h <= 0 {
		return ""
	}
	if w < minWidth || h < minHeight {
		lines := []string{"", a.st.Warn().On("  " + ui.Cut("The terminal is too small.", w-2)), "  " + ui.Cut("Make it at least 40 × 12.", w-2)}
		return frame(lines, w, h)
	}

	status := a.status(w)
	bodyHeight := h - 3 - len(status)
	var body []string
	if a.help {
		body = a.helpLines(w)
	} else {
		body = a.top().view(a, w, bodyHeight)
	}
	body = frameLines(body, w, bodyHeight)

	lines := []string{a.header(w), ""}
	lines = append(lines, body...)
	lines = append(lines, status...)
	lines = append(lines, a.footer(w))
	return frame(lines, w, h)
}

// frameLines makes lines exactly h lines, none wider than w.
func frameLines(lines []string, w, h int) []string {
	out := make([]string, h)
	for i := range out {
		if i < len(lines) {
			out[i] = fitLine(lines[i], w)
		}
	}
	return out
}

func frame(lines []string, w, h int) string {
	return strings.Join(frameLines(lines, w, h), "\n")
}

// fitLine cuts a line that is wider than w.
func fitLine(line string, w int) string {
	if ui.Width(line) > w {
		return ui.Cut(line, w)
	}
	return line
}

// header names the workbench and the way to the screen on top, with the
// workspace at the right.
func (a *App) header(w int) string {
	var crumbs []string
	for _, s := range a.stack {
		if c := s.crumb(); c != "" {
			crumbs = append(crumbs, c)
		}
	}
	left := "  factory"
	trail := ""
	if len(crumbs) > 0 {
		trail = " › " + strings.Join(crumbs, " › ")
	}
	trail = ui.Cut(trail, w-2-ui.Width(left))
	right := a.place()
	space := w - 2 - ui.Width(left) - ui.Width(trail) - ui.Width(right)
	if space < 2 {
		return a.st.Bold().On(left) + trail
	}
	return a.st.Bold().On(left) + trail + strings.Repeat(" ", space) + a.st.Dim().On(right)
}

// place is the workspace as a person would name it: below the home
// directory with a tilde.
func (a *App) place() string {
	dir, err := filepath.Abs(a.opts.Workspace)
	if err != nil {
		return a.opts.Workspace
	}
	if home := a.opts.Getenv("HOME"); home != "" {
		if rel, err := filepath.Rel(home, dir); err == nil && filepath.IsLocal(rel) {
			return filepath.ToSlash(filepath.Join("~", rel))
		}
	}
	return ui.CutLeft(filepath.ToSlash(dir), 40)
}

// maxStatus is how many lines the workbench takes to ask or to say
// something.
const maxStatus = 3

// status is the lines above the keys: a question, what just happened, or
// the command for a pipeline. It is one line at least, so that the screen
// does not move when the workbench has something to say.
func (a *App) status(w int) []string {
	wrapped := func(lead, text string, p interface{ On(string) string }) []string {
		lines := ui.Wrap(lead+oneLine(text), w-4)
		if len(lines) > maxStatus {
			lines = append(lines[:maxStatus-1], ui.Cut(strings.Join(lines[maxStatus-1:], " "), w-4))
		}
		for i, line := range lines {
			lines[i] = p.On("  " + line)
		}
		return lines
	}
	switch {
	case a.quitting:
		return []string{a.st.Warn().On("  stopping" + ui.Ellipsis)}
	case a.ask != nil:
		return wrapped("? ", a.ask.text, a.st.Warn())
	case a.note != "" && a.noteBad:
		return wrapped(ui.GlyphFail+" ", a.note, a.st.Bad())
	case a.note != "":
		return wrapped("", a.note, a.st.Accent())
	case a.showCommand && !a.help:
		if command := a.top().command(a); command != "" {
			lines := ui.Wrap("pipeline "+command, w-4)
			if len(lines) > maxStatus {
				lines = append(lines[:maxStatus-1], ui.Cut(strings.Join(lines[maxStatus-1:], " "), w-4))
			}
			for i, line := range lines {
				if i == 0 {
					lines[i] = "  " + a.st.Dim().On("pipeline") + strings.TrimPrefix(line, "pipeline")
				} else {
					lines[i] = "  " + line
				}
			}
			return lines
		}
	}
	return []string{""}
}

// footer is the keys that do something now.
func (a *App) footer(w int) string {
	var parts []string
	switch {
	case a.quitting:
	case a.ask != nil:
		parts = []string{"y yes", "n no"}
	case a.help:
		parts = []string{"any key closes the help"}
	default:
		for _, h := range a.top().hints(a) {
			if !h.quiet {
				parts = append(parts, h.keys+" "+h.what)
			}
		}
		if a.top().typing() {
			parts = append(parts, "ctrl+c quit")
		} else {
			parts = append(parts, "? help", "q quit")
		}
	}
	return a.st.Dim().On("  " + ui.Cut(strings.Join(parts, " · "), w-2))
}

// helpLines lists every key of the screen on top and of the workbench.
func (a *App) helpLines(w int) []string {
	hints := append([]hint(nil), a.top().hints(a)...)
	hints = append(hints,
		hint{keys: "c", what: "show the command for a pipeline"},
		hint{keys: "?", what: "help"},
		hint{keys: "q", long: "q or ctrl+c", what: "quit"},
	)
	keysWidth := 0
	for i := range hints {
		if hints[i].long == "" {
			hints[i].long = hints[i].keys
		}
		keysWidth = max(keysWidth, ui.Width(hints[i].long))
	}
	lines := []string{a.st.Bold().On("  Keys of this screen"), ""}
	for _, h := range hints {
		lines = append(lines, "  "+a.st.Accent().On(ui.Pad(h.long, keysWidth))+"   "+ui.Cut(h.what, w-5-keysWidth))
	}
	return lines
}

// oneLine puts a text of several lines on one.
func oneLine(text string) string { return strings.Join(strings.Fields(text), " ") }

// ago says how long ago a time was, as a person would: 5m ago, 2h ago.
func ago(now, then time.Time) string {
	d := now.Sub(then)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d/time.Minute))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d/time.Hour))
	}
	return fmt.Sprintf("%dd ago", int(d/(24*time.Hour)))
}
