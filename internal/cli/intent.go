package cli

import (
	"cmp"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/teoeter/baukasten-factory/internal/check"
	"github.com/teoeter/baukasten-factory/internal/intent"
	"github.com/teoeter/baukasten-factory/internal/report"
)

func (a App) intentCmd(opts *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "intent",
		Short: "Write and check an intent: the change request as a file, with what should change and why",
		Long: "Write and check an intent: the change request as a file. An intent says what should change and why,\n" +
			"in five sections: Problem, Proposed outcome, Affected users and systems, Constraints, Open questions.\n" +
			"A person owns it, no agent may change it, and `factory produce --request-file <intent>` builds from it.\n\n" +
			"The workbench (`factory ui`) helps to write one: with a template, from a ticket, with a wizard, or\n" +
			"in an interview.",
	}
	cmd.AddCommand(a.intentNewCmd(opts), a.intentLintCmd(opts), a.intentDraftCmd(opts))
	return cmd
}

func author(flag string) string { return cmp.Or(flag, os.Getenv("USER"), "unknown") }

func (a App) intentNewCmd(opts *options) *cobra.Command {
	var by string
	cmd := &cobra.Command{
		Use:   "new [title]",
		Short: "Write the template of an intent into intents/ and print where",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			s, err := load(opts)
			if err != nil {
				return err
			}
			doc := intent.Doc{Title: intent.TitlePlaceholder, Author: author(by)}
			if len(args) > 0 {
				doc.Title = args[0]
			}
			// The guidance of the template is what a person fills in, so
			// the file is written as it is.
			file, err := s.SaveTemplate(doc, time.Now())
			if err != nil {
				return err
			}
			fmt.Fprintln(a.Stdout, file)
			return nil
		},
	}
	cmd.Flags().StringVar(&by, "author", "", "who answers questions about the intent (default: $USER)")
	return cmd
}

// lintReport is what `factory intent lint` found.
type lintReport struct {
	File     string           `json:"file"`
	Pass     bool             `json:"pass"`
	Findings []intent.Finding `json:"findings"`
	Review   *reviewReport    `json:"review,omitempty"`
}

// reviewReport is what the judge said about an intent.
type reviewReport struct {
	Score    float64              `json:"score"`
	Pass     bool                 `json:"pass"`
	Model    string               `json:"model,omitempty"`
	Findings []check.JudgeFinding `json:"findings"`
}

func (a App) intentLintCmd(opts *options) *cobra.Command {
	var review bool
	cmd := &cobra.Command{
		Use:   "lint <file>",
		Short: "Check a file against the rules of an intent, and with --review ask Claude what rules cannot see",
		Long: "Check a file against the rules of an intent: the title, the author and the five sections, each with\n" +
			"something written. The rules cost nothing. With --review, an intent that meets the rules is also\n" +
			"scored by Claude against a rubric: is the problem a problem and not a solution, can the outcome be\n" +
			"observed. That costs one call on your Claude account.\n\n" +
			"Exit codes: 0 the intent passes, 1 it has findings, 2 the file cannot be read.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			raw, err := os.ReadFile(args[0])
			if err != nil {
				return err
			}
			result := lintReport{File: args[0], Findings: intent.Lint(string(raw))}
			if result.Findings == nil {
				result.Findings = []intent.Finding{}
			}
			result.Pass = len(result.Findings) == 0
			if review && result.Pass {
				verdict, err := a.engine(opts).Review(cmd.Context(), string(raw))
				if err != nil {
					return err
				}
				result.Review = &reviewReport{Score: verdict.Score, Pass: verdict.Score >= intent.PassScore, Model: verdict.Model, Findings: verdict.Findings}
				result.Pass = result.Review.Pass
			}
			if opts.json {
				if err := report.JSON(a.Stdout, result); err != nil {
					return err
				}
			} else {
				a.printLint(a.Stdout, result)
			}
			if !result.Pass {
				return errGateFailed
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&review, "review", false, "also ask Claude to score the intent against the rubric; costs one call")
	return cmd
}

func (a App) printLint(w io.Writer, result lintReport) {
	for _, f := range result.Findings {
		fmt.Fprintf(w, "%s:%d: %s: %s\n", result.File, f.Line, f.Rule, f.Message)
	}
	switch n := len(result.Findings); {
	case n == 1:
		fmt.Fprintf(w, "%s: 1 finding\n", result.File)
	case n > 1:
		fmt.Fprintf(w, "%s: %d findings\n", result.File, n)
	default:
		fmt.Fprintf(w, "%s meets the rules of an intent\n", result.File)
	}
	if r := result.Review; r != nil {
		for _, f := range r.Findings {
			fmt.Fprintf(w, "%s: %s: %s\n", result.File, f.Criterion, f.Message)
		}
		if r.Pass {
			fmt.Fprintf(w, "review: %.2f\n", r.Score)
		} else {
			fmt.Fprintf(w, "review: %.2f, below %.2f\n", r.Score, intent.PassScore)
		}
	}
}

func (a App) intentDraftCmd(opts *options) *cobra.Command {
	var by string
	cmd := &cobra.Command{
		Use:   "draft <file>",
		Short: "Ask Claude to write an intent from a ticket or another text, save it and print where",
		Long: "Ask Claude to sort a ticket, or another text that asks for a change, into the sections of an intent.\n" +
			"A dash reads the text from stdin, as in `jira issue view SHOP-412 | factory intent draft -`. Claude\n" +
			"leaves a section empty where the text says nothing. The intent is saved below intents/, its file is\n" +
			"printed, and what it still lacks is listed on stderr. That costs one call on your Claude account.\n\n" +
			"Exit codes: 0 the draft meets the rules of an intent, 1 it has gaps for a person to fill, 2 error.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := load(opts)
			if err != nil {
				return err
			}
			var raw []byte
			if args[0] == "-" {
				raw, err = io.ReadAll(os.Stdin)
			} else {
				raw, err = os.ReadFile(args[0])
			}
			if err != nil {
				return err
			}
			draft, err := a.engine(opts).Draft(cmd.Context(), string(raw))
			if err != nil {
				return err
			}
			draft.Doc.Author = author(by)
			text := draft.Doc.Markdown()
			file, err := s.SaveIntent(text, "", time.Now())
			if err != nil {
				return err
			}
			fmt.Fprintln(a.Stdout, file)
			findings := intent.Lint(text)
			a.printLint(a.Stderr, lintReport{File: file, Findings: findings})
			if len(findings) > 0 {
				return errGateFailed
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&by, "author", "", "who answers questions about the intent (default: $USER)")
	return cmd
}
