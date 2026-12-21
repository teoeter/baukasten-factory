package runner

import (
	"context"
	"errors"
	"testing"

	"github.com/teoeter/baukasten-factory/core/agent"
	"github.com/teoeter/baukasten-factory/core/journal"
)

func TestTheRunnerHoldsTheLockUntilTheRunEnds(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	held, asked, seen := false, "", true
	fx.runner.Admit = func(runID string) (func(), error) {
		held, asked = true, runID
		return func() { held = false }, nil
	}
	work := fx.agent.do
	fx.agent.do = func(n int, task agent.Task) (agent.Result, error) {
		seen = seen && held
		return work(n, task)
	}

	fx.start(Options{})

	if asked != fx.run.ID {
		t.Errorf("the lock was asked for %q, want the run %s", asked, fx.run.ID)
	}
	if len(fx.agent.tasks) == 0 || !seen {
		t.Error("a session ran without the lock")
	}
	if held {
		t.Error("the lock is held after the run ended")
	}
}

func TestARunnerThatIsRefusedStartsNoSession(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	refused := errors.New("run 1 is at work")
	fx.runner.Admit = func(string) (func(), error) { return nil, refused }

	err := fx.runner.Run(context.Background(), fx.run, Options{})

	if !errors.Is(err, refused) {
		t.Fatalf("err %v, want what the lock said", err)
	}
	if len(fx.agent.tasks) != 0 {
		t.Errorf("%d session(s) started without the lock", len(fx.agent.tasks))
	}
	if fx.run.Status != journal.Running || len(fx.run.Acts) != 0 {
		t.Errorf("the record changed: status %q, %d act(s)", fx.run.Status, len(fx.run.Acts))
	}
}
