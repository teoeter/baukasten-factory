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

	agentcli "github.com/teoeter/baukasten-factory/internal/agent/claudecli"
	"github.com/teoeter/baukasten-factory/internal/check"
	"github.com/teoeter/baukasten-factory/internal/contract"
	"github.com/teoeter/baukasten-factory/internal/factory"
	"github.com/teoeter/baukasten-factory/internal/gate"
	"github.com/teoeter/baukasten-factory/internal/guard"
	"github.com/teoeter/baukasten-factory/internal/journal"
	"github.com/teoeter/baukasten-factory/internal/progress"
	"github.com/teoeter/baukasten-factory/internal/report"
	"github.com/teoeter/baukasten-factory/internal/runcfg"
	"github.com/teoeter/baukasten-factory/internal/runner"
	"github.com/teoeter/baukasten-factory/internal/stats"
	"github.com/teoeter/baukasten-factory/internal/ui"
)

// latest is what --resume takes in place of a run id to mean the newest run.
const latest = "latest"

// defaultRunnerFile is the name of the runner settings at the root of a
// workspace or of the package that ships the factory.
const defaultRunnerFile = "runner.yaml"

func (a App) produceCmd(opts *options) *cobra.Command {
	var requestFile, resume, from, until, mode string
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
			runnerFile := runnerSettings(s, opts)
			cfg, err := runcfg.Load(runnerFile, s.factory)
			if err != nil {
				return err
			}
			fromAddr, err := address(s.factory, "from", from)
			if err != nil {
				return err
			}
			untilAddr, err := address(s.factory, "until", until)
			if err != nil {
				return err
			}

			var run *journal.Run
			if resume != "" {
				if len(args) > 0 || requestFile != "" || from != "" {
					return errors.New("--resume continues a run: it takes no request and no --from")
				}
				if run, err = loadRun(s.workspace, resume); err != nil {
					return err
				}
				if run.Status == journal.Completed {
					return fmt.Errorf("run %s is completed: there is nothing to resume", run.ID)
				}
			} else {
				request, err := request(args, requestFile)
				if err != nil {
					return err
				}
				start, changed := origin(s.workspace)
				if len(changed) > 0 && !allowDirty {
					return fmt.Errorf("the workspace has %d file(s) with changes that are not committed, for example %s. "+
						"The run could not tell its own changes from these. Commit them, or start the run with --allow-dirty", len(changed), changed[0])
				}
				if run, err = journal.Create(s.workspace, request, s.factory.Walk(), time.Now()); err != nil {
					return err
				}
				run.Origin = &start
				if err := run.Save(); err != nil {
					return err
				}
			}

			// With --json the report on stdout must stay parseable, so the
			// progress lines go to stderr.
			progress := a.Stdout
			if opts.json {
				progress = a.Stderr
			}

			worker := a.Agent
			if worker == nil {
				worker = agentcli.Agent{}
			}
			r := &runner.Runner{
				Workspace: s.workspace,
				Factory:   s.factory,
				Packages:  s.packages,
				Config:    cfg,
				Agent:     worker,
				Runners:   a.runners(opts),
				Protected: protected(s.workspace, s.assembly.FactoryFile, runnerFile),
				Events:    report.Lines{W: progress},
			}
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
	cmd.Flags().StringVar(&requestFile, "request-file", "", "read the change request from this file")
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
				if waiting, err = journal.Latest(s.workspace); err != nil {
					return err
				}
				at := slices.IndexFunc(waiting.Steps, func(st *journal.Step) bool { return st.Status == journal.StepAwaiting })
				if at < 0 {
					return fmt.Errorf("run %s does not wait for an approval: name the gate with --loop and --step", waiting.ID)
				}
				addr = waiting.Steps[at].Address()
			case addr.Loop == "" || addr.Step == "":
				return errors.New("name the gate with both --loop and --step")
			}
			if !s.factory.Has(addr) {
				return fmt.Errorf("this factory has no gate %s", addr)
			}

			decision, verb := check.Approved, "approved"
			if reject {
				decision, verb = check.Rejected, "rejected"
			}
			recorded := 0
			for _, pc := range gate.Resolve(addr, s.packages).Checks {
				name := pc.Package + "/" + pc.ID
				if pc.Check.Type != contract.TypeApproval || (only != "" && only != name) {
					continue
				}
				artifacts, err := gate.Artifacts(s.workspace, pc.Check.Artifacts)
				if err != nil {
					return err
				}
				if len(artifacts) == 0 {
					return fmt.Errorf("%s has nothing to decide on: no file matches %s", name, strings.Join(pc.Check.Artifacts, ", "))
				}
				digest, err := check.ArtifactDigest(s.workspace, artifacts)
				if err != nil {
					return err
				}
				decided := check.Approval{Decision: decision, Digest: digest, By: by, At: time.Now().UTC(), Reason: reason}
				if err := check.SaveApproval(s.workspace, addr.Loop, addr.Step, pc.Package, pc.ID, decided); err != nil {
					return err
				}
				fmt.Fprintf(a.Stdout, "%s %s at gate %s for %s: %d file(s)\n", verb, name, addr, by, len(artifacts))
				recorded++
			}
			if recorded == 0 {
				if only != "" {
					return fmt.Errorf("gate %s has no approval check %s", addr, only)
				}
				return fmt.Errorf("gate %s has no approval check", addr)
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
			run, err := loadRun(workspace, id)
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
				model.Apply(progress.RunStarted{Run: state, Factory: s.factory.Name, Tree: progress.Tree(s.factory)}, now)
				model.Apply(progress.RunFinished{Run: state}, now)
				out := colorprofile.NewWriter(tty, os.Environ())
				fmt.Fprintf(out, "\n%s\n\n", model.View(columns(tty), 0, now, ui.Colours()))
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

func loadRun(workspace, id string) (*journal.Run, error) {
	if id == latest {
		return journal.Latest(workspace)
	}
	return journal.Load(workspace, id)
}

// request takes the change request from the argument or from a file.
func request(args []string, file string) (string, error) {
	text := ""
	switch {
	case len(args) > 0 && file != "":
		return "", errors.New("give the request as an argument or with --request-file, not both")
	case len(args) > 0:
		text = args[0]
	case file == "-":
		raw, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", err
		}
		text = string(raw)
	case file != "":
		raw, err := os.ReadFile(file)
		if err != nil {
			return "", err
		}
		text = string(raw)
	}
	if strings.TrimSpace(text) == "" {
		return "", errors.New("produce needs a change request: `factory produce \"<what to build>\"` or --request-file")
	}
	return strings.TrimSpace(text), nil
}

// address parses a loop/step flag. An empty value means the flag is not set.
func address(f *factory.Factory, flag, value string) (*factory.Address, error) {
	if value == "" {
		return nil, nil
	}
	loop, step, ok := strings.Cut(value, "/")
	addr := factory.Address{Loop: loop, Step: step}
	if !ok || !f.Has(addr) {
		return nil, fmt.Errorf("--%s %q is not a step of this factory; write it as loop/step", flag, value)
	}
	return &addr, nil
}

// runnerSettings is the file the runner settings are read from: the one
// --runner names, else runner.yaml of the workspace, else runner.yaml of the
// package that ships the factory. The file need not exist.
func runnerSettings(s *session, opts *options) string {
	if opts.runnerFile != "" {
		return inWorkspace(s.workspace, opts.runnerFile)
	}
	own := filepath.Join(s.workspace, defaultRunnerFile)
	if _, err := os.Stat(own); err == nil || s.assembly.FactoryPackage == "" {
		return own
	}
	return filepath.Join(s.assembly.FactoryDir, defaultRunnerFile)
}

// protected is the list of paths no agent may change: the fixed list, plus
// the factory definition and the runner settings when they are files of the
// workspace that the fixed list does not cover.
func protected(workspace string, files ...string) []string {
	paths := slices.Clone(guard.Protected)
	for _, file := range files {
		rel, err := filepath.Rel(workspace, file)
		if err != nil || !filepath.IsLocal(rel) {
			continue // outside the workspace, where the agent does not work
		}
		rel = filepath.ToSlash(rel)
		covered := slices.ContainsFunc(paths, func(path string) bool {
			return path == rel || (strings.HasSuffix(path, "/") && strings.HasPrefix(rel, path))
		})
		if !covered {
			paths = append(paths, rel)
		}
	}
	return paths
}

func inWorkspace(workspace, file string) string {
	if filepath.IsAbs(file) {
		return file
	}
	return filepath.Join(workspace, file)
}
