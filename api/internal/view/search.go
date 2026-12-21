package view

import (
	"strings"

	"github.com/teoeter/baukasten-factory/core/journal"
)

// What a person can do from the search.
const (
	// ActionDecide opens the decision of a run that waits for a person.
	ActionDecide = "decide"
	// ActionStart starts a run.
	ActionStart = "start"
	// ActionStop stops the newest run, which is at work, after its step.
	ActionStop = "stop"
	// ActionPack packs a skill onto a step.
	ActionPack = "pack"
)

// maxFound is how many runs the search gives without a text.
const maxFound = 6

// Search is what a person finds from any view: what can be done now, and
// the runs, the steps and the packages that match a text (UC-0705).
type Search struct {
	Q        string        `json:"q"`
	Actions  []FoundAction `json:"actions"`
	Runs     []RunCost     `json:"runs"`
	Steps    []FoundStep   `json:"steps"`
	Packages []FoundModule `json:"packages"`
}

// FoundAction is one thing that a person can do now. The web UI writes its
// sentence and knows where it leads.
type FoundAction struct {
	Kind string `json:"kind"`
	// Run, Title, Loop, Step and Wait name the run that waits, for a
	// decision, and the run to stop.
	Run   string `json:"run"`
	Title string `json:"title"`
	Loop  string `json:"loop"`
	Step  string `json:"step"`
	Wait  string `json:"wait"`
}

// FoundStep is one step of the newest run.
type FoundStep struct {
	// Run is the id of the newest run. Empty when no run was recorded: the
	// step is then one of the factory.
	Run   string `json:"run"`
	Loop  string `json:"loop"`
	Step  string `json:"step"`
	State string `json:"state"`
	// Checks counts the checks at the gate of the step.
	Checks int `json:"checks"`
}

// FoundModule is one installed package.
type FoundModule struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// holds reports whether a text holds every word of what a person typed,
// without regard to case. Nothing typed matches everything.
func holds(words []string, parts ...string) bool {
	text := strings.ToLower(strings.Join(parts, " "))
	for _, word := range words {
		if !strings.Contains(text, word) {
			return false
		}
	}
	return true
}

// Search gives what can be done now, and what matches q. Without a text it
// gives the newest runs and the steps of the newest run, and no package.
// Each list comes from an operation that a command has too: the runs, what
// waits, the plan of the factory, the packages.
func (w Workspace) Search(q string) (Search, error) {
	q = strings.TrimSpace(q)
	words := strings.Fields(strings.ToLower(q))
	out := Search{Q: q, Actions: []FoundAction{}, Runs: []RunCost{}, Steps: []FoundStep{}, Packages: []FoundModule{}}

	waits, err := w.Waiting()
	if err != nil {
		return out, err
	}
	for _, wait := range waits {
		if holds(words, "decide", wait.Kind, wait.Title, wait.Step, "gate", "approve", "inbox") {
			out.Actions = append(out.Actions, FoundAction{Kind: ActionDecide, Run: wait.ID, Title: wait.Title, Loop: wait.Loop, Step: wait.Step, Wait: wait.Kind})
		}
	}
	if holds(words, "start a new run") {
		out.Actions = append(out.Actions, FoundAction{Kind: ActionStart})
	}

	costs, err := w.Costs()
	if err != nil {
		return out, err
	}
	if len(costs.Runs) > 0 && costs.Runs[0].Status == journal.Running && holds(words, "stop this run after the current step", costs.Runs[0].Title) {
		newest := costs.Runs[0]
		out.Actions = append(out.Actions, FoundAction{Kind: ActionStop, Run: newest.ID, Title: newest.Title, Loop: newest.Loop, Step: newest.Step})
	}
	f := w.Factory()
	if f.Valid && holds(words, "pack a skill onto a block step design") {
		out.Actions = append(out.Actions, FoundAction{Kind: ActionPack})
	}

	for _, run := range costs.Runs {
		if len(words) == 0 && len(out.Runs) == maxFound {
			break
		}
		if holds(words, run.Title, run.ID, run.Status, run.Step, run.Wait) {
			out.Runs = append(out.Runs, run)
		}
	}

	// The steps of the newest run, or of the factory when no run was
	// recorded, with the checks of each gate.
	checks := map[string]int{}
	var order []FactoryStep
	var flat func(steps []FactoryStep)
	flat = func(steps []FactoryStep) {
		for _, s := range steps {
			flat(s.Steps)
			checks[s.Loop+"/"+s.Step] = len(s.Checks)
			order = append(order, s)
		}
	}
	flat(f.Steps)
	if run, err := w.Run("latest"); err == nil {
		for _, s := range run.Steps {
			if holds(words, s.Step, s.Loop, "loop", s.State) {
				out.Steps = append(out.Steps, FoundStep{Run: run.ID, Loop: s.Loop, Step: s.Step, State: s.State, Checks: checks[s.Loop+"/"+s.Step]})
			}
		}
	} else {
		for _, s := range order {
			if holds(words, s.Step, s.Loop, "loop") {
				out.Steps = append(out.Steps, FoundStep{Loop: s.Loop, Step: s.Step, State: StateTodo, Checks: len(s.Checks)})
			}
		}
	}

	if len(words) > 0 {
		for _, p := range w.Packages().Packages {
			if holds(words, p.Name, p.Description, "package module") {
				out.Packages = append(out.Packages, FoundModule{Name: p.Name, Description: p.Description})
			}
		}
	}
	return out, nil
}
