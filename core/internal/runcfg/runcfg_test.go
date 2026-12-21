package runcfg

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/fgc/factory"
)

const factoryYAML = `apiVersion: fgc/v1alpha1
kind: Factory
name: demo
entry: outer
loops:
  outer:
    steps:
      - id: specify
      - id: build
        loop: inner
  inner:
    steps:
      - id: implement
`

const runnerYAML = `apiVersion: factory-runner/v1alpha1
kind: Runner
budget_usd: 10
defaults:
  model: sonnet
  max_attempts: 2
  budget_usd: 1.5
  timeout_minutes: 5
steps:
  inner/implement:
    tools: [Read, Edit, "Bash(go *)"]
    max_attempts: 4
`

func demo(t *testing.T) *factory.Factory {
	t.Helper()
	f, err := factory.Parse([]byte(factoryYAML))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

var (
	specify   = factory.Address{Loop: "outer", Step: "specify"}
	implement = factory.Address{Loop: "inner", Step: "implement"}
)

func TestAMissingFileGivesTheBuiltInDefaults(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "runner.yaml"), demo(t))
	if err != nil {
		t.Fatal(err)
	}

	got := cfg.For(specify)
	if got.Model != "" || got.MaxAttempts != 3 || got.BudgetUSD != 0 || got.Timeout != 30*time.Minute {
		t.Errorf("settings = %+v, want the CLI's model, 3 attempts, no budget, 30 minutes", got)
	}
	if !slices.Equal(got.Tools, []string{"Read", "Glob", "Grep", "Edit", "Write"}) {
		t.Errorf("tools = %v, want read and edit tools only", got.Tools)
	}
	if cfg.BudgetUSD != 0 {
		t.Errorf("run budget = %v, want none", cfg.BudgetUSD)
	}
	if cfg.MaxReturns != 0 || len(got.BackTo) != 0 {
		t.Errorf("returns = %d, back to %v; want a run that does not go back", cfg.MaxReturns, got.BackTo)
	}
	if cfg.MaxRuns != 1 {
		t.Errorf("runs at once = %d, want 1 without a file", cfg.MaxRuns)
	}
}

func TestMaxRunsIsOneWithoutTheSetting(t *testing.T) {
	cfg, err := Parse([]byte(runnerHead), demo(t))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MaxRuns != 1 {
		t.Errorf("runs at once = %d, want 1 without the setting", cfg.MaxRuns)
	}

	cfg, err = Parse([]byte(runnerHead+"max_runs: 3\n"), demo(t))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MaxRuns != 3 {
		t.Errorf("runs at once = %d, want the 3 of the setting", cfg.MaxRuns)
	}
}

func TestMaxRunsBelowOneIsRefused(t *testing.T) {
	for _, value := range []string{"0", "-1", "1.5"} {
		if _, err := Parse([]byte(runnerHead+"max_runs: "+value+"\n"), demo(t)); err == nil {
			t.Errorf("no error for max_runs: %s", value)
		}
	}
}

func TestDefaultsOverrideTheBuiltInSettings(t *testing.T) {
	cfg, err := Parse([]byte(runnerYAML), demo(t))
	if err != nil {
		t.Fatal(err)
	}

	got := cfg.For(specify)
	if got.Model != "sonnet" || got.MaxAttempts != 2 || got.BudgetUSD != 1.5 || got.Timeout != 5*time.Minute {
		t.Errorf("settings = %+v, want the file's defaults", got)
	}
	if len(got.Tools) != 5 {
		t.Errorf("tools = %v, want the built-in list, which the file does not set", got.Tools)
	}
	if cfg.BudgetUSD != 10 {
		t.Errorf("run budget = %v, want 10", cfg.BudgetUSD)
	}
}

func TestAStepOverridesSingleFieldsAndInheritsTheRest(t *testing.T) {
	cfg, err := Parse([]byte(runnerYAML), demo(t))
	if err != nil {
		t.Fatal(err)
	}

	got := cfg.For(implement)
	if got.MaxAttempts != 4 || got.Model != "sonnet" || got.BudgetUSD != 1.5 {
		t.Errorf("settings = %+v, want 4 attempts and the inherited model and budget", got)
	}
	if !slices.Equal(got.Tools, []string{"Read", "Edit", "Bash(go *)"}) {
		t.Errorf("tools = %v, want the step's list in place of the default one", got.Tools)
	}
}

// BR-0228: a model for one run replaces the model of its step, and every
// other setting of the step and of the other steps stays.
func TestAModelForOneRunWinsOverTheSettingsOfItsStep(t *testing.T) {
	cfg, err := Parse([]byte(runnerYAML), demo(t))
	if err != nil {
		t.Fatal(err)
	}

	cfg.SetModel(implement, "haiku")

	got := cfg.For(implement)
	if got.Model != "haiku" {
		t.Errorf("model of inner/implement = %q, want haiku", got.Model)
	}
	if got.MaxAttempts != 4 || got.BudgetUSD != 1.5 || !slices.Equal(got.Tools, []string{"Read", "Edit", "Bash(go *)"}) {
		t.Errorf("settings = %+v, want the other settings of the step as the file has them", got)
	}
	if other := cfg.For(specify); other.Model != "sonnet" {
		t.Errorf("model of outer/specify = %q, want sonnet of the defaults", other.Model)
	}
}

func TestInvalidSettingsAreRejected(t *testing.T) {
	cases := map[string]string{
		"an unknown key":        strings.Replace(runnerYAML, "budget_usd: 10", "budget: 10", 1),
		"a step of no factory":  strings.Replace(runnerYAML, "inner/implement", "inner/deploy", 1),
		"a key without a loop":  strings.Replace(runnerYAML, "inner/implement", "implement", 1),
		"zero attempts":         strings.Replace(runnerYAML, "max_attempts: 4", "max_attempts: 0", 1),
		"an empty tool list":    strings.Replace(runnerYAML, `[Read, Edit, "Bash(go *)"]`, "[]", 1),
		"a wrong kind":          strings.Replace(runnerYAML, "kind: Runner", "kind: Factory", 1),
		"an unknown step field": strings.Replace(runnerYAML, "max_attempts: 4", "retries: 4", 1),
	}
	for name, src := range cases {
		if _, err := Parse([]byte(src), demo(t)); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestAnAgentGetsTheToolsItsGuidanceNeedsExceptTheDeniedOnes(t *testing.T) {
	cfg, err := Parse([]byte(runnerYAML+"deny_tools: [WebFetch, Edit]\n"), demo(t))
	if err != nil {
		t.Fatal(err)
	}

	tools, refused := cfg.Grant(cfg.For(implement).Tools, []string{"Bash(go *)", "Bash(gofmt *)", "WebFetch"})

	if got := strings.Join(tools, ","); got != "Read,Bash(go *),Bash(gofmt *)" {
		t.Errorf("tools = %s, want the step's tools without Edit, then the needed ones without WebFetch, each once", got)
	}
	if got := strings.Join(refused, ","); got != "WebFetch" {
		t.Errorf("refused = %s, want the needed tool that is denied", got)
	}
	if !slices.Equal(cfg.DenyTools, []string{"WebFetch", "Edit"}) {
		t.Errorf("deny_tools = %v", cfg.DenyTools)
	}
}

func TestWithoutADenyListEveryNeededToolIsGranted(t *testing.T) {
	tools, refused := Default().Grant([]string{"Read"}, []string{"Bash(go *)"})

	if strings.Join(tools, ",") != "Read,Bash(go *)" || len(refused) != 0 {
		t.Errorf("tools = %v, refused = %v", tools, refused)
	}
}

func TestAStepCanProtectPathsOfTheWorkspace(t *testing.T) {
	cfg, err := Parse([]byte(runnerYAML+"    protect: [specs/, plans/PLAN.md]\n"), demo(t))
	if err != nil {
		t.Fatal(err)
	}

	if got := cfg.For(implement).Protect; !slices.Equal(got, []string{"specs/", "plans/PLAN.md"}) {
		t.Errorf("protect of the step = %v, want the paths of the file", got)
	}
	if got := cfg.For(specify).Protect; len(got) != 0 {
		t.Errorf("protect of a step that sets none = %v, want none", got)
	}
}

func TestAProtectedPathMustBeInsideTheWorkspace(t *testing.T) {
	for _, path := range []string{"../specs/", "/etc/passwd", "specs/../../x", `""`, "[]"} {
		src := runnerYAML + "    protect: [" + path + "]\n"
		if path == "[]" {
			src = runnerYAML + "    protect: []\n"
		}
		if _, err := Parse([]byte(src), demo(t)); err == nil {
			t.Errorf("protect %s was accepted", path)
		}
	}
}

func TestEachTaskAddsToTheBudgetOfARun(t *testing.T) {
	cfg, err := Parse([]byte("apiVersion: factory-runner/v1alpha1\nkind: Runner\nbudget_usd: 10\nbudget_usd_per_task: 8\n"), demo(t))
	if err != nil {
		t.Fatal(err)
	}

	if cfg.BudgetUSDPerTask != 8 || cfg.RunBudget(0) != 10 || cfg.RunBudget(3) != 34 {
		t.Errorf("per task %v, budget without tasks %v, with 3 tasks %v; want 8, 10 and 34", cfg.BudgetUSDPerTask, cfg.RunBudget(0), cfg.RunBudget(3))
	}
}

func TestWithoutARunBudgetTasksAddNoLimit(t *testing.T) {
	cfg, err := Parse([]byte("apiVersion: factory-runner/v1alpha1\nkind: Runner\nbudget_usd_per_task: 8\n"), demo(t))
	if err != nil {
		t.Fatal(err)
	}

	if got := cfg.RunBudget(3); got != 0 {
		t.Errorf("RunBudget(3) = %v, want 0: the run has no limit", got)
	}
}

func TestABudgetPerTaskMustBeMoreThanZero(t *testing.T) {
	_, err := Parse([]byte("apiVersion: factory-runner/v1alpha1\nkind: Runner\nbudget_usd_per_task: 0\n"), demo(t))

	if err == nil {
		t.Error("a budget per task of 0 was accepted")
	}
}

// backFactoryYAML has an outer loop of three steps, so that the last one has
// two steps before it.
const backFactoryYAML = `apiVersion: fgc/v1alpha1
kind: Factory
name: demo
entry: outer
loops:
  outer:
    steps:
      - id: specify
      - id: build
        loop: inner
      - id: review
  inner:
    steps:
      - id: implement
`

func backFactory(t *testing.T) *factory.Factory {
	t.Helper()
	f, err := factory.Parse([]byte(backFactoryYAML))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

const runnerHead = "apiVersion: factory-runner/v1alpha1\nkind: Runner\n"

func TestAStepNamesTheStepThatRepairsACheck(t *testing.T) {
	src := runnerHead + `max_returns: 2
steps:
  outer/review:
    back_to:
      specify: [demo/wording, demo/actors]
      build: [demo/built]
`
	cfg, err := Parse([]byte(src), backFactory(t))
	if err != nil {
		t.Fatal(err)
	}

	if cfg.MaxReturns != 2 {
		t.Errorf("returns = %d, want 2", cfg.MaxReturns)
	}
	got := cfg.For(factory.Address{Loop: "outer", Step: "review"}).BackTo
	if len(got) != 3 || got["demo/wording"] != "specify" || got["demo/actors"] != "specify" || got["demo/built"] != "build" {
		t.Errorf("back to = %v, want the step of each of the three checks", got)
	}
	if other := cfg.For(specify).BackTo; len(other) != 0 {
		t.Errorf("specify sends back to %v, want nothing: the setting is of one step", other)
	}
}

func TestBackToNamesAnEarlierStepOfTheSameLoop(t *testing.T) {
	cases := map[string]string{
		"a step of another loop":    "steps:\n  outer/review:\n    back_to:\n      implement: [demo/wording]\n",
		"a later step":              "steps:\n  outer/specify:\n    back_to:\n      review: [demo/wording]\n",
		"the step itself":           "steps:\n  outer/review:\n    back_to:\n      review: [demo/wording]\n",
		"under the defaults":        "defaults:\n  back_to:\n    specify: [demo/wording]\n",
		"a check with two steps":    "steps:\n  outer/review:\n    back_to:\n      specify: [demo/wording]\n      build: [demo/wording]\n",
		"a check without a package": "steps:\n  outer/review:\n    back_to:\n      specify: [wording]\n",
		"returns below zero":        "max_returns: -1\n",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse([]byte(runnerHead+body), backFactory(t)); err == nil {
				t.Errorf("no error for settings with %s:\n%s", name, body)
			}
		})
	}
}
