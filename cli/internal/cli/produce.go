package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/colorprofile"
	"github.com/spf13/cobra"

	"github.com/teoeter/baukasten-factory/cli/internal/ui"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/ops"
	"github.com/teoeter/baukasten-factory/core/progress"
	"github.com/teoeter/baukasten-factory/core/report"
	"github.com/teoeter/baukasten-factory/core/runner"
	"github.com/teoeter/baukasten-factory/core/stats"
	"github.com/teoeter/baukasten-factory/fgc/factory"
)

// latest is what --resume takes in place of a run id to mean the newest run.
const latest = ops.Latest

func (a App) produceCmd(opts *options) *cobra.Command {
	var requestFile, resume, from, until, mode, intent, by string
	var allowDirty, work, runWorkspace bool
	var models []string
	cmd := &cobra.Command{
		Use:   "produce [request]",
		Short: "Run a change through the factory: an agent does the work of each step and the step's gate checks it",
		Long: "Run a change through the factory. For every step that installed packages give guidance to, an agent\n" +
			"does the work; then the step's gate runs. A failed gate sends its findings back to the agent.\n\n" +
			"In a terminal the run is shown as a live view of the factory. A pipe, a CI job and --json get one\n" +
			"line per event; --progress chooses between the two.\n\n" +
			"A workspace holds one run at work. With --run-workspace the run gets a run workspace: a worktree of\n" +
			"the repository at the commit of this workspace, with its installed packages. This workspace stays as\n" +
			"it is, and several such runs work at once, up to max_runs of the runner settings. Without the flag\n" +
			"the run works in this workspace, which is how a job of a pipeline runs it.\n\n" +
			"Exit codes: 0 completed or stopped as asked, 1 failed, 2 configuration error, 3 waiting for approval.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := load(opts)
			if err != nil {
				return err
			}
			tty, isTerminal := terminal(a.Stdout)
			live, err := liveView(mode, isTerminal, opts.json, os.Getenv)
			if err != nil {
				return err
			}
			a.warn(s)

			// The run works in the workspace that the flags name, unless a
			// run workspace is asked for (BR-0224). A continued run works
			// where its record is.
			var run *journal.Run
			var own *ops.Session
			switch {
			case runWorkspace && resume != "":
				return errors.New("--run-workspace starts a new run: a continued run works where it is, so give --resume without it")
			case runWorkspace:
				home := s
				if own, err = home.RunWorkspace(opts.runsFolder, time.Now()); err != nil {
					return err
				}
				// A run workspace whose run does not start goes again.
				defer func() {
					if run == nil {
						_ = ops.DropRunWorkspace(own)
					}
				}()
				s = own
				if intent, err = own.CarryIntent(home, intent); err != nil {
					return err
				}
				if requestFile != "" && requestFile != "-" {
					if requestFile, err = carryFile(home, own, requestFile); err != nil {
						return err
					}
				}
			case resume != "":
				if found, err := ops.LoadRun(s.Workspace, resume); err == nil {
					resume = found.ID
					if s, err = at(opts, s, found); err != nil {
						return err
					}
				}
			}

			r, err := s.Runner(a.engine(opts), opts.runnerFile, nil)
			if err != nil {
				return err
			}
			if err := s.Models(r, models); err != nil {
				return err
			}
			fromAddr, err := s.Address("from", from)
			if err != nil {
				return err
			}
			untilAddr, err := s.Address("until", until)
			if err != nil {
				return err
			}

			if intent != "" && (len(args) > 0 || requestFile != "" || resume != "") {
				return errors.New("--intent takes the place of the request: give one of them")
			}
			if work && resume == "" {
				return errors.New("--work continues a run that failed at a gate: give it with --resume")
			}

			if intent != "" {
				if run, err = s.StartIntent(intent, allowDirty, time.Now()); err != nil {
					return err
				}
			} else if resume != "" {
				if len(args) > 0 || requestFile != "" || from != "" {
					return errors.New("--resume continues a run: it takes no request and no --from")
				}
				if run, err = ops.LoadRun(s.Workspace, resume); err != nil {
					return err
				}
				if !ops.Resumable(run) {
					return fmt.Errorf("run %s is completed: there is nothing to resume", run.ID)
				}
				if err := ops.Continuable(run); err != nil {
					return err
				}
				if _, _, failed := ops.FailedGate(run); work && !failed {
					return fmt.Errorf("--work gives the findings of a failed gate to the work again, and run %s did not fail at a gate: resume it without --work", run.ID)
				}
			} else {
				if run, err = a.start(s, args, requestFile, allowDirty); err != nil {
					return err
				}
			}

			// With --json the report on stdout must stay parseable, so the
			// progress lines go to stderr.
			progress := a.Stdout
			if opts.json {
				progress = a.Stderr
			}

			if own != nil {
				fmt.Fprintf(progress, "run workspace %s\n", own.Workspace)
			}
			r.Events = report.Lines{W: progress}
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt)
			defer stop()
			var view *ui.Live
			if live {
				// The view reads Ctrl-C as a key; a signal from another
				// process still stops the run through ctx.
				view = ui.Start(ui.Options{Out: tty, Keys: isTerminalFile(os.Stdin), Stop: stop, Base: workingDir()})
				r.Events = view
			}
			err = r.Run(ctx, run, runner.Options{From: fromAddr, Until: untilAddr, By: by, Work: work})
			if view != nil {
				// The view gives the terminal back before anything else is
				// printed. A view that broke does not fail a run: the
				// summary is printed as lines then.
				if closeErr := view.Close(); closeErr != nil {
					fmt.Fprintln(a.Stderr, "warning: the live view stopped:", closeErr)
					view = nil
				}
			}
			if err != nil {
				return err
			}

			switch {
			case opts.json:
				if err := report.JSON(a.Stdout, run); err != nil {
					return err
				}
			case view == nil:
				fmt.Fprintln(a.Stdout)
				report.Run(a.Stdout, run)
			}
			if own != nil && !opts.json {
				fmt.Fprintf(a.Stdout, "\nthe run worked in its run workspace: %s\nremove it with: factory workspaces remove %s\n", own.Workspace, run.ID)
			}
			switch run.Status {
			case journal.Failed:
				return errGateFailed
			case journal.Awaiting:
				return errGatePending
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&requestFile, "request-file", "", "read the change request from this file, such as an intent (see `factory intent`); a dash reads stdin")
	cmd.Flags().StringSliceVar(&models, "model", nil, "the model of the agent of one step in this run, as loop/step=model, such as inner/implement=haiku; give it again, or separate several with commas; it wins over the runner settings")
	cmd.Flags().StringVar(&intent, "intent", "", "the change request as one value: the path of an intent file, or the request as text")
	cmd.Flags().StringVar(&resume, "resume", "", "continue the run with this id, or `latest`; a run of a run workspace is found from its home workspace")
	cmd.Flags().BoolVar(&runWorkspace, "run-workspace", false, "give the run a run workspace: a worktree at the commit of this workspace, so that this workspace stays as it is and several runs work at once")
	cmd.Flags().BoolVar(&work, "work", false, "with --resume, for a run that failed at a gate: start with the work of that step and give it the findings of the last gate, in place of running the gate first")
	cmd.Flags().StringVar(&from, "from", "", "start at this step, as loop/step; earlier steps are skipped")
	cmd.Flags().StringVar(&until, "until", "", "stop after the gate of this step passed, as loop/step")
	cmd.Flags().BoolVar(&allowDirty, "allow-dirty", false, "start a run also when files of the workspace have changes that are not committed")
	cmd.Flags().StringVar(&by, "by", person(), "who starts or continues the run; the record of the run keeps the name")
	cmd.Flags().StringVar(&mode, "progress", progressAuto, "how the run is shown: auto, live (a view that is repainted in the terminal) or plain (one line per event)")
	return cmd
}

func (a App) approveCmd(opts *options) *cobra.Command {
	var addr factory.Address
	var only, reason, by, forID string
	var reject bool
	cmd := &cobra.Command{
		Use:   "approve",
		Short: "Record a person's approval, or rejection, for the approval checks of one gate",
		Long: "Record a person's decision for the approval checks of one gate. Without --loop and --step it is the\n" +
			"gate that the latest run waits at. The decision covers the files as they are now: when they change,\n" +
			"the gate asks again. A rejection needs a --reason, which goes back to the step's agent as a finding.",
		Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			s, err := load(opts)
			if err != nil {
				return err
			}
			if reject && strings.TrimSpace(reason) == "" {
				return errors.New("--reject needs a --reason: it is what the step's agent is told to repair")
			}

			// The newest run, or the one that --run names, may work in a
			// run workspace: the decision is recorded there, for its files.
			var waiting *journal.Run
			if forID != "" || (addr.Loop == "" && addr.Step == "") {
				id := forID
				if id == "" {
					id = latest
				}
				if waiting, err = ops.LoadRun(s.Workspace, id); err != nil {
					return err
				}
				if s, err = at(opts, s, waiting); err != nil {
					return err
				}
			}
			switch {
			case addr.Loop == "" && addr.Step == "":
				var found bool
				if addr, found = ops.Waiting(waiting); !found {
					return fmt.Errorf("run %s does not wait for an approval: name the gate with --loop and --step", waiting.ID)
				}
			case addr.Loop == "" || addr.Step == "":
				return errors.New("name the gate with both --loop and --step")
			}
			// The log of decisions names the run that waits at the gate.
			forRun := waitingAt(s.Workspace, addr.Loop, addr.Step)

			verb := "approved"
			if reject {
				verb = "rejected"
			}
			recorded, err := s.Approve(ops.Decision{Addr: addr, Only: only, Reject: reject, Reason: reason, By: by, At: time.Now(), Run: forRun})
			for _, r := range recorded {
				fmt.Fprintf(a.Stdout, "%s %s at gate %s for %s: %d file(s)\n", verb, r.Check, addr, by, r.Files)
			}
			if err != nil {
				return err
			}
			if waiting != nil && forRun != "" {
				fmt.Fprintf(a.Stdout, "continue with: factory produce --resume %s\n", waiting.ID)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&addr.Loop, "loop", "", "loop id of the gate")
	cmd.Flags().StringVar(&addr.Step, "step", "", "step id of the gate")
	cmd.Flags().StringVar(&only, "check", "", "decide this check only, as package/check")
	cmd.Flags().BoolVar(&reject, "reject", false, "record a rejection instead of an approval")
	cmd.Flags().StringVar(&reason, "reason", "", "why; required with --reject")
	cmd.Flags().StringVar(&by, "by", person(), "who decides")
	cmd.Flags().StringVar(&forID, "run", "", "decide for this run and not for the latest; a run of a run workspace is found from its home workspace")
	return cmd
}

func (a App) statusCmd(opts *options) *cobra.Command {
	var findings, all bool
	var gateFlag string
	cmd := &cobra.Command{
		Use:   "status [run-id]",
		Short: "Show where a run stands; without an id, the latest run",
		Long: "Show where a run stands: every step, the agent sessions it took and the cost. Without an id it is\n" +
			"the latest run. With --findings it prints, in full, the newest gate result of the run that has\n" +
			"findings; --gate names the gate whose newest result is printed.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if all {
				if len(args) > 0 || findings || gateFlag != "" {
					return errors.New("--all lists every run: give it without a run id, --findings and --gate")
				}
				return a.allRuns(opts)
			}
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
			tty, isTerminal := terminal(a.Stdout)
			pretty, _ := liveView(progressAuto, isTerminal, opts.json, os.Getenv)

			if findings || gateFlag != "" {
				result, err := ops.GateResult(run, gateFlag)
				if err != nil {
					return err
				}
				switch {
				case result == nil:
					fmt.Fprintf(a.Stdout, "run %s has no findings\n", run.ID)
				case opts.json:
					return report.JSON(a.Stdout, result)
				case pretty:
					out := colorprofile.NewWriter(tty, os.Environ())
					styles := ui.Colours()
					fmt.Fprintf(out, "\n%s\n\n%s\n\n", ui.Heading(*result, styles), ui.Findings(*result, columns(tty), styles))
				default:
					report.Text(a.Stdout, *result)
				}
				return nil
			}

			if opts.json {
				return report.JSON(a.Stdout, run)
			}
			// The tree needs the factory. A workspace whose factory no longer
			// loads still shows its runs, as lines.
			if s, err := load(opts); pretty && err == nil {
				model := &ui.Model{Base: workingDir()}
				state := progress.Snapshot(run)
				now := time.Now()
				model.Apply(progress.RunStarted{Run: state, Factory: s.Factory.Name, Tree: progress.Tree(s.Factory)}, now)
				model.Apply(progress.RunFinished{Run: state}, now)
				out := colorprofile.NewWriter(tty, os.Environ())
				fmt.Fprintf(out, "\n%s\n\n", model.View(columns(tty), 0, now, ui.Colours()))
				report.Tasks(out, run)
				return nil
			}
			report.Run(a.Stdout, run)
			return nil
		},
	}
	cmd.Flags().BoolVar(&all, "all", false, "list every run of the workspace and of its run workspaces, the newest first, one line each")
	cmd.Flags().BoolVar(&findings, "findings", false, "print in full the newest gate result of the run that has findings")
	cmd.Flags().StringVar(&gateFlag, "gate", "", "print in full the newest result of this gate, as loop/step")
	return cmd
}

func (a App) summaryCmd(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "summary [run]",
		Short: "Print one Markdown page about a run; without an id, the latest run",
		Long: "Print one Markdown page about a run: the request, what changed, the checks and their results,\n" +
			"the findings that are still open, the report of the last agent and what the run cost. It is the\n" +
			"text of a merge request. The run is an id or `latest`, the default.",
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
			in, err := s.Summary(run)
			if err != nil {
				return err
			}
			report.Summary(a.Stdout, in)
			return nil
		},
	}
}

func (a App) statsCmd(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "stats",
		Short: "Sum up all recorded runs: how many completed, what they cost, and which steps and checks failed",
		Long: "Sum up all recorded runs of the workspace: how many completed, what a completed run costs, how often\n" +
			"the work of each step was done again, which checks failed most often, and which tool calls were\n" +
			"refused. Compare the numbers before and after you change an instruction, a check or a model.",
		Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			workspace, err := filepath.Abs(opts.workspace)
			if err != nil {
				return err
			}
			runs, err := ops.AllRuns(workspace)
			if err != nil {
				return err
			}
			summary := stats.Summarise(runs)
			if opts.json {
				return report.JSON(a.Stdout, summary)
			}
			stats.Text(a.Stdout, summary)
			return nil
		},
	}
}

// start records a new run. Its request is the argument, the text of a file
// or, when the file is a dash, what stdin holds.
func (a App) start(s *ops.Session, args []string, file string, allowDirty bool) (*journal.Run, error) {
	switch {
	case len(args) > 0 && file != "":
		return nil, errors.New("give the request as an argument or with --request-file, not both")
	case len(args) > 0:
		return s.Start(args[0], allowDirty, time.Now())
	case file == "-":
		raw, err := io.ReadAll(os.Stdin)
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(string(raw)) == "" {
			return nil, errors.New("produce read no change request from stdin")
		}
		return s.Start(string(raw), allowDirty, time.Now())
	case file != "":
		return s.StartFrom(file, allowDirty, time.Now())
	}
	return nil, errors.New("produce needs a change request: `factory produce \"<what to build>\"` or --request-file")
}
