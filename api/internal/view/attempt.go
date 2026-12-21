package view

import (
	"errors"
	"io/fs"
	"time"

	"github.com/teoeter/baukasten-factory/core/gate"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/ops"
)

// ErrNoAttempt says the run has no attempt with that number.
var ErrNoAttempt = errors.New("no such attempt")

// Attempt is one attempt of a step: its agent session, what the agent was
// given, what it reported, and the verdict of the gate.
type Attempt struct {
	Run         string `json:"run"`
	Seq         int    `json:"seq"`
	Loop        string `json:"loop"`
	Step        string `json:"step"`
	Attempt     int    `json:"attempt"`
	MaxAttempts int    `json:"max_attempts"`
	// Task is the task of the plan that the attempt worked on. Nil outside
	// one.
	Task *Task `json:"task"`
	// Live says the attempt is the one the run works on now.
	Live bool `json:"live"`
	// StartedAt is when the session started. Nil when the record does not
	// say.
	StartedAt *time.Time `json:"started_at"`
	// Session is the agent session. Nil when no agent worked, or the session
	// has not ended yet.
	Session *Session `json:"session"`
	// Limits is what the runner settings give a session of the step now.
	Limits SessionLimits `json:"limits"`
	// Calls counts the tool calls of the session that ended, and Refused
	// those that were refused. ConsoleKept is false when the record has no
	// console.
	Calls       int  `json:"calls"`
	Refused     int  `json:"refused"`
	ConsoleKept bool `json:"console_kept"`
	// Brief is what the agent was given before it started, Prompt the task
	// of the attempt and Report the last message of the agent. Each is empty
	// when the record has none.
	Brief  string `json:"brief"`
	Prompt string `json:"prompt"`
	Report string `json:"report"`
	// Gate is the verdict of the gate. Nil when the gate has not run.
	Gate *Gate `json:"gate"`
}

// Session is what one agent session cost and how it ended.
type Session struct {
	Model      string  `json:"model"`
	CostUSD    float64 `json:"cost_usd"`
	Turns      int     `json:"turns"`
	DurationMS int64   `json:"duration_ms"`
	// Error says why the session did not finish its work. Empty when it did.
	Error string `json:"error"`
	// Denied names the tool calls that the settings of the runner refused.
	Denied []string `json:"denied"`
}

// Gate is the verdict of a gate.
type Gate struct {
	Status string      `json:"status"`
	Checks []GateCheck `json:"checks"`
}

// GateCheck is the result of one check of a gate.
type GateCheck struct {
	Package string `json:"package"`
	Check   string `json:"check"`
	Type    string `json:"type"`
	Status  string `json:"status"`
	// Error says why the check could not decide. Empty when it did.
	Error    string    `json:"error"`
	Findings []Finding `json:"findings"`
}

// Finding is one thing a check found.
type Finding struct {
	// Artifact is the file, and Line the line in it. Zero means no line.
	Artifact string `json:"artifact"`
	Line     int    `json:"line"`
	Rule     string `json:"rule"`
	Message  string `json:"message"`
}

// Console is the console of one agent session.
type Console struct {
	Run string `json:"run"`
	Seq int    `json:"seq"`
	// Kept is false when the record of the attempt has no console: no agent
	// session ran, or it ran before the factory kept the console.
	Kept bool `json:"kept"`
	// Live says the session may still add lines.
	Live bool `json:"live"`
	// Prompts says the agent of the session works now, so the session
	// takes a prompt of a person (ADR-0045).
	Prompts bool `json:"prompts"`
	// Total counts every line of the console. Lines holds those after the
	// line that the request named.
	Total int    `json:"total"`
	Lines []Line `json:"lines"`
}

// The kinds of a line of a console.
const (
	LineCall   = "call"
	LinePrompt = journal.LinePrompt
	LineAnswer = journal.LineAnswer
)

// Line is one line of the console of an agent session: a tool call with
// what came back, a prompt of a person, or what the agent said first after
// a prompt.
type Line struct {
	N  int       `json:"n"`
	At time.Time `json:"at"`
	// Kind is LineCall, LinePrompt or LineAnswer. By is the name of the
	// person who wrote a prompt.
	Kind string `json:"kind"`
	By   string `json:"by"`
	Tool string `json:"tool"`
	// Detail is a short form of what the agent asked the tool to do. For a
	// prompt and an answer it is the text in one line.
	Detail string `json:"detail"`
	Output string `json:"output"`
	// Cut says the output was longer than the record keeps.
	Cut        bool  `json:"cut"`
	Failed     bool  `json:"failed"`
	Refused    bool  `json:"refused"`
	DurationMS int64 `json:"duration_ms"`
}

// attempt reads the record of a run and one of its attempts.
func (w Workspace) attempt(id string, seq int) (*journal.Run, journal.Attempt, bool, error) {
	rec, err := w.record(id)
	if err != nil {
		return nil, journal.Attempt{}, false, err
	}
	if seq <= 0 {
		return nil, journal.Attempt{}, false, ErrNoAttempt
	}
	a, live, err := ops.AttemptOf(rec, seq)
	if err != nil {
		return nil, journal.Attempt{}, false, ErrNoAttempt
	}
	return rec, a, live && rec.Status == journal.Running, nil
}

// Attempt gives the attempt of a run with the number seq.
func (w Workspace) Attempt(id string, seq int) (*Attempt, error) {
	rec, a, live, err := w.attempt(id, seq)
	if err != nil {
		return nil, err
	}
	f, _ := w.open()
	out := &Attempt{Run: rec.ID, Seq: a.Seq, Loop: a.Loop, Step: a.Step, Attempt: a.Attempt, Live: live}
	out.Limits = SessionLimits{Tools: []string{}, Protect: []string{}}
	walk(f.Steps, func(s FactoryStep) {
		if s.Loop == a.Loop && s.Step == a.Step {
			out.MaxAttempts, out.Limits = s.MaxAttempts, s.Session
		}
	})
	if !a.StartedAt.IsZero() {
		out.StartedAt = &a.StartedAt
	}
	if l := rec.Ledger; l != nil && a.Task != "" {
		for i, t := range l.Tasks {
			if t.ID == a.Task {
				out.Task = &Task{Step: l.Step, ID: t.ID, Title: t.Title, Index: i + 1, Total: len(l.Tasks)}
			}
		}
	}
	if a.Agent != nil {
		out.Session = &Session{
			Model:      a.Agent.Model,
			CostUSD:    a.Agent.CostUSD,
			Turns:      a.Agent.Turns,
			DurationMS: a.Agent.DurationMS,
			Error:      a.Agent.Error,
			Denied:     append([]string{}, a.Agent.Denied...),
		}
	}
	lines, kept, err := ops.Console(rec, a)
	if err != nil {
		return nil, err
	}
	out.ConsoleKept = kept
	for _, l := range lines {
		// A prompt of a person and its answer are lines, and no tool call.
		if l.Kind == "" {
			out.Calls++
		}
		if l.Refused {
			out.Refused++
		}
	}
	for name, into := range map[string]*string{"system.md": &out.Brief, "task.md": &out.Prompt, "report.md": &out.Report} {
		raw, err := rec.ReadFile(a.Dir + "/" + name)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		*into = string(raw)
	}
	if a.Gate != nil {
		out.Gate = gateOf(a.Gate)
	}
	return out, nil
}

func gateOf(result *gate.Result) *Gate {
	out := &Gate{Status: result.Status, Checks: []GateCheck{}}
	for _, c := range result.Checks {
		gc := GateCheck{Package: c.Package, Check: c.Check, Type: c.Type, Status: string(c.Status), Error: c.Error, Findings: []Finding{}}
		for _, f := range c.Findings {
			gc.Findings = append(gc.Findings, Finding{Artifact: f.Artifact, Line: f.Line, Rule: f.Rule, Message: f.Message})
		}
		out.Checks = append(out.Checks, gc)
	}
	return out
}

// Console gives the console of the attempt of a run with the number seq:
// the lines after the line with the number after. Zero gives every line.
func (w Workspace) Console(id string, seq, after int) (*Console, error) {
	rec, a, live, err := w.attempt(id, seq)
	if err != nil {
		return nil, err
	}
	lines, kept, err := ops.Console(rec, a)
	if err != nil {
		return nil, err
	}
	out := &Console{Run: rec.ID, Seq: a.Seq, Kept: kept, Live: live, Total: len(lines), Lines: []Line{}}
	// The record names the attempt at work until its gate decided. Its
	// session runs as long as the record has no result of the session.
	out.Prompts = live && rec.Working != nil && rec.Working.Agent == nil
	for _, l := range lines {
		if l.N > after {
			kind := l.Kind
			if kind == "" {
				kind = LineCall
			}
			out.Lines = append(out.Lines, Line{N: l.N, At: l.At, Kind: kind, By: l.By, Tool: l.Tool, Detail: l.Detail, Output: l.Output, Cut: l.Cut, Failed: l.Failed, Refused: l.Refused, DurationMS: l.DurationMS})
		}
	}
	return out, nil
}

// Working says which attempt a run works on now and how many lines its
// console has. Seq is zero when no session runs. A route that follows a run
// asks for it often: it costs one read of the record and one of the console.
func (w Workspace) Working(id string) (seq, lines int, err error) {
	rec, err := w.record(id)
	if err != nil {
		return 0, 0, err
	}
	if rec.Working == nil || rec.Status != journal.Running {
		return 0, 0, nil
	}
	got, _, err := ops.Console(rec, *rec.Working)
	if err != nil {
		return 0, 0, err
	}
	return rec.Working.Seq, len(got), nil
}

// walk calls visit for every step of a tree of steps.
func walk(steps []FactoryStep, visit func(FactoryStep)) {
	for _, s := range steps {
		visit(s)
		walk(s.Steps, visit)
	}
}
