package report

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/teoeter/baukasten-factory/internal/check"
	"github.com/teoeter/baukasten-factory/internal/gate"
	"github.com/teoeter/baukasten-factory/internal/journal"
)

// SummaryInput is what Summary needs to know about a run.
type SummaryInput struct {
	Run  *journal.Run
	Stat string // what changed, as git prints it; empty when not known
	// StatErr says why the change could not be read. Nil when it was read
	// or when the run did not start from a commit.
	StatErr error
}

// Summary prints one Markdown page about a run. It becomes the description
// of a merge request. A section with nothing to say is left out, except
// "What changed". The tasks of the run, when it worked through a task file,
// come after what changed.
func Summary(w io.Writer, in SummaryInput) {
	run := in.Run
	newest := newestGates(run)

	fmt.Fprintf(w, "## Request\n\n")
	if run.RequestFile != "" {
		title, _, _ := strings.Cut(run.Request, "\n")
		fmt.Fprintf(w, "%s (`%s`)\n\n", title, run.RequestFile)
	} else {
		fmt.Fprintf(w, "%s\n\n", strings.TrimSpace(run.Request))
	}

	fmt.Fprintf(w, "## What changed\n\n")
	if stat := strings.TrimRight(in.Stat, "\n"); stat != "" {
		for _, line := range strings.Split(stat, "\n") {
			fmt.Fprintf(w, "    %s\n", line)
		}
		fmt.Fprintln(w)
	} else if in.StatErr != nil {
		fmt.Fprintf(w, "Not known: the change could not be read (%s).\n\n", in.StatErr)
	} else {
		fmt.Fprintf(w, "Not known: the run did not start from a commit.\n\n")
	}

	if l := run.Ledger; l != nil && len(l.Tasks) > 0 {
		fmt.Fprintf(w, "## Tasks\n\nThe step %s worked through `%s`, one task after the other.\n\n| Task | Title | Status |\n|---|---|---|\n", l.Step, l.File)
		for _, t := range l.Tasks {
			fmt.Fprintf(w, "| %s | %s | %s |\n", t.ID, strings.ReplaceAll(t.Title, "|", `\|`), t.Status)
		}
		fmt.Fprintln(w)
	}

	var rows, open []string
	for _, s := range run.Steps {
		result := newest[s.Loop+"/"+s.Step]
		if result == nil {
			continue
		}
		for _, c := range result.Checks {
			if c.Status != check.StatusSkipped {
				rows = append(rows, fmt.Sprintf("| %s/%s | %s/%s | %s | %s |", s.Loop, s.Step, c.Package, c.Check, c.Type, outcome(c)))
			}
			for _, f := range c.Findings {
				open = append(open, fmt.Sprintf("- `%s/%s` at %s/%s: %s", c.Package, c.Check, s.Loop, s.Step, finding(f)))
			}
		}
	}
	if len(rows) > 0 {
		fmt.Fprintf(w, "## Checks\n\n| Step | Check | Kind | Result |\n|---|---|---|---|\n%s\n\n", strings.Join(rows, "\n"))
	}
	if len(open) > 0 {
		fmt.Fprintf(w, "## Findings that are still open\n\n%s\n\n", strings.Join(open, "\n"))
	}

	for _, s := range slices.Backward(run.Steps) {
		if s.Status == journal.StepPassed && s.Report != "" {
			fmt.Fprintf(w, "## Report of the last agent (%s/%s)\n\n%s\n\n", s.Loop, s.Step, strings.TrimSpace(s.Report))
			break
		}
	}

	if went := howItWent(run); len(went) > 0 {
		fmt.Fprintf(w, "## How the run went\n\n| Step | Agent sessions | Gate |\n|---|---|---|\n%s\n\n", strings.Join(went, "\n"))
	}

	fmt.Fprintln(w, footer(run))
}

// newestGates maps loop/step to the newest gate result of that step.
func newestGates(run *journal.Run) map[string]*gate.Result {
	newest := map[string]*gate.Result{}
	for _, a := range run.Attempts {
		if a.Gate != nil {
			newest[a.Loop+"/"+a.Step] = a.Gate
		}
	}
	return newest
}

// outcome is the result column of a check: its status and, for a judge, its
// score and threshold.
func outcome(c gate.CheckResult) string {
	out := string(c.Status)
	if c.Score != nil && c.Threshold != nil {
		out += fmt.Sprintf(", %.2f of %.2f", *c.Score, *c.Threshold)
	}
	return out
}

// howItWent has one row per step that has attempts.
func howItWent(run *journal.Run) []string {
	var rows []string
	for _, s := range run.Steps {
		sessions, tries := 0, 0
		var failed []string
		var last string
		for _, a := range run.Attempts {
			if a.Loop != s.Loop || a.Step != s.Step {
				continue
			}
			tries++
			if a.Agent != nil {
				sessions++
			}
			if a.Gate == nil {
				continue
			}
			last = a.Gate.Status
			if a.Gate.Status != gate.StatusFail {
				continue
			}
			failed = append(failed, "")
			for _, c := range a.Gate.Checks {
				name := c.Package + "/" + c.Check
				if (c.Status == check.StatusFail || c.Status == check.StatusError) && !slices.Contains(failed, name) {
					failed = append(failed, name)
				}
			}
		}
		if tries == 0 {
			continue
		}
		times, names := 0, []string{}
		for _, f := range failed {
			if f == "" {
				times++
			} else {
				names = append(names, f)
			}
		}
		var verdict string
		switch {
		case times > 0:
			unit := "times"
			if times == 1 {
				unit = "time"
			}
			verdict = fmt.Sprintf("failed %d %s", times, unit)
			if len(names) > 0 {
				verdict += ": " + strings.Join(names, ", ")
			}
		case last == gate.StatusPass:
			verdict = "passed at once"
		case last == gate.StatusPending:
			verdict = "waits for approval"
		default:
			verdict = "no gate result"
		}
		rows = append(rows, fmt.Sprintf("| %s/%s | %d | %s |", s.Loop, s.Step, sessions, verdict))
	}
	return rows
}

// footer is the last line: refused tool calls, cost, run and commit. It
// leaves out what is not known.
func footer(run *journal.Run) string {
	sessions, denied := 0, 0
	for _, a := range run.Attempts {
		if a.Agent != nil {
			sessions++
			denied += len(a.Agent.Denied)
		}
	}
	var parts []string
	if denied > 0 {
		parts = append(parts, fmt.Sprintf("Refused tool calls: %d.", denied))
	}
	unit := "sessions"
	if sessions == 1 {
		unit = "session"
	}
	parts = append(parts, fmt.Sprintf("Cost: $%.2f in %d agent %s.", run.CostUSD, sessions, unit))
	last := fmt.Sprintf("Run `%s`", run.ID)
	if o := run.Origin; o != nil && o.Commit != "" {
		commit := o.Commit
		if len(commit) > 7 {
			commit = commit[:7]
		}
		last += fmt.Sprintf(", from commit `%s`", commit)
	}
	return strings.Join(append(parts, last+"."), " ")
}
