package runcfg

import (
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/fgc/factory"
)

const commented = `apiVersion: factory-runner/v1alpha1
kind: Runner

# Upper limit for all agent sessions of one run, in US dollars.
budget_usd: 10 # the team agreed on this

deny_tools:
  - "Bash(go install *)"

defaults:
  model: sonnet
  tools: [Read, Edit]
  budget_usd: 1.5

steps:
  inner/implement:
    max_attempts: 4
    budget_usd: 3
`

func TestSetBudgetsChangesTheThreeLimitsAndKeepsEveryOtherLine(t *testing.T) {
	out, err := SetBudgets([]byte(commented), 15, 8, 2)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.NewReplacer(
		"budget_usd: 10 # the team agreed on this", "budget_usd: 15 # the team agreed on this\nbudget_usd_per_task: 8",
		"  budget_usd: 1.5", "  budget_usd: 2",
	).Replace(commented)
	if string(out) != want {
		t.Errorf("the settings are\n%s\nwant\n%s", out, want)
	}

	cfg, err := Parse(out, demo(t))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BudgetUSD != 15 || cfg.BudgetUSDPerTask != 8 || cfg.For(factory.Address{Loop: "outer", Step: "specify"}).BudgetUSD != 2 {
		t.Errorf("the limits are %v, %v and %v", cfg.BudgetUSD, cfg.BudgetUSDPerTask, cfg.For(factory.Address{Loop: "outer", Step: "specify"}).BudgetUSD)
	}
	// The limit of a session that one step sets stays its own.
	if got := cfg.For(factory.Address{Loop: "inner", Step: "implement"}).BudgetUSD; got != 3 {
		t.Errorf("the session limit of inner/implement is %v, want 3", got)
	}
}

func TestSetBudgetsRemovesALimitThatIsZeroWithItsComment(t *testing.T) {
	out, err := SetBudgets([]byte(commented), 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.NewReplacer(
		"# Upper limit for all agent sessions of one run, in US dollars.\nbudget_usd: 10 # the team agreed on this\n", "",
		"  budget_usd: 1.5\n", "",
	).Replace(commented)
	if string(out) != want {
		t.Errorf("the settings are\n%s\nwant\n%s", out, want)
	}
	cfg, err := Parse(out, demo(t))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BudgetUSD != 0 || cfg.For(factory.Address{Loop: "outer", Step: "specify"}).BudgetUSD != 0 {
		t.Errorf("a limit is left: %v, %v", cfg.BudgetUSD, cfg.For(factory.Address{Loop: "outer", Step: "specify"}).BudgetUSD)
	}
}

func TestSetBudgetsWritesSettingsWhereNoneWere(t *testing.T) {
	out, err := SetBudgets(nil, 10, 0, 1.25)
	if err != nil {
		t.Fatal(err)
	}
	want := "apiVersion: factory-runner/v1alpha1\nkind: Runner\nbudget_usd: 10\ndefaults:\n  budget_usd: 1.25\n"
	if string(out) != want {
		t.Errorf("the settings are\n%s\nwant\n%s", out, want)
	}
	if _, err := Parse(out, demo(t)); err != nil {
		t.Fatal(err)
	}
}

func TestSetBudgetsAddsTheSessionLimitToDefaultsThatHaveNone(t *testing.T) {
	src := "apiVersion: factory-runner/v1alpha1\nkind: Runner\ndefaults:\n    model: sonnet\n"
	out, err := SetBudgets([]byte(src), 0, 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	// The new line takes the indentation of the lines beside it.
	want := "apiVersion: factory-runner/v1alpha1\nkind: Runner\ndefaults:\n    budget_usd: 2\n    model: sonnet\n"
	if string(out) != want {
		t.Errorf("the settings are\n%s\nwant\n%s", out, want)
	}
}

func TestSetBudgetsLeavesSettingsItCannotChangeLineByLine(t *testing.T) {
	for name, src := range map[string]string{
		"defaults in one line": "apiVersion: factory-runner/v1alpha1\nkind: Runner\ndefaults: {model: sonnet}\n",
		"not a mapping":        "- one\n- two\n",
		"not YAML":             "budget_usd: [\n",
	} {
		if _, err := SetBudgets([]byte(src), 10, 0, 2); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	// A limit that is not changed needs no line of its own.
	src := "apiVersion: factory-runner/v1alpha1\nkind: Runner\ndefaults: {model: sonnet}\n"
	out, err := SetBudgets([]byte(src), 10, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if want := "apiVersion: factory-runner/v1alpha1\nkind: Runner\nbudget_usd: 10\ndefaults: {model: sonnet}\n"; string(out) != want {
		t.Errorf("the settings are\n%s\nwant\n%s", out, want)
	}
}
