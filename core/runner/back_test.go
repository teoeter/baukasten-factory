package runner

import (
	"bytes"
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/core/agent"
	"github.com/teoeter/baukasten-factory/core/check"
	"github.com/teoeter/baukasten-factory/core/internal/runcfg"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/progress"
	"github.com/teoeter/baukasten-factory/core/report"
	"github.com/teoeter/baukasten-factory/fgc/factory"
)

// backContractYAML is contractYAML with an agent at outer/review and two
// checks at its gate: wording reads the specs, which the agent of
// outer/specify writes, and quality reads the code.
var backContractYAML = strings.Replace(strings.Replace(contractYAML,
	"  sign:\n", "  reviewer:\n    type: instruction\n  wording:\n    type: validator\n    artifacts: [\"specs/*.md\"]\n    run:\n      exec: [\"true\"]\n  quality:\n    type: validator\n    artifacts: [\"app/*.txt\"]\n    run:\n      exec: [\"true\"]\n  sign:\n", 1),
	"extends:\n", "extends:\n  - loop: outer\n    step: review\n    with: [reviewer, wording, quality]\n", 1)

// backValidators pass the work of the first pass at every gate but the one
// of outer/review. wording wants a spec that says plain, and quality wants
// the third version of the code.
var backValidators = validators{
	"format":  fileHas("specs/a.md", "ok"),
	"tests":   fileHas("app/code.txt", "v"),
	"built":   fileHas("app/code.txt", "v"),
	"wording": fileHas("specs/a.md", "plain"),
	"quality": fileHas("app/code.txt", "v3"),
}

// sentBack says the session is told the findings of a gate that came after
// its step.
func sentBack(task agent.Task) bool {
	return strings.Contains(task.Prompt, "sent this loop back")
}

func stepOf(task agent.Task, addr factory.Address) bool {
	return strings.Contains(task.System, "step "+addr.String()+"\n")
}

// setupBack is a factory whose review has an agent that repairs nothing.
// The agents of outer/specify and inner/implement write what the gate of
// outer/review wants only when they are told its findings. settings is the
// body of the runner settings.
func setupBack(t *testing.T, settings string, v validators) *fixture {
	t.Helper()
	fx := setup(t, backContractYAML, v)
	backAgents(t, fx)
	return withSettings(t, fx, settings)
}

func backAgents(t *testing.T, fx *fixture) {
	t.Helper()
	write(t, fx.ws, "apm_modules/demo/.apm/instructions/reviewer.instructions.md", "Review the change.\n")
	fx.agent.do = func(_ int, task agent.Task) (agent.Result, error) {
		switch {
		case stepOf(task, review):
			return agent.Result{Report: "Reviewed. Repaired nothing."}, nil
		case stepOf(task, specify) && sentBack(task):
			write(t, fx.ws, "specs/a.md", "ok plain")
			return agent.Result{Report: "Repaired the spec."}, nil
		case stepOf(task, specify):
			write(t, fx.ws, "specs/a.md", "ok")
			return agent.Result{Report: "Wrote the spec."}, nil
		case sentBack(task):
			write(t, fx.ws, "app/code.txt", "v3")
			return agent.Result{Report: "Repaired the code."}, nil
		}
		write(t, fx.ws, "app/code.txt", "v2")
		return agent.Result{Report: "Wrote the code."}, nil
	}
}

func withSettings(t *testing.T, fx *fixture, settings string) *fixture {
	t.Helper()
	cfg, err := runcfg.Parse([]byte("apiVersion: factory-runner/v1alpha1\nkind: Runner\n"+settings), fx.runner.Factory)
	if err != nil {
		t.Fatal(err)
	}
	fx.runner.Config = cfg
	return fx
}

// wordingToSpecify names outer/specify as the step that repairs what the
// check wording finds.
const wordingToSpecify = "steps:\n  outer/review:\n    back_to:\n      specify: [demo/wording]\n"

func TestAFailedCheckSendsTheRunBackToTheStepThatItsSettingsName(t *testing.T) {
	v := validators{"format": backValidators["format"], "tests": backValidators["tests"], "built": backValidators["built"], "wording": backValidators["wording"]}
	fx := setupBack(t, "max_returns: 1\n"+wordingToSpecify, v)

	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
	}
	want := "outer/specify inner/implement outer/review outer/specify inner/implement outer/review"
	if got := fx.agent.steps(); got != want {
		t.Errorf("agents worked on %q, want %q: one session at the review, then the loop again from specify", got, want)
	}
	again := fx.agent.tasks[3].Prompt
	for _, text := range []string{"# Findings that sent this loop back to work", "gate outer/review: FAIL", "not good: wording", "This is attempt 1 of 3."} {
		if !strings.Contains(again, text) {
			t.Errorf("the second session at specify lacks %q:\n%s", text, again)
		}
	}
	if got := fx.run.Returns; len(got) != 1 || got[0].From != "outer/review" || got[0].To != "outer/specify" || got[0].Why != journal.ReturnCheck {
		t.Errorf("returns = %+v, want one from the review to specify, sent by a check", got)
	}
}

func TestAStepThatUsedUpItsAttemptsSendsItsLoopBackToItsFirstStep(t *testing.T) {
	v := validators{"format": backValidators["format"], "tests": backValidators["tests"], "built": backValidators["built"], "quality": backValidators["quality"]}
	fx := setupBack(t, "max_returns: 1\n", v)

	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
	}
	want := "outer/specify inner/implement outer/review outer/review outer/review outer/specify inner/implement outer/review"
	if got := fx.agent.steps(); got != want {
		t.Errorf("agents worked on %q, want %q: three attempts at the review, then the loop again", got, want)
	}
	for _, n := range []int{5, 6, 7} {
		if prompt := fx.agent.tasks[n].Prompt; !strings.Contains(prompt, "gate outer/review: FAIL") || !strings.Contains(prompt, "not good: quality") {
			t.Errorf("session %d after the return was not told the findings of outer/review:\n%s", n+1, prompt)
		}
	}
	if got := fx.run.Returns; len(got) != 1 || got[0].To != "outer/specify" || got[0].Why != journal.ReturnAttempts {
		t.Errorf("returns = %+v, want one to the first step, sent by the used up attempts", got)
	}
	if got := fx.run.Step(review).Attempts; got != 1 {
		t.Errorf("review attempts = %d, want 1: the step started over after the return", got)
	}
}

func TestAStepWithoutAnAgentSendsItsLoopBack(t *testing.T) {
	// inner/verify has no agent. Its check wants the third version of the
	// code, which the agent of inner/implement writes when it is told so.
	v := validators{"format": passing["format"], "tests": fileHas("app/code.txt", "v3"), "built": fileHas("app/code.txt", "v")}
	fx := setup(t, contractYAML, v)
	good := fx.agent.do
	fx.agent.do = func(n int, task agent.Task) (agent.Result, error) {
		if stepOf(task, implement) && sentBack(task) {
			write(t, fx.ws, "app/code.txt", "v3")
			return agent.Result{Report: "Repaired the code."}, nil
		}
		return good(n, task)
	}
	withSettings(t, fx, "max_returns: 1\n")

	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
	}
	if got := fx.agent.steps(); got != "outer/specify inner/implement inner/implement" {
		t.Errorf("agents worked on %q, want implement twice", got)
	}
	if got := fx.run.Returns; len(got) != 1 || got[0].From != "inner/verify" || got[0].To != "inner/implement" {
		t.Errorf("returns = %+v, want one from verify to implement", got)
	}
}

func TestALoopGoesBackAtMostAsOftenAsTheSettingsAllow(t *testing.T) {
	v := validators{"format": backValidators["format"], "tests": backValidators["tests"], "built": backValidators["built"], "quality": func(string) bool { return false }}
	fx := setupBack(t, "max_returns: 1\n", v)

	fx.start(Options{})

	if fx.run.Status != journal.Failed || fx.run.Reason != journal.ReasonGate || fx.status(review) != journal.StepFailed {
		t.Fatalf("status = %s, reason = %s, review = %s; want a run that failed at the gate of the review", fx.run.Status, fx.run.Reason, fx.status(review))
	}
	if got := strings.Count(fx.agent.steps(), "outer/review"); got != 6 {
		t.Errorf("%d sessions at the review, want 6: three before the return and three after it", got)
	}
	if len(fx.run.Returns) != 1 {
		t.Errorf("returns = %+v, want one", fx.run.Returns)
	}
	if want := "step outer/review did not pass its gate in 3 attempt(s), after loop outer went back 1 time(s)"; fx.run.Message != want {
		t.Errorf("message = %q, want %q", fx.run.Message, want)
	}
}

func TestWithoutTheSettingARunDoesNotGoBack(t *testing.T) {
	v := validators{"format": backValidators["format"], "tests": backValidators["tests"], "built": backValidators["built"], "wording": func(string) bool { return false }}
	fx := setupBack(t, wordingToSpecify, v)

	fx.start(Options{})

	if fx.run.Status != journal.Failed || len(fx.run.Returns) != 0 {
		t.Fatalf("status = %s, returns = %+v; want a failed run that did not go back", fx.run.Status, fx.run.Returns)
	}
	if got := fx.agent.steps(); got != "outer/specify inner/implement outer/review outer/review outer/review" {
		t.Errorf("agents worked on %q, want three attempts at the review and nothing after", got)
	}
	if want := "step outer/review did not pass its gate in 3 attempt(s)"; fx.run.Message != want {
		t.Errorf("message = %q, want %q", fx.run.Message, want)
	}
}

func TestTheRecordKeepsEachReturn(t *testing.T) {
	v := validators{"format": backValidators["format"], "tests": backValidators["tests"], "built": backValidators["built"], "wording": backValidators["wording"]}
	fx := setupBack(t, "max_returns: 1\n"+wordingToSpecify, v)

	fx.start(Options{})

	saved, err := journal.Load(fx.ws, fx.run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved.Returns) != 1 {
		t.Fatalf("the record holds %d returns, want 1", len(saved.Returns))
	}
	got := saved.Returns[0]
	failed := saved.Attempts[got.Seq-1]
	if failed.Loop+"/"+failed.Step != "outer/review" || failed.Gate == nil || failed.Gate.Passed() {
		t.Errorf("return %+v names attempt %+v, want the attempt at the review whose gate failed", got, failed)
	}
	if got.At.IsZero() || got.Task != "" {
		t.Errorf("return = %+v, want a time and no task", got)
	}
}

func TestTheReturnsOfALoopCountAnewForEachTask(t *testing.T) {
	// In each task the check of inner/verify fails once, until the agent of
	// inner/implement works with its findings.
	fx := setupTasks(t, contractYAML, nil, twoTasks)
	repaired := false
	fx.runner.Runners.Validator = validators{
		"format": passing["format"],
		"built":  fileHas("app/code.txt", "v"),
		"tests":  func(string) bool { return repaired },
	}
	good := fx.agent.do
	fx.agent.do = func(n int, task agent.Task) (agent.Result, error) {
		if stepOf(task, implement) {
			repaired = sentBack(task)
		}
		return good(n, task)
	}
	withSettings(t, fx, "max_returns: 1\n")

	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
	}
	got := fx.run.Returns
	if len(got) != 2 || got[0].Task != "T1" || got[1].Task != "T2" || got[1].From != "inner/verify" {
		t.Errorf("returns = %+v, want one in each of the two tasks", got)
	}
}

func TestARunDoesNotGoBackToAStepThatWasSkipped(t *testing.T) {
	v := validators{"wording": func(string) bool { return false }}
	fx := setupBack(t, "max_returns: 2\n"+wordingToSpecify, v)
	write(t, fx.ws, "specs/a.md", "ok")

	fx.start(Options{From: &review})

	if fx.run.Status != journal.Failed || len(fx.run.Returns) != 0 {
		t.Fatalf("status = %s, returns = %+v; want a failed run that did not go back", fx.run.Status, fx.run.Returns)
	}
	if got := fx.agent.steps(); got != "outer/review outer/review outer/review" {
		t.Errorf("agents worked on %q, want the review only", got)
	}
	if fx.status(specify) != journal.StepSkipped {
		t.Errorf("specify = %s, want it still skipped", fx.status(specify))
	}
}

func TestAStepThatWorkedThroughTasksRepairsTheChangeWithoutATaskAfterAReturn(t *testing.T) {
	v := validators{"format": backValidators["format"], "tests": backValidators["tests"], "built": backValidators["built"], "quality": backValidators["quality"]}
	fx := setupTasks(t, backContractYAML, v, twoTasks)
	backAgents(t, fx)
	withSettings(t, fx, "max_returns: 1\nsteps:\n  outer/review:\n    back_to:\n      specify: [demo/quality]\n")

	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
	}
	want := "inner/verify@T2 outer/build@ outer/review@ outer/specify@ inner/implement@ inner/verify@ outer/build@ outer/review@"
	if got := tagged(fx.run); !strings.HasSuffix(got, want) {
		t.Errorf("attempts = %s, want them to end with %s: one pass of the loop without a task after the return", got, want)
	}
	for _, task := range fx.run.Ledger.Tasks {
		if task.Status != journal.TaskPassed {
			t.Errorf("task %s is %s, want it still passed", task.ID, task.Status)
		}
	}
}

// gates keeps the verdict of every gate of a run.
type gates struct{ finished []progress.GateFinished }

func (g *gates) Handle(e progress.Event) {
	if e, ok := e.(progress.GateFinished); ok {
		g.finished = append(g.finished, e)
	}
}

func TestAGateThatSendsTheRunBackSaysSo(t *testing.T) {
	v := validators{"format": backValidators["format"], "tests": backValidators["tests"], "built": backValidators["built"], "wording": backValidators["wording"]}

	fx := setupBack(t, "max_returns: 1\n"+wordingToSpecify, v)
	heard := &gates{}
	fx.runner.Events = heard
	fx.start(Options{})

	var back []progress.GateFinished
	for _, e := range heard.finished {
		if e.Next == progress.NextBack {
			back = append(back, e)
		}
	}
	if len(back) != 1 || back[0].Addr != review || back[0].Back != specify {
		t.Errorf("gates that sent the run back = %+v, want the one of the review, back to specify", back)
	}

	fx = setupBack(t, "max_returns: 1\n"+wordingToSpecify, v)
	var out bytes.Buffer
	fx.runner.Events = report.Lines{W: &out}
	fx.start(Options{})

	if want := "loop outer: goes back to step outer/specify, sent back by gate outer/review\n"; !strings.Contains(out.String(), want) {
		t.Errorf("the lines of the run lack %q:\n%s", want, out.String())
	}
}

func TestAContinuedRunKeepsTheFindingsOfItsLastReturn(t *testing.T) {
	v := validators{"format": backValidators["format"], "tests": backValidators["tests"], "built": backValidators["built"], "wording": backValidators["wording"]}
	fx := setupBack(t, "max_returns: 1\n"+wordingToSpecify, v)
	work := fx.agent.do
	// A person asks the run to stop while specify works for the second time.
	fx.agent.do = func(n int, task agent.Task) (agent.Result, error) {
		if stepOf(task, specify) && sentBack(task) {
			if err := fx.run.RequestStop(journal.StopRequest{By: "ana"}); err != nil {
				t.Fatal(err)
			}
		}
		return work(n, task)
	}

	fx.start(Options{})
	if fx.run.Status != journal.Stopped || fx.status(specify) != journal.StepPassed {
		t.Fatalf("status = %s (%s), specify = %s; want a run that stopped after specify passed again", fx.run.Status, fx.run.Message, fx.status(specify))
	}
	sessions := len(fx.agent.tasks)
	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
	}
	next := fx.agent.tasks[sessions]
	if !stepOf(next, implement) || !strings.Contains(next.Prompt, "gate outer/review: FAIL") || !strings.Contains(next.Prompt, "not good: wording") {
		t.Errorf("the first session of the continued run was not told the findings that sent the loop back:\n%s\n%s", next.System[:40], next.Prompt)
	}
}

// told keeps, for each gate, whether its checks were told that the step
// runs again after a return.
type told struct {
	validators
	rework []string
}

func (v *told) Run(ctx context.Context, req check.Request) check.Outcome {
	if req.Run != nil {
		v.rework = append(v.rework, fmt.Sprintf("%s/%s=%v", req.Loop, req.Step, req.Run.Rework))
	}
	return v.validators.Run(ctx, req)
}

func TestAGateIsToldThatItsStepRunsAgainAfterAReturn(t *testing.T) {
	v := &told{validators: validators{"format": backValidators["format"], "tests": backValidators["tests"], "built": backValidators["built"], "wording": backValidators["wording"]}}
	fx := setupBack(t, "max_returns: 1\n"+wordingToSpecify, nil)
	fx.runner.Runners.Validator = v

	fx.start(Options{})

	if fx.run.Status != journal.Completed {
		t.Fatalf("status = %s (%s), want completed", fx.run.Status, fx.run.Message)
	}
	// Only the steps that the return passed over run again: the review, whose
	// gate sent the run back, comes after them.
	seen := strings.Join(slices.Compact(v.rework), " ")
	want := "outer/specify=false inner/verify=false outer/build=false outer/review=false " +
		"outer/specify=true inner/verify=false outer/build=true outer/review=false"
	if seen != want {
		t.Errorf("gates were told\n%s\nwant\n%s", seen, want)
	}
}
