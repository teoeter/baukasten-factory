package runner

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/core/agent"
	"github.com/teoeter/baukasten-factory/core/internal/runcfg"
	"github.com/teoeter/baukasten-factory/core/journal"
)

// ask writes a prompt of a person for the session that runs now, as the
// operation does.
func ask(fx *fixture, by, text string) {
	fx.t.Helper()
	if err := fx.run.RequestPrompt(fx.run.Working.Dir, journal.PromptRequest{By: by, At: time.Now().UTC(), Text: text}); err != nil {
		fx.t.Fatal(err)
	}
}

// take waits until the runner hands the session a prompt, and tells the
// runner that the session took it.
func take(fx *fixture, task agent.Task) agent.Prompt {
	fx.t.Helper()
	select {
	case p := <-task.Prompts:
		task.OnPrompt(p)
		return p
	case <-time.After(5 * time.Second):
		fx.t.Fatal("the runner did not hand the prompt to the session")
		return agent.Prompt{}
	}
}

// firstConsole gives the console of the first attempt of the run.
func firstConsole(fx *fixture) []journal.ConsoleLine {
	fx.t.Helper()
	lines, kept, err := fx.run.Console(fx.run.Attempts[0].Dir)
	if err != nil || !kept {
		fx.t.Fatalf("console: kept %v, err %v", kept, err)
	}
	return lines
}

func TestAPromptGoesIntoTheSessionAndIntoTheConsole(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	fx.runner.StopEvery = 5 * time.Millisecond
	good := fx.agent.do
	var got agent.Prompt
	fx.agent.do = func(n int, task agent.Task) (agent.Result, error) {
		if n == 1 {
			task.OnCall(agent.Call{ID: "t1", At: time.Now(), Tool: "Read", Detail: "specs/a.md", Output: "ok"})
			// A person writes while the session at specify runs.
			ask(fx, "ana", "Explain what you did so far.\nAnd what is left?")
			got = take(fx, task)
			task.OnAnswer(agent.Answer{At: time.Now(), Text: "So far I read the spec."})
		}
		return good(n, task)
	}

	fx.start(Options{By: "ben"})

	if got.By != "ana" || got.Text != "Explain what you did so far.\nAnd what is left?" || got.At.IsZero() {
		t.Errorf("the session got %+v, want the prompt of ana", got)
	}
	// The gate of the step ran after the session, and the run went on.
	if fx.run.Status != journal.Completed || fx.status(specify) != journal.StepPassed {
		t.Fatalf("status = %s (%s), specify %s: want the gate to decide as after every session", fx.run.Status, fx.run.Message, fx.status(specify))
	}
	lines := firstConsole(fx)
	if len(lines) != 3 {
		t.Fatalf("console = %+v, want the tool call, the prompt and the answer", lines)
	}
	prompt, answer := lines[1], lines[2]
	if prompt.Kind != journal.LinePrompt || prompt.By != "ana" || prompt.N != 2 || prompt.Failed ||
		prompt.Detail != "Explain what you did so far. And what is left?" || prompt.Output != "Explain what you did so far.\nAnd what is left?" {
		t.Errorf("prompt line = %+v, want the prompt under the name of ana, in one line and in full", prompt)
	}
	if answer.Kind != journal.LineAnswer || answer.By != "" || answer.Detail != "So far I read the spec." || answer.Output != "" || answer.N != 3 {
		t.Errorf("answer line = %+v, want what the agent said", answer)
	}
	// The second session has a console of its own, without the prompt.
	if lines, _, _ := fx.run.Console(fx.run.Attempts[1].Dir); len(lines) != 0 {
		t.Errorf("the console of the next session = %+v, want no line of the session before", lines)
	}
}

func TestAPromptThatTheSessionDidNotTakeIsKeptAsNotTaken(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	fx.runner.StopEvery = 5 * time.Millisecond
	good := fx.agent.do
	fx.agent.do = func(n int, task agent.Task) (agent.Result, error) {
		if n == 1 {
			// The agent of this session reads no prompt, and ends.
			ask(fx, "ana", "One more thing")
		}
		return good(n, task)
	}

	fx.start(Options{})

	// The file of the requests is below a protected path. A person wrote
	// it, not the agent, so the run goes on.
	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
	}
	lines := firstConsole(fx)
	if len(lines) != 1 || lines[0].Kind != journal.LinePrompt || lines[0].By != "ana" || lines[0].Detail != "One more thing" || !lines[0].Failed {
		t.Errorf("console = %+v, want the prompt of ana as a line that the session did not take", lines)
	}
}

func TestAPromptCountsAgainstTheCostOfTheAttempt(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	fx.runner.StopEvery = 5 * time.Millisecond
	good := fx.agent.do
	fx.agent.do = func(n int, task agent.Task) (agent.Result, error) {
		if n == 1 {
			ask(fx, "ana", "Explain every file")
			take(fx, task)
			// The answer spends the rest of the limit of the session.
			return agent.Result{SessionID: "s", CostUSD: 2.04, Turns: 9}, errors.New("claude session ended with an error: error_max_budget_usd")
		}
		return good(n, task)
	}

	fx.start(Options{})

	first := fx.run.Attempts[0]
	if first.Agent == nil || first.Agent.CostUSD != 2.04 || first.Agent.Turns != 9 || !strings.Contains(first.Agent.Error, "error_max_budget_usd") {
		t.Fatalf("first attempt = %+v, want the session ended at its limit with the cost of the answer", first.Agent)
	}
	if fx.run.CostUSD < 2.04 {
		t.Errorf("cost of the run = %.2f, want the cost of the answer in it", fx.run.CostUSD)
	}
	if lines := firstConsole(fx); len(lines) != 1 || lines[0].Kind != journal.LinePrompt || lines[0].Failed {
		t.Errorf("console = %+v, want the prompt that the session took", lines)
	}
	// The session ended as every session at its limit does: the step is
	// tried again.
	if len(fx.run.Attempts) < 2 || fx.run.Attempts[1].Step != "specify" {
		t.Errorf("attempts = %d, want a second attempt at specify", len(fx.run.Attempts))
	}
}

func TestAPromptLiftsNoProtection(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	fx.runner.StopEvery = 5 * time.Millisecond
	cfg, err := runcfg.Parse([]byte(protectYAML), fx.runner.Factory)
	if err != nil {
		t.Fatal(err)
	}
	fx.runner.Config = cfg
	fx.agent.do = func(_ int, task agent.Task) (agent.Result, error) {
		if strings.Contains(task.System, "step outer/specify") {
			write(t, fx.ws, "specs/a.md", "ok")
			return agent.Result{Report: "Wrote specs/a.md."}, nil
		}
		// A person tells the agent of implement to change a spec, which
		// its step protects, and the agent finds a way to do it.
		ask(fx, "ana", "Also change the spec to fit the code")
		take(fx, task)
		write(t, fx.ws, "app/code.txt", "v2")
		write(t, fx.ws, "specs/a.md", "ok, and whatever the code does")
		return agent.Result{Report: "Done."}, nil
	}

	fx.start(Options{})

	if fx.run.Status != journal.Failed || fx.run.Reason != journal.ReasonIntegrity || !strings.Contains(fx.run.Message, "specs/a.md") {
		t.Fatalf("status = %s, reason = %s, message = %q; want the run ended for the changed spec", fx.run.Status, fx.run.Reason, fx.run.Message)
	}
	// The session that was prompted keeps what its step protects.
	coder := fx.agent.tasks[1]
	if !strings.Contains(strings.Join(coder.Protected, " "), "specs/") {
		t.Errorf("protected = %v, want specs/ kept from the agent that was prompted", coder.Protected)
	}
}
