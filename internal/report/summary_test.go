package report

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/internal/check"
	"github.com/teoeter/baukasten-factory/internal/gate"
	"github.com/teoeter/baukasten-factory/internal/journal"
)

func ptr(f float64) *float64 { return &f }

func passed(loop, step string, checks ...gate.CheckResult) journal.Attempt {
	return journal.Attempt{Loop: loop, Step: step, Gate: &gate.Result{Loop: loop, Step: step, Status: gate.StatusPass, Checks: checks}}
}

// summaryRun is a run of four steps: a judge that passed with a finding, and
// a step whose gate failed once.
func summaryRun() *journal.Run {
	agent := &journal.AgentRecord{CostUSD: 0.5, Denied: []string{"Bash(rm)"}}
	failed := journal.Attempt{Loop: "inner", Step: "verify", Agent: agent, Gate: &gate.Result{
		Loop: "inner", Step: "verify", Status: gate.StatusFail,
		Checks: []gate.CheckResult{{Package: "go-tdd", Check: "go-test", Type: "validator", Status: check.StatusFail}},
	}}
	return &journal.Run{
		ID:          "20261218-110000-a1b2",
		Request:     "Customers can cancel an order.\nMore text.",
		RequestFile: "intents/20261218-cancel/intent.md",
		CostUSD:     1.23,
		Origin:      &journal.Origin{Commit: "3229769abcdef"},
		Steps: []*journal.Step{
			{Loop: "outer", Step: "specify", Status: journal.StepPassed, Report: "Wrote the spec."},
			{Loop: "inner", Step: "verify", Status: journal.StepPassed},
			{Loop: "outer", Step: "build", Status: journal.StepPassed},
			{Loop: "outer", Step: "review", Status: journal.StepPassed, Report: "Reviewed."},
		},
		Attempts: []journal.Attempt{
			{Loop: "outer", Step: "specify", Agent: agent, Gate: passed("outer", "specify",
				gate.CheckResult{Package: "spec-as-code", Check: "use-case-template", Type: "validator", Status: check.StatusPass},
				gate.CheckResult{Package: "spec-as-code", Check: "intent-coverage", Type: "judge", Status: check.StatusPass, Score: ptr(0.9), Threshold: ptr(0.8)},
				gate.CheckResult{Package: "spec-as-code", Check: "tone", Type: "judge", Status: check.StatusSkipped},
			).Gate},
			failed,
			{Loop: "inner", Step: "verify", Agent: agent, Gate: passed("inner", "verify",
				gate.CheckResult{Package: "go-tdd", Check: "go-test", Type: "validator", Status: check.StatusPass}).Gate},
			passed("outer", "build", gate.CheckResult{Package: "go-tdd", Check: "mutation", Type: "validator", Status: check.StatusPass}),
			{Loop: "outer", Step: "review", Agent: agent, Gate: passed("outer", "review",
				gate.CheckResult{Package: "code-review", Check: "code-quality", Type: "judge", Status: check.StatusPass, Score: ptr(0.85), Threshold: ptr(0.8),
					Findings: []check.Finding{{Artifact: "app/order.go", Criterion: "A person can read it", Message: "The name `proc` does not say what the function does."}}},
			).Gate},
		},
	}
}

const wantSummary = "## Request\n\n" +
	"Customers can cancel an order. (`intents/20261218-cancel/intent.md`)\n\n" +
	"## What changed\n\n" +
	"     app/order.go | 4 ++++\n" +
	"    new: specs/a.md\n\n" +
	"## Checks\n\n" +
	"| Step | Check | Kind | Result |\n|---|---|---|---|\n" +
	"| outer/specify | spec-as-code/use-case-template | validator | pass |\n" +
	"| outer/specify | spec-as-code/intent-coverage | judge | pass, 0.90 of 0.80 |\n" +
	"| inner/verify | go-tdd/go-test | validator | pass |\n" +
	"| outer/build | go-tdd/mutation | validator | pass |\n" +
	"| outer/review | code-review/code-quality | judge | pass, 0.85 of 0.80 |\n\n" +
	"## Findings that are still open\n\n" +
	"- `code-review/code-quality` at outer/review: app/order.go [A person can read it] The name `proc` does not say what the function does.\n\n" +
	"## Report of the last agent (outer/review)\n\n" +
	"Reviewed.\n\n" +
	"## How the run went\n\n" +
	"| Step | Agent sessions | Gate |\n|---|---|---|\n" +
	"| outer/specify | 1 | passed at once |\n" +
	"| inner/verify | 2 | failed 1 time: go-tdd/go-test |\n" +
	"| outer/build | 0 | passed at once |\n" +
	"| outer/review | 1 | passed at once |\n\n" +
	"Refused tool calls: 4. Cost: $1.23 in 4 agent sessions. Run `20261218-110000-a1b2`, from commit `3229769`.\n"

func summarise(in SummaryInput) string {
	var b bytes.Buffer
	Summary(&b, in)
	return b.String()
}

func TestTheSummaryOfARunHasEverySection(t *testing.T) {
	got := summarise(SummaryInput{Run: summaryRun(), Stat: " app/order.go | 4 ++++\nnew: specs/a.md\n"})
	if got != wantSummary {
		t.Errorf("summary =\n%s\nwant\n%s", got, wantSummary)
	}
}

func TestTheSummaryOfARunWithoutACommitSaysSo(t *testing.T) {
	got := summarise(SummaryInput{Run: summaryRun()})
	if !strings.Contains(got, "## What changed\n\nNot known: the run did not start from a commit.\n") {
		t.Errorf("summary lacks the Not known line:\n%s", got)
	}
}

func TestASkippedCheckIsNotListed(t *testing.T) {
	got := summarise(SummaryInput{Run: summaryRun()})
	if strings.Contains(got, "spec-as-code/tone") {
		t.Errorf("a skipped check is listed:\n%s", got)
	}
}

func TestTheNewestGateResultOfAStepCounts(t *testing.T) {
	got := summarise(SummaryInput{Run: summaryRun()})
	if !strings.Contains(got, "| inner/verify | go-tdd/go-test | validator | pass |") {
		t.Errorf("the newest result of inner/verify is not listed as pass:\n%s", got)
	}
	run := summaryRun()
	run.Attempts[1].Gate.Checks[0].Findings = []check.Finding{{Message: "old finding"}}
	if got := summarise(SummaryInput{Run: run}); strings.Contains(got, "old finding") {
		t.Errorf("a finding of an old gate result is open:\n%s", got)
	}
}

func TestTheSummaryOfARunWhoseChangeCannotBeReadSaysWhy(t *testing.T) {
	got := summarise(SummaryInput{Run: summaryRun(), StatErr: errors.New("git diff failed")})
	if !strings.Contains(got, "## What changed\n\nNot known: the change could not be read (git diff failed).\n") {
		t.Errorf("summary lacks the reason:\n%s", got)
	}
}
