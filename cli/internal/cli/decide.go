package cli

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/ops"
	"github.com/teoeter/baukasten-factory/core/report"
)

// waitWords says in words why a run waits for a person.
var waitWords = map[string]string{
	ops.WaitApproval: "waits for an approval",
	ops.WaitGate:     "failed its gate",
	ops.WaitBudget:   "stopped at its cost limit",
}

// firstLine is the first line of a request that says something.
func firstLine(request string) string {
	for _, line := range strings.Split(request, "\n") {
		if line = strings.TrimSpace(strings.TrimLeft(line, "# ")); line != "" {
			return line
		}
	}
	return ""
}

func (a App) waitingCmd(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "waiting",
		Short: "List the runs that wait for a person: for an approval, after a failed gate, or at their cost limit",
		Long: "List the runs of the workspace that wait for a person. A run waits when a gate waits for an approval,\n" +
			"when a step still failed its gate after the last attempt, or when the run stopped at its cost limit.\n" +
			"A run that a person left with `factory leave` no longer waits.",
		Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			workspace, err := filepath.Abs(opts.workspace)
			if err != nil {
				return err
			}
			waits, err := ops.Waits(workspace)
			if err != nil {
				return err
			}
			if opts.json {
				type row struct {
					Run     string    `json:"run"`
					Kind    string    `json:"kind"`
					Step    string    `json:"step"`
					Since   time.Time `json:"since"`
					CostUSD float64   `json:"cost_usd"`
					Request string    `json:"request"`
				}
				rows := []row{}
				for _, w := range waits {
					rows = append(rows, row{w.Run.ID, w.Kind, w.Addr.String(), w.Since, w.Run.CostUSD, firstLine(w.Run.Request)})
				}
				return report.JSON(a.Stdout, rows)
			}
			if len(waits) == 0 {
				fmt.Fprintln(a.Stdout, "no run waits for a person")
				return nil
			}
			fmt.Fprintf(a.Stdout, "%d run(s) wait for a person\n", len(waits))
			kinds := map[string]bool{}
			for _, w := range waits {
				kinds[w.Kind] = true
				fmt.Fprintf(a.Stdout, "  %s  %s at %s  since %s  $%.2f  %s\n", w.Run.ID, waitWords[w.Kind], w.Addr, w.Since.Local().Format("2006-01-02 15:04"), w.Run.CostUSD, firstLine(w.Run.Request))
			}
			fmt.Fprintln(a.Stdout)
			if kinds[ops.WaitApproval] {
				fmt.Fprintln(a.Stdout, "an approval: factory approve, then factory produce --resume <run-id>")
			}
			if kinds[ops.WaitGate] {
				fmt.Fprintln(a.Stdout, "a failed gate: repair the files, then factory produce --resume <run-id>; add --work to give the findings to the agent again; or factory leave <run-id>")
			}
			if kinds[ops.WaitBudget] {
				fmt.Fprintln(a.Stdout, "a cost limit: raise budget_usd in the runner settings, then factory produce --resume <run-id>; or factory leave <run-id>")
			}
			return nil
		},
	}
}

func (a App) leaveCmd(opts *options) *cobra.Command {
	var by string
	cmd := &cobra.Command{
		Use:   "leave [run-id]",
		Short: "Leave a run that failed its gate or stopped at its cost limit as it is; without an id, the latest run",
		Long: "Record that a person leaves a run as it is: failed at its gate, or stopped at its cost limit. Nothing\n" +
			"starts and nothing is spent. The run keeps its status and no longer shows in `factory waiting`. It can\n" +
			"still be continued later with `factory produce --resume <run-id>`.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			workspace, err := filepath.Abs(opts.workspace)
			if err != nil {
				return err
			}
			id := latest
			if len(args) == 1 {
				id = args[0]
			}
			run, err := ops.LoadRun(workspace, id)
			if err != nil {
				return err
			}
			if err := ops.Leave(run, by, time.Now()); err != nil {
				return err
			}
			fmt.Fprintf(a.Stdout, "run %s was left %s by %s\n", run.ID, run.Status, by)
			return nil
		},
	}
	cmd.Flags().StringVar(&by, "by", person(), "who leaves the run; the record of the run keeps the name")
	return cmd
}

func (a App) decisionsCmd(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "decisions",
		Short: "Print every decision of a person at the gates of the factory, the newest first",
		Long: "Print the log of decisions: every approval and every rejection that a person gave, with the time,\n" +
			"the person, the run, the gate and the check, the number of files and their digest, and the reason of\n" +
			"a rejection. A decision stays in the log when a later one is given at the same check.",
		Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			workspace, err := filepath.Abs(opts.workspace)
			if err != nil {
				return err
			}
			log, err := ops.Decisions(workspace)
			if err != nil {
				return err
			}
			slices.Reverse(log)
			if opts.json {
				return report.JSON(a.Stdout, log)
			}
			if len(log) == 0 {
				fmt.Fprintln(a.Stdout, "no decision was recorded")
				return nil
			}
			for _, d := range log {
				run := "no run"
				if d.Run != "" {
					run = "run " + d.Run
				}
				fmt.Fprintf(a.Stdout, "%s  %s %s %s at gate %s/%s, %s: %d file(s), %s\n", d.At.Local().Format("2006-01-02 15:04"), d.By, d.Decision, d.Check, d.Loop, d.Step, run, d.Files, d.Digest)
				if d.Reason != "" {
					fmt.Fprintf(a.Stdout, "    reason: %s\n", d.Reason)
				}
			}
			return nil
		},
	}
}

func (a App) changesCmd(opts *options) *cobra.Command {
	var file string
	var whole bool
	cmd := &cobra.Command{
		Use:   "changes [run-id]",
		Short: "Print what a run changed in one file, against the commit it started from; without an id, the latest run",
		Long: "Print the changes of one file of the workspace against the commit that a run started from, as git\n" +
			"writes them. A new file is printed whole. --whole prints the file as it is now. It reads only.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			s, err := load(opts)
			if err != nil {
				return err
			}
			id := latest
			if len(args) == 1 {
				id = args[0]
			}
			run, err := ops.LoadRun(s.Workspace, id)
			if err != nil {
				return err
			}
			if s, err = at(opts, s, run); err != nil {
				return err
			}
			change, err := s.FileChange(run, file)
			if err != nil {
				return err
			}
			if opts.json {
				return report.JSON(a.Stdout, map[string]any{"run": run.ID, "path": change.Path, "state": change.State, "added": change.Added, "removed": change.Removed, "diff": change.Diff, "content": change.Content, "cut": change.Cut, "binary": change.Binary})
			}
			switch {
			case change.Binary:
				fmt.Fprintf(a.Stdout, "%s is not text\n", change.Path)
			case whole:
				fmt.Fprint(a.Stdout, change.Content)
			case change.State == "":
				fmt.Fprintf(a.Stdout, "run %s started from no commit, so there is nothing to compare %s with: --whole prints the file\n", run.ID, change.Path)
			case change.Diff == "":
				fmt.Fprintf(a.Stdout, "%s did not change since run %s started\n", change.Path, run.ID)
			default:
				fmt.Fprintf(a.Stdout, "%s: %s, +%d -%d since run %s started\n", change.Path, change.State, change.Added, change.Removed, run.ID)
				fmt.Fprint(a.Stdout, change.Diff)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&file, "file", "", "the file, relative to the workspace")
	cmd.Flags().BoolVar(&whole, "whole", false, "print the whole file as it is now")
	_ = cmd.MarkFlagRequired("file")
	return cmd
}

// waitingAt gives the id of the newest run when it waits for an approval at
// the gate at addr, for the log of decisions. It is empty when no run does.
func waitingAt(workspace string, loop, step string) string {
	run, err := journal.Latest(workspace)
	if err != nil {
		return ""
	}
	if addr, ok := ops.Waiting(run); ok && addr.Loop == loop && addr.Step == step {
		return run.ID
	}
	return ""
}
