package ops

import (
	"fmt"
	"strings"
	"time"

	"github.com/teoeter/baukasten-factory/core/journal"
)

// MaxPrompt is how long a prompt of a person may be, in bytes.
const MaxPrompt = 4000

// PromptError says a prompt was not asked because its text is not valid.
type PromptError struct{ Message string }

func (e *PromptError) Error() string { return e.Message }

// NoSessionError says a prompt was not asked because the attempt has no
// agent session that is at work.
type NoSessionError struct {
	ID      string
	Message string
}

func (e *NoSessionError) Error() string { return e.Message }

// Prompt asks the agent session of the attempt seq of run to take a prompt
// of a person, under the name by. Zero means the attempt whose session runs
// now. The program that runs the session reads the request, whatever
// program that is, and the console of the attempt keeps the prompt and the
// answer (ADR-0045). A prompt lifts no protection of the step and spends
// from its limits (BR-0215, BR-0304).
//
// A run that is not at work gives a NotAtWorkError, an attempt whose
// session does not run a NoSessionError, and a text that is empty or longer
// than MaxPrompt a PromptError. The number is that of the attempt that was
// asked.
func Prompt(run *journal.Run, seq int, by, text string, at time.Time) (journal.PromptRequest, int, error) {
	text = strings.TrimSpace(text)
	switch {
	case text == "":
		return journal.PromptRequest{}, 0, &PromptError{Message: "The prompt has no text."}
	case len(text) > MaxPrompt:
		return journal.PromptRequest{}, 0, &PromptError{Message: fmt.Sprintf("The prompt has %d bytes. A prompt may have %d.", len(text), MaxPrompt)}
	case run.Status != journal.Running:
		return journal.PromptRequest{}, 0, &NotAtWorkError{ID: run.ID, Status: run.Status}
	}
	w := run.Working
	switch {
	case w == nil:
		return journal.PromptRequest{}, 0, &NoSessionError{ID: run.ID, Message: fmt.Sprintf("no agent session of run %s is at work: a gate or an action runs", run.ID)}
	case seq != 0 && seq != w.Seq:
		return journal.PromptRequest{}, 0, &NoSessionError{ID: run.ID, Message: fmt.Sprintf("attempt %d of run %s has no session at work: the session that runs is that of attempt %d", seq, run.ID, w.Seq)}
	case w.Agent != nil:
		return journal.PromptRequest{}, 0, &NoSessionError{ID: run.ID, Message: fmt.Sprintf("the session of attempt %d of run %s has ended, and its gate decides now", w.Seq, run.ID)}
	}
	req := journal.PromptRequest{By: by, At: at.UTC(), Text: text}
	if err := run.RequestPrompt(w.Dir, req); err != nil {
		return journal.PromptRequest{}, 0, err
	}
	return req, w.Seq, nil
}
