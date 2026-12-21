package cli

import (
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/ops"
	"github.com/teoeter/baukasten-factory/core/report"
)

// at opens the workspace that a run works in, when that is not the
// workspace of s: a run of a run workspace that was named in its home
// workspace (UC-0312).
func at(opts *options, s *ops.Session, run *journal.Run) (*ops.Session, error) {
	workspace := ops.WorkspaceOf(run)
	if ops.SameWorkspace(workspace, s.Workspace) {
		return s, nil
	}
	return ops.Open(workspace, opts.factoryFile)
}

// carryFile brings the file of a request into a run workspace and names it
// there. A file outside the home workspace is read where it is.
func carryFile(home, own *ops.Session, file string) (string, error) {
	path, err := filepath.Abs(file)
	if err != nil {
		return "", err
	}
	value, err := own.CarryIntent(home, path)
	if err != nil {
		return "", err
	}
	if filepath.IsAbs(value) {
		return value, nil
	}
	return filepath.Join(own.Workspace, filepath.FromSlash(value)), nil
}

// allRuns prints one line for each run of the workspace and of its run
// workspaces, the newest first.
func (a App) allRuns(opts *options) error {
	workspace, err := filepath.Abs(opts.workspace)
	if err != nil {
		return err
	}
	runs, missing, err := ops.Runs(workspace)
	if err != nil {
		return err
	}
	for _, place := range missing {
		fmt.Fprintf(a.Stderr, "warning: the run workspace of run %s is missing: %s. Version control still lists it: `git worktree prune` forgets it\n", place.RunID, place.Dir)
	}
	if opts.json {
		type row struct {
			ID           string    `json:"id"`
			Status       string    `json:"status"`
			AtWork       bool      `json:"at_work"`
			Interrupted  bool      `json:"interrupted"`
			CostUSD      float64   `json:"cost_usd"`
			RunWorkspace bool      `json:"run_workspace"`
			Workspace    string    `json:"workspace"`
			StartedAt    time.Time `json:"started_at"`
			Request      string    `json:"request"`
		}
		rows := []row{}
		for _, l := range runs {
			rows = append(rows, row{l.Run.ID, l.Run.Status, l.AtWork, l.Interrupted, l.Run.CostUSD, l.Own, l.Workspace, l.Run.StartedAt, firstLine(l.Run.Request)})
		}
		return report.JSON(a.Stdout, rows)
	}
	if len(runs) == 0 {
		fmt.Fprintln(a.Stdout, "no run yet: start one with `factory produce \"<what to build>\"`")
		return nil
	}
	for _, l := range runs {
		fmt.Fprintf(a.Stdout, "%s  %s  %s  %s%s\n", l.Run.ID, runState(l), usd(l.Run.CostUSD), where(l), firstLine(l.Run.Request))
	}
	return nil
}

// runState is the status of a listed run, with whether a program holds it.
func runState(l ops.Listed) string {
	switch {
	case l.AtWork:
		return l.Run.Status + ", at work"
	case l.Interrupted:
		return l.Run.Status + ", interrupted"
	case l.Run.WorkspaceRemoved != nil:
		return l.Run.Status + ", run workspace removed"
	}
	return l.Run.Status
}

func where(l ops.Listed) string {
	if l.Own {
		return "run workspace  "
	}
	return ""
}

func (a App) workspacesCmd(opts *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "workspaces",
		Short: "List the run workspaces of the workspace, each with its run",
		Long: "List the run workspaces of the workspace: the worktrees that `factory produce --run-workspace` made,\n" +
			"each with its run, the status of that run, and whether it holds changes that are not committed.\n" +
			"`factory workspaces remove <run-id>` removes one and keeps the record of its run.",
		Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			workspace, err := filepath.Abs(opts.workspace)
			if err != nil {
				return err
			}
			places, err := ops.RunWorkspaces(workspace)
			if err != nil {
				return err
			}
			type row struct {
				Run       string `json:"run"`
				Status    string `json:"status"`
				AtWork    bool   `json:"at_work"`
				Changed   int    `json:"changed"`
				Missing   bool   `json:"missing"`
				Workspace string `json:"workspace"`
			}
			rows := []row{}
			for _, place := range places {
				r := row{Run: place.RunID, Missing: place.Missing, Workspace: place.Dir}
				if !place.Missing {
					if run, err := journal.Load(place.Dir, place.RunID); err == nil {
						r.Status = run.Status
					}
					_, r.AtWork = journal.AtWork(place.Dir)
					_, changed := ops.Origin(place.Dir)
					r.Changed = len(changed)
				}
				rows = append(rows, r)
			}
			if opts.json {
				return report.JSON(a.Stdout, rows)
			}
			if len(rows) == 0 {
				fmt.Fprintln(a.Stdout, "no run workspace: `factory produce \"<what to build>\" --run-workspace` makes one for its run")
				return nil
			}
			for _, r := range rows {
				state := r.Status
				switch {
				case r.Missing:
					state = "missing: its folder is gone"
				case state == "":
					state = "no run"
				case r.AtWork:
					state += ", at work"
				}
				if r.Changed > 0 {
					state += ", changes that are not committed"
				}
				fmt.Fprintf(a.Stdout, "%s  %s  %s\n", r.Run, state, r.Workspace)
			}
			return nil
		},
	}
	cmd.AddCommand(a.workspacesRemoveCmd(opts))
	return cmd
}

func (a App) workspacesRemoveCmd(opts *options) *cobra.Command {
	var discard bool
	cmd := &cobra.Command{
		Use:   "remove <run-id>",
		Short: "Remove the run workspace of a run, and keep the record of the run",
		Long: "Remove the run workspace of a run that is not at work. The record of the run and its decisions move\n" +
			"to this workspace first, so `factory status`, `factory stats` and `factory costs` still have the run.\n" +
			"The branch of the run stays in the repository. A run workspace that holds changes that are not\n" +
			"committed is kept, because its run did not release them: --discard removes it all the same.\n" +
			"A run whose run workspace was removed cannot be continued.",
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			workspace, err := filepath.Abs(opts.workspace)
			if err != nil {
				return err
			}
			branch, err := ops.RemoveRunWorkspace(workspace, args[0], discard, time.Now())
			var kept *ops.UnreleasedError
			if errors.As(err, &kept) {
				return fmt.Errorf("%w: --discard", err)
			}
			if err != nil {
				return err
			}
			fmt.Fprintf(a.Stdout, "removed the run workspace of run %s; its record is in this workspace\n", args[0])
			if branch != "" {
				fmt.Fprintf(a.Stdout, "the branch %s stays in the repository\n", branch)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&discard, "discard", false, "remove the run workspace also when it holds changes that are not committed; they are lost")
	return cmd
}
