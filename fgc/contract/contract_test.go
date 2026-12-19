package contract

import (
	"strings"
	"testing"
)

const valid = `apiVersion: fgc/v1alpha1
kind: Contract
package: demo
components:
  writer:
    type: skill
  format:
    type: validator
    artifacts: ["specs/*.md"]
    run:
      exec: [sh, -c, "true"]
  wording:
    type: judge
    artifacts: ["specs/**/*.md"]
    judge:
      rubric: checks/wording/rubric.md
extends:
  - loop: inner
    step: verify
    with: [format]
  - loop: outer
    step: review
    with: [wording]
    on_fail: warn
  - loop: outer
    step: specify
    with: [writer]
`

func TestParseReadsAnExtensionWithoutChecks(t *testing.T) {
	c, err := Parse([]byte(valid))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	ext := c.Extends[2]
	if strings.Join(ext.With, ",") != "writer" || c.Components["writer"].Type != TypeSkill {
		t.Errorf("with = %v of type %q, want the skill writer", ext.With, c.Components["writer"].Type)
	}
	if ext.OnFail != "" {
		t.Errorf("on_fail = %q, want none on an entry that names no check", ext.OnFail)
	}
}

func TestComponentIsCheckForValidatorsAndJudgesOnly(t *testing.T) {
	for typ, want := range map[string]bool{TypeSkill: false, TypeInstruction: false, TypeValidator: true, TypeJudge: true} {
		if got := (Component{Type: typ}).IsCheck(); got != want {
			t.Errorf("IsCheck of a %s = %v, want %v", typ, got, want)
		}
	}
}

func TestParseRejectsAFailurePolicyWithNoCheckToApplyItTo(t *testing.T) {
	for _, policy := range []string{"on_fail: warn", "on_empty: skip"} {
		src := strings.Replace(valid, "    with: [writer]\n", "    with: [writer]\n    "+policy+"\n", 1)

		_, err := Parse([]byte(src))

		key, _, _ := strings.Cut(policy, ":")
		if err == nil || !strings.Contains(err.Error(), key) || !strings.Contains(err.Error(), "outer/specify") {
			t.Errorf("%s: Parse error = %v, want one naming %s and outer/specify", policy, err, key)
		}
	}
}

func TestParseAllowsAFailurePolicyWhenTheEntryMixesGuidanceAndChecks(t *testing.T) {
	src := strings.Replace(valid, "    with: [writer]\n", "    with: [writer, format]\n    on_fail: warn\n    on_empty: skip\n", 1)

	c, err := Parse([]byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	if ext := c.Extends[2]; ext.OnFail != OnFailWarn || ext.OnEmpty != "skip" {
		t.Errorf("on_fail=%q on_empty=%q, want warn and skip", ext.OnFail, ext.OnEmpty)
	}
}

func TestParseAppliesDefaults(t *testing.T) {
	c, err := Parse([]byte(valid))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	if got := c.Extends[0].OnFail; got != OnFailBlock {
		t.Errorf("extends 1 on_fail = %q, want block", got)
	}
	if got := c.Extends[1].OnFail; got != OnFailWarn {
		t.Errorf("extends 2 on_fail = %q, want warn", got)
	}
	if got := c.Components["format"].Run.TimeoutSeconds; got != 60 {
		t.Errorf("default timeout = %d, want 60", got)
	}
	if got := c.Components["wording"].Judge.PassScore(); got != 0.8 {
		t.Errorf("default pass score = %v, want 0.8", got)
	}
}

func TestParseKeepsAnExplicitThresholdOfZero(t *testing.T) {
	src := strings.Replace(valid, "rubric: checks/wording/rubric.md", "rubric: checks/wording/rubric.md\n      threshold: 0", 1)

	c, err := Parse([]byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	if got := c.Components["wording"].Judge.PassScore(); got != 0 {
		t.Errorf("pass score = %v, want 0", got)
	}
}

func TestParseRejectsAnExtensionThatNamesAnUndefinedComponent(t *testing.T) {
	src := strings.Replace(valid, "with: [format]", "with: [format, ghost]", 1)

	_, err := Parse([]byte(src))

	if err == nil || !strings.Contains(err.Error(), `"ghost"`) {
		t.Errorf("Parse error = %v, want one naming \"ghost\"", err)
	}
}

func TestParseRejectsAContractThatBreaksTheSpecification(t *testing.T) {
	src := strings.Replace(valid, "type: validator", "type: linter", 1)

	if _, err := Parse([]byte(src)); err == nil {
		t.Error("Parse = nil error for an unknown component type")
	}
}

func TestLoadTheSpecAsCodeContract(t *testing.T) {
	c, err := Load("../../packages/spec-as-code/contract.yaml")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if c.Package != "spec-as-code" || len(c.Components) != 6 || len(c.Extends) != 3 {
		t.Fatalf("package=%s components=%d extends=%d, want spec-as-code 6 3", c.Package, len(c.Components), len(c.Extends))
	}
	specify := c.Extends[0]
	if specify.Loop != "outer" || specify.Step != "specify" || strings.Join(specify.With, ",") != "spec-as-code,use-case-template,rule-references,intent-coverage" {
		t.Errorf("first entry of extends = %+v, want outer/specify with the skill, the two validators and the judge", specify)
	}
	if c.Components["spec-as-code"].Type != TypeSkill {
		t.Errorf("spec-as-code is a %q, want a skill", c.Components["spec-as-code"].Type)
	}
	if got := c.Components["use-case-template"].Run.Exec; strings.Join(got, " ") != "go run ./checks/use-case-template" {
		t.Errorf("exec = %v", got)
	}
}

func TestLoadTheGoAcceptanceContract(t *testing.T) {
	c, err := Load("../../packages/go-acceptance/contract.yaml")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if c.Package != "go-acceptance" || len(c.Components) != 5 || len(c.Extends) != 5 {
		t.Fatalf("package=%s components=%d extends=%d, want go-acceptance 5 5", c.Package, len(c.Components), len(c.Extends))
	}
	var respect []string
	for _, ext := range c.Extends[1:] {
		if strings.Join(ext.With, ",") == "acceptance-respect" {
			respect = append(respect, ext.Loop+"/"+ext.Step)
		}
	}
	if got := strings.Join(respect, ","); got != "inner/implement,inner/verify,inner/refine,outer/review" {
		t.Errorf("acceptance-respect goes to %s, want every step after outer/scenarios whose agent works on the code", got)
	}
	scenarios := c.Extends[0]
	if scenarios.Loop != "outer" || scenarios.Step != "scenarios" || strings.Join(scenarios.With, ",") != "acceptance-write,scenario-form,scenario-coverage,scenario-fidelity" {
		t.Errorf("first entry of extends = %+v, want outer/scenarios with the instruction, the two validators and the judge", scenarios)
	}
	if c.Components["acceptance-respect"].Type != TypeInstruction {
		t.Errorf("acceptance-respect is a %q, want an instruction", c.Components["acceptance-respect"].Type)
	}
	if got := c.Components["scenario-coverage"].Run.Exec; strings.Join(got, " ") != "go run ./checks/scenario-coverage" {
		t.Errorf("exec = %v", got)
	}
}

func TestLoadTheGoSecurityContract(t *testing.T) {
	c, err := Load("../../packages/go-security/contract.yaml")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if c.Package != "go-security" || len(c.Components) != 4 {
		t.Fatalf("package=%s components=%d, want go-security 4", c.Package, len(c.Components))
	}
	if !c.Components["security-review"].Wants(ContextDiff) {
		t.Errorf("security-review context = %v, want the diff", c.Components["security-review"].Context)
	}
}

func TestLoadTheGitReleaseContract(t *testing.T) {
	c, err := Load("../../packages/git-release/contract.yaml")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if c.Package != "git-release" || len(c.Components) != 1 || len(c.Extends) != 1 {
		t.Fatalf("package=%s components=%d extends=%d, want git-release 1 1", c.Package, len(c.Components), len(c.Extends))
	}
	commit := c.Components["commit-change"]
	if !commit.IsAction() {
		t.Errorf("commit-change is a %q, want an action", commit.Type)
	}
	if commit.Run == nil || strings.Join(commit.Run.Exec, " ") != "go run ./actions/commit-change" {
		t.Errorf("run = %+v, want go run ./actions/commit-change", commit.Run)
	}
	release := c.Extends[0]
	if release.Loop != "outer" || release.Step != "release" || strings.Join(release.With, ",") != "commit-change" {
		t.Errorf("extends = %+v, want outer/release with commit-change", release)
	}
}

func TestParseRejectsComponentsWithFieldsOfAnotherType(t *testing.T) {
	cases := map[string][2]string{
		"a skill with artifacts":          {"  writer:\n    type: skill\n", "  writer:\n    type: skill\n    artifacts: [\"specs/*.md\"]\n"},
		"an instruction with a command":   {"  writer:\n    type: skill\n", "  writer:\n    type: instruction\n    run:\n      exec: [sh]\n"},
		"a validator without artifacts":   {"    artifacts: [\"specs/*.md\"]\n    run:", "    run:"},
		"a judge without artifacts":       {"    artifacts: [\"specs/**/*.md\"]\n", ""},
		"a validator with a rubric":       {"      exec: [sh, -c, \"true\"]\n", "      exec: [sh, -c, \"true\"]\n    judge:\n      rubric: r.md\n"},
		"an entry of extends with no ids": {"    with: [writer]\n", "    with: []\n"},
		"an entry that still says checks": {"    with: [format]\n", "    checks: [format]\n"},
	}
	for name, change := range cases {
		if !strings.Contains(valid, change[0]) {
			t.Fatalf("%s: fixture does not contain %q", name, change[0])
		}
		if _, err := Parse([]byte(strings.Replace(valid, change[0], change[1], 1))); err == nil {
			t.Errorf("Parse = nil error for %s", name)
		}
	}
}

func TestParseReadsRequiredPackagesAndTheToolsOfGuidance(t *testing.T) {
	src := strings.Replace(valid, "package: demo\n", "package: demo\nrequires: [specs, plans]\n", 1)
	src = strings.Replace(src, "    type: skill\n", "    type: skill\n    tools: [\"Bash(go *)\"]\n", 1)

	c, err := Parse([]byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	if got := strings.Join(c.Requires, ","); got != "specs,plans" {
		t.Errorf("requires = %s, want specs,plans", got)
	}
	if got := strings.Join(c.Components["writer"].Tools, ","); got != "Bash(go *)" {
		t.Errorf("tools of the skill = %s, want Bash(go *)", got)
	}
}

func TestParseRejectsAPackageThatRequiresItself(t *testing.T) {
	src := strings.Replace(valid, "package: demo\n", "package: demo\nrequires: [demo]\n", 1)

	if _, err := Parse([]byte(src)); err == nil || !strings.Contains(err.Error(), "the package itself") {
		t.Errorf("err = %v, want a package that requires itself rejected", err)
	}
}

func TestParseRejectsToolsOnACheck(t *testing.T) {
	src := strings.Replace(valid, "    type: validator\n", "    type: validator\n    tools: [Bash]\n", 1)

	if _, err := Parse([]byte(src)); err == nil {
		t.Error("a validator with tools was accepted; tools are what an agent needs, and a check starts none")
	}
}

func TestParseReadsOnlyAndContextOfACheck(t *testing.T) {
	src := strings.Replace(valid, "    artifacts: [\"specs/*.md\"]\n", "    artifacts: [\"specs/*.md\"]\n    only: changed\n    context: [request, diff]\n", 1)

	c, err := Parse([]byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	format := c.Components["format"]
	if format.Only != OnlyChanged {
		t.Errorf("Only = %q, want %q", format.Only, OnlyChanged)
	}
	if !format.Wants(ContextRequest) || !format.Wants(ContextDiff) {
		t.Errorf("Context = %v, want request and diff", format.Context)
	}
	if c.Components["wording"].Wants(ContextRequest) {
		t.Error("a component without context wants the request")
	}
}

func TestParseRejectsOnlyAndContextOnGuidance(t *testing.T) {
	for name, field := range map[string]string{
		"only":    "    only: changed\n",
		"context": "    context: [request]\n",
	} {
		src := strings.Replace(valid, "  writer:\n    type: skill\n", "  writer:\n    type: skill\n"+field, 1)
		if _, err := Parse([]byte(src)); err == nil {
			t.Errorf("Parse = nil error for a skill with %s", name)
		}
	}
}

func TestParseRejectsAnUnknownValueOfOnlyOrContext(t *testing.T) {
	for name, field := range map[string]string{
		"only":    "    only: all\n",
		"context": "    context: [history]\n",
	} {
		src := strings.Replace(valid, "    artifacts: [\"specs/*.md\"]\n", "    artifacts: [\"specs/*.md\"]\n"+field, 1)
		if _, err := Parse([]byte(src)); err == nil {
			t.Errorf("Parse = nil error for %s", name)
		}
	}
}

const withAction = `apiVersion: fgc/v1alpha1
kind: Contract
package: demo
components:
  gofmt-fix:
    type: action
    description: Formats the Go files that the change touched.
    artifacts: ["app/**/*.go"]
    run:
      exec: [go, run, ./actions/gofmt-fix]
extends:
  - loop: inner
    step: build
    with: [gofmt-fix]
`

func TestParseReadsAnAction(t *testing.T) {
	c, err := Parse([]byte(withAction))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	a := c.Components["gofmt-fix"]
	if !a.IsAction() || a.IsCheck() || a.IsGuidance() {
		t.Errorf("IsAction, IsCheck, IsGuidance = %v, %v, %v, want true, false, false", a.IsAction(), a.IsCheck(), a.IsGuidance())
	}
	if a.Run == nil || a.Run.TimeoutSeconds != 60 {
		t.Errorf("run = %+v, want the default timeout of 60 seconds", a.Run)
	}
	if got := strings.Join(c.Extends[0].With, ","); got != "gofmt-fix" {
		t.Errorf("with = %s, want gofmt-fix", got)
	}
}

func TestParseRejectsAnActionWithoutACommand(t *testing.T) {
	src := strings.Replace(withAction, "    run:\n      exec: [go, run, ./actions/gofmt-fix]\n", "", 1)

	if _, err := Parse([]byte(src)); err == nil {
		t.Error("Parse = nil error for an action without run")
	}
}

func TestParseRejectsAnActionWithFieldsOfAnotherType(t *testing.T) {
	cases := map[string]string{
		"judge":   "    judge:\n      rubric: r.md\n",
		"tools":   "    tools: [\"Bash(go *)\"]\n",
		"only":    "    only: changed\n",
		"context": "    context: [request]\n",
	}
	for field, extra := range cases {
		src := strings.Replace(withAction, "    run:\n", extra+"    run:\n", 1)
		if _, err := Parse([]byte(src)); err == nil {
			t.Errorf("Parse = nil error for an action with %s", field)
		}
	}
}

func TestParseRejectsAFailurePolicyOnAnEntryWithActionsOnly(t *testing.T) {
	src := strings.Replace(withAction, "    with: [gofmt-fix]\n", "    with: [gofmt-fix]\n    on_fail: warn\n", 1)

	_, err := Parse([]byte(src))

	if err == nil || !strings.Contains(err.Error(), "on_fail") {
		t.Errorf("Parse error = %v, want one naming on_fail", err)
	}
}

func TestLoadTheTasksContract(t *testing.T) {
	c, err := Load("../../packages/tasks/contract.yaml")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if c.Package != "tasks" || len(c.Components) != 4 || len(c.Extends) != 6 {
		t.Fatalf("package=%s components=%d extends=%d, want tasks 4 6", c.Package, len(c.Components), len(c.Extends))
	}
	plan := c.Extends[0]
	if plan.Loop != "outer" || plan.Step != "plan" || strings.Join(plan.With, ",") != "task-split,task-graph" {
		t.Errorf("first entry = %+v, want outer/plan with task-split and task-graph", plan)
	}
	var focus, scope []string
	for _, ext := range c.Extends[1:] {
		switch strings.Join(ext.With, ",") {
		case "task-focus":
			focus = append(focus, ext.Loop+"/"+ext.Step)
		case "task-scope":
			scope = append(scope, ext.Loop+"/"+ext.Step)
			if ext.OnFail != OnFailWarn || ext.OnEmpty != OnEmptySkip {
				t.Errorf("task-scope at %s/%s: on_fail %q, on_empty %q; want warn and skip", ext.Loop, ext.Step, ext.OnFail, ext.OnEmpty)
			}
		}
	}
	if strings.Join(focus, ",") != "inner/implement,inner/verify,inner/refine" || strings.Join(scope, ",") != "inner/verify,inner/refine" {
		t.Errorf("task-focus at %v, task-scope at %v", focus, scope)
	}
	if got := c.Components["task-graph"].Run.Exec; strings.Join(got, " ") != "go run ./checks/task-graph" {
		t.Errorf("exec = %v", got)
	}
}
