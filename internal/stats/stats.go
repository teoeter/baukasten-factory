// Package stats sums up the recorded runs of a workspace: how many complete,
// what a completed run costs, where the work is done again and which checks
// fail. These are the numbers to compare before and after a change to an
// instruction, a check or a model.
package stats

import (
	"cmp"
	"fmt"
	"io"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/teoeter/baukasten-factory/internal/check"
	"github.com/teoeter/baukasten-factory/internal/gate"
	"github.com/teoeter/baukasten-factory/internal/journal"
)

// Summary is what the runs of a workspace add up to.
type Summary struct {
	Runs     int            `json:"runs"`
	ByStatus map[string]int `json:"by_status"`
	// CostUSD is what all agent sessions of all runs cost. A judge call is
	// not in it: the record of a run does not hold its cost.
	CostUSD  float64 `json:"cost_usd"`
	Sessions int     `json:"sessions"`
	// CostPerCompletedUSD is CostUSD divided by the number of completed
	// runs: a run that failed is paid for by the ones that complete. Zero
	// when no run completed.
	CostPerCompletedUSD float64 `json:"cost_per_completed_usd"`
	// Steps are in the order the runs reached them.
	Steps []Step `json:"steps"`
	// Checks are sorted by how often they failed, the highest rate first.
	Checks []Check `json:"checks"`
	// Refused counts the tool calls that the permission rules of a step
	// refused. RefusedCalls has the most frequent ones first.
	Refused      int       `json:"refused"`
	RefusedCalls []Refusal `json:"refused_calls"`
	// Escalated counts the runs that failed because a gate still failed
	// after the last attempt, because an action failed that no agent could
	// repair, or because a task file is not valid and a person must repair it:
	// the factory gave up and a person had to act.
	Escalated int `json:"escalated"`
	// TopFindings are the rules and criteria that failed most often, the
	// most frequent first. Each is a place where an instruction is unclear
	// or a check is missing earlier in the factory.
	TopFindings []FindingCount `json:"top_findings"`
}

// FindingCount is how often one finding came back.
type FindingCount struct {
	Check string `json:"check"` // as package/check
	// Key is the rule of a validator's finding or the criterion of a
	// judge's. Empty for a finding that has neither.
	Key   string `json:"key"`
	Count int    `json:"count"`
}

// Step is what happened at one step over all runs.
type Step struct {
	Step string `json:"step"`
	// Runs counts the runs that reached the step.
	Runs     int     `json:"runs"`
	Sessions int     `json:"sessions"`
	CostUSD  float64 `json:"cost_usd"`
	// Gates counts how often the gate of the step ran, and GateFails how
	// often it failed. A gate that waits for a person did not fail.
	Gates     int `json:"gates"`
	GateFails int `json:"gate_fails"`
	// FirstPass counts the runs in which the first gate of the step did not
	// fail. With Runs it gives the share of work that was right at once.
	FirstPass int `json:"first_pass"`
}

// Check is how one check decided over all runs.
type Check struct {
	Check string `json:"check"` // as package/check
	Type  string `json:"type"`
	// Ran counts the times the check gave a verdict. A check that was
	// skipped or waits for a person gave none.
	Ran    int `json:"ran"`
	Failed int `json:"failed"`
	// MeanScore is the mean score of a judge.
	MeanScore *float64 `json:"mean_score,omitempty"`
}

// Refusal is one refused tool call and how often it was tried.
type Refusal struct {
	Call  string `json:"call"`
	Count int    `json:"count"`
}

// Summarise adds up runs.
func Summarise(runs []*journal.Run) Summary {
	s := Summary{ByStatus: map[string]int{}, Steps: []Step{}, Checks: []Check{}, RefusedCalls: []Refusal{}, TopFindings: []FindingCount{}}
	findings := map[FindingCount]int{}
	steps := map[string]*Step{}
	checks := map[string]*Check{}
	scores := map[string][]float64{}
	refused := map[string]int{}
	var stepOrder, checkOrder []string

	for _, run := range runs {
		s.Runs++
		s.ByStatus[run.Status]++
		s.CostUSD += run.CostUSD
		reached := map[string]bool{}
		gateSeen := map[string]bool{}
		if run.Status == journal.Failed && (run.Reason == journal.ReasonGate || run.Reason == journal.ReasonAction || run.Reason == journal.ReasonTasks) {
			s.Escalated++
		}

		for _, a := range run.Attempts {
			name := a.Loop + "/" + a.Step
			st := steps[name]
			if st == nil {
				st = &Step{Step: name}
				steps[name] = st
				stepOrder = append(stepOrder, name)
			}
			if !reached[name] {
				reached[name] = true
				st.Runs++
			}
			if a.Agent != nil {
				s.Sessions++
				st.Sessions++
				st.CostUSD += a.Agent.CostUSD
				for _, call := range a.Agent.Denied {
					s.Refused++
					refused[call]++
				}
			}
			if a.Gate == nil {
				continue
			}
			st.Gates++
			if !gateSeen[name] {
				gateSeen[name] = true
				if a.Gate.Status != gate.StatusFail {
					st.FirstPass++
				}
			}
			if a.Gate.Status == gate.StatusFail {
				st.GateFails++
			}
			for _, c := range a.Gate.Checks {
				if c.Status == check.StatusFail || c.Status == check.StatusWarn {
					for _, f := range c.Findings {
						findings[FindingCount{Check: c.Package + "/" + c.Check, Key: cmp.Or(f.Rule, f.Criterion)}]++
					}
				}
				if c.Status == check.StatusSkipped || c.Status == check.StatusPending {
					continue
				}
				id := c.Package + "/" + c.Check
				ck := checks[id]
				if ck == nil {
					ck = &Check{Check: id, Type: c.Type}
					checks[id] = ck
					checkOrder = append(checkOrder, id)
				}
				ck.Ran++
				if c.Status != check.StatusPass {
					ck.Failed++
				}
				if c.Score != nil {
					scores[id] = append(scores[id], *c.Score)
				}
			}
		}
	}

	if done := s.ByStatus[journal.Completed]; done > 0 {
		s.CostPerCompletedUSD = s.CostUSD / float64(done)
	}
	for _, name := range stepOrder {
		s.Steps = append(s.Steps, *steps[name])
	}
	for _, id := range checkOrder {
		ck := *checks[id]
		if all := scores[id]; len(all) > 0 {
			sum := 0.0
			for _, score := range all {
				sum += score
			}
			mean := sum / float64(len(all))
			ck.MeanScore = &mean
		}
		s.Checks = append(s.Checks, ck)
	}
	slices.SortStableFunc(s.Checks, func(a, b Check) int {
		return cmp.Or(cmp.Compare(rate(b), rate(a)), cmp.Compare(b.Failed, a.Failed), cmp.Compare(a.Check, b.Check))
	})
	for call, count := range refused {
		s.RefusedCalls = append(s.RefusedCalls, Refusal{Call: call, Count: count})
	}
	slices.SortFunc(s.RefusedCalls, func(a, b Refusal) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Call, b.Call))
	})
	for key, n := range findings {
		key.Count = n
		s.TopFindings = append(s.TopFindings, key)
	}
	slices.SortFunc(s.TopFindings, func(a, b FindingCount) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Check, b.Check), cmp.Compare(a.Key, b.Key))
	})
	if len(s.TopFindings) > maxFindings {
		s.TopFindings = s.TopFindings[:maxFindings]
	}
	return s
}

func rate(c Check) float64 {
	if c.Ran == 0 {
		return 0
	}
	return float64(c.Failed) / float64(c.Ran)
}

// statusOrder is the order in which Text names the statuses of the runs.
var statusOrder = []string{journal.Completed, journal.Failed, journal.Awaiting, journal.Stopped, journal.Running}

// maxRefusals is how many different refused calls Text lists.
const maxRefusals = 10

// maxFindings is how many different findings a summary lists.
const maxFindings = 10

// Text prints a summary for a person.
func Text(w io.Writer, s Summary) {
	if s.Runs == 0 {
		fmt.Fprintln(w, "no runs: start one with `factory produce`")
		return
	}
	var parts []string
	for _, status := range statusOrder {
		if n := s.ByStatus[status]; n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n, status))
		}
	}
	fmt.Fprintf(w, "%d run(s): %s\n", s.Runs, strings.Join(parts, ", "))
	fmt.Fprintf(w, "cost: $%.2f in %d agent session(s)", s.CostUSD, s.Sessions)
	if s.CostPerCompletedUSD > 0 {
		fmt.Fprintf(w, ", $%.2f for each completed run", s.CostPerCompletedUSD)
	}
	fmt.Fprintln(w)
	fmt.Fprintf(w, "escalated to a person: %d of %d run(s)\n", s.Escalated, s.Runs)

	fmt.Fprintln(w, "\nsteps")
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "  step\truns\tsessions for each run\tgate failed\tfirst pass\tcost for each run")
	for _, st := range s.Steps {
		fmt.Fprintf(tw, "  %s\t%d\t%.1f\t%d of %d\t%d/%d\t$%.2f\n", st.Step, st.Runs, float64(st.Sessions)/float64(st.Runs), st.GateFails, st.Gates, st.FirstPass, st.Runs, st.CostUSD/float64(st.Runs))
	}
	tw.Flush()

	fmt.Fprintln(w, "\nchecks, the ones that failed most often first")
	tw = tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "  check\ttype\tfailed\t")
	for _, c := range s.Checks {
		score := ""
		if c.MeanScore != nil {
			score = fmt.Sprintf("mean score %.2f", *c.MeanScore)
		}
		fmt.Fprintf(tw, "  %s\t%s\t%d of %d\t%s\n", c.Check, c.Type, c.Failed, c.Ran, score)
	}
	tw.Flush()

	if s.Refused > 0 {
		fmt.Fprintf(w, "\n%d tool call(s) were refused\n", s.Refused)
		for i, r := range s.RefusedCalls {
			if i == maxRefusals {
				fmt.Fprintf(w, "  ... and %d more\n", len(s.RefusedCalls)-maxRefusals)
				break
			}
			fmt.Fprintf(w, "  %dx %s\n", r.Count, r.Call)
		}
	}

	if len(s.TopFindings) > 0 {
		fmt.Fprintln(w, "\nmost frequent findings")
		for _, f := range s.TopFindings {
			fmt.Fprintf(w, "  %dx  %s  %s\n", f.Count, f.Check, f.Key)
		}
	}
}
