package runner

import (
	"context"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/core/agent"
	"github.com/teoeter/baukasten-factory/core/check"
	"github.com/teoeter/baukasten-factory/core/gate"
	"github.com/teoeter/baukasten-factory/core/journal"
)

// counted counts the checks that ran.
type counted struct {
	inner check.Runner
	n     *int
}

func (c counted) Run(ctx context.Context, req check.Request) check.Outcome {
	*c.n++
	return c.inner.Run(ctx, req)
}

func TestARunThatContinuesWithTheWorkStartsTheAgentWithTheFindingsAndRunsNoCheckFirst(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	checks := 0
	fx.runner.Runners = gate.Runners{Validator: counted{passing, &checks}, Approval: check.ApprovalRunner{}}
	fx.agent.do = func(int, agent.Task) (agent.Result, error) {
		write(t, fx.ws, "specs/a.md", "bad")
		return agent.Result{}, nil
	}
	fx.start(Options{By: "ben"})
	if fx.run.Status != journal.Failed || fx.run.Reason != journal.ReasonGate {
		t.Fatalf("status = %s, reason = %s: want a run that failed at the gate of specify", fx.run.Status, fx.run.Reason)
	}
	sessions, before := len(fx.agent.tasks), checks

	// The first check that runs after the continuation must come after a
	// session.
	var checksAtSession []int
	fx.agent.do = func(_ int, task agent.Task) (agent.Result, error) {
		checksAtSession = append(checksAtSession, checks)
		if strings.Contains(task.System, "step outer/specify") {
			write(t, fx.ws, "specs/a.md", "ok")
		} else {
			write(t, fx.ws, "app/code.txt", "v2")
		}
		return agent.Result{Report: "Repaired."}, nil
	}
	fx.start(Options{By: "ana", Work: true})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
	}
	if len(checksAtSession) == 0 || checksAtSession[0] != before {
		t.Fatalf("checks before the first new session: %v, want %d: no check runs before the work", checksAtSession, before)
	}
	first := fx.agent.tasks[sessions]
	if !strings.Contains(first.System, "step outer/specify") {
		t.Fatalf("the first new session worked at %q, want specify", strings.SplitN(first.System, "\n", 2)[0])
	}
	if !strings.Contains(first.Prompt, "not good: format") {
		t.Errorf("the session was not given the findings of the last gate:\n%s", first.Prompt)
	}
	if !strings.Contains(first.Prompt, "This is attempt 1 of 3.") {
		t.Errorf("the session did not start a new count of attempts:\n%s", first.Prompt)
	}
	last := fx.run.Acts[len(fx.run.Acts)-1]
	if last.What != journal.ActContinued || last.By != "ana" || !last.Work {
		t.Errorf("the newest act = %+v, want the continuation of ana with the work", last)
	}
}

func TestARunThatContinuesWithTheWorkOfAStepThatRunsALoopRunsThatLoopAgain(t *testing.T) {
	// The gate of build never passes, so each pass of the loop fails there.
	v := validators{"format": passing["format"], "tests": passing["tests"], "built": func(string) bool { return false }}
	fx := setup(t, contractYAML, v)
	fx.start(Options{})
	if addr, _, ok := FailedGate(fx.run); fx.run.Status != journal.Failed || !ok || addr != build {
		t.Fatalf("status = %s, failed gate %v %v: want a run that failed at the gate of build", fx.run.Status, addr, ok)
	}
	sessions := len(fx.agent.tasks)

	fx.runner.Runners = gate.Runners{Validator: passing, Approval: check.ApprovalRunner{}}
	fx.start(Options{Work: true})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
	}
	if len(fx.agent.tasks) != sessions+1 {
		t.Fatalf("%d new sessions, want one: implement works again", len(fx.agent.tasks)-sessions)
	}
	again := fx.agent.tasks[sessions]
	if !strings.Contains(again.System, "step inner/implement") || !strings.Contains(again.Prompt, "not good: built") {
		t.Errorf("the loop did not start again with the findings of the gate of build:\n%s", again.Prompt)
	}
}

func TestARunThatDidNotFailAtAGateDoesNotContinueWithTheWork(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	fx.start(Options{Until: &specify})
	if fx.run.Status != journal.Stopped {
		t.Fatalf("status = %s, want stopped", fx.run.Status)
	}
	acts := len(fx.run.Acts)

	err := fx.runner.Run(context.Background(), fx.run, Options{Work: true})

	if err == nil || !strings.Contains(err.Error(), "did not fail at a gate") {
		t.Fatalf("err = %v, want a refusal that says the run did not fail at a gate", err)
	}
	if fx.run.Status != journal.Stopped || len(fx.run.Acts) != acts {
		t.Errorf("status = %s, %d acts: the refusal changed the record", fx.run.Status, len(fx.run.Acts))
	}
}
