package view

import (
	"cmp"
	"slices"
	"time"

	"github.com/teoeter/baukasten-factory/core/check"
	"github.com/teoeter/baukasten-factory/core/gate"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/ops"
)

// Why a run waits for a person: the kinds are the ones of the engine
// (BR-0216).
const (
	WaitApproval = ops.WaitApproval
	WaitGate     = ops.WaitGate
	WaitBudget   = ops.WaitBudget
)

// Wait is one run that waits for a person, as the inbox lists it.
type Wait struct {
	// ID is the id of the run.
	ID   string `json:"id"`
	Kind string `json:"kind"`
	// Title is the first line of the request of the run.
	Title string `json:"title"`
	// Loop and Step name the step that the run waits at.
	Loop string `json:"loop"`
	Step string `json:"step"`
	// Since is when the run began to wait.
	Since   time.Time `json:"since"`
	CostUSD float64   `json:"cost_usd"`
	// LimitUSD is the cost limit of the run. Zero means no limit.
	LimitUSD    float64 `json:"limit_usd"`
	StepsPassed int     `json:"steps_passed"`
	StepsTotal  int     `json:"steps_total"`
	// States is the state of each step of the run, in the order the factory
	// reaches its gates.
	States []string `json:"states"`
	// Agent says an agent works at the step, so that the step can repair
	// what a person rejects.
	Agent bool `json:"agent"`
	// Attempts is how often the work of the step was done, of MaxAttempts.
	Attempts    int `json:"attempts"`
	MaxAttempts int `json:"max_attempts"`
	// Sessions counts the agent sessions of the run.
	Sessions int `json:"sessions"`
	// Files is how many files the approval covers, and AsksAgain says a
	// person decided before and a file changed since. For an approval.
	Files     int  `json:"files"`
	AsksAgain bool `json:"asks_again"`
	// Check is the check that fails, as package/check: a judge when one
	// fails. Score and Threshold are set for a judge. Findings counts the
	// findings of the last gate. For a failed gate.
	Check     string   `json:"check"`
	Score     *float64 `json:"score"`
	Threshold *float64 `json:"threshold"`
	Findings  int      `json:"findings"`
}

// order is how the inbox sorts the kinds: what one answer lets go on comes
// first.
var order = map[string]int{WaitApproval: 0, WaitGate: 1, WaitBudget: 2}

// Waiting lists every run of the workspace that waits for a person: first
// the approvals, then the failed gates, then the cost limits, and in each
// kind the longest wait first.
func (w Workspace) Waiting() ([]Wait, error) {
	waits, err := ops.Waits(w.Dir)
	if err != nil {
		return nil, err
	}
	f, lim := w.open()
	// A workspace whose factory does not open still lists what waits.
	sess, _ := ops.Open(w.Dir, "")
	out := []Wait{}
	for _, wait := range waits {
		// The files of a run are in the workspace that it works in.
		in := sess
		if at := ops.WorkspaceOf(wait.Run); !ops.SameWorkspace(at, w.Dir) {
			in, _ = ops.Open(at, "")
		}
		out = append(out, waitOf(wait, f, lim, in))
	}
	slices.SortStableFunc(out, func(a, b Wait) int {
		return cmp.Or(cmp.Compare(order[a.Kind], order[b.Kind]), a.Since.Compare(b.Since))
	})
	return out, nil
}

func waitOf(wait ops.Wait, f Factory, lim limits, sess *ops.Session) Wait {
	rec := wait.Run
	run := runOf(rec, f, lim)
	out := Wait{
		ID:          rec.ID,
		Kind:        wait.Kind,
		Title:       run.Title,
		Loop:        wait.Addr.Loop,
		Step:        wait.Addr.Step,
		Since:       wait.Since,
		CostUSD:     rec.CostUSD,
		LimitUSD:    run.LimitUSD,
		StepsPassed: run.StepsPassed,
		StepsTotal:  run.StepsTotal,
		States:      []string{},
		Sessions:    sessions(rec),
	}
	for _, st := range run.Steps {
		out.States = append(out.States, st.State)
		if st.Loop == out.Loop && st.Step == out.Step {
			out.Attempts, out.MaxAttempts = st.Attempts, st.MaxAttempts
		}
	}
	if step, ok := find(f.Steps, out.Loop, out.Step); ok {
		out.Agent = step.Agent
	}

	switch wait.Kind {
	case WaitApproval:
		if sess == nil {
			break
		}
		pending, err := sess.Pending(wait.Addr)
		if err != nil {
			break
		}
		for _, p := range pending {
			out.Files += len(p.Files)
			if decided, err := ops.Decided(sess.Workspace, wait.Addr, p.Check); err == nil && decided != nil && decided.Digest != p.Digest {
				out.AsksAgain = true
			}
		}
	case WaitGate:
		if _, result, ok := ops.FailedGate(rec); ok {
			failing := failingCheck(*result)
			if failing != nil {
				out.Check, out.Score, out.Threshold = failing.Package+"/"+failing.Check, failing.Score, failing.Threshold
			}
			out.Findings = findingsOf(*result)
		}
	}
	return out
}

// sessions counts the agent sessions of a run.
func sessions(rec *journal.Run) int {
	n := 0
	for _, a := range rec.Attempts {
		if a.Agent != nil {
			n++
		}
	}
	return n
}

// failingCheck is the check that made a gate fail: the first judge that
// failed, else the first check that failed or could not decide. Nil when
// none did.
func failingCheck(result gate.Result) *gate.CheckResult {
	var first *gate.CheckResult
	for i, c := range result.Checks {
		if c.Status != check.StatusFail && c.Status != check.StatusError {
			continue
		}
		if c.Type == "judge" {
			return &result.Checks[i]
		}
		if first == nil {
			first = &result.Checks[i]
		}
	}
	return first
}

// findingsOf counts the findings of a gate. What an approval check says
// while it waits is not a finding.
func findingsOf(result gate.Result) int {
	n := 0
	for _, c := range result.Checks {
		if c.Status != check.StatusPending {
			n += len(c.Findings)
		}
	}
	return n
}

// find looks for a step of the factory by its loop and its name.
func find(steps []FactoryStep, loop, step string) (FactoryStep, bool) {
	for _, s := range steps {
		if s.Loop == loop && s.Step == step {
			return s, true
		}
		if found, ok := find(s.Steps, loop, step); ok {
			return found, true
		}
	}
	return FactoryStep{}, false
}
