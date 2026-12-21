package report

import (
	"fmt"
	"io"
	"strings"

	"github.com/teoeter/baukasten-factory/core/journal"
)

// Run prints where a run stands: its status, what it cost, and every step
// with the agent sessions it took.
func Run(w io.Writer, r *journal.Run) {
	sessions := 0
	perStep := map[string]int{}
	costOf := map[string]float64{}
	for _, a := range r.Attempts {
		if a.Agent != nil {
			sessions++
			perStep[a.Loop+"/"+a.Step]++
			costOf[a.Loop+"/"+a.Step] += a.Agent.CostUSD
		}
	}

	fmt.Fprintf(w, "run %s: %s\n", r.ID, r.Status)
	if r.RequestFile != "" {
		title, _, _ := strings.Cut(r.Request, "\n")
		fmt.Fprintf(w, "  request: %s (%s)\n", title, r.RequestFile)
	} else {
		fmt.Fprintf(w, "  request: %s\n", oneLine(r.Request))
	}
	fmt.Fprintf(w, "  cost:    $%.2f in %d agent session(s)\n", r.CostUSD, sessions)
	if o := r.Origin; o != nil && o.Commit != "" {
		base := o.Commit
		if len(base) > 12 {
			base = base[:12]
		}
		if o.Dirty {
			base += ", with changes that were not committed"
		}
		fmt.Fprintf(w, "  base:    %s\n", base)
	}
	if r.Message != "" {
		fmt.Fprintf(w, "  note:    %s\n", r.Message)
	}
	fmt.Fprintln(w)
	for _, s := range r.Steps {
		line := fmt.Sprintf("  %-17s %s/%s", s.Status, s.Loop, s.Step)
		if n := perStep[s.Loop+"/"+s.Step]; n > 0 {
			line += fmt.Sprintf("  (%d agent session(s), $%.2f)", n, costOf[s.Loop+"/"+s.Step])
		}
		fmt.Fprintln(w, line)
	}
	Tasks(w, r)
}

// Tasks prints the tasks of a run's ledger with their status. It prints
// nothing for a run without one.
func Tasks(w io.Writer, r *journal.Run) {
	l := r.Ledger
	if l == nil {
		return
	}
	fmt.Fprintf(w, "\n  tasks of %s, from %s:\n", l.Step, l.File)
	for _, t := range l.Tasks {
		fmt.Fprintf(w, "  %-17s %s  %s\n", t.Status, t.ID, t.Title)
	}
}

// oneLine shortens a request to its first line, for a summary.
func oneLine(text string) string {
	for i, r := range text {
		if r == '\n' {
			return text[:i] + " ..."
		}
	}
	return text
}
