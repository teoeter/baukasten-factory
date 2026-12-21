// Package agent defines what the runner needs from the program that does a
// step's work: one session, started with a task, that changes files in the
// workspace and ends with a report.
package agent

import (
	"context"
	"time"
)

// Task is the work of one step, for one attempt.
type Task struct {
	// Workspace is the directory the agent works in.
	Workspace string
	// System is added to the agent's system prompt: the rules of the factory
	// and the step brief.
	System string
	// Prompt is what the agent is asked to do.
	Prompt string
	// Model is the model to use. Empty means the backend's default.
	Model string
	// Tools are the permission rules the agent is allowed. Everything else is denied.
	Tools []string
	// DenyTools are permission rules the agent is refused, also where a rule
	// in Tools would allow the call.
	DenyTools []string
	// Protected are workspace paths the agent must not change. A trailing
	// slash marks a directory.
	Protected []string
	// BudgetUSD limits the session. Zero means no limit.
	BudgetUSD float64
	// Timeout limits the session. Zero means no limit.
	Timeout time.Duration
	// OnActivity hears what the agent does while the session runs. Nil means
	// nobody listens. A backend that cannot tell never calls it.
	OnActivity func(Activity)
	// OnCall hears each tool call of the session when it ended, with what
	// came back. Nil means nobody listens. A backend that cannot tell never
	// calls it.
	OnCall func(Call)
	// Prompts gives what a person tells the agent while the session runs
	// (ADR-0045). Nil means nobody can. A backend that cannot take input
	// while it runs never reads it. A backend stops reading when the
	// session takes no more input.
	Prompts <-chan Prompt
	// OnPrompt hears a prompt when the session took it, and OnAnswer what
	// the agent said first after it. Nil means nobody listens.
	OnPrompt func(Prompt)
	OnAnswer func(Answer)
}

// A backend never calls two of the callbacks of one task at the same time.

// Prompt is what a person tells the agent of a session that runs.
type Prompt struct {
	// By is the name of the person.
	By string
	// At is when the person wrote it.
	At   time.Time
	Text string
}

// Answer is what the agent said first after a prompt.
type Answer struct {
	At   time.Time
	Text string
}

// Activity is the newest action of a running session.
type Activity struct {
	// Turns counts the agent's turns so far.
	Turns int
	// Tool is the tool the agent calls, and Detail a short form of what it
	// asks the tool to do: a path, a command or a pattern.
	Tool   string
	Detail string
}

// Call is one tool call of a session that ended: what the agent asked for
// and what came back.
type Call struct {
	// ID names the call in the backend. Result.Refused uses the same ids.
	ID string
	// At is when the agent made the call.
	At time.Time
	// Tool and Detail are as in Activity.
	Tool   string
	Detail string
	// Output is what the tool gave back, cut at a fixed length. Cut says
	// that it was longer.
	Output string
	Cut    bool
	// Failed says the tool gave an error.
	Failed   bool
	Duration time.Duration
}

// Result is what one session produced besides the files it changed.
type Result struct {
	// SessionID identifies the session in the backend, for inspection.
	SessionID string
	// Report is the agent's last message. A session that a person prompted
	// can have more than one turn: the report is then the last message of
	// each turn, in order.
	Report string
	// Model names the model, or the models, that did the work, as the
	// backend reports them. Empty when the backend does not tell.
	Model   string
	CostUSD float64
	Turns   int
	// Denied names every tool call the permission rules refused, as the
	// tool and a short form of what it was asked to do. It shows what the
	// agent wanted beyond the tools its step allows.
	Denied []string
	// Refused holds the ids of the calls that were refused, as Call.ID
	// names them. Empty when the backend does not tell.
	Refused  []string
	Duration time.Duration
}

// Agent runs one session. A non-nil error means the session did not finish
// its work; the Result returned with it still carries what the session cost.
type Agent interface {
	Run(ctx context.Context, task Task) (Result, error)
}
