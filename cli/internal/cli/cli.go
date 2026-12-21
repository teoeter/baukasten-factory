// Package cli implements the factory command.
package cli

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/teoeter/baukasten-factory/cli/internal/tui"
	"github.com/teoeter/baukasten-factory/cli/internal/ui"
	"github.com/teoeter/baukasten-factory/core/agent"
	"github.com/teoeter/baukasten-factory/core/check"
	"github.com/teoeter/baukasten-factory/core/gate"
	"github.com/teoeter/baukasten-factory/core/intent"
	"github.com/teoeter/baukasten-factory/core/ops"
	"github.com/teoeter/baukasten-factory/core/report"
	"github.com/teoeter/baukasten-factory/core/step"
	"github.com/teoeter/baukasten-factory/fgc/factory"
)

// Exit codes.
const (
	exitOK         = 0
	exitGateFailed = 1
	exitError      = 2
	exitPending    = 3
)

var (
	errGateFailed  = errors.New("gate failed")
	errGatePending = errors.New("gate waits for approval")
)

// App is the factory command. Judge overrides the judge backend and Agent
// the backend that does a step's work; nil means the Claude CLI.
type App struct {
	Stdout io.Writer
	Stderr io.Writer
	Judge  check.Judge
	Agent  agent.Agent
	// Analyst overrides the backend that helps to write an intent.
	Analyst intent.Analyst
}

type options struct {
	workspace    string
	factoryFile  string
	json         bool
	judgeTimeout time.Duration
	runnerFile   string
	// runsFolder is where the run workspaces are made. Empty means beside
	// the root of the repository.
	runsFolder string
}

// Run executes the command line and returns the process exit code.
func (a App) Run(args []string) int {
	opts := &options{}
	root := &cobra.Command{
		Use:   "factory",
		Short: "Resolve what each step of a software factory loads and run its gates, from Federated Gate Contracts",
		Long: "Resolve what each step of a software factory loads and run its gates, from Federated Gate Contracts.\n\n" +
			"Without a command, a person at a terminal gets the workbench: the factory as a full-screen program\n" +
			"with a menu (see `factory ui`). A pipe and a CI job get this help. Every command works without a\n" +
			"terminal, prints JSON with --json, and says how it ended with its exit code.",
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, stdout := terminal(a.Stdout)
			if interactive(isTerminalFile(os.Stdin), stdout, opts.json, os.Getenv) {
				return a.workbench(opts)
			}
			return cmd.Help()
		},
	}
	root.SetOut(a.Stdout)
	root.SetErr(a.Stderr)
	root.SetArgs(args)

	flags := root.PersistentFlags()
	flags.StringVar(&opts.workspace, "workspace", ".", "project root holding apm.lock.yaml")
	flags.StringVar(&opts.factoryFile, "factory", "", "factory definition, relative to the workspace (default: factory.yaml of the workspace, else of the installed package that ships one)")
	flags.BoolVar(&opts.json, "json", false, "print machine-readable JSON")
	flags.DurationVar(&opts.judgeTimeout, "judge-timeout", 180*time.Second, "time limit for one judge call")

	flags.StringVar(&opts.runnerFile, "runner", "", "runner settings for produce, relative to the workspace (default: runner.yaml of the workspace, else of the package that ships the factory; the file is optional)")

	root.AddCommand(a.validateCmd(opts), a.planCmd(opts), a.stepCmd(opts), a.gateCmd(opts), a.runCmd(opts))
	root.AddCommand(a.produceCmd(opts), a.stopCmd(opts), a.approveCmd(opts), a.statusCmd(opts), a.consoleCmd(opts), a.promptCmd(opts), a.summaryCmd(opts), a.statsCmd(opts), a.intentCmd(opts), a.uiCmd(opts))
	root.AddCommand(a.waitingCmd(opts), a.leaveCmd(opts), a.decisionsCmd(opts), a.changesCmd(opts))
	flags.StringVar(&opts.runsFolder, "runs-folder", "", "where run workspaces are made (default: a folder beside the root of the repository, named after it with -runs at its end)")

	root.AddCommand(a.costsCmd(opts), a.limitsCmd(opts), a.workspacesCmd(opts))
	root.AddCommand(a.packagesCmd(opts), a.packCmd(opts), a.saveCmd(opts))

	err := root.Execute()
	switch {
	case err == nil:
		return exitOK
	case errors.Is(err, errGateFailed):
		return exitGateFailed
	case errors.Is(err, errGatePending):
		return exitPending
	default:
		fmt.Fprintln(a.Stderr, "error:", err)
		return exitError
	}
}

// load opens the workspace that the flags name.
func load(opts *options) (*ops.Session, error) {
	return ops.Open(opts.workspace, opts.factoryFile)
}

// warn prints what the installed contracts ask for that this factory will
// not do. None of it is an error.
func (a App) warn(s *ops.Session) {
	for _, warning := range s.Warnings() {
		fmt.Fprintln(a.Stderr, "warning:", warning)
	}
}

// engine is the backends of this command: the ones of the App, or the
// Claude CLI.
func (a App) engine(opts *options) ops.Engine {
	return ops.Engine{Judge: a.Judge, Agent: a.Agent, Analyst: a.Analyst, JudgeTimeout: opts.judgeTimeout}
}

func (a App) runners(opts *options) gate.Runners { return a.engine(opts).Runners() }

func (a App) uiCmd(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "ui",
		Short: "Open the workbench: the factory as a full-screen program with a menu, for a person at a terminal",
		Long: "Open the workbench: the factory as a full-screen program for a person at a terminal. From its menu\n" +
			"you start a run and watch it, approve or reject at a gate, read the findings, look at earlier runs,\n" +
			"and see what each package adds to each step.\n\n" +
			"The workbench does nothing that the commands cannot do: press c on a screen to see the command a\n" +
			"pipeline would use. It needs a terminal. `factory` without a command opens it too.",
		Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			return a.workbench(opts)
		},
	}
}

// workbench shows the factory as a full-screen program until the person
// leaves it.
func (a App) workbench(opts *options) error {
	tty, isTerminal := terminal(a.Stdout)
	switch {
	case opts.json:
		return errors.New("the workbench is for a person and prints no JSON: use the commands, such as `factory status --json`")
	case !isTerminal || !isTerminalFile(os.Stdin):
		return errors.New("the workbench needs a terminal: in a pipeline use the commands, such as `factory produce` and `factory approve`")
	}
	farewell, err := tui.Run(tui.Options{
		Workspace:   opts.workspace,
		FactoryFile: opts.factoryFile,
		RunnerFile:  opts.runnerFile,
		Engine:      a.engine(opts),
		By:          cmp.Or(os.Getenv("USER"), "unknown"),
		Styles:      ui.Colours(),
		Tick:        100 * time.Millisecond,
	}, os.Stdin, tty)
	if farewell != "" {
		fmt.Fprintln(a.Stdout, farewell)
	}
	return err
}

func (a App) validateCmd(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "validate",
		Short: "Check factory.yaml and every installed contract",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			s, err := load(opts)
			if err != nil {
				return err
			}
			a.warn(s)
			fmt.Fprintf(a.Stdout, "factory %s (%s) and %d contract(s) are valid\n", s.Factory.Name, s.Assembly.Origin(), len(s.Packages))
			return nil
		},
	}
}

func (a App) planCmd(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "plan",
		Short: "Show what every step would load and which checks would run at its gate, without running them",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			s, err := load(opts)
			if err != nil {
				return err
			}
			a.warn(s)
			plan, err := s.Plan()
			if err != nil {
				return err
			}
			views := []any{}
			for _, p := range plan {
				if opts.json {
					views = append(views, report.PlanView(p.Brief, p.Gate))
					continue
				}
				report.Plan(a.Stdout, p.Brief, p.Gate)
			}
			if opts.json {
				return report.JSON(a.Stdout, views)
			}
			return nil
		},
	}
}

func (a App) stepCmd(opts *options) *cobra.Command {
	var addr factory.Address
	cmd := &cobra.Command{
		Use:   "step",
		Short: "Print the step brief: the instructions and skills one step loads, with their content",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			s, err := load(opts)
			if err != nil {
				return err
			}
			if !s.Factory.Has(addr) {
				return fmt.Errorf("this factory has no step %s", addr)
			}
			brief, err := step.Resolve(s.Factory, s.Workspace, s.Packages, addr)
			if err != nil {
				return err
			}
			if opts.json {
				return report.JSON(a.Stdout, brief)
			}
			report.Brief(a.Stdout, brief)
			return nil
		},
	}
	cmd.Flags().StringVar(&addr.Loop, "loop", "", "loop id of the step")
	cmd.Flags().StringVar(&addr.Step, "step", "", "step id")
	_ = cmd.MarkFlagRequired("loop")
	_ = cmd.MarkFlagRequired("step")
	return cmd
}

func (a App) gateCmd(opts *options) *cobra.Command {
	var addr factory.Address
	var requestFile, base, checks string
	cmd := &cobra.Command{
		Use:   "gate",
		Short: "Run the checks attached to one gate",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			validatorsOnly, err := onlyValidators(checks)
			if err != nil {
				return err
			}
			s, err := load(opts)
			if err != nil {
				return err
			}
			if !s.Factory.Has(addr) {
				return fmt.Errorf("this factory has no gate %s", addr)
			}
			plan := gate.Resolve(addr, s.Packages)
			plan.ValidatorsOnly = validatorsOnly
			if plan.Change, err = a.change(s, requestFile, base); err != nil {
				return err
			}
			result := gate.Run(cmd.Context(), s.Workspace, plan, a.runners(opts))
			if opts.json {
				if err := report.JSON(a.Stdout, result); err != nil {
					return err
				}
			} else {
				report.Text(a.Stdout, result)
			}
			return verdict(result)
		},
	}
	cmd.Flags().StringVar(&addr.Loop, "loop", "", "loop id of the gate")
	cmd.Flags().StringVar(&addr.Step, "step", "", "step id of the gate")
	addChangeFlags(cmd, &requestFile, &base)
	addChecksFlag(cmd, &checks)
	_ = cmd.MarkFlagRequired("loop")
	_ = cmd.MarkFlagRequired("step")
	return cmd
}

func (a App) runCmd(opts *options) *cobra.Command {
	var requestFile, base, checks string
	cmd := &cobra.Command{
		Use:   "run",
		Short: "Run every gate in factory order, stopping after the first that fails",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			validatorsOnly, err := onlyValidators(checks)
			if err != nil {
				return err
			}
			s, err := load(opts)
			if err != nil {
				return err
			}
			change, err := a.change(s, requestFile, base)
			if err != nil {
				return err
			}
			runners := a.runners(opts)
			results := []gate.Result{}
			var stopped error
			for _, addr := range s.Factory.Walk() {
				plan := gate.Resolve(addr, s.Packages)
				plan.Change = change
				plan.ValidatorsOnly = validatorsOnly
				result := gate.Run(cmd.Context(), s.Workspace, plan, runners)
				results = append(results, result)
				if !opts.json {
					report.Text(a.Stdout, result)
				}
				if stopped = verdict(result); stopped != nil {
					break
				}
			}
			if opts.json {
				if err := report.JSON(a.Stdout, results); err != nil {
					return err
				}
			}
			return stopped
		},
	}
	addChangeFlags(cmd, &requestFile, &base)
	addChecksFlag(cmd, &checks)
	return cmd
}

func addChecksFlag(cmd *cobra.Command, checks *string) {
	cmd.Flags().StringVar(checks, "checks", "all", "which checks run: all, or validators to leave out the judges and approvals")
}

// onlyValidators reads the value of --checks.
func onlyValidators(checks string) (bool, error) {
	switch checks {
	case "all":
		return false, nil
	case "validators":
		return true, nil
	}
	return false, errors.New("--checks takes all or validators")
}

func addChangeFlags(cmd *cobra.Command, requestFile, base *string) {
	cmd.Flags().StringVar(requestFile, "request-file", "", "read the change request from this file, for checks that read it; a dash reads stdin")
	cmd.Flags().StringVar(base, "base", "", "the commit the changed files are compared with (default: the commit of the workspace)")
}

// change loads what the gates look at: the request in the file, or on stdin
// for a dash, and the files that differ from base.
func (a App) change(s *ops.Session, requestFile, base string) (*gate.Change, error) {
	var request string
	switch requestFile {
	case "":
	case "-":
		raw, err := io.ReadAll(os.Stdin)
		if err != nil {
			return nil, err
		}
		request = string(raw)
	default:
		raw, err := os.ReadFile(requestFile)
		if err != nil {
			return nil, err
		}
		request = string(raw)
	}
	return s.Change(request, base)
}

// verdict turns a gate result into the error that sets the exit code: none
// for a gate that passed.
func verdict(result gate.Result) error {
	switch result.Status {
	case gate.StatusPass:
		return nil
	case gate.StatusPending:
		return errGatePending
	default:
		return errGateFailed
	}
}
