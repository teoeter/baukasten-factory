package gate

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/bmatcuk/doublestar/v4"

	"github.com/teoeter/baukasten-factory/internal/check"
	"github.com/teoeter/baukasten-factory/internal/contract"
)

// Gate verdicts. A pending gate has not failed, but waits for a person to
// give an approval before it lets the step through.
const (
	StatusPass    = "pass"
	StatusFail    = "fail"
	StatusPending = "pending"
)

// Runners supplies the runner for each check type.
type Runners struct {
	Validator check.Runner
	Judge     check.Runner
	Approval  check.Runner
}

// CheckResult is the outcome of one check at a gate.
type CheckResult struct {
	Package string       `json:"package"`
	Check   string       `json:"check"`
	Type    string       `json:"type"`
	OnFail  string       `json:"on_fail"`
	Status  check.Status `json:"status"`
	Score   *float64     `json:"score,omitempty"`
	// Threshold is the lowest score at which a judge check passes.
	Threshold *float64 `json:"threshold,omitempty"`
	// Model names the model that judged, when the check is a judge that ran.
	Model    string          `json:"model,omitempty"`
	Findings []check.Finding `json:"findings"`
	Error    string          `json:"error,omitempty"`
}

// Result is the verdict of one gate.
type Result struct {
	Loop   string        `json:"loop"`
	Step   string        `json:"step"`
	Status string        `json:"status"`
	Checks []CheckResult `json:"checks"`
}

// Passed reports whether the gate let the step through.
func (r Result) Passed() bool { return r.Status == StatusPass }

// Observer hears how a gate goes, check by check, while it runs. index is
// the position of the check in the plan. A check that is skipped ends
// without a start.
type Observer interface {
	CheckStarted(index int)
	CheckFinished(index int, result CheckResult)
}

// Run executes plan and computes the gate verdict.
//
// Every validator runs. Judges run only if no validator under on_fail: block
// failed or errored. Approvals are asked for only if no check under on_fail:
// block failed or errored, so a person never signs off work the machines
// reject. The gate fails if any check under on_fail: block failed or errored;
// failures under on_fail: warn are reported only. A gate that did not fail is
// pending while an approval under on_fail: block is missing.
func Run(ctx context.Context, workspace string, plan Plan, runners Runners) Result {
	return RunObserved(ctx, workspace, plan, runners, nil)
}

// RunObserved is Run with an observer that hears each check start and end.
// A nil observer hears nothing.
func RunObserved(ctx context.Context, workspace string, plan Plan, runners Runners, observer Observer) Result {
	result := Result{Loop: plan.Address.Loop, Step: plan.Address.Step, Status: StatusPass, Checks: []CheckResult{}}
	validatorBlocked := false // a blocking validator failed
	blocked := false          // any blocking check failed
	pending := false          // a blocking approval is missing

	// skip records cr as skipped, with a finding that says why when there
	// is a message. A skipped check ends without a start.
	skip := func(i int, cr CheckResult, message string) {
		cr.Status = check.StatusSkipped
		if message != "" {
			cr.Findings = []check.Finding{{Message: message}}
		}
		result.Checks = append(result.Checks, cr)
		if observer != nil {
			observer.CheckFinished(i, cr)
		}
	}

	for i, pc := range plan.Checks {
		kind := pc.Check.Type
		cr := CheckResult{Package: pc.Package, Check: pc.ID, Type: kind, OnFail: pc.OnFail, Findings: []check.Finding{}}
		if kind == contract.TypeJudge && pc.Check.Judge != nil {
			needs := pc.Check.Judge.PassScore()
			cr.Threshold = &needs
		}

		if plan.ValidatorsOnly && (kind == contract.TypeJudge || kind == contract.TypeApproval) {
			skip(i, cr, "left out: only the validators were asked for")
			continue
		}
		if (kind == contract.TypeJudge && validatorBlocked) || (kind == contract.TypeApproval && blocked) {
			skip(i, cr, "")
			continue
		}
		files, err := expand(workspace, pc.Check.Artifacts)
		changed := plan.Change.Touched(files)
		if pc.Check.Only == contract.OnlyChanged {
			files = changed
		}
		if err == nil && len(files) == 0 && pc.OnEmpty == contract.OnEmptySkip {
			skip(i, cr, nothingMatches(pc)+": skipped, as on_empty says")
			continue
		}
		if err == nil && pc.Check.Wants(contract.ContextRequest) && (plan.Change == nil || plan.Change.Request == "") {
			skip(i, cr, "this check reads the change request, and this gate has none: give one with --request-file")
			continue
		}
		if observer != nil {
			observer.CheckStarted(i)
		}

		runner := runners.Validator
		switch kind {
		case contract.TypeJudge:
			runner = runners.Judge
		case contract.TypeApproval:
			runner = runners.Approval
		}
		outcome := runOne(ctx, workspace, plan, pc, runner, files, changed, err)

		cr.Score = outcome.Score
		cr.Model = outcome.Model
		if outcome.Findings != nil {
			cr.Findings = outcome.Findings
		}
		switch {
		case outcome.Err != nil:
			cr.Status = check.StatusError
			cr.Error = outcome.Err.Error()
		case outcome.Pending:
			cr.Status = check.StatusPending
		case outcome.Passed:
			cr.Status = check.StatusPass
		default:
			cr.Status = check.StatusFail
		}

		if cr.Status != check.StatusPass {
			switch {
			case pc.OnFail != contract.OnFailBlock:
				if cr.Status != check.StatusError {
					cr.Status = check.StatusWarn
				}
			case cr.Status == check.StatusPending:
				pending = true
			default:
				result.Status = StatusFail
				blocked = true
				validatorBlocked = validatorBlocked || kind == contract.TypeValidator
			}
		}
		result.Checks = append(result.Checks, cr)
		if observer != nil {
			observer.CheckFinished(i, cr)
		}
	}
	if result.Status == StatusPass && pending {
		result.Status = StatusPending
	}
	return result
}

// runOne hands runner the files the check reads and what the gate knows
// about the change: the base and the changed files always, the request and
// the diff when the check asks for them. A check with nothing to read fails
// closed without running.
func runOne(ctx context.Context, workspace string, plan Plan, pc PlannedCheck, runner check.Runner, artifacts, changed []string, err error) check.Outcome {
	if err != nil {
		return check.Outcome{Err: err}
	}
	if len(artifacts) == 0 {
		message := "no artifacts matched: "
		if pc.Check.Only == contract.OnlyChanged {
			message = "no changed artifacts matched: "
		}
		return check.Outcome{Findings: []check.Finding{{
			Message: message + strings.Join(pc.Check.Artifacts, ", "),
		}}}
	}
	if runner == nil {
		return check.Outcome{Err: fmt.Errorf("no runner configured for %s checks", pc.Check.Type)}
	}
	var change check.ChangeContext
	if plan.Change != nil {
		change.Base = plan.Change.Base
		if pc.Check.Wants(contract.ContextRequest) {
			change.Request = plan.Change.Request
		}
	}
	if change.Base != "" {
		change.Changed = changed
	}
	if pc.Check.Wants(contract.ContextDiff) {
		diff, err := plan.Change.Diff(artifacts)
		if err != nil {
			return check.Outcome{Err: err}
		}
		change.Diff = diff
	}
	return runner.Run(ctx, check.Request{
		Workspace: workspace,
		Loop:      plan.Address.Loop,
		Step:      plan.Address.Step,
		Spec:      pc.Spec,
		Artifacts: artifacts,
		Change:    change,
		Run:       plan.Run,
		Task:      plan.taskFor(artifacts),
	})
}

// taskFor is the task as the check that reads artifacts is told it: Changed
// holds those of its artifacts that the task changed. Nil outside a task.
func (p Plan) taskFor(artifacts []string) *check.TaskContext {
	if p.Task == nil {
		return nil
	}
	t := p.Task.Info
	t.Changed = p.Task.Scope.Touched(artifacts)
	return &t
}

// nothingMatches says that no file is left for the check to read.
func nothingMatches(pc PlannedCheck) string {
	if pc.Check.Only == contract.OnlyChanged {
		return "the change touched no file that matches " + strings.Join(pc.Check.Artifacts, ", ")
	}
	return "no file matches " + strings.Join(pc.Check.Artifacts, ", ")
}

// expand returns the files under workspace that match any pattern, sorted and
// without duplicates, as slash-separated paths relative to workspace.
func expand(workspace string, patterns []string) ([]string, error) {
	fsys := os.DirFS(workspace)
	seen := map[string]bool{}
	var files []string
	for _, pattern := range patterns {
		matches, err := doublestar.Glob(fsys, pattern, doublestar.WithFilesOnly())
		if err != nil {
			return nil, fmt.Errorf("artifact pattern %q is not valid: %w", pattern, err)
		}
		for _, m := range matches {
			if !seen[m] {
				seen[m] = true
				files = append(files, m)
			}
		}
	}
	slices.Sort(files)
	return files, nil
}
