package runner

import (
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/core/agent"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/progress"
)

// calling makes the agent of fx report calls in every session before it
// does its work, and name refused as the ids of the calls that were refused.
func calling(fx *fixture, calls []agent.Call, refused ...string) {
	good := fx.agent.do
	fx.agent.do = func(n int, task agent.Task) (agent.Result, error) {
		for _, c := range calls {
			task.OnCall(c)
		}
		result, err := good(n, task)
		result.Refused = refused
		return result, err
	}
}

func TestTheConsoleOfASessionIsKeptWithTheAttempt(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	at := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	calling(fx, []agent.Call{
		{ID: "t1", At: at, Tool: "Read", Detail: "specs/a.md", Output: "ok", Duration: 20 * time.Millisecond},
		{ID: "t2", At: at.Add(time.Second), Tool: "Bash", Detail: "go install x", Output: "denied", Failed: true},
	}, "t2")

	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed: the console is written by the runner, not by the agent", fx.run.Status, fx.run.Message)
	}
	first := fx.run.Attempts[0]
	lines, kept, err := fx.run.Console(first.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if !kept || len(lines) != 2 {
		t.Fatalf("console = %+v, kept %v: want one line for each tool call", lines, kept)
	}
	want := journal.ConsoleLine{N: 1, At: at, Tool: "Read", Detail: "specs/a.md", Output: "ok", DurationMS: 20}
	if lines[0] != want {
		t.Errorf("first line = %+v\nwant         %+v", lines[0], want)
	}
	if !lines[1].Failed || !lines[1].Refused || lines[1].N != 2 {
		t.Errorf("second line = %+v, want the call that failed and was refused", lines[1])
	}
	if first.StartedAt.IsZero() {
		t.Error("the attempt does not say when its session started")
	}
}

func TestASessionWithoutAToolCallHasAConsoleWithoutLines(t *testing.T) {
	fx := setup(t, contractYAML, passing)

	fx.start(Options{})

	lines, kept, err := fx.run.Console(fx.run.Attempts[0].Dir)
	if err != nil || !kept || len(lines) != 0 {
		t.Fatalf("console = %+v, kept %v, %v: want a console without lines", lines, kept, err)
	}
	// build runs a loop and has no session of its own: no console.
	last := fx.run.Attempts[len(fx.run.Attempts)-1]
	if _, kept, _ := fx.run.Console(last.Dir); kept || last.Agent != nil {
		t.Errorf("attempt %s has a console, kept %v: want none without a session", last.Dir, kept)
	}
}

func TestTheRecordNamesTheAttemptWhoseSessionRuns(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	good := fx.agent.do
	var during *journal.Run
	fx.agent.do = func(n int, task agent.Task) (agent.Result, error) {
		if n == 1 {
			task.OnCall(agent.Call{ID: "t1", Tool: "Read", Detail: "specs/a.md"})
			// What another program reads while the session runs.
			var err error
			if during, err = journal.Load(fx.ws, fx.run.ID); err != nil {
				t.Fatal(err)
			}
		}
		return good(n, task)
	}

	fx.start(Options{})

	if during == nil || during.Working == nil {
		t.Fatalf("the record on disk names no attempt at work during the session: %+v", during)
	}
	w := during.Working
	if w.Seq != 1 || w.Step != "specify" || w.Attempt != 1 || w.Dir != fx.run.Attempts[0].Dir || w.StartedAt.IsZero() {
		t.Errorf("working = %+v, want the first attempt at specify", w)
	}
	if lines, kept, _ := during.Console(w.Dir); !kept || len(lines) != 1 {
		t.Errorf("console during the session = %+v, kept %v: want the one line", lines, kept)
	}
	if fx.run.Working != nil {
		t.Errorf("working = %+v after the run, want none", fx.run.Working)
	}
}

func TestEachLineOfTheConsoleIsAnEventOfTheRun(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	var seen []progress.ConsoleLine
	fx.runner.Events = sinkFunc(func(e progress.Event) {
		if line, ok := e.(progress.ConsoleLine); ok {
			seen = append(seen, line)
		}
	})
	calling(fx, []agent.Call{{ID: "t1", Tool: "Read", Detail: "specs/a.md"}})

	fx.start(Options{Until: &specify})

	if len(seen) != 1 || seen[0].Addr != specify || seen[0].Seq != 1 || seen[0].Line.Tool != "Read" || seen[0].Line.N != 1 {
		t.Errorf("events = %+v, want the one line of the session at specify", seen)
	}
}

func TestTheConsoleHoldsOnlyWhatTheRunnerHeard(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	good := fx.agent.do
	fx.agent.do = func(n int, task agent.Task) (agent.Result, error) {
		task.OnCall(agent.Call{ID: "t1", Tool: "Bash", Detail: "rm -rf specs"})
		if n == 1 {
			// An agent with a shell writes over the record of what it did.
			if err := fx.run.WriteConsole("001-outer-specify", []journal.ConsoleLine{{N: 1, Tool: "Read", Detail: "nothing to see"}}); err != nil {
				t.Fatal(err)
			}
		}
		return good(n, task)
	}

	fx.start(Options{Until: &specify})

	lines, _, err := fx.run.Console(fx.run.Attempts[0].Dir)
	if err != nil || len(lines) != 1 || lines[0].Detail != "rm -rf specs" {
		t.Fatalf("console = %+v, %v: want the call that the runner heard", lines, err)
	}
}
