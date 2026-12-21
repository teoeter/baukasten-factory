package ops

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/core/journal"
)

func TestPromptReachesTheSessionOfAnotherProgram(t *testing.T) {
	s, run, worker, done := held(t)
	// Another program asks: it reads the record from disk.
	other, err := LoadRun(s.Workspace, run.ID)
	if err != nil {
		t.Fatal(err)
	}

	req, seq, err := Prompt(other, 0, "ana", "  Explain what you did so far  ", now)
	if err != nil {
		t.Fatal(err)
	}
	if seq != 1 || req.By != "ana" || req.Text != "Explain what you did so far" || !req.At.Equal(now) {
		t.Fatalf("request = %+v at attempt %d, want the prompt of ana at attempt 1", req, seq)
	}

	// The session takes the prompt within the time at which the runner
	// looks, and the console of the attempt shows it while the session runs.
	var lines []journal.ConsoleLine
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(2 * time.Millisecond) {
		during, err := LoadRun(s.Workspace, run.ID)
		if err != nil {
			t.Fatal(err)
		}
		attempt, _, _ := AttemptOf(during, 0)
		if lines, _, _ = Console(during, attempt); len(lines) >= 3 {
			break
		}
	}
	if len(lines) != 3 || lines[1].Kind != journal.LinePrompt || lines[1].By != "ana" || lines[1].Detail != "Explain what you did so far" ||
		lines[2].Kind != journal.LineAnswer || lines[2].Detail != "You asked: Explain what you did so far" {
		t.Fatalf("console = %+v, want the prompt of ana and the answer of the agent", lines)
	}

	close(worker.Hold)
	ended(t, done)

	if run.Status != journal.Completed {
		t.Errorf("status = %s (%s), want the run completed: the gate decided as after every session", run.Status, run.Message)
	}
	attempt, _, _ := AttemptOf(run, 1)
	if lines, _, _ = Console(run, attempt); len(lines) != 4 || lines[1].Kind != journal.LinePrompt || lines[3].Tool != "Write" {
		t.Errorf("console of the record = %+v, want the prompt and the answer kept between the tool calls", lines)
	}
}

func TestPromptRefusesASessionThatIsNotAtWork(t *testing.T) {
	s, run, worker, done := held(t)
	during, err := LoadRun(s.Workspace, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	var noSession *NoSessionError

	// Another attempt than the one whose session runs.
	if _, _, err := Prompt(during, 7, "ana", "Hello", now); !errors.As(err, &noSession) || !strings.Contains(err.Error(), "attempt 1") {
		t.Errorf("err = %v, want that attempt 7 has no session at work and that attempt 1 has", err)
	}
	// The session ended and its gate decides.
	gate := *during
	working := *during.Working
	working.Agent = &journal.AgentRecord{SessionID: "s-1"}
	gate.Working = &working
	if _, _, err := Prompt(&gate, 0, "ana", "Hello", now); !errors.As(err, &noSession) || !strings.Contains(err.Error(), "has ended") {
		t.Errorf("err = %v, want that the session has ended", err)
	}
	// No session: a gate or an action runs.
	none := *during
	none.Working = nil
	if _, _, err := Prompt(&none, 0, "ana", "Hello", now); !errors.As(err, &noSession) {
		t.Errorf("err = %v, want that no session is at work", err)
	}

	close(worker.Hold)
	ended(t, done)

	// The run ended.
	var notAtWork *NotAtWorkError
	if _, _, err := Prompt(run, 0, "ana", "Hello", now); !errors.As(err, &notAtWork) || notAtWork.Status != journal.Completed {
		t.Errorf("err = %v, want that the run is not at work", err)
	}
	for _, attempt := range run.Attempts {
		if asked, _ := run.PromptRequests(attempt.Dir); len(asked) != 0 {
			t.Errorf("a prompt that was refused was written: %+v", asked)
		}
	}
}

func TestPromptRefusesATextThatIsEmptyOrTooLong(t *testing.T) {
	s, run, worker, done := held(t)
	during, err := LoadRun(s.Workspace, run.ID)
	if err != nil {
		t.Fatal(err)
	}

	var notValid *PromptError
	if _, _, err := Prompt(during, 0, "ana", " \n ", now); !errors.As(err, &notValid) || notValid.Message != "The prompt has no text." {
		t.Errorf("err = %v, want that the prompt has no text", err)
	}
	if _, _, err := Prompt(during, 0, "ana", strings.Repeat("x", MaxPrompt+1), now); !errors.As(err, &notValid) || !strings.Contains(notValid.Message, "4001 bytes") {
		t.Errorf("err = %v, want that the prompt is too long", err)
	}
	if _, _, err := Prompt(during, 0, "ana", strings.Repeat("x", MaxPrompt), now); err != nil {
		t.Errorf("a prompt of %d bytes was refused: %v", MaxPrompt, err)
	}

	close(worker.Hold)
	ended(t, done)

	attempt, _, _ := AttemptOf(run, 1)
	lines, _, _ := Console(run, attempt)
	prompts := 0
	for _, line := range lines {
		if line.Kind == journal.LinePrompt {
			prompts++
		}
	}
	if prompts != 1 {
		t.Errorf("console = %+v, want one prompt: the two that were refused left no line", lines)
	}
}
