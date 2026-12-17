package ui

import (
	"io"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/teoeter/baukasten-factory/internal/progress"
)

// Live is the sink of a run that a person watches in a terminal. It repaints
// the view in place while the run goes on and leaves the tree and the end of
// the run in the scrollback.
type Live struct {
	program *tea.Program
	done    chan struct{}
	err     error
}

// Options say where the live view is shown.
type Options struct {
	// Out is the terminal.
	Out io.Writer
	// Keys says the view may read the keyboard, to take Ctrl-C. Without it
	// the terminal keeps its own handling of Ctrl-C.
	Keys bool
	// Stop asks the run to stop. Ctrl-C calls it.
	Stop func()
	// Base is the directory that paths are shown relative to.
	Base string
}

// Start opens the live view. Every event of the run goes to Handle; Close
// ends the view when the runner returned.
func Start(opts Options) *Live {
	s := &screen{model: &Model{Base: opts.Base}, styles: Colours(), stop: opts.Stop, width: 80, height: 24, now: time.Now()}
	options := []tea.ProgramOption{tea.WithOutput(opts.Out), tea.WithoutSignalHandler()}
	if !opts.Keys {
		options = append(options, tea.WithInput(nil))
	}
	l := &Live{program: tea.NewProgram(s, options...), done: make(chan struct{})}
	go func() {
		defer close(l.done)
		_, l.err = l.program.Run()
	}()
	return l
}

// Handle passes one event of the run to the view.
func (l *Live) Handle(event progress.Event) {
	select {
	case <-l.done:
		// The view is gone, for example because the terminal is. The run goes on.
	default:
		l.program.Send(eventMsg{event: event, at: time.Now()})
	}
}

// Close paints the view one last time, gives the terminal back and reports
// what went wrong with the view, if anything did.
func (l *Live) Close() error {
	select {
	case <-l.done:
	default:
		l.program.Send(closeMsg{at: time.Now()})
		<-l.done
	}
	return l.err
}

type (
	eventMsg struct {
		event progress.Event
		at    time.Time
	}
	closeMsg struct{ at time.Time }
	tickMsg  time.Time
)

// tick moves the spinner and the clocks ten times a second.
func tick() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// screen is the Bubble Tea program around the model: it feeds the events to
// it and asks it for text at the size of the terminal.
type screen struct {
	model  *Model
	styles Styles
	stop   func()
	width  int
	height int
	now    time.Time
	closed bool
}

func (s *screen) Init() tea.Cmd { return tick() }

func (s *screen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		s.width, s.height = msg.Width, msg.Height

	case tickMsg:
		s.now = time.Time(msg)
		if !s.closed {
			return s, tick()
		}

	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" && !s.closed {
			s.model.Stopping = true
			if s.stop != nil {
				s.stop()
			}
		}

	case eventMsg:
		s.model.Apply(msg.event, msg.at)
		s.now = msg.at
		if notice := s.model.Notice(msg.event, s.width, s.styles); notice != "" {
			return s, tea.Println(notice + "\n")
		}

	case closeMsg:
		// The last frame is printed above the view, where a frame of any
		// length stays whole, and the view itself is left empty.
		s.closed = true
		if s.model.RunID == "" {
			return s, tea.Quit
		}
		if s.model.Final == nil {
			s.model.Halt(msg.at)
		}
		return s, tea.Sequence(tea.Println(s.model.View(s.width, 0, msg.at, s.styles)), tea.Quit)
	}
	return s, nil
}

func (s *screen) View() tea.View {
	if s.closed || s.model.RunID == "" {
		return tea.NewView("")
	}
	return tea.NewView(s.model.View(s.width, s.height, s.now, s.styles))
}
