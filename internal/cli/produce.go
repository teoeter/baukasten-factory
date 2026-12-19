package cli

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/colorprofile"
	"github.com/spf13/cobra"

	"github.com/teoeter/baukasten-factory/internal/check"
	"github.com/teoeter/baukasten-factory/internal/factory"
	"github.com/teoeter/baukasten-factory/internal/gate"
	"github.com/teoeter/baukasten-factory/internal/journal"
	"github.com/teoeter/baukasten-factory/internal/ops"
	"github.com/teoeter/baukasten-factory/internal/progress"
	"github.com/teoeter/baukasten-factory/internal/report"
	"github.com/teoeter/baukasten-factory/internal/runner"
	"github.com/teoeter/baukasten-factory/internal/stats"
	"github.com/teoeter/baukasten-factory/internal/ui"
)

// latest is what --resume takes in place of a run id to mean the newest run.
const latest = ops.Latest

func (a App) produceCmd(opts *options) *cobra.Command {
	var requestFile, resume, from, until, mode, intent string
	var allowDirty bool
	cmd := &cobra.Command{
		Use:   "produce [request]",
		Short: "Run a change through the factory: an agent does the work of each step and the step's gate checks it",
		Long: "Run a change through the factory. For every step that installed packages give guidance to, an agent\n" +
			"does the work; then the step's gate runs. A failed gate sends its findings back to the agent.\n\n" +
			"In a terminal the run is shown as a live view of the factory. A pipe, a CI job and --json get one\n" +
			"line per event; --progress chooses between the two.\n\n" +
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
			r, err := s.Runner(a.engine(opts), opts.runnerFile, nil)
			if err != nil {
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

			var run *journal.Run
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
			err = r.Run(ctx, run, runner.Options{From: fromAddr, Until: untilAddr})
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
	cmd.Flags().StringVar(&intent, "intent", "", "the change request as one value: the path of an intent file, or the request as text")
	cmd.Flags().StringVar(&resume, "resume", "", "continue the run with this id, or `latest`")
	cmd.Flags().StringVar(&from, "from", "", "start at this step, as loop/step; earlier steps are skipped")
	cmd.Flags().StringVar(&until, "until", "", "stop after the gate of this step passed, as loop/step")
	cmd.Flags().BoolVar(&allowDirty, "allow-dirty", false, "start a run also when files of the workspace have changes that are not committed")
	cmd.Flags().StringVar(&mode, "progress", progressAuto, "how the run is shown: auto, live (a view that is repainted in the terminal) or plain (one line per event)")
	return cmd
}

func (a App) approveCmd(opts *options) *cobra.Command {
	var addr factory.Address
	var only, reason, by string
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

			var waiting *journal.Run
			switch {
			case addr.Loop == "" && addr.Step == "":
				if waiting, err = journal.Latest(s.Workspace); err != nil {
					return err
				}
				var found bool
				if addr, found = ops.Waiting(waiting); !found {
					return fmt.Errorf("run %s does not wait for an approval: name the gate with --loop and --step", waiting.ID)
				}
			case addr.Loop == "" || addr.Step == "":
				return errors.New("name the gate with both --loop and --step")
			}

			verb := "approved"
			if reject {
				verb = "rejected"
			}
			recorded, err := s.Approve(ops.Decision{Addr: addr, Only: only, Reject: reject, Reason: reason, By: by, At: time.Now()})
			for _, r := range recorded {
				fmt.Fprintf(a.Stdout, "%s %s at gate %s for %s: %d file(s)\n", verb, r.Check, addr, by, r.Files)
			}
			if err != nil {
				return err
			}
			if waiting != nil {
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
	cmd.Flags().StringVar(&by, "by", cmp.Or(os.Getenv("USER"), "unknown"), "who decides")
	return cmd
}

func (a App) statusCmd(opts *options) *cobra.Command {
	var findings bool
	var gateFlag string
	cmd := &cobra.Command{
		Use:   "status [run-id]",
		Short: "Show where a run stands; without an id, the latest run",
		Long: "Show where a run stands: every step, the agent sessions it took and the cost. Without an id it is\n" +
			"the latest run. With --findings it prints, in full, the newest gate result of the run that has\n" +
			"findings; --gate names the gate whose newest result is printed.",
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
			tty, isTerminal := terminal(a.Stdout)
			pretty, _ := liveView(progressAuto, isTerminal, opts.json, os.Getenv)

			if findings || gateFlag != "" {
				result, err := gateResult(run, gateFlag)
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
			runs, err := journal.All(workspace)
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

// gateResult picks the gate result that `status --findings` prints: the
// newest result of the gate named by flag, or without a flag the newest
// result that has findings. It is nil when no gate of the run has any.
func gateResult(run *journal.Run, flag string) (*gate.Result, error) {
	for _, attempt := range slices.Backward(run.Attempts) {
		if attempt.Gate == nil {
			continue
		}
		if flag != "" {
			if attempt.Loop+"/"+attempt.Step == flag {
				return attempt.Gate, nil
			}
			continue
		}
		// What an approval check says while it waits is not a finding.
		for _, c := range attempt.Gate.Checks {
			if c.Status != check.StatusPending && (len(c.Findings) > 0 || c.Error != "") {
				return attempt.Gate, nil
			}
		}
	}
	if flag != "" {
		return nil, fmt.Errorf("run %s has no result of a gate %s; write it as loop/step", run.ID, flag)
	}
	return nil, nil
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
