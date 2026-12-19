package runner

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/internal/agent"
	"github.com/teoeter/baukasten-factory/internal/progress"
)

// recorder keeps every event of a run as one short line.
type recorder struct{ lines []string }

func (r *recorder) Handle(e progress.Event) {
	switch e := e.(type) {
	case progress.RunStarted:
		r.add("run started: %s, %d steps in the tree, resumed %v", e.Factory, len(e.Tree), e.Resumed)
	case progress.LoopStarted:
		r.add("loop %s at %s: pass %d of %d", e.Loop, e.Addr, e.Pass, e.MaxPasses)
	case progress.TaskStarted:
		r.add("task started %s: %s %d of %d, resumed %v", e.Addr, e.ID, e.Index, e.Total, e.Resumed)
	case progress.TaskFinished:
		r.add("task finished %s: %s %s", e.Addr, e.ID, e.Status)
	case progress.NoGuidance:
		r.add("no guidance %s", e.Addr)
	case progress.ToolsDenied:
		r.add("tools denied %s: %s", e.Addr, strings.Join(e.Tools, " "))
	case progress.AgentStarted:
		r.add("agent started %s: %d of %d", e.Addr, e.Attempt, e.MaxAttempts)
	case progress.AgentActivity:
		r.add("activity %s: turn %d, %s %s", e.Addr, e.Turns, e.Tool, e.Detail)
	case progress.AgentFinished:
		r.add("agent finished %s: %d turns, $%.2f, refused %d, err %v", e.Addr, e.Turns, e.CostUSD, len(e.Refused), e.Err)
	case progress.GateStarted:
		r.add("gate started %s: %d checks", e.Addr, len(e.Checks))
	case progress.CheckStarted:
		r.add("check started %s: %d", e.Addr, e.Index)
	case progress.CheckFinished:
		r.add("check finished %s: %d %s", e.Addr, e.Index, e.Result.Status)
	case progress.GateFinished:
		r.add("gate finished %s: %s, attempt %d of %d, next %d", e.Addr, e.Result.Status, e.Attempt, e.MaxAttempts, e.Next)
	case progress.RunFailed:
		r.add("run failed: %s", e.Message)
	case progress.RunFinished:
		r.add("run finished: %s, %d attempts", e.Run.Status, len(e.Run.Attempts))
	}
}

func (r *recorder) add(format string, args ...any) {
	r.lines = append(r.lines, fmt.Sprintf(format, args...))
}

// from returns the recorded lines from the first that starts with prefix up
// to and including the first after it that starts with until.
func (r *recorder) from(prefix, until string) string {
	var out []string
	for _, line := range r.lines {
		if len(out) == 0 && !strings.HasPrefix(line, prefix) {
			continue
		}
		out = append(out, line)
		if len(out) > 1 && strings.HasPrefix(line, until) {
			break
		}
	}
	return strings.Join(out, "\n")
}

func watched(t *testing.T, v validators) (*fixture, *recorder) {
	t.Helper()
	fx := setup(t, contractYAML, v)
	rec := &recorder{}
	fx.runner.Events = rec
	return fx, rec
}

func TestARunReportsEveryStepAsEvents(t *testing.T) {
	fx, rec := watched(t, passing)

	fx.start(Options{})

	want := strings.Join([]string{
		"run started: demo, 3 steps in the tree, resumed false",
		"agent started outer/specify: 1 of 3",
		"agent finished outer/specify: 3 turns, $0.50, refused 0, err <nil>",
		"gate started outer/specify: 1 checks",
		"check started outer/specify: 0",
		"check finished outer/specify: 0 pass",
		"gate finished outer/specify: pass, attempt 1 of 3, next 0",
		"loop inner at outer/build: pass 1 of 3",
		"agent started inner/implement: 1 of 3",
		"agent finished inner/implement: 3 turns, $0.50, refused 0, err <nil>",
		"gate started inner/implement: 0 checks",
		"gate finished inner/implement: pass, attempt 1 of 3, next 0",
		"no guidance inner/verify",
		"gate started inner/verify: 1 checks",
		"check started inner/verify: 0",
		"check finished inner/verify: 0 pass",
		"gate finished inner/verify: pass, attempt 0 of 3, next 0",
		"gate started outer/build: 1 checks",
		"check started outer/build: 0",
		"check finished outer/build: 0 pass",
		"gate finished outer/build: pass, attempt 1 of 3, next 0",
		"no guidance outer/review",
		"gate started outer/review: 0 checks",
		"gate finished outer/review: pass, attempt 0 of 3, next 0",
		"run finished: completed, 5 attempts",
	}, "\n")
	if got := strings.Join(rec.lines, "\n"); got != want {
		t.Errorf("events =\n%s\n\nwant\n%s", got, want)
	}
}

func TestAFailedGateSaysTheFindingsGoBackToTheAgent(t *testing.T) {
	fx, rec := watched(t, passing)
	good := fx.agent.do
	fx.agent.do = func(n int, task agent.Task) (agent.Result, error) {
		if n == 1 {
			write(t, fx.ws, "specs/a.md", "bad")
			return agent.Result{}, nil
		}
		return good(n, task)
	}

	fx.start(Options{})

	want := fmt.Sprintf("gate finished outer/specify: fail, attempt 1 of 3, next %d\nagent started outer/specify: 2 of 3", progress.NextRetry)
	if got := rec.from("gate finished outer/specify", "agent started"); got != want {
		t.Errorf("events =\n%s\n\nwant\n%s", got, want)
	}
}

func TestAGateThatSendsItsLoopBackSaysSo(t *testing.T) {
	fx, rec := watched(t, passing)
	good := fx.agent.do
	fx.agent.do = func(n int, task agent.Task) (agent.Result, error) {
		if strings.Contains(task.System, "step inner/implement") && !strings.Contains(task.Prompt, "sent this loop back") {
			write(t, fx.ws, "app/code.txt", "v1")
			return agent.Result{}, nil
		}
		return good(n, task)
	}

	fx.start(Options{})

	want := fmt.Sprintf("gate finished outer/build: fail, attempt 1 of 3, next %d\nloop inner at outer/build: pass 2 of 3", progress.NextLoop)
	if got := rec.from("gate finished outer/build", "loop inner"); got != want {
		t.Errorf("events =\n%s\n\nwant\n%s", got, want)
	}
}

func TestTheLastFailedGateSaysTheRunEndsAndTheRunSaysWhy(t *testing.T) {
	fx, rec := watched(t, passing)
	fx.agent.do = func(int, agent.Task) (agent.Result, error) {
		write(t, fx.ws, "specs/a.md", "bad")
		return agent.Result{}, nil
	}

	fx.start(Options{})

	tail := strings.Join(rec.lines[len(rec.lines)-3:], "\n")
	want := fmt.Sprintf("gate finished outer/specify: fail, attempt 3 of 3, next %d\n"+
		"run failed: step outer/specify did not pass its gate in 3 attempt(s)\n"+
		"run finished: failed, 3 attempts", progress.NextEnd)
	if tail != want {
		t.Errorf("last events =\n%s\n\nwant\n%s", tail, want)
	}
}

func TestAnAgentThatFailsAndItsRefusedToolCallsAreReported(t *testing.T) {
	fx, rec := watched(t, passing)
	good := fx.agent.do
	fx.agent.do = func(n int, task agent.Task) (agent.Result, error) {
		if n == 1 {
			return agent.Result{CostUSD: 0.1, Turns: 2}, errors.New("session ended with an error")
		}
		result, err := good(n, task)
		result.Denied = []string{"Bash: rm -rf /"}
		return result, err
	}

	fx.start(Options{})

	want := "agent finished outer/specify: 2 turns, $0.10, refused 0, err session ended with an error\n" +
		"agent started outer/specify: 2 of 3\n" +
		"agent finished outer/specify: 3 turns, $0.50, refused 1, err <nil>"
	if got := rec.from("agent finished outer/specify", "agent finished"); got != want {
		t.Errorf("events =\n%s\n\nwant\n%s", got, want)
	}
}

func TestWhatTheAgentDoesIsReportedWhileItWorks(t *testing.T) {
	fx, rec := watched(t, passing)
	good := fx.agent.do
	fx.agent.do = func(n int, task agent.Task) (agent.Result, error) {
		if n == 1 {
			task.OnActivity(agent.Activity{Turns: 2, Tool: "Write", Detail: "specs/a.md"})
		}
		return good(n, task)
	}

	fx.start(Options{})

	if got, want := rec.lines[2], "activity outer/specify: turn 2, Write specs/a.md"; got != want {
		t.Errorf("third event = %q, want %q", got, want)
	}
}

func TestAnAttemptRecordsHowLongItTook(t *testing.T) {
	fx, _ := watched(t, passing)
	good := fx.agent.do
	fx.agent.do = func(n int, task agent.Task) (agent.Result, error) {
		time.Sleep(20 * time.Millisecond)
		return good(n, task)
	}

	fx.start(Options{})

	if got := fx.run.Attempts[0].DurationMS; got < 20 {
		t.Errorf("duration of the first attempt = %d ms, want at least the 20 ms its agent took", got)
	}
}

func TestAResumedRunSaysSo(t *testing.T) {
	fx, rec := watched(t, passing)
	fx.start(Options{Until: &specify})
	rec.lines = nil

	fx.start(Options{})

	if got, want := rec.lines[0], "run started: demo, 3 steps in the tree, resumed true"; got != want {
		t.Errorf("first event = %q, want %q", got, want)
	}
}

func TestAnAgentCutOffByTheEndOfTheRunIsMarkedAsStopped(t *testing.T) {
	fx, _ := watched(t, passing)
	var finished []progress.AgentFinished
	fx.runner.Events = sinkFunc(func(e progress.Event) {
		if f, ok := e.(progress.AgentFinished); ok {
			finished = append(finished, f)
		}
	})
	ctx, cancel := context.WithCancel(context.Background())
	fx.agent.do = func(int, agent.Task) (agent.Result, error) {
		cancel()
		return agent.Result{}, context.Canceled
	}

	if err := fx.runner.Run(ctx, fx.run, Options{}); err != nil {
		t.Fatal(err)
	}

	if len(finished) != 1 || finished[0].Err == nil || !finished[0].Stopped {
		t.Errorf("finished = %+v, want one session that failed because the run was stopped", finished)
	}
}

type sinkFunc func(progress.Event)

func (f sinkFunc) Handle(e progress.Event) { f(e) }
