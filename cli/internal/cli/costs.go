package cli

import (
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/teoeter/baukasten-factory/core/ops"
	"github.com/teoeter/baukasten-factory/core/report"
)

// usd writes an amount as a person reads it: $1.50.
func usd(amount float64) string { return "$" + strconv.FormatFloat(amount, 'f', 2, 64) }

func (a App) costsCmd(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "costs",
		Short: "Print what the runs of the workspace spent, each against its cost limit",
		Long: "Print what all runs of the workspace spent on agent sessions, and each run with its cost, its cost\n" +
			"limit and its sessions, the newest first. The calls of the judges are not in these numbers: the record\n" +
			"of a run keeps no cost for them. `factory status <run-id>` prints the cost of each step of one run.",
		Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			workspace, err := filepath.Abs(opts.workspace)
			if err != nil {
				return err
			}
			all, err := ops.Costs(workspace)
			if err != nil {
				return err
			}
			// A workspace whose factory does not load still has its costs,
			// without the limits.
			sess, _ := ops.Open(workspace, opts.factoryFile)
			limit := func(cost ops.RunCost) float64 {
				if sess == nil {
					return 0
				}
				of, _ := sess.LimitOf(cost.Run)
				return of
			}

			if opts.json {
				type row struct {
					Run      string  `json:"run"`
					Status   string  `json:"status"`
					Reason   string  `json:"reason"`
					CostUSD  float64 `json:"cost_usd"`
					LimitUSD float64 `json:"limit_usd"`
					Sessions int     `json:"sessions"`
					Request  string  `json:"request"`
				}
				out := struct {
					CostUSD  float64 `json:"cost_usd"`
					Sessions int     `json:"sessions"`
					Runs     []row   `json:"runs"`
				}{CostUSD: all.CostUSD, Sessions: all.Sessions, Runs: []row{}}
				for _, c := range all.Runs {
					out.Runs = append(out.Runs, row{Run: c.Run.ID, Status: c.Run.Status, Reason: c.Run.Reason, CostUSD: c.CostUSD, LimitUSD: limit(c), Sessions: c.Sessions, Request: firstLine(c.Run.Request)})
				}
				return report.JSON(a.Stdout, out)
			}

			if len(all.Runs) == 0 {
				fmt.Fprintln(a.Stdout, "no run was recorded")
				return nil
			}
			fmt.Fprintf(a.Stdout, "%s spent in %d run(s) and %d agent session(s)\n\n", usd(all.CostUSD), len(all.Runs), all.Sessions)
			for _, c := range all.Runs {
				of := "no limit"
				if l := limit(c); l > 0 {
					of = "of " + usd(l)
				}
				status := c.Run.Status
				if c.Run.Reason != "" {
					status += " (" + c.Run.Reason + ")"
				}
				fmt.Fprintf(a.Stdout, "%s  %s %s, %d agent session(s), %s\n    %s\n", c.Run.ID, usd(c.CostUSD), of, c.Sessions, status, firstLine(c.Run.Request))
			}
			return nil
		},
	}
}

func (a App) limitsCmd(opts *options) *cobra.Command {
	var (
		set ops.Limits
		by  string
	)
	cmd := &cobra.Command{
		Use:   "limits",
		Short: "Print the cost limits of the runner settings, or write them",
		Long: "Without a flag, print the three cost limits of the runner settings in force: of one run, what each\n" +
			"task of a plan adds to it, and of one agent session of a step that sets none of its own.\n\n" +
			"With --run, --task or --session, write the limits that the flags name to runner.yaml of the workspace.\n" +
			"A limit that no flag names stays as it is, and 0 takes a limit away. Every other setting stays. A\n" +
			"workspace without a runner.yaml starts from the settings in force, so no setting of the package of the\n" +
			"factory is lost. In a repository the file is committed alone, with the person as author. Nothing is\n" +
			"written when runner.yaml has changes that are not committed, or while a run of the workspace is at work.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			sess, err := load(opts)
			if err != nil {
				return err
			}
			now, from, err := sess.Limits()
			if err != nil {
				return err
			}
			flags := cmd.Flags()
			var saved *ops.Saved
			if flags.Changed("run") || flags.Changed("task") || flags.Changed("session") {
				// A limit that no flag names stays as it is.
				if !flags.Changed("run") {
					set.RunUSD = now.RunUSD
				}
				if !flags.Changed("task") {
					set.TaskUSD = now.TaskUSD
				}
				if !flags.Changed("session") {
					set.SessionUSD = now.SessionUSD
				}
				done, err := sess.SetLimits(set, by)
				if err != nil {
					return err
				}
				saved = &done
				if now, from, err = sess.Limits(); err != nil {
					return err
				}
			}

			if opts.json {
				out := struct {
					RunUSD     float64 `json:"run_usd"`
					TaskUSD    float64 `json:"task_usd"`
					SessionUSD float64 `json:"session_usd"`
					From       string  `json:"from"`
					File       string  `json:"file,omitempty"`
					Commit     string  `json:"commit,omitempty"`
				}{RunUSD: now.RunUSD, TaskUSD: now.TaskUSD, SessionUSD: now.SessionUSD, From: from}
				if saved != nil {
					out.File, out.Commit = saved.File, saved.Commit
				}
				return report.JSON(a.Stdout, out)
			}
			say := func(amount float64, none string) string {
				if amount == 0 {
					return none
				}
				return usd(amount)
			}
			fmt.Fprintf(a.Stdout, "one run:            %s\n", say(now.RunUSD, "no limit"))
			fmt.Fprintf(a.Stdout, "more for each task: %s\n", say(now.TaskUSD, "nothing"))
			fmt.Fprintf(a.Stdout, "one agent session:  %s\n", say(now.SessionUSD, "no limit"))
			switch {
			case saved == nil:
				fmt.Fprintf(a.Stdout, "read from: %s\n", map[string]string{
					ops.LimitsFromWorkspace: "runner.yaml of the workspace",
					ops.LimitsFromPackage:   "runner.yaml of the package of the factory",
					ops.LimitsFromNone:      "no runner.yaml, so the built-in settings",
				}[from])
			case saved.Commit != "":
				fmt.Fprintf(a.Stdout, "wrote %s and committed it alone as %.12s\n", saved.File, saved.Commit)
			default:
				fmt.Fprintf(a.Stdout, "wrote %s, without a commit\n", saved.File)
			}
			return nil
		},
	}
	cmd.Flags().Float64Var(&set.RunUSD, "run", 0, "the cost limit of one run, in US dollars; 0 takes it away")
	cmd.Flags().Float64Var(&set.TaskUSD, "task", 0, "what each task of a plan adds to the limit of a run, in US dollars; 0 takes it away")
	cmd.Flags().Float64Var(&set.SessionUSD, "session", 0, "the cost limit of one agent session, in US dollars; 0 takes it away")
	cmd.Flags().StringVar(&by, "by", "", "who sets the limits; the author of the commit (default: the user of version control)")
	return cmd
}
