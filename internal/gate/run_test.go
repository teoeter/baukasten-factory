package gate

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/internal/check"
	"github.com/teoeter/baukasten-factory/internal/contract"
	"github.com/teoeter/baukasten-factory/internal/factorytest"
)

// fakeRunner returns a canned outcome per check id and records what it ran.
type fakeRunner struct {
	outcomes map[string]check.Outcome
	requests []check.Request
}

func (f *fakeRunner) Run(_ context.Context, req check.Request) check.Outcome {
	f.requests = append(f.requests, req)
	return f.outcomes[req.Spec.ID]
}

func (f *fakeRunner) ran() string {
	var ids []string
	for _, r := range f.requests {
		ids = append(ids, r.Spec.ID)
	}
	return strings.Join(ids, ",")
}

var (
	pass = check.Outcome{Passed: true}
	fail = check.Outcome{Passed: false, Findings: []check.Finding{{Artifact: "specs/a.md", Message: "bad"}}}
)

func planned(id, typ, onFail string) PlannedCheck {
	return PlannedCheck{
		Spec:   check.Spec{Package: "demo", PackageDir: "/pkgs/demo", ID: id, Check: contract.Component{Type: typ, Artifacts: []string{"specs/*.md"}}},
		OnFail: onFail,
	}
}

// workspaceWithSpecs holds two files so artifact expansion has something to find.
func workspaceWithSpecs(t *testing.T) string {
	t.Helper()
	ws := t.TempDir()
	for _, name := range []string{"specs/b.md", "specs/a.md"} {
		path := filepath.Join(ws, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("# x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return ws
}

func statuses(r Result) string {
	var parts []string
	for _, c := range r.Checks {
		parts = append(parts, c.Check+"="+string(c.Status))
	}
	return strings.Join(parts, " ")
}

func TestRunPassesWhenEveryCheckPasses(t *testing.T) {
	validators := &fakeRunner{outcomes: map[string]check.Outcome{"v": pass}}
	judges := &fakeRunner{outcomes: map[string]check.Outcome{"j": pass}}
	plan := Plan{Address: verify, Checks: []PlannedCheck{planned("v", "validator", "block"), planned("j", "judge", "block")}}

	result := Run(context.Background(), workspaceWithSpecs(t), plan, Runners{Validator: validators, Judge: judges})

	if !result.Passed() || result.Loop != "inner" || result.Step != "verify" {
		t.Errorf("result = %+v, want a pass at inner/verify", result)
	}
	if got := statuses(result); got != "v=pass j=pass" {
		t.Errorf("statuses = %s", got)
	}
}

func TestRunHandsRunnersSortedArtifactsAndTheAddress(t *testing.T) {
	validators := &fakeRunner{outcomes: map[string]check.Outcome{"v": pass}}
	ws := workspaceWithSpecs(t)
	plan := Plan{Address: verify, Checks: []PlannedCheck{planned("v", "validator", "block")}}

	Run(context.Background(), ws, plan, Runners{Validator: validators})

	req := validators.requests[0]
	if strings.Join(req.Artifacts, ",") != "specs/a.md,specs/b.md" {
		t.Errorf("artifacts = %v, want sorted specs/a.md, specs/b.md", req.Artifacts)
	}
	if req.Workspace != ws || req.Loop != "inner" || req.Step != "verify" || req.Spec.PackageDir != "/pkgs/demo" {
		t.Errorf("request = %+v", req)
	}
}

func TestRunABlockingValidatorFailureFailsTheGateAndSkipsJudges(t *testing.T) {
	validators := &fakeRunner{outcomes: map[string]check.Outcome{"v1": fail, "v2": pass}}
	judges := &fakeRunner{outcomes: map[string]check.Outcome{"j": pass}}
	plan := Plan{Address: verify, Checks: []PlannedCheck{
		planned("v1", "validator", "block"), planned("v2", "validator", "block"), planned("j", "judge", "block"),
	}}

	result := Run(context.Background(), workspaceWithSpecs(t), plan, Runners{Validator: validators, Judge: judges})

	if result.Passed() {
		t.Error("gate passed despite a blocking validator failure")
	}
	if got := statuses(result); got != "v1=fail v2=pass j=skipped" {
		t.Errorf("statuses = %s, want every validator run and the judge skipped", got)
	}
	if judges.ran() != "" {
		t.Errorf("judge runner was called for %s", judges.ran())
	}
	if len(result.Checks[0].Findings) != 1 || result.Checks[0].Findings[0].Message != "bad" {
		t.Errorf("findings = %+v", result.Checks[0].Findings)
	}
}

func TestRunAFailureUnderWarnIsReportedButDoesNotFailTheGateOrSkipJudges(t *testing.T) {
	validators := &fakeRunner{outcomes: map[string]check.Outcome{"v": fail}}
	judges := &fakeRunner{outcomes: map[string]check.Outcome{"j": pass}}
	plan := Plan{Address: verify, Checks: []PlannedCheck{planned("v", "validator", "warn"), planned("j", "judge", "block")}}

	result := Run(context.Background(), workspaceWithSpecs(t), plan, Runners{Validator: validators, Judge: judges})

	if !result.Passed() {
		t.Error("gate failed on a warn-only failure")
	}
	if got := statuses(result); got != "v=warn j=pass" {
		t.Errorf("statuses = %s", got)
	}
}

func TestRunABlockingJudgeFailureFailsTheGate(t *testing.T) {
	score := 0.4
	judges := &fakeRunner{outcomes: map[string]check.Outcome{"j": {Passed: false, Score: &score}}}
	plan := Plan{Address: verify, Checks: []PlannedCheck{planned("j", "judge", "block")}}

	result := Run(context.Background(), workspaceWithSpecs(t), plan, Runners{Judge: judges})

	if result.Passed() || result.Checks[0].Status != check.StatusFail {
		t.Errorf("result = %+v, want a failed gate", result)
	}
	if result.Checks[0].Score == nil || *result.Checks[0].Score != 0.4 {
		t.Errorf("score = %v, want 0.4", result.Checks[0].Score)
	}
}

func TestRunACheckThatErrorsFailsTheGate(t *testing.T) {
	validators := &fakeRunner{outcomes: map[string]check.Outcome{"v": {Err: errors.New("validator timed out")}}}
	plan := Plan{Address: verify, Checks: []PlannedCheck{planned("v", "validator", "block")}}

	result := Run(context.Background(), workspaceWithSpecs(t), plan, Runners{Validator: validators})

	if result.Passed() {
		t.Error("gate passed although a blocking check errored")
	}
	if c := result.Checks[0]; c.Status != check.StatusError || c.Error != "validator timed out" {
		t.Errorf("check = %+v, want status error with the message", c)
	}
}

func TestRunACheckWithNoArtifactsFailsWithoutRunning(t *testing.T) {
	validators := &fakeRunner{outcomes: map[string]check.Outcome{"v": pass}}
	plan := Plan{Address: verify, Checks: []PlannedCheck{planned("v", "validator", "block")}}

	result := Run(context.Background(), t.TempDir(), plan, Runners{Validator: validators})

	if result.Passed() || validators.ran() != "" {
		t.Errorf("passed=%v ran=%q, want a failure without running the validator", result.Passed(), validators.ran())
	}
	c := result.Checks[0]
	if c.Status != check.StatusFail || len(c.Findings) != 1 || !strings.Contains(c.Findings[0].Message, "no artifacts matched") {
		t.Errorf("check = %+v", c)
	}
}

func TestRunAnEmptyPlanPasses(t *testing.T) {
	result := Run(context.Background(), t.TempDir(), Plan{Address: verify}, Runners{})

	if !result.Passed() || result.Checks == nil || len(result.Checks) != 0 {
		t.Errorf("result = %+v, want a pass with an empty, non-nil check list", result)
	}
}

func TestRunRecordsTheModelOfAJudge(t *testing.T) {
	score := 0.9
	judges := &fakeRunner{outcomes: map[string]check.Outcome{"j": {Passed: true, Score: &score, Model: "claude-sonnet-5-5"}}}
	plan := Plan{Address: verify, Checks: []PlannedCheck{planned("j", "judge", "block")}}

	result := Run(context.Background(), workspaceWithSpecs(t), plan, Runners{Judge: judges})

	if got := result.Checks[0].Model; got != "claude-sonnet-5-5" {
		t.Errorf("model = %q, want the model that judged", got)
	}
}

func TestRunACheckWithNoArtifactsIsSkippedUnderOnEmptySkip(t *testing.T) {
	validators := &fakeRunner{outcomes: map[string]check.Outcome{"format": pass}}
	pc := planned("format", contract.TypeValidator, contract.OnFailBlock)
	pc.OnEmpty = contract.OnEmptySkip

	result := Run(context.Background(), t.TempDir(), Plan{Checks: []PlannedCheck{pc}}, Runners{Validator: validators})

	if result.Status != StatusPass {
		t.Errorf("gate status = %s, want pass: a skipped check does not block", result.Status)
	}
	if got := result.Checks[0]; got.Status != check.StatusSkipped || len(got.Findings) != 1 {
		t.Errorf("check = %+v, want skipped with one finding that says why", got)
	}
	if validators.ran() != "" {
		t.Errorf("ran %q, want nothing: there was no file to read", validators.ran())
	}
}

// changedSpecs commits the two specifications of workspaceWithSpecs, edits
// specs/b.md when edit is set, and loads the change with request.
func changedSpecs(t *testing.T, request string, edit bool) (ws string, change *Change) {
	t.Helper()
	ws = workspaceWithSpecs(t)
	factorytest.Commit(t, ws)
	base := head(t, ws)
	if edit {
		factorytest.Write(t, ws, "specs/b.md", "# B, edited\n")
	}
	change, err := LoadChange(ws, request, base)
	if err != nil {
		t.Fatal(err)
	}
	return ws, change
}

func TestRunHandsACheckOnlyTheChangedFilesWhenItAsks(t *testing.T) {
	ws, change := changedSpecs(t, "", true)
	validators := &fakeRunner{outcomes: map[string]check.Outcome{"v": pass}}
	pc := planned("v", contract.TypeValidator, contract.OnFailBlock)
	pc.Check.Only = contract.OnlyChanged
	plan := Plan{Address: verify, Checks: []PlannedCheck{pc}, Change: change}

	Run(context.Background(), ws, plan, Runners{Validator: validators})

	if len(validators.requests) != 1 {
		t.Fatalf("ran %q, want the validator once", validators.ran())
	}
	if got := validators.requests[0].Artifacts; !reflect.DeepEqual(got, []string{"specs/b.md"}) {
		t.Errorf("artifacts = %v, want only the changed specs/b.md", got)
	}
}

func TestRunHandsEveryCheckTheBaseAndTheChangedFiles(t *testing.T) {
	ws, change := changedSpecs(t, "Cancel an order", true)
	validators := &fakeRunner{outcomes: map[string]check.Outcome{"v": pass}}
	plan := Plan{Address: verify, Checks: []PlannedCheck{planned("v", contract.TypeValidator, contract.OnFailBlock)}, Change: change}

	Run(context.Background(), ws, plan, Runners{Validator: validators})

	if len(validators.requests) != 1 {
		t.Fatalf("ran %q, want the validator once", validators.ran())
	}
	req := validators.requests[0]
	if want := []string{"specs/a.md", "specs/b.md"}; !reflect.DeepEqual(req.Artifacts, want) {
		t.Errorf("artifacts = %v, want %v", req.Artifacts, want)
	}
	if want := []string{"specs/b.md"}; !reflect.DeepEqual(req.Change.Changed, want) {
		t.Errorf("changed = %v, want %v", req.Change.Changed, want)
	}
	if req.Change.Base != change.Base || req.Change.Base == "" {
		t.Errorf("base = %q, want the commit %q", req.Change.Base, change.Base)
	}
	if req.Change.Request != "" || req.Change.Diff != "" {
		t.Errorf("change = %+v, want no request and no diff: the check asked for neither", req.Change)
	}
}

func TestRunHandsTheRequestAndTheDiffToAJudgeThatAsks(t *testing.T) {
	ws, change := changedSpecs(t, "Cancel an order", true)
	judges := &fakeRunner{outcomes: map[string]check.Outcome{"j": pass}}
	pc := planned("j", contract.TypeJudge, contract.OnFailBlock)
	pc.Check.Context = []string{contract.ContextRequest, contract.ContextDiff}
	plan := Plan{Address: verify, Checks: []PlannedCheck{pc}, Change: change}

	Run(context.Background(), ws, plan, Runners{Judge: judges})

	if len(judges.requests) != 1 {
		t.Fatalf("ran %q, want the judge once", judges.ran())
	}
	got := judges.requests[0].Change
	if got.Request != "Cancel an order" {
		t.Errorf("request = %q, want the change request", got.Request)
	}
	if !strings.Contains(got.Diff, "specs/b.md") {
		t.Errorf("diff = %q, want the diff of specs/b.md", got.Diff)
	}
}

func TestRunSkipsACheckThatNeedsARequestWhenThereIsNone(t *testing.T) {
	judges := &fakeRunner{outcomes: map[string]check.Outcome{"j": pass}}
	pc := planned("j", contract.TypeJudge, contract.OnFailBlock)
	pc.Check.Context = []string{contract.ContextRequest}
	plan := Plan{Address: verify, Checks: []PlannedCheck{pc}}

	result := Run(context.Background(), workspaceWithSpecs(t), plan, Runners{Judge: judges})

	if result.Status != StatusPass {
		t.Errorf("gate status = %s, want pass: a skipped check does not block", result.Status)
	}
	c := result.Checks[0]
	want := "this check reads the change request, and this gate has none: give one with --request-file"
	if c.Status != check.StatusSkipped || len(c.Findings) != 1 || c.Findings[0].Message != want {
		t.Errorf("check = %+v, want skipped with the finding %q", c, want)
	}
	if judges.ran() != "" {
		t.Errorf("ran %q, want nothing: there was no request to read", judges.ran())
	}
}

func TestRunSkipsACheckOfChangedFilesWhenNothingChangedAndOnEmptySaysSkip(t *testing.T) {
	ws, change := changedSpecs(t, "", false)
	validators := &fakeRunner{outcomes: map[string]check.Outcome{"v": pass}}
	pc := planned("v", contract.TypeValidator, contract.OnFailBlock)
	pc.Check.Only = contract.OnlyChanged
	pc.OnEmpty = contract.OnEmptySkip
	plan := Plan{Address: verify, Checks: []PlannedCheck{pc}, Change: change}

	result := Run(context.Background(), ws, plan, Runners{Validator: validators})

	if c := result.Checks[0]; c.Status != check.StatusSkipped {
		t.Errorf("check = %+v, want skipped: the change touched none of its files", c)
	}
	if validators.ran() != "" {
		t.Errorf("ran %q, want nothing", validators.ran())
	}
}

func TestRunFailsACheckOfChangedFilesWhenNothingChanged(t *testing.T) {
	ws, change := changedSpecs(t, "", false)
	validators := &fakeRunner{outcomes: map[string]check.Outcome{"v": pass}}
	pc := planned("v", contract.TypeValidator, contract.OnFailBlock)
	pc.Check.Only = contract.OnlyChanged
	plan := Plan{Address: verify, Checks: []PlannedCheck{pc}, Change: change}

	result := Run(context.Background(), ws, plan, Runners{Validator: validators})

	if c := result.Checks[0]; c.Status != check.StatusFail {
		t.Errorf("check = %+v, want fail: a check with nothing to read fails closed", c)
	}
	if validators.ran() != "" {
		t.Errorf("ran %q, want nothing", validators.ran())
	}
}

func TestRunLeavesOutJudgesAndApprovalsWhenOnlyValidatorsAreAskedFor(t *testing.T) {
	validators := &fakeRunner{outcomes: map[string]check.Outcome{"v": pass}}
	judges := &fakeRunner{outcomes: map[string]check.Outcome{"j": fail}}
	approvals := &fakeRunner{outcomes: map[string]check.Outcome{"a": fail}}
	plan := Plan{Address: verify, ValidatorsOnly: true, Checks: []PlannedCheck{
		planned("v", "validator", "block"), planned("j", "judge", "block"), planned("a", "approval", "block"),
	}}

	result := Run(context.Background(), workspaceWithSpecs(t), plan, Runners{Validator: validators, Judge: judges, Approval: approvals})

	if !result.Passed() {
		t.Errorf("gate status = %s, want pass", result.Status)
	}
	if got := statuses(result); got != "v=pass j=skipped a=skipped" {
		t.Errorf("statuses = %s", got)
	}
	if validators.ran() != "v" || judges.ran() != "" || approvals.ran() != "" {
		t.Errorf("ran validators %q, judges %q, approvals %q", validators.ran(), judges.ran(), approvals.ran())
	}
	for _, cr := range result.Checks[1:] {
		if len(cr.Findings) != 1 || cr.Findings[0].Message != "left out: only the validators were asked for" {
			t.Errorf("%s findings = %+v", cr.Check, cr.Findings)
		}
	}
}

func TestRunFailsWhenOnlyValidatorsAreAskedForAndABlockingValidatorFails(t *testing.T) {
	validators := &fakeRunner{outcomes: map[string]check.Outcome{"v": fail}}
	judges := &fakeRunner{outcomes: map[string]check.Outcome{"j": pass}}
	approvals := &fakeRunner{outcomes: map[string]check.Outcome{"a": pass}}
	plan := Plan{Address: verify, ValidatorsOnly: true, Checks: []PlannedCheck{
		planned("v", "validator", "block"), planned("j", "judge", "block"), planned("a", "approval", "block"),
	}}

	result := Run(context.Background(), workspaceWithSpecs(t), plan, Runners{Validator: validators, Judge: judges, Approval: approvals})

	if result.Status != StatusFail {
		t.Errorf("gate status = %s, want fail", result.Status)
	}
	if got := statuses(result); got != "v=fail j=skipped a=skipped" {
		t.Errorf("statuses = %s", got)
	}
	if judges.ran() != "" || approvals.ran() != "" {
		t.Errorf("ran judges %q, approvals %q, want none", judges.ran(), approvals.ran())
	}
}

func TestEveryCheckIsToldTheRunOfItsGate(t *testing.T) {
	for _, tc := range []struct {
		name string
		run  *check.RunInfo
	}{
		{"inside a run", &check.RunInfo{ID: "r1", Dir: "/w/.factory/runs/r1"}},
		{"outside a run", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			validators := &fakeRunner{outcomes: map[string]check.Outcome{"v": pass}}
			plan := Plan{Address: verify, Run: tc.run, Checks: []PlannedCheck{planned("v", "validator", "block")}}

			Run(context.Background(), workspaceWithSpecs(t), plan, Runners{Validator: validators})

			if len(validators.requests) != 1 || !reflect.DeepEqual(validators.requests[0].Run, tc.run) {
				t.Errorf("requests = %+v, want run %+v", validators.requests, tc.run)
			}
		})
	}
}
