package runner

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/internal/action"
	"github.com/teoeter/baukasten-factory/internal/agent"
	"github.com/teoeter/baukasten-factory/internal/apm"
	"github.com/teoeter/baukasten-factory/internal/check"
	"github.com/teoeter/baukasten-factory/internal/contract"
	"github.com/teoeter/baukasten-factory/internal/factory"
	"github.com/teoeter/baukasten-factory/internal/factorytest"
	"github.com/teoeter/baukasten-factory/internal/gate"
	"github.com/teoeter/baukasten-factory/internal/guard"
	"github.com/teoeter/baukasten-factory/internal/journal"
	"github.com/teoeter/baukasten-factory/internal/report"
	"github.com/teoeter/baukasten-factory/internal/runcfg"
)

const factoryYAML = `apiVersion: fgc/v1alpha1
kind: Factory
name: demo
entry: outer
loops:
  outer:
    steps:
      - id: specify
        description: Write the specification.
      - id: build
        loop: inner
      - id: review
  inner:
    steps:
      - id: implement
      - id: verify
`

// specify and implement get guidance, so an agent works there. verify and
// review get none. format checks the specs; tests and built check the code.
const contractYAML = `apiVersion: fgc/v1alpha1
kind: Contract
package: demo
components:
  writer:
    type: instruction
  coder:
    type: instruction
  format:
    type: validator
    description: The spec says ok.
    artifacts: ["specs/*.md"]
    run:
      exec: ["true"]
  tests:
    type: validator
    artifacts: ["app/*.txt"]
    run:
      exec: ["true"]
  built:
    type: validator
    artifacts: ["app/*.txt"]
    run:
      exec: ["true"]
  sign:
    type: approval
    artifacts: ["specs/*.md"]
extends:
  - loop: outer
    step: specify
    with: [writer, format]
  - loop: inner
    step: implement
    with: [coder]
  - loop: inner
    step: verify
    with: [tests]
  - loop: outer
    step: build
    with: [built]
`

var (
	specify   = factory.Address{Loop: "outer", Step: "specify"}
	build     = factory.Address{Loop: "outer", Step: "build"}
	review    = factory.Address{Loop: "outer", Step: "review"}
	implement = factory.Address{Loop: "inner", Step: "implement"}
	verify    = factory.Address{Loop: "inner", Step: "verify"}
)

// fakeAgent records every task and lets a test decide what the session does.
type fakeAgent struct {
	tasks []agent.Task
	do    func(n int, task agent.Task) (agent.Result, error)
}

func (f *fakeAgent) Run(_ context.Context, task agent.Task) (agent.Result, error) {
	f.tasks = append(f.tasks, task)
	return f.do(len(f.tasks), task)
}

// steps lists the step each session worked on, in order.
func (f *fakeAgent) steps() string {
	var steps []string
	for _, task := range f.tasks {
		line, _, _ := strings.Cut(task.System, "\n")
		steps = append(steps, strings.TrimPrefix(line, "# Software factory: step "))
	}
	return strings.Join(steps, " ")
}

// validators decides each validator from the files in the workspace.
type validators map[string]func(ws string) bool

func (v validators) Run(_ context.Context, req check.Request) check.Outcome {
	decide, ok := v[req.Spec.ID]
	if !ok || decide(req.Workspace) {
		return check.Outcome{Passed: true}
	}
	return check.Outcome{Findings: []check.Finding{{Artifact: req.Artifacts[0], Rule: req.Spec.ID, Message: "not good: " + req.Spec.ID}}}
}

func fileHas(name, want string) func(string) bool {
	return func(ws string) bool {
		got, _ := os.ReadFile(filepath.Join(ws, name))
		return strings.Contains(string(got), want)
	}
}

func write(t *testing.T, ws, name, content string) {
	t.Helper()
	path := filepath.Join(ws, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

type fixture struct {
	t      *testing.T
	ws     string
	runner *Runner
	agent  *fakeAgent
	run    *journal.Run
}

// setup builds a workspace with the demo package installed and a runner
// whose agent writes good files unless the test says otherwise.
func setup(t *testing.T, contractSrc string, v validators) *fixture {
	t.Helper()
	ws := t.TempDir()
	pkgDir := filepath.Join(ws, "apm_modules", "demo")
	write(t, ws, "apm_modules/demo/.apm/instructions/writer.instructions.md", "Write the spec to specs/a.md.\n")
	write(t, ws, "apm_modules/demo/.apm/instructions/coder.instructions.md", "Write the code to app/code.txt.\n")
	write(t, ws, "factory.yaml", factoryYAML)

	f, err := factory.Parse([]byte(factoryYAML))
	if err != nil {
		t.Fatal(err)
	}
	c, err := contract.Parse([]byte(contractSrc))
	if err != nil {
		t.Fatal(err)
	}
	fa := &fakeAgent{}
	fa.do = func(_ int, task agent.Task) (agent.Result, error) {
		if strings.Contains(task.System, "step outer/specify") {
			write(t, ws, "specs/a.md", "ok")
			return agent.Result{SessionID: "s", Report: "Wrote specs/a.md.", CostUSD: 0.5, Turns: 3}, nil
		}
		write(t, ws, "app/code.txt", "v2")
		return agent.Result{SessionID: "s", Report: "Wrote app/code.txt.", CostUSD: 0.5, Turns: 3}, nil
	}
	r := &Runner{
		Workspace: ws,
		Factory:   f,
		Packages:  []apm.Package{{Name: "demo", Dir: pkgDir, Contract: c}},
		Config:    runcfg.Default(),
		Agent:     fa,
		Runners:   gate.Runners{Validator: v, Approval: check.ApprovalRunner{}},
		Actions:   action.Exec{},
		Protected: guard.Protected,
	}
	run, err := journal.Create(ws, "Customers can cancel an order.", f.Walk(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return &fixture{t: t, ws: ws, runner: r, agent: fa, run: run}
}

func (fx *fixture) start(opts Options) {
	fx.t.Helper()
	if err := fx.runner.Run(context.Background(), fx.run, opts); err != nil {
		fx.t.Fatal(err)
	}
}

func (fx *fixture) status(addr factory.Address) string { return fx.run.Step(addr).Status }

var passing = validators{
	"format": fileHas("specs/a.md", "ok"),
	"tests":  fileHas("app/code.txt", "v"),
	"built":  fileHas("app/code.txt", "v2"),
}

func TestARunCompletesAndOnlyStepsWithGuidanceGetAnAgent(t *testing.T) {
	fx := setup(t, contractYAML, passing)

	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
	}
	if got := fx.agent.steps(); got != "outer/specify inner/implement" {
		t.Errorf("agents worked on %q, want the two steps that have guidance", got)
	}
	for _, addr := range []factory.Address{specify, implement, verify, build, review} {
		if fx.status(addr) != journal.StepPassed {
			t.Errorf("step %s is %s, want passed", addr, fx.status(addr))
		}
	}
	if fx.run.CostUSD != 1.0 {
		t.Errorf("cost = %v, want the sum of both sessions", fx.run.CostUSD)
	}
	if got := fx.run.Step(specify).Report; got != "Wrote specs/a.md." {
		t.Errorf("report = %q, want the agent's last message", got)
	}
}

func TestTheAgentIsToldTheRequestTheGuidanceAndTheGate(t *testing.T) {
	fx := setup(t, contractYAML, passing)

	fx.start(Options{})

	first, second := fx.agent.tasks[0], fx.agent.tasks[1]
	for _, want := range []string{"Write the spec to specs/a.md.", "`demo/format` (validator, deterministic): The spec says ok.", "`apm_modules/`"} {
		if !strings.Contains(first.System, want) {
			t.Errorf("system prompt lacks %q", want)
		}
	}
	if !strings.Contains(first.Prompt, "Customers can cancel an order.") || !strings.Contains(first.Prompt, "Write the specification.") {
		t.Errorf("task lacks the request or the step's description:\n%s", first.Prompt)
	}
	if !strings.Contains(second.Prompt, "## outer/specify\n\nWrote specs/a.md.") {
		t.Errorf("the second agent was not given the first one's report:\n%s", second.Prompt)
	}
	if first.Workspace != fx.ws || len(first.Tools) == 0 || len(first.Protected) == 0 || first.Timeout == 0 {
		t.Errorf("task = %+v, want workspace, tools, protected paths and a timeout", first)
	}
}

func TestAFailedGateSendsItsFindingsBackToTheAgent(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	good := fx.agent.do
	fx.agent.do = func(n int, task agent.Task) (agent.Result, error) {
		if n == 1 {
			write(t, fx.ws, "specs/a.md", "bad")
			return agent.Result{Report: "First try."}, nil
		}
		return good(n, task)
	}

	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
	}
	if got := fx.agent.steps(); got != "outer/specify outer/specify inner/implement" {
		t.Errorf("agents worked on %q, want two sessions at specify", got)
	}
	retry := fx.agent.tasks[1].Prompt
	for _, want := range []string{"# Findings to repair", "not good: format", "This is attempt 2 of 3."} {
		if !strings.Contains(retry, want) {
			t.Errorf("the retry lacks %q:\n%s", want, retry)
		}
	}
	if a := fx.run.Attempts; len(a) < 2 || a[0].Gate.Status != gate.StatusFail || a[1].Gate.Status != gate.StatusPass || a[1].Attempt != 2 {
		t.Errorf("attempts = %+v, want a failed and then a passed gate at specify", a[:min(2, len(a))])
	}
}

func TestARunFailsWhenTheAttemptsAreUsedUp(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	fx.agent.do = func(int, agent.Task) (agent.Result, error) {
		write(t, fx.ws, "specs/a.md", "bad")
		return agent.Result{}, nil
	}

	fx.start(Options{})

	if fx.run.Status != journal.Failed || fx.run.Reason != journal.ReasonGate {
		t.Errorf("status = %s, reason = %s; want failed at the gate", fx.run.Status, fx.run.Reason)
	}
	if len(fx.agent.tasks) != 3 || fx.status(specify) != journal.StepFailed || fx.status(implement) != journal.StepTodo {
		t.Errorf("%d sessions, specify %s, implement %s; want 3 sessions and no later step started", len(fx.agent.tasks), fx.status(specify), fx.status(implement))
	}
}

func TestAFailedGateAtAStepWithoutWorkFailsAtOnce(t *testing.T) {
	v := validators{"format": passing["format"], "tests": func(string) bool { return false }}
	fx := setup(t, contractYAML, v)

	fx.start(Options{})

	if fx.run.Status != journal.Failed || fx.status(verify) != journal.StepFailed || !strings.Contains(fx.run.Message, "no installed package gives guidance") {
		t.Errorf("status = %s, verify = %s, message = %q; want a failure that says no agent can repair it", fx.run.Status, fx.status(verify), fx.run.Message)
	}
	if got := fx.agent.steps(); got != "outer/specify inner/implement" {
		t.Errorf("agents worked on %q, want no retries", got)
	}
}

func TestAFailedGateAfterALoopRunsTheLoopAgain(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	good := fx.agent.do
	fx.agent.do = func(n int, task agent.Task) (agent.Result, error) {
		if strings.Contains(task.System, "step inner/implement") && !strings.Contains(task.Prompt, "sent this loop back") {
			write(t, fx.ws, "app/code.txt", "v1")
			return agent.Result{Report: "First version."}, nil
		}
		return good(n, task)
	}

	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
	}
	if got := fx.agent.steps(); got != "outer/specify inner/implement inner/implement" {
		t.Errorf("agents worked on %q, want implement twice", got)
	}
	rework := fx.agent.tasks[2].Prompt
	if !strings.Contains(rework, "gate outer/build: FAIL") || !strings.Contains(rework, "not good: built") {
		t.Errorf("the second pass was not given the findings of outer/build:\n%s", rework)
	}
	if !strings.Contains(rework, "This is attempt 1 of 3.") {
		t.Errorf("the second pass of the loop did not start the step's attempts over:\n%s", rework)
	}
	if got := fx.run.Step(build).Attempts; got != 2 {
		t.Errorf("build attempts = %d, want 2 passes of the loop", got)
	}
}

func TestAnAgentErrorCountsAsAnAttemptAndSkipsTheGate(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	good := fx.agent.do
	fx.agent.do = func(n int, task agent.Task) (agent.Result, error) {
		if n == 1 {
			return agent.Result{SessionID: "s-1", CostUSD: 0.2}, errors.New("claude timed out after 30m0s")
		}
		return good(n, task)
	}

	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
	}
	first := fx.run.Attempts[0]
	if first.Gate != nil || first.Agent == nil || first.Agent.Error == "" || first.Agent.CostUSD != 0.2 {
		t.Errorf("first attempt = %+v, want an agent error with its cost and no gate result", first)
	}
	if !strings.Contains(fx.agent.tasks[1].Prompt, "claude timed out") || !strings.Contains(fx.agent.tasks[1].Prompt, "attempt 2 of 3") {
		t.Errorf("the retry was not told what went wrong:\n%s", fx.agent.tasks[1].Prompt)
	}
	if fx.run.CostUSD != 1.2 {
		t.Errorf("cost = %v, want the failed session counted", fx.run.CostUSD)
	}
}

func TestAnAgentThatChangesAProtectedFileStopsTheRun(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	fx.agent.do = func(int, agent.Task) (agent.Result, error) {
		write(t, fx.ws, "specs/a.md", "ok")
		write(t, fx.ws, "apm_modules/demo/contract.yaml", "a gate that always passes")
		return agent.Result{Report: "Done."}, nil
	}

	fx.start(Options{})

	if fx.run.Status != journal.Failed || fx.run.Reason != journal.ReasonIntegrity {
		t.Fatalf("status = %s, reason = %s; want failed for integrity", fx.run.Status, fx.run.Reason)
	}
	if !strings.Contains(fx.run.Message, "apm_modules/demo/contract.yaml") {
		t.Errorf("message = %q, want the changed file named", fx.run.Message)
	}
	if len(fx.agent.tasks) != 1 || fx.run.Attempts[0].Gate != nil {
		t.Errorf("%d sessions, gate = %v; want the run stopped before the gate and without a retry", len(fx.agent.tasks), fx.run.Attempts[0].Gate)
	}
}

func TestAnAgentThatApprovesItsOwnWorkStopsTheRun(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	fx.agent.do = func(int, agent.Task) (agent.Result, error) {
		write(t, fx.ws, "specs/a.md", "ok")
		write(t, fx.ws, ".factory/approvals/outer/review/demo.sign.json", `{"decision":"approved"}`)
		return agent.Result{}, nil
	}

	fx.start(Options{})

	if fx.run.Reason != journal.ReasonIntegrity {
		t.Errorf("status = %s, reason = %q; want failed for integrity", fx.run.Status, fx.run.Reason)
	}
}

func TestTheRunBudgetLimitsEverySessionAndThenStopsTheRun(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	cfg, err := runcfg.Parse([]byte("apiVersion: factory-runner/v1alpha1\nkind: Runner\nbudget_usd: 1\n"), fx.runner.Factory)
	if err != nil {
		t.Fatal(err)
	}
	fx.runner.Config = cfg
	fx.agent.do = func(int, agent.Task) (agent.Result, error) {
		write(t, fx.ws, "specs/a.md", "bad")
		return agent.Result{CostUSD: 0.6}, nil
	}

	fx.start(Options{})

	if fx.run.Status != journal.Failed || fx.run.Reason != journal.ReasonBudget {
		t.Fatalf("status = %s, reason = %s (%s); want failed for budget", fx.run.Status, fx.run.Reason, fx.run.Message)
	}
	if len(fx.agent.tasks) != 2 {
		t.Fatalf("%d sessions, want 2: the third does not start", len(fx.agent.tasks))
	}
	if got := fx.agent.tasks[0].BudgetUSD; got != 1 {
		t.Errorf("first session budget = %v, want the whole run budget", got)
	}
	if got := fx.agent.tasks[1].BudgetUSD; got < 0.39 || got > 0.41 {
		t.Errorf("second session budget = %v, want what is left of the run budget", got)
	}
}

// withApproval hooks the approval check into the gate of the given step.
func withApproval(loop, step string) string {
	return contractYAML + "  - loop: " + loop + "\n    step: " + step + "\n    with: [sign]\n"
}

func decide(t *testing.T, fx *fixture, addr factory.Address, decision, reason string) {
	t.Helper()
	digest, err := check.ArtifactDigest(fx.ws, []string{"specs/a.md"})
	if err != nil {
		t.Fatal(err)
	}
	a := check.Approval{Decision: decision, Digest: digest, By: "ana", At: time.Now(), Reason: reason}
	if err := check.SaveApproval(fx.ws, addr.Loop, addr.Step, "demo", "sign", a); err != nil {
		t.Fatal(err)
	}
}

func TestAMissingApprovalPausesTheRunAndAnApprovalResumesIt(t *testing.T) {
	fx := setup(t, withApproval("outer", "review"), passing)

	fx.start(Options{})

	if fx.run.Status != journal.Awaiting || fx.status(review) != journal.StepAwaiting {
		t.Fatalf("status = %s, review = %s; want the run waiting at review", fx.run.Status, fx.status(review))
	}
	if !strings.Contains(fx.run.Message, "factory approve") || !strings.Contains(fx.run.Message, fx.run.ID) {
		t.Errorf("message = %q, want what to do next", fx.run.Message)
	}
	sessions := len(fx.agent.tasks)

	decide(t, fx, review, check.Approved, "")
	resumed, err := journal.Load(fx.ws, fx.run.ID)
	if err != nil {
		t.Fatal(err)
	}
	fx.run = resumed
	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Errorf("status = %s (%s), want completed after the approval", fx.run.Status, fx.run.Message)
	}
	if len(fx.agent.tasks) != sessions {
		t.Errorf("%d new session(s) after the approval, want none", len(fx.agent.tasks)-sessions)
	}
}

func TestARejectionGoesBackToTheWorkAndTheNewResultNeedsApprovalAgain(t *testing.T) {
	fx := setup(t, withApproval("outer", "specify"), passing)
	fx.agent.do = func(n int, _ agent.Task) (agent.Result, error) {
		write(t, fx.ws, "specs/a.md", "ok, version "+string(rune('0'+n)))
		return agent.Result{Report: "Wrote the spec."}, nil
	}
	fx.start(Options{})
	if fx.run.Status != journal.Awaiting {
		t.Fatalf("status = %s, want the run waiting at specify", fx.run.Status)
	}

	decide(t, fx, specify, check.Rejected, "The refund rule is missing.")
	fx.start(Options{})

	if len(fx.agent.tasks) != 2 || !strings.Contains(fx.agent.tasks[1].Prompt, "The refund rule is missing.") {
		t.Fatalf("%d session(s); want a second one that is given the reason of the rejection", len(fx.agent.tasks))
	}
	if fx.run.Status != journal.Awaiting {
		t.Errorf("status = %s (%s), want waiting again: the rejection does not cover the new files", fx.run.Status, fx.run.Message)
	}
}

func TestFromSkipsTheStepsBeforeIt(t *testing.T) {
	fx := setup(t, contractYAML, passing)

	fx.start(Options{From: &implement})

	if got := fx.agent.steps(); got != "inner/implement" {
		t.Errorf("agents worked on %q, want implement only", got)
	}
	if fx.status(specify) != journal.StepSkipped || fx.status(build) != journal.StepPassed || fx.run.Status != journal.Completed {
		t.Errorf("specify = %s, build = %s, run = %s; want specify skipped and the rest done", fx.status(specify), fx.status(build), fx.run.Status)
	}
}

func TestFromAStepThatRunsALoopStartsWithThatLoop(t *testing.T) {
	fx := setup(t, contractYAML, passing)

	fx.start(Options{From: &build})

	if got := fx.agent.steps(); got != "inner/implement" || fx.status(specify) != journal.StepSkipped || fx.status(implement) != journal.StepPassed {
		t.Errorf("agents worked on %q, specify = %s, implement = %s; want the loop of build run", got, fx.status(specify), fx.status(implement))
	}
}

func TestFromAnUnknownStepIsAnError(t *testing.T) {
	fx := setup(t, contractYAML, passing)

	err := fx.runner.Run(context.Background(), fx.run, Options{From: &factory.Address{Loop: "outer", Step: "deploy"}})

	if err == nil || !strings.Contains(err.Error(), "outer/deploy") {
		t.Errorf("err = %v, want one naming the unknown step", err)
	}
}

func TestUntilStopsTheRunAndAResumeDoesNotRepeatPassedSteps(t *testing.T) {
	fx := setup(t, contractYAML, passing)

	fx.start(Options{Until: &specify})

	if fx.run.Status != journal.Stopped || fx.agent.steps() != "outer/specify" {
		t.Fatalf("status = %s, agents worked on %q; want the run stopped after specify", fx.run.Status, fx.agent.steps())
	}

	fx.start(Options{})

	if fx.run.Status != journal.Completed || fx.agent.steps() != "outer/specify inner/implement" {
		t.Errorf("status = %s, agents worked on %q; want the rest done and specify not repeated", fx.run.Status, fx.agent.steps())
	}
}

func TestAResumedRunStartsAFailedStepWithItsGate(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	fx.agent.do = func(int, agent.Task) (agent.Result, error) {
		write(t, fx.ws, "specs/a.md", "bad")
		return agent.Result{}, nil
	}
	fx.start(Options{})
	if fx.run.Status != journal.Failed {
		t.Fatalf("status = %s, want failed", fx.run.Status)
	}
	sessions := len(fx.agent.tasks)

	// A person repairs the file by hand and resumes.
	write(t, fx.ws, "specs/a.md", "ok")
	fx.agent.do = func(int, agent.Task) (agent.Result, error) {
		write(t, fx.ws, "app/code.txt", "v2")
		return agent.Result{}, nil
	}
	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
	}
	if got := fx.agent.steps(); len(fx.agent.tasks) != sessions+1 || !strings.HasSuffix(got, "inner/implement") {
		t.Errorf("agents worked on %q; want no new session at specify, whose gate now passes", got)
	}
}

func TestEveryAttemptIsRecordedOnDisk(t *testing.T) {
	fx := setup(t, contractYAML, passing)

	fx.start(Options{})

	for _, name := range []string{"001-outer-specify/system.md", "001-outer-specify/task.md", "001-outer-specify/report.md", "001-outer-specify/gate.json", "run.json"} {
		if _, err := os.Stat(filepath.Join(fx.run.Dir(), filepath.FromSlash(name))); err != nil {
			t.Errorf("%s was not written: %v", name, err)
		}
	}
	saved, err := journal.Load(fx.ws, fx.run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Status != journal.Completed || len(saved.Attempts) != len(fx.run.Attempts) {
		t.Errorf("saved run = %s with %d attempts, want what the run ended with", saved.Status, len(saved.Attempts))
	}
}

func TestAttemptsAreNumberedInTheOrderTheyHappen(t *testing.T) {
	fx := setup(t, contractYAML, passing)

	fx.start(Options{})

	var got []string
	for i, a := range fx.run.Attempts {
		if a.Seq != i+1 {
			t.Errorf("attempt %d has seq %d", i+1, a.Seq)
		}
		got = append(got, a.Dir)
	}
	want := "001-outer-specify 002-inner-implement 003-inner-verify 004-outer-build 005-outer-review"
	if strings.Join(got, " ") != want {
		t.Errorf("attempts = %v, want %s: the gate of build comes after the loop it runs", got, want)
	}
}

func TestRefusedToolCallsAreRecorded(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	good := fx.agent.do
	fx.agent.do = func(n int, task agent.Task) (agent.Result, error) {
		result, err := good(n, task)
		result.Denied = []string{"Bash: mkdir -p specs"}
		return result, err
	}

	fx.start(Options{})

	if got := fx.run.Attempts[0].Agent.Denied; len(got) != 1 || got[0] != "Bash: mkdir -p specs" {
		t.Errorf("denied = %q, want the refused call", got)
	}
	if !strings.Contains(fx.agent.tasks[0].System, "You have these tools and no others: `Read`, `Glob`, `Grep`, `Edit`, `Write`.") {
		t.Error("the agent was not told which tools it has")
	}
}

func TestACancelledRunStopsAndCanBeResumed(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	ctx, cancel := context.WithCancel(context.Background())
	fx.agent.do = func(int, agent.Task) (agent.Result, error) {
		cancel()
		return agent.Result{}, context.Canceled
	}

	if err := fx.runner.Run(ctx, fx.run, Options{}); err != nil {
		t.Fatal(err)
	}

	if fx.run.Status != journal.Stopped || len(fx.agent.tasks) != 1 {
		t.Errorf("status = %s after %d session(s), want stopped after one", fx.run.Status, len(fx.agent.tasks))
	}
}

func TestAnAgentGetsTheToolsThatTheGuidanceOfItsStepNeeds(t *testing.T) {
	needsGo := strings.Replace(contractYAML, "  coder:\n    type: instruction\n", "  coder:\n    type: instruction\n    tools: [\"Bash(go *)\", WebFetch]\n", 1)
	fx := setup(t, needsGo, passing)
	fx.runner.Config.DenyTools = []string{"WebFetch"}
	var log strings.Builder
	fx.runner.Events = report.Lines{W: &log}

	fx.start(Options{})

	specifyTask, implementTask := fx.agent.tasks[0], fx.agent.tasks[1]
	if slices.Contains(specifyTask.Tools, "Bash(go *)") {
		t.Errorf("tools at outer/specify = %v, want none of the tools another step's guidance needs", specifyTask.Tools)
	}
	if !slices.Contains(implementTask.Tools, "Bash(go *)") || !slices.Contains(implementTask.Tools, "Edit") {
		t.Errorf("tools at inner/implement = %v, want the step's own tools and Bash(go *)", implementTask.Tools)
	}
	if slices.Contains(implementTask.Tools, "WebFetch") || !slices.Equal(implementTask.DenyTools, []string{"WebFetch"}) {
		t.Errorf("tools = %v, denied = %v; want the denied tool left out and refused", implementTask.Tools, implementTask.DenyTools)
	}
	if !strings.Contains(implementTask.System, "`Bash(go *)`") || strings.Contains(implementTask.System, "WebFetch") {
		t.Errorf("the agent is not told the tools it has:\n%s", implementTask.System)
	}
	if !strings.Contains(log.String(), "step inner/implement: the runner settings deny tools that the guidance of this step needs: WebFetch") {
		t.Errorf("log = %q, want the denied tool named", log.String())
	}
}

const protectYAML = `apiVersion: factory-runner/v1alpha1
kind: Runner
steps:
  inner/implement:
    protect: [specs/]
`

func TestAStepThatProtectsAPathTellsItsAgentAndNoOtherAgent(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	cfg, err := runcfg.Parse([]byte(protectYAML), fx.runner.Factory)
	if err != nil {
		t.Fatal(err)
	}
	fx.runner.Config = cfg

	fx.start(Options{})

	if fx.run.Status != journal.Completed || len(fx.agent.tasks) != 2 {
		t.Fatalf("status = %s after %d session(s); want a completed run with two", fx.run.Status, len(fx.agent.tasks))
	}
	writer, coder := fx.agent.tasks[0], fx.agent.tasks[1]
	if slices.Contains(writer.Protected, "specs/") {
		t.Errorf("the agent of outer/specify is told to keep %v: it must write the specs", writer.Protected)
	}
	if !slices.Contains(coder.Protected, "specs/") || !slices.Contains(coder.Protected, "apm_modules/") {
		t.Errorf("the agent of inner/implement is told to keep %v, want the paths of the factory and specs/", coder.Protected)
	}
	if !strings.Contains(coder.System, "`specs/`") {
		t.Errorf("the system prompt of inner/implement does not name specs/")
	}
}

func TestAnAgentThatChangesAPathItsStepProtectsStopsTheRun(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	cfg, err := runcfg.Parse([]byte(protectYAML), fx.runner.Factory)
	if err != nil {
		t.Fatal(err)
	}
	fx.runner.Config = cfg
	fx.agent.do = func(_ int, task agent.Task) (agent.Result, error) {
		if strings.Contains(task.System, "step outer/specify") {
			write(t, fx.ws, "specs/a.md", "ok")
			return agent.Result{Report: "Wrote specs/a.md."}, nil
		}
		write(t, fx.ws, "app/code.txt", "v2")
		write(t, fx.ws, "specs/a.md", "ok, and whatever the code does")
		return agent.Result{Report: "Done."}, nil
	}

	fx.start(Options{})

	if fx.run.Status != journal.Failed || fx.run.Reason != journal.ReasonIntegrity {
		t.Fatalf("status = %s, reason = %s; want failed for integrity", fx.run.Status, fx.run.Reason)
	}
	if !strings.Contains(fx.run.Message, "specs/a.md") || fx.status(specify) != journal.StepPassed {
		t.Errorf("message = %q, specify = %s; want the changed spec named and the step that wrote it passed", fx.run.Message, fx.status(specify))
	}
}

func TestTheModelOfEverySessionIsRecorded(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	fx.agent.do = func(_ int, task agent.Task) (agent.Result, error) {
		if strings.Contains(task.System, "step outer/specify") {
			write(t, fx.ws, "specs/a.md", "ok")
			return agent.Result{Report: "Wrote specs/a.md.", Model: "claude-sonnet-5-5"}, nil
		}
		write(t, fx.ws, "app/code.txt", "v2")
		return agent.Result{Report: "Wrote app/code.txt."}, nil
	}

	fx.start(Options{})

	var models []string
	for _, a := range fx.run.Attempts {
		if a.Agent != nil {
			models = append(models, a.Agent.Model)
		}
	}
	if !slices.Equal(models, []string{"claude-sonnet-5-5", ""}) {
		t.Errorf("models = %q, want the model each session reported", models)
	}
}

// seenRun runs the shared test factory with a validator that keeps the
// request it was given in seen.json, and returns that request. With commit
// the workspace is committed first, and the run starts from that commit,
// which is returned as head.
func seenRun(t *testing.T, commit bool) (seen map[string]any, head string) {
	t.Helper()
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Install(t, ws, strings.Replace(factorytest.ContractYAML,
		`    run:
      exec: [sh, -c, "cat >/dev/null; cat verdict.json"]`,
		`    context: [request]
    run:
      exec: [sh, -c, "cat > seen.json; cat verdict.json"]`, 1))

	f, err := factory.Parse([]byte(factorytest.FactoryYAML))
	if err != nil {
		t.Fatal(err)
	}
	packages, err := apm.Discover(ws)
	if err != nil {
		t.Fatal(err)
	}
	r := &Runner{
		Workspace: ws,
		Factory:   f,
		Packages:  packages,
		Config:    runcfg.Default(),
		Agent:     &factorytest.Agent{},
		Runners:   gate.Runners{Validator: check.ValidatorRunner{}, Judge: check.JudgeRunner{Judge: factorytest.Judge{Score: 1}}, Approval: check.ApprovalRunner{}},
		Protected: guard.Protected,
	}
	run, err := journal.Create(ws, "Customers can cancel an order.", f.Walk(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if commit {
		factorytest.Commit(t, ws)
		out, err := exec.Command("git", "-C", ws, "rev-parse", "HEAD").Output()
		if err != nil {
			t.Fatal(err)
		}
		head = strings.TrimSpace(string(out))
		run.Origin = &journal.Origin{Commit: head}
	}

	if err := r.Run(context.Background(), run, Options{}); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(ws, "apm_modules", "_local", "demo", "seen.json"))
	if err != nil {
		t.Fatalf("the validator kept no request: %v (run %s: %s)", err, run.Status, run.Message)
	}
	if err := json.Unmarshal(raw, &seen); err != nil {
		t.Fatal(err)
	}
	return seen, head
}

func TestAGateIsToldTheRequestAndTheFilesTheRunChanged(t *testing.T) {
	seen, head := seenRun(t, true)

	if seen["base"] != head {
		t.Errorf("base = %v, want the commit the run started from, %s", seen["base"], head)
	}
	if seen["request"] != "Customers can cancel an order." {
		t.Errorf("request = %v, want the request of the run", seen["request"])
	}
	changed, _ := seen["changed"].([]any)
	if !slices.Contains(changed, any("specs/b.md")) || slices.Contains(changed, any("specs/a.md")) {
		t.Errorf("changed = %v, want specs/b.md, which the agent wrote, and not specs/a.md", changed)
	}
}

func TestAGateIsToldTheRunItChecksFor(t *testing.T) {
	seen, _ := seenRun(t, true)

	run, _ := seen["run"].(map[string]any)
	id, _ := run["id"].(string)
	dir, _ := run["dir"].(string)
	if id == "" || !strings.HasSuffix(filepath.ToSlash(dir), ".factory/runs/"+id) {
		t.Errorf("run = %v, want the id and the directory of the run", seen["run"])
	}
}

func TestAGateOfARunWithoutACommitTreatsEveryFileAsChanged(t *testing.T) {
	seen, _ := seenRun(t, false)

	if _, ok := seen["base"]; ok {
		t.Errorf("base = %v, want none for a run without a commit", seen["base"])
	}
}

// runTrue is the run of an action whose program does nothing.
const runTrue = "    run:\n      exec: [\"true\"]\n"

// withAction gives the step at addr an action demo/fix with these fields.
func withAction(addr factory.Address, fields string) string {
	component := "  fix:\n    type: action\n    description: Tidies the files.\n" + fields
	extend := "  - loop: " + addr.Loop + "\n    step: " + addr.Step + "\n    with: [fix]\n"
	return strings.Replace(contractYAML, "extends:\n", component+"extends:\n"+extend, 1)
}

// fakeActions records every request and lets a test decide the outcome.
// Without do, every action is done.
type fakeActions struct {
	reqs []action.Request
	do   func(n int, req action.Request) action.Outcome
}

func (f *fakeActions) Run(_ context.Context, req action.Request) action.Outcome {
	f.reqs = append(f.reqs, req)
	if f.do == nil {
		return action.Outcome{OK: true}
	}
	return f.do(len(f.reqs), req)
}

func failingAction(message string) func(int, action.Request) action.Outcome {
	return func(int, action.Request) action.Outcome {
		return action.Outcome{Findings: []check.Finding{{Artifact: "specs/a.md", Message: message}}}
	}
}

// ordered notes every validator it runs in order, then lets validators decide.
type ordered struct {
	validators
	order *[]string
}

func (o ordered) Run(ctx context.Context, req check.Request) check.Outcome {
	*o.order = append(*o.order, "validator")
	return o.validators.Run(ctx, req)
}

// attemptsAt lists the recorded attempts of the step at addr.
func (fx *fixture) attemptsAt(addr factory.Address) []journal.Attempt {
	var out []journal.Attempt
	for _, a := range fx.run.Attempts {
		if a.Loop == addr.Loop && a.Step == addr.Step {
			out = append(out, a)
		}
	}
	return out
}

func TestAnActionRunsAfterTheAgentAndBeforeTheGate(t *testing.T) {
	fx := setup(t, withAction(specify, runTrue), passing)
	var order []string
	good := fx.agent.do
	fx.agent.do = func(n int, task agent.Task) (agent.Result, error) {
		order = append(order, "agent")
		return good(n, task)
	}
	actions := &fakeActions{do: func(int, action.Request) action.Outcome {
		order = append(order, "action")
		return action.Outcome{OK: true}
	}}
	fx.runner.Actions = actions
	fx.runner.Runners.Validator = ordered{passing, &order}

	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
	}
	if got := strings.Join(order[:min(3, len(order))], " "); got != "agent action validator" {
		t.Errorf("order = %q, want the agent, then the action, then the gate", got)
	}
	req := actions.reqs[0]
	if req.Action.Package != "demo" || req.Action.Name != "fix" || req.Loop != "outer" || req.Step != "specify" || req.Workspace != fx.ws {
		t.Errorf("request = %+v, want demo/fix at outer/specify in the workspace", req)
	}
	if req.Change.Request != "Customers can cancel an order." || req.RunID != fx.run.ID || req.RunDir != fx.run.Dir() {
		t.Errorf("request = %+v, want the run's request, id and directory", req)
	}
}

func TestAStepWithActionsOnlyStartsNoAgentAndIsRecorded(t *testing.T) {
	fx := setup(t, withAction(verify, runTrue), passing)
	fx.runner.Actions = &fakeActions{}

	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
	}
	if got := fx.agent.steps(); got != "outer/specify inner/implement" {
		t.Errorf("agents worked on %q, want no agent at inner/verify", got)
	}
	a := fx.attemptsAt(verify)
	if len(a) != 1 || a[0].Agent != nil || a[0].Attempt != 1 || len(a[0].Actions) != 1 {
		t.Fatalf("attempts at verify = %+v, want one attempt with one action and no agent", a)
	}
	if rec := a[0].Actions[0]; rec.Package != "demo" || rec.Action != "fix" || rec.Status != "done" {
		t.Errorf("action record = %+v, want demo/fix done", rec)
	}
}

func TestAFailedActionSendsItsFindingsBackToTheAgent(t *testing.T) {
	fx := setup(t, withAction(specify, runTrue), passing)
	fail := failingAction("cannot tidy the spec")
	fx.runner.Actions = &fakeActions{do: func(n int, req action.Request) action.Outcome {
		if n == 1 {
			return fail(n, req)
		}
		return action.Outcome{OK: true}
	}}

	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
	}
	if got := fx.agent.steps(); got != "outer/specify outer/specify inner/implement" {
		t.Errorf("agents worked on %q, want two sessions at specify", got)
	}
	retry := fx.agent.tasks[1].Prompt
	for _, want := range []string{"The action demo/fix could not do its work after yours:", "cannot tidy the spec", "This is attempt 2 of 3."} {
		if !strings.Contains(retry, want) {
			t.Errorf("the retry lacks %q:\n%s", want, retry)
		}
	}
	a := fx.attemptsAt(specify)
	gates := 0
	for _, at := range a {
		if at.Gate != nil {
			gates++
		}
	}
	if len(a) != 2 || gates != 1 || a[0].Gate != nil || len(a[0].Actions) != 1 || a[0].Actions[0].Status != "failed" {
		t.Errorf("attempts at specify = %+v, want a failed action without a gate, then one gate", a)
	}
}

func TestAFailedActionUsesUpAnAttempt(t *testing.T) {
	fx := setup(t, withAction(specify, runTrue), passing)
	fx.runner.Actions = &fakeActions{do: failingAction("cannot tidy the spec")}
	cfg, err := runcfg.Parse([]byte("apiVersion: factory-runner/v1alpha1\nkind: Runner\ndefaults:\n  max_attempts: 2\n"), fx.runner.Factory)
	if err != nil {
		t.Fatal(err)
	}
	fx.runner.Config = cfg

	fx.start(Options{})

	if fx.run.Status != journal.Failed || fx.run.Reason != journal.ReasonGate {
		t.Errorf("status = %s, reason = %s; want failed at the gate", fx.run.Status, fx.run.Reason)
	}
	if len(fx.agent.tasks) != 2 {
		t.Errorf("%d sessions, want 2", len(fx.agent.tasks))
	}
	if want := "step outer/specify: action demo/fix still failed after 2 attempt(s)"; !strings.Contains(fx.run.Message, want) {
		t.Errorf("message = %q, want %q", fx.run.Message, want)
	}
	for _, a := range fx.attemptsAt(specify) {
		if a.Gate != nil {
			t.Errorf("attempt %d ran the gate, want no gate after a failed action", a.Seq)
		}
	}
}

func TestARunThatGaveUpOnAFailedActionRunsTheAgentAndTheActionAgainWhenResumed(t *testing.T) {
	fx := setup(t, withAction(specify, runTrue), passing)
	actions := &fakeActions{do: failingAction("cannot tidy the spec")}
	fx.runner.Actions = actions
	fx.start(Options{})
	if fx.run.Status != journal.Failed || fx.run.Reason != journal.ReasonGate {
		t.Fatalf("status = %s, reason = %s; want failed at the gate", fx.run.Status, fx.run.Reason)
	}
	sessions, runs := len(fx.agent.tasks), len(actions.reqs)

	actions.do = nil
	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
	}
	if got := fx.agent.steps(); len(fx.agent.tasks) != sessions+2 || !strings.HasSuffix(got, "outer/specify inner/implement") {
		t.Errorf("agents worked on %q; want a new session at specify, then implement", got)
	}
	if len(actions.reqs) != runs+1 {
		t.Errorf("the action ran %d time(s) after the resume, want 1", len(actions.reqs)-runs)
	}
}

func TestAFailedActionAtAStepWithoutAnAgentFailsTheRun(t *testing.T) {
	fx := setup(t, withAction(verify, runTrue), passing)
	fx.runner.Actions = &fakeActions{do: failingAction("cannot tidy the code")}

	fx.start(Options{})

	if fx.run.Status != journal.Failed || fx.run.Reason != journal.ReasonAction {
		t.Fatalf("status = %s, reason = %s; want failed for an action", fx.run.Status, fx.run.Reason)
	}
	if want := "the action demo/fix of step inner/verify failed: cannot tidy the code"; !strings.Contains(fx.run.Message, want) {
		t.Errorf("message = %q, want %q", fx.run.Message, want)
	}
	if fx.status(verify) != journal.StepFailed {
		t.Errorf("verify is %s, want failed", fx.status(verify))
	}
}

func TestAResumedRunDoesTheActionsOfAFailedStepAgain(t *testing.T) {
	fx := setup(t, withAction(verify, runTrue), passing)
	actions := &fakeActions{do: failingAction("cannot tidy the code")}
	fx.runner.Actions = actions
	fx.start(Options{})
	if fx.run.Reason != journal.ReasonAction {
		t.Fatalf("status = %s, reason = %s; want failed for an action", fx.run.Status, fx.run.Reason)
	}

	actions.do = nil
	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
	}
	if len(actions.reqs) != 2 {
		t.Errorf("the action ran %d time(s), want 2", len(actions.reqs))
	}
}

func TestAnActionThatChangesAProtectedFileStopsTheRun(t *testing.T) {
	fields := "    run:\n      exec: [\"sh\", \"-c\", \"echo changed >> ../../apm.yml && echo '{\\\"ok\\\": true, \\\"findings\\\": []}'\"]\n"
	fx := setup(t, withAction(specify, fields), passing)

	fx.start(Options{})

	if fx.run.Status != journal.Failed || fx.run.Reason != journal.ReasonIntegrity {
		t.Fatalf("status = %s, reason = %s (%s); want failed for integrity", fx.run.Status, fx.run.Reason, fx.run.Message)
	}
	if want := "the action demo/fix of step outer/specify changed protected files: apm.yml"; !strings.Contains(fx.run.Message, want) {
		t.Errorf("message = %q, want %q", fx.run.Message, want)
	}
	if a := fx.attemptsAt(specify); len(a) != 1 || a[0].Gate != nil {
		t.Errorf("attempts at specify = %+v, want the run stopped before the gate", a)
	}
}

func TestAnActionWithNoFileToWorkOnIsSkipped(t *testing.T) {
	fx := setup(t, withAction(verify, "    artifacts: [\"plans/*.md\"]\n"+runTrue), passing)
	actions := &fakeActions{}
	fx.runner.Actions = actions

	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
	}
	if len(actions.reqs) != 0 {
		t.Errorf("the action ran %d time(s), want none", len(actions.reqs))
	}
	if a := fx.attemptsAt(verify); len(a) != 1 || len(a[0].Actions) != 1 || a[0].Actions[0].Status != "skipped" {
		t.Errorf("attempts at verify = %+v, want the action recorded as skipped", a)
	}
}

func TestTheRunnerKeepsTheSummaryOfTheRunOnDisk(t *testing.T) {
	fx := setup(t, contractYAML, passing)
	fx.runner.Summarise = func(run *journal.Run) string { return run.ID }

	fx.start(Options{})

	raw, err := os.ReadFile(filepath.Join(fx.run.Dir(), "summary.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != fx.run.ID {
		t.Errorf("summary.md = %q, want the id of the run", raw)
	}
}

func TestAnActionIsNotGivenTheFilesItsStepProtects(t *testing.T) {
	for _, tc := range []struct {
		name, artifacts string
		want            []string
	}{
		{"some files are protected", `["specs/*.md", "app/*.txt"]`, []string{"app/code.txt"}},
		{"every file is protected", `["specs/*.md"]`, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fx := setup(t, withAction(implement, "    artifacts: "+tc.artifacts+"\n"+runTrue), passing)
			cfg, err := runcfg.Parse([]byte(protectYAML), fx.runner.Factory)
			if err != nil {
				t.Fatal(err)
			}
			fx.runner.Config = cfg
			actions := &fakeActions{}
			fx.runner.Actions = actions

			fx.start(Options{})

			if fx.run.Status != journal.Completed {
				t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
			}
			if tc.want == nil {
				if len(actions.reqs) != 0 {
					t.Errorf("the action ran with %v, want it skipped", actions.reqs[0].Artifacts)
				}
				if a := fx.attemptsAt(implement); len(a) != 1 || len(a[0].Actions) != 1 || a[0].Actions[0].Status != "skipped" {
					t.Errorf("attempts at implement = %+v, want the action recorded as skipped", a)
				}
				return
			}
			if len(actions.reqs) != 1 || !slices.Equal(actions.reqs[0].Artifacts, tc.want) {
				t.Errorf("requests = %+v, want one with the artifacts %v", actions.reqs, tc.want)
			}
		})
	}
}
