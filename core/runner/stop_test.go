package runner

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/core/agent"
	"github.com/teoeter/baukasten-factory/core/check"
	"github.com/teoeter/baukasten-factory/core/journal"
)

// acts lists what was done to the run, as "what by step".
func acts(run *journal.Run) string {
	var out []string
	for _, a := range run.Acts {
		out = append(out, strings.TrimSpace(a.What+" "+a.By+" "+a.Step))
	}
	return strings.Join(out, ", ")
}

func TestARunAskedToStopAfterItsStepStopsWhenTheStepPassed(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	good := fx.agent.do
	fx.agent.do = func(n int, task agent.Task) (agent.Result, error) {
		if n == 1 {
			// A person asks while the session at specify runs.
			if err := fx.run.RequestStop(journal.StopRequest{By: "ana", At: time.Now()}); err != nil {
				t.Fatal(err)
			}
		}
		return good(n, task)
	}

	fx.start(Options{By: "ben"})

	if fx.run.Status != journal.Stopped || fx.status(specify) != journal.StepPassed || fx.agent.steps() != "outer/specify" {
		t.Fatalf("status = %s, specify %s, agents worked on %q: want the run stopped after specify passed", fx.run.Status, fx.status(specify), fx.agent.steps())
	}
	if fx.run.Message != "stopped after step outer/specify, as ana asked" {
		t.Errorf("message = %q", fx.run.Message)
	}
	if got := acts(fx.run); got != "started ben, stopped ana outer/specify" {
		t.Errorf("acts = %q, want the start of ben and the stop of ana", got)
	}
	if req, _ := fx.run.StopRequested(); req != nil {
		t.Errorf("the request is still there: %+v", req)
	}

	fx.start(Options{By: "ana"})

	if fx.run.Status != journal.Completed || fx.agent.steps() != "outer/specify inner/implement" {
		t.Errorf("status = %s, agents worked on %q: want the rest done and no second session at specify", fx.run.Status, fx.agent.steps())
	}
	if got := acts(fx.run); got != "started ben, stopped ana outer/specify, continued ana" {
		t.Errorf("acts = %q, want the continuation of ana", got)
	}
}

func TestARunAskedToStopNowEndsItsSessionAtOnce(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	fx.runner.StopEvery = 5 * time.Millisecond
	fx.runner.Agent = agentFunc(func(ctx context.Context, _ agent.Task) (agent.Result, error) {
		if err := fx.run.RequestStop(journal.StopRequest{By: "ana", At: time.Now(), Now: true}); err != nil {
			t.Fatal(err)
		}
		select {
		case <-ctx.Done():
			return agent.Result{CostUSD: 0.1}, ctx.Err()
		case <-time.After(5 * time.Second):
			t.Error("the session was not cut off")
			return agent.Result{}, nil
		}
	})

	fx.start(Options{By: "ben"})

	if fx.run.Status != journal.Stopped || fx.run.Message != "stopped at step outer/specify, as ana asked" {
		t.Fatalf("status = %s, message = %q: want the run stopped at specify by ana", fx.run.Status, fx.run.Message)
	}
	if len(fx.run.Attempts) != 1 || fx.run.Attempts[0].Agent.Error == "" || fx.run.Working != nil {
		t.Errorf("attempts = %+v, working = %+v: want the one session that was cut off", fx.run.Attempts, fx.run.Working)
	}
	if got := acts(fx.run); got != "started ben, stopped ana outer/specify" {
		t.Errorf("acts = %q", got)
	}
	if req, _ := fx.run.StopRequested(); req != nil {
		t.Errorf("the request is still there: %+v", req)
	}
}

type agentFunc func(context.Context, agent.Task) (agent.Result, error)

func (f agentFunc) Run(ctx context.Context, task agent.Task) (agent.Result, error) {
	return f(ctx, task)
}

func TestARunThatFailsBeforeItCouldStopIsRecordedAsFailed(t *testing.T) {
	fx := setup(t, contractYAML, validators{"format": func(string) bool { return false }})
	if err := fx.run.RequestStop(journal.StopRequest{By: "ana", At: time.Now()}); err != nil {
		t.Fatal(err)
	}
	good := fx.agent.do
	fx.agent.do = func(n int, task agent.Task) (agent.Result, error) {
		if n == 1 {
			// The start removed the request above. This one comes during the run.
			if err := fx.run.RequestStop(journal.StopRequest{By: "ana", At: time.Now()}); err != nil {
				t.Fatal(err)
			}
		}
		return good(n, task)
	}

	fx.start(Options{})

	if fx.run.Status != journal.Failed || fx.run.Reason != journal.ReasonGate {
		t.Fatalf("status = %s (%s), want failed at its gate", fx.run.Status, fx.run.Reason)
	}
	if req, _ := fx.run.StopRequested(); req != nil {
		t.Errorf("the request is still there after the run ended: %+v", req)
	}
}

func TestARequestThatIsStillThereDoesNotStopTheNextRun(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	// The program that ran the run before was killed and never read it.
	if err := fx.run.RequestStop(journal.StopRequest{By: "ana", At: time.Now()}); err != nil {
		t.Fatal(err)
	}

	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Errorf("status = %s (%s), want completed: the request was meant for another program", fx.run.Status, fx.run.Message)
	}
}

func TestARequestAtTheLastStepLetsTheRunComplete(t *testing.T) {
	// format also checks at review, the last step of the factory.
	fx := setup(t, contractYAML+"  - loop: outer\n    step: review\n    with: [format]\n", passing)
	seen := 0
	fx.runner.Runners.Validator = asking{validators: passing, at: "format", ask: func() {
		if seen++; seen == 2 {
			_ = fx.run.RequestStop(journal.StopRequest{By: "ana", At: time.Now()})
		}
	}}

	fx.start(Options{})

	if fx.run.Status != journal.Completed || seen != 2 {
		t.Errorf("status = %s (%s) after %d checks of format: want completed, nothing is left to stop before", fx.run.Status, fx.run.Message, seen)
	}
	if req, _ := fx.run.StopRequested(); req != nil {
		t.Errorf("the request is still there after the run ended: %+v", req)
	}
}

// asking lets validators decide, and calls ask before the check at runs.
type asking struct {
	validators
	at  string
	ask func()
}

func (a asking) Run(ctx context.Context, req check.Request) check.Outcome {
	if req.Spec.ID == a.at {
		a.ask()
	}
	return a.validators.Run(ctx, req)
}

func TestAnInterruptIsRecordedUnderTheNameOfWhoRanTheRun(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	ctx, cancel := context.WithCancel(context.Background())
	fx.agent.do = func(int, agent.Task) (agent.Result, error) {
		cancel()
		return agent.Result{}, context.Canceled
	}

	if err := fx.runner.Run(ctx, fx.run, Options{By: "ben"}); err != nil {
		t.Fatal(err)
	}

	if fx.run.Message != "interrupted at step outer/specify" || acts(fx.run) != "started ben, stopped ben outer/specify" {
		t.Errorf("message = %q, acts = %q", fx.run.Message, acts(fx.run))
	}
}
