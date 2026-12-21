package cli

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/ops"
	"github.com/teoeter/baukasten-factory/core/report"
)

// person is the name a command records when no flag names one.
func person() string { return cmp.Or(os.Getenv("USER"), "unknown") }

func (a App) stopCmd(opts *options) *cobra.Command {
	var now bool
	var by string
	cmd := &cobra.Command{
		Use:   "stop [run-id]",
		Short: "Ask a run that is at work to stop; without an id, the latest run",
		Long: "Ask a run that is at work to stop. Without --now the agent of the current step finishes and its\n" +
			"gate runs: when the gate passed, the run stops, and nothing is lost. With --now the session or the\n" +
			"gate that runs is ended at once, and a run that continues does that step again.\n\n" +
			"The request reaches the run whatever program runs it: another terminal, the web API or a job. A stop\n" +
			"now is seen within a second. Continue the run with `factory produce --resume <run-id>`.",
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
			if err := ops.Stop(run, by, now, time.Now()); err != nil {
				return err
			}
			if now {
				fmt.Fprintf(a.Stdout, "run %s was asked by %s to stop now\n", run.ID, by)
			} else {
				fmt.Fprintf(a.Stdout, "run %s was asked by %s to stop after its current step\n", run.ID, by)
			}
			fmt.Fprintf(a.Stdout, "continue with: factory produce --resume %s\n", run.ID)
			return nil
		},
	}
	cmd.Flags().BoolVar(&now, "now", false, "end the session or the gate that runs at once")
	cmd.Flags().StringVar(&by, "by", person(), "who stops the run; the record of the run keeps the name")
	return cmd
}

func (a App) consoleCmd(opts *options) *cobra.Command {
	var seq int
	var output bool
	cmd := &cobra.Command{
		Use:   "console [run-id]",
		Short: "Print the console of an agent session: one line for each tool call; without an id, the latest run",
		Long: "Print the console of an agent session of a run: one line for each tool call, with its time, its\n" +
			"tool and what the agent asked for. Without --attempt it is the newest session of the run, also one\n" +
			"that still runs. --output adds what each tool gave back. A tool call that still runs has no line yet.\n\n" +
			"A prompt that a person gave the session with `factory prompt` is a line too, under the name of the\n" +
			"person, and so is what the agent said first after it.",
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
			attempt, live, err := ops.AttemptOf(run, seq)
			if err != nil {
				return err
			}
			lines, kept, err := ops.Console(run, attempt)
			if err != nil {
				return err
			}
			if opts.json {
				return report.JSON(a.Stdout, map[string]any{"run": run.ID, "attempt": attempt.Seq, "loop": attempt.Loop, "step": attempt.Step, "live": live, "kept": kept, "lines": lines})
			}
			state := "ended"
			if live {
				state = "runs now"
			}
			fmt.Fprintf(a.Stdout, "run %s, attempt %d at %s/%s (%s)\n", run.ID, attempt.Seq, attempt.Loop, attempt.Step, state)
			if !kept {
				fmt.Fprintln(a.Stdout, "the record of this attempt has no console: no agent session ran, or it ran before the factory kept the console")
				return nil
			}
			for _, line := range lines {
				who, mark := line.Tool, ""
				switch {
				case line.Kind == journal.LinePrompt:
					who = cmp.Or(line.By, "a person") + " ›"
					if line.Failed {
						mark = "  (the session ended before it took this prompt)"
					}
				case line.Kind == journal.LineAnswer:
					who = "agent"
				case line.Refused:
					mark = "  (refused)"
				case line.Failed:
					mark = "  (failed)"
				}
				fmt.Fprintf(a.Stdout, "%s  %-6s %s%s\n", line.At.Local().Format("15:04:05"), who, line.Detail, mark)
				if !output || line.Output == "" {
					continue
				}
				for _, row := range strings.Split(line.Output, "\n") {
					fmt.Fprintf(a.Stdout, "    %s\n", row)
				}
				if line.Cut {
					fmt.Fprintln(a.Stdout, "    ... the output was longer and is cut here")
				}
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&seq, "attempt", 0, "the number of the attempt, as `factory status --json` lists it (default: the newest session)")
	cmd.Flags().BoolVar(&output, "output", false, "print what each tool gave back")
	return cmd
}

func (a App) promptCmd(opts *options) *cobra.Command {
	var id, by string
	var seq int
	cmd := &cobra.Command{
		Use:   "prompt <text>",
		Short: "Tell the agent of a session that runs something; without --run, the latest run",
		Long: "Give a prompt to the agent session of a run that is at work: ask what it did, or point it at the\n" +
			"part of its task that matters now. The agent answers and goes on with its work. The console of the\n" +
			"attempt keeps the prompt under your name, and what the agent said first after it: read both with\n" +
			"`factory console`.\n\n" +
			"The prompt reaches the session whatever program runs it: another terminal, the web API or a job. It\n" +
			"is seen within a second. A prompt that comes while the agent calls tools reaches the agent after\n" +
			"those calls. A session takes a prompt only while its agent works: when the agent has answered its\n" +
			"task, the session ends and its gate decides.\n\n" +
			"A prompt lifts nothing: the session keeps the tools and the protected files of its step, the gate\n" +
			"decides as after every session, and what the answer costs counts against the limits of the step.",
		Args: cobra.MinimumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			workspace, err := filepath.Abs(opts.workspace)
			if err != nil {
				return err
			}
			run, err := ops.LoadRun(workspace, id)
			if err != nil {
				return err
			}
			req, at, err := ops.Prompt(run, seq, by, strings.Join(args, " "), time.Now())
			if err != nil {
				return err
			}
			if opts.json {
				return report.JSON(a.Stdout, map[string]any{"run": run.ID, "attempt": at, "by": req.By, "at": req.At, "text": req.Text})
			}
			fmt.Fprintf(a.Stdout, "run %s, attempt %d: the session was asked to take the prompt of %s\n", run.ID, at, by)
			fmt.Fprintf(a.Stdout, "read the answer with: factory console %s --attempt %d\n", run.ID, at)
			return nil
		},
	}
	cmd.Flags().StringVar(&id, "run", latest, "the id of the run")
	cmd.Flags().IntVar(&seq, "attempt", 0, "the number of the attempt (default: the attempt whose session runs now)")
	cmd.Flags().StringVar(&by, "by", person(), "who prompts the agent; the console of the attempt keeps the name")
	return cmd
}
