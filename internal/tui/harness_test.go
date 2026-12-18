package tui

import (
	"context"
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/teoeter/baukasten-factory/internal/check"
	"github.com/teoeter/baukasten-factory/internal/factorytest"
	"github.com/teoeter/baukasten-factory/internal/intent"
	"github.com/teoeter/baukasten-factory/internal/journal"
	"github.com/teoeter/baukasten-factory/internal/ops"
	"github.com/teoeter/baukasten-factory/internal/runner"
	"github.com/teoeter/baukasten-factory/internal/ui"
)

var update = flag.Bool("update", false, "write the golden files anew")

var runID = regexp.MustCompile(`(\d{8}-\d{6})-[0-9a-f]{4}`)

var noon = time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)

// bench drives the workbench as Bubble Tea would: it passes one message
// after the other to Update and runs every command that comes back, until
// nothing is left to do.
type bench struct {
	t      *testing.T
	app    *App
	ws     string
	worker *factorytest.Agent
	// analyst is who the workbench asks to help with an intent.
	analyst *factorytest.Analyst
	quit    bool
	judge   *judge
	// held are the commands that wait for a run whose agent is held.
	held []chan tea.Msg
}

// open starts the workbench in a workspace, in a terminal of 100 by 30.
func open(t *testing.T, ws string) *bench {
	t.Helper()
	return openWith(t, ws, &factorytest.Agent{})
}

// openHeld is open with an agent that waits in every session until the test
// calls release, or until the run is stopped.
func openHeld(t *testing.T, ws string) *bench {
	t.Helper()
	return openWith(t, ws, &factorytest.Agent{Hold: make(chan struct{})})
}

func openWith(t *testing.T, ws string, worker *factorytest.Agent) *bench {
	t.Helper()
	b := &bench{t: t, ws: ws, worker: worker, analyst: &factorytest.Analyst{
		Questions: []string{"Until when can a customer cancel?"},
		Doc:       intent.Parse(factorytest.Intent),
	}}
	b.judge = &judge{score: 0.9}
	b.app = New(Options{
		Workspace: ws,
		Engine:    ops.Engine{Judge: b.judge, Agent: b.worker, Analyst: b.analyst},
		By:        "ana",
		Styles:    ui.Plain(),
		Now:       func() time.Time { return noon },
		// The workspace is shown below the home directory, so that a golden
		// file does not hold the name of a temporary directory.
		Getenv: func(name string) string {
			if name == "HOME" {
				return filepath.Dir(ws)
			}
			return ""
		},
	})
	b.run(b.app.Init())
	b.send(tea.WindowSizeMsg{Width: 100, Height: 30})
	return b
}

// judge scores what it is given and counts how often it was asked.
type judge struct {
	score    float64
	findings []check.JudgeFinding
	mu       sync.Mutex
	calls    int
}

func (j *judge) Evaluate(context.Context, check.JudgeRequest) (check.JudgeVerdict, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.calls++
	return check.JudgeVerdict{Score: j.score, Findings: j.findings}, nil
}

// send passes messages to the workbench and runs what follows from them.
func (b *bench) send(msgs ...tea.Msg) {
	b.t.Helper()
	for _, msg := range msgs {
		_, cmd := b.app.Update(msg)
		b.run(cmd)
	}
}

// run runs a command and everything that follows from its message.
func (b *bench) run(cmds ...tea.Cmd) {
	b.t.Helper()
	for len(cmds) > 0 {
		cmd := cmds[0]
		cmds = cmds[1:]
		if cmd == nil {
			continue
		}
		done := make(chan tea.Msg, 1)
		go func() { done <- cmd() }()
		msg, parked := b.wait(done)
		if parked {
			continue
		}
		switch msg := msg.(type) {
		case nil:
		case tea.BatchMsg:
			cmds = append(cmds, msg...)
		case tea.QuitMsg:
			b.quit = true
		default:
			_, next := b.app.Update(msg)
			cmds = append(cmds, next)
		}
	}
}

// wait waits for the message of a command. A command that waits for a run
// whose agent is held is set aside: resume takes it up again.
func (b *bench) wait(done chan tea.Msg) (msg tea.Msg, parked bool) {
	b.t.Helper()
	deadline := time.After(10 * time.Second)
	for {
		select {
		case msg := <-done:
			return msg, false
		case <-deadline:
			b.t.Fatal("a command of the workbench did not return within 10 seconds")
		case <-time.After(5 * time.Millisecond):
			if !b.worker.Holding() && !b.analyst.Holding() {
				continue
			}
			// What the run reported before its agent was held is on its way.
			select {
			case msg := <-done:
				return msg, false
			case <-time.After(100 * time.Millisecond):
				b.held = append(b.held, done)
				return nil, true
			}
		}
	}
}

// resume takes up the commands that were set aside while the agent was held.
func (b *bench) resume() {
	b.t.Helper()
	held := b.held
	b.held = nil
	for _, done := range held {
		msg, parked := b.wait(done)
		if parked {
			continue
		}
		b.run(func() tea.Msg { return msg })
	}
}

// release lets the held agent finish and runs what follows.
func (b *bench) release() {
	b.t.Helper()
	close(b.worker.Hold)
	b.resume()
}

// keys presses keys one after the other. A key is a name such as enter,
// esc, up, down, tab, shift+tab, ctrl+c or space, or a single character.
func (b *bench) keys(names ...string) {
	b.t.Helper()
	for _, name := range names {
		b.send(key(name))
	}
}

// typed types a text, character by character.
func (b *bench) typed(text string) {
	b.t.Helper()
	for _, r := range text {
		b.send(key(string(r)))
	}
}

func key(name string) tea.KeyPressMsg {
	special := map[string]rune{
		"enter": tea.KeyEnter, "esc": tea.KeyEscape, "up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight,
		"tab": tea.KeyTab, "backspace": tea.KeyBackspace, "pgup": tea.KeyPgUp, "pgdown": tea.KeyPgDown, "home": tea.KeyHome, "end": tea.KeyEnd,
	}
	mod := tea.KeyMod(0)
	for {
		switch {
		case strings.HasPrefix(name, "ctrl+"):
			mod, name = mod|tea.ModCtrl, strings.TrimPrefix(name, "ctrl+")
			continue
		case strings.HasPrefix(name, "shift+"):
			mod, name = mod|tea.ModShift, strings.TrimPrefix(name, "shift+")
			continue
		}
		break
	}
	if code, ok := special[name]; ok {
		return tea.KeyPressMsg{Code: code, Mod: mod}
	}
	if name == "space" {
		return tea.KeyPressMsg{Code: tea.KeySpace, Text: " ", Mod: mod}
	}
	r := []rune(name)[0]
	if mod != 0 {
		return tea.KeyPressMsg{Code: r, Mod: mod}
	}
	return tea.KeyPressMsg{Code: r, Text: string(r)}
}

// screen is what the terminal shows, without colours.
func (b *bench) screen() string {
	return ansi.Strip(b.app.View().Content)
}

// squash drops the indentation and the padding of every line, so a test can
// say what a line reads without counting spaces.
func squash(text string) []string {
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		if fields := strings.Fields(line); len(fields) > 0 {
			lines = append(lines, strings.Join(fields, " "))
		}
	}
	return lines
}

// shows fails the test unless a line of the screen reads each of want.
func (b *bench) shows(want ...string) {
	b.t.Helper()
	screen := b.screen()
	lines := squash(screen)
	for _, w := range want {
		found := false
		for _, line := range lines {
			if line == w {
				found = true
				break
			}
		}
		if !found {
			b.t.Errorf("no line reads %q in:\n%s", w, screen)
		}
	}
}

// has fails the test unless the screen contains each of want somewhere. A
// text may run over the end of a line.
func (b *bench) has(want ...string) {
	b.t.Helper()
	screen := b.screen()
	flat := strings.Join(strings.Fields(screen), " ")
	for _, w := range want {
		if !strings.Contains(flat, w) {
			b.t.Errorf("the screen lacks %q:\n%s", w, screen)
		}
	}
}

// lacks fails the test when the screen contains one of the texts.
func (b *bench) lacks(texts ...string) {
	b.t.Helper()
	screen := b.screen()
	for _, text := range texts {
		if strings.Contains(screen, text) {
			b.t.Errorf("the screen has %q:\n%s", text, screen)
		}
	}
}

// golden compares the screen with the file of that name under testdata.
func (b *bench) golden(name string) {
	b.t.Helper()
	// The end of a run id is drawn at random.
	got := runID.ReplaceAllString(b.screen(), "$1-xxxx")
	path := filepath.Join("testdata", name+".golden")
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			b.t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			b.t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		b.t.Fatalf("%v (run the test with -update to write it)", err)
	}
	if got != string(want) {
		b.t.Errorf("%s differs from its golden file.\n--- got\n%s\n--- want\n%s", name, got, want)
	}
}

// recorded runs a change through the factory of ws before the workbench
// opens, and returns the record. The contract decides how the run ends.
func recorded(t *testing.T, ws, request string, at time.Time) *journal.Run {
	t.Helper()
	s, err := ops.Open(ws, "")
	if err != nil {
		t.Fatal(err)
	}
	run, err := s.Start(request, true, at)
	if err != nil {
		t.Fatal(err)
	}
	r, err := s.Runner(ops.Engine{Judge: factorytest.Judge{Score: 0.9}, Agent: &factorytest.Agent{}}, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Run(context.Background(), run, runner.Options{}); err != nil {
		t.Fatal(err)
	}
	// How long the machine took is not what a test looks at.
	for i := range run.Attempts {
		run.Attempts[i].DurationMS = 0
		if run.Attempts[i].Agent != nil {
			run.Attempts[i].Agent.DurationMS = 0
		}
	}
	if err := run.Save(); err != nil {
		t.Fatal(err)
	}
	return run
}

// runs reads the records of the workspace, oldest first.
func (b *bench) runs() []*journal.Run {
	b.t.Helper()
	runs, err := journal.All(b.ws)
	if err != nil {
		b.t.Fatal(err)
	}
	return runs
}
