package cli

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/core/agent"
	"github.com/teoeter/baukasten-factory/core/journal"
)

// writingAgent does what the specify step's agent would: it writes a spec.
type writingAgent struct {
	ws       string
	sessions int
}

func (w *writingAgent) Run(_ context.Context, task agent.Task) (agent.Result, error) {
	w.sessions++
	path := filepath.Join(task.Workspace, "specs", "b.md")
	if err := os.WriteFile(path, []byte("# B\n"), 0o644); err != nil {
		return agent.Result{}, err
	}
	return agent.Result{SessionID: "s-1", Report: "Wrote specs/b.md.", CostUSD: 0.25, Turns: 4}, nil
}

// withSignOff adds an approval check at the gate of outer/review.
var withSignOff = strings.Replace(contractYAML, "extends:\n",
	"  sign:\n    type: approval\n    artifacts: [\"specs/*.md\"]\nextends:\n  - loop: outer\n    step: review\n    with: [sign]\n", 1)

func install(t *testing.T, ws, contract string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(ws, "apm_modules/_local/demo/contract.yaml"), []byte(contract), 0o644); err != nil {
		t.Fatal(err)
	}
}

func produce(ws string, worker agent.Agent, args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	app := App{Stdout: &out, Stderr: &errOut, Judge: fakeJudge{score: 0.9}, Agent: worker}
	code = app.Run(append(args, "--workspace", ws))
	return code, out.String(), errOut.String()
}

func TestProduceRunsAChangeThroughTheFactory(t *testing.T) {
	ws := workspace(t, passing)
	worker := &writingAgent{}

	code, stdout, stderr := produce(ws, worker, "produce", "Customers can cancel an order.")

	if code != 0 {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if worker.sessions != 1 {
		t.Errorf("%d agent session(s), want 1: only outer/specify has guidance", worker.sessions)
	}
	for _, want := range []string{"run 2", "step outer/specify: agent started, attempt 1 of 3", "gate outer/review: PASS", ": completed", "$0.25 in 1 agent session(s)"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout lacks %q:\n%s", want, stdout)
		}
	}
	if entries, err := os.ReadDir(filepath.Join(ws, ".factory", "runs")); err != nil || len(entries) != 1 {
		t.Errorf("runs recorded: %v, err %v; want one", entries, err)
	}
}

func TestProduceJSONPrintsTheRunAndKeepsProgressOffStdout(t *testing.T) {
	ws := workspace(t, passing)

	code, stdout, stderr := produce(ws, &writingAgent{}, "produce", "Customers can cancel an order.", "--json")

	var run struct {
		Status string `json:"status"`
		Steps  []any  `json:"steps"`
	}
	if err := json.Unmarshal([]byte(stdout), &run); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, stdout)
	}
	if code != 0 || run.Status != "completed" || len(run.Steps) != 5 || !strings.Contains(stderr, "agent started") {
		t.Errorf("code=%d status=%q steps=%d stderr=%q", code, run.Status, len(run.Steps), stderr)
	}
}

func TestProduceFailsWhenAGateCannotBeRepaired(t *testing.T) {
	ws := workspace(t, failing)

	code, stdout, _ := produce(ws, &writingAgent{}, "produce", "Customers can cancel an order.")

	if code != 1 || !strings.Contains(stdout, ": failed") || !strings.Contains(stdout, "gate inner/verify failed") {
		t.Errorf("code=%d, want 1 with the failed gate named:\n%s", code, stdout)
	}
}

func TestProduceNeedsARequest(t *testing.T) {
	ws := workspace(t, passing)

	for _, args := range [][]string{{"produce"}, {"produce", "  "}, {"produce", "x", "--from", "outer/deploy"}, {"produce", "x", "--until", "review"}} {
		if code, _, stderr := produce(ws, &writingAgent{}, args...); code != 2 || stderr == "" {
			t.Errorf("%v: code=%d stderr=%q, want a configuration error", args, code, stderr)
		}
	}
}

func TestProduceReadsTheRequestFromAFile(t *testing.T) {
	ws := workspace(t, passing)
	file := filepath.Join(t.TempDir(), "request.md")
	if err := os.WriteFile(file, []byte("Customers can cancel an order.\nBefore dispatch only.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	code, stdout, _ := produce(ws, &writingAgent{}, "produce", "--request-file", file)

	if code != 0 || !strings.Contains(stdout, "request: Customers can cancel an order. ...") {
		t.Errorf("code=%d stdout=%q", code, stdout)
	}
}

func TestProduceRejectsRunnerSettingsForAnUnknownStep(t *testing.T) {
	ws := workspace(t, passing)
	settings := "apiVersion: factory-runner/v1alpha1\nkind: Runner\nsteps:\n  inner/deploy:\n    max_attempts: 2\n"
	if err := os.WriteFile(filepath.Join(ws, "runner.yaml"), []byte(settings), 0o644); err != nil {
		t.Fatal(err)
	}

	code, _, stderr := produce(ws, &writingAgent{}, "produce", "x")

	if code != 2 || !strings.Contains(stderr, "inner/deploy") {
		t.Errorf("code=%d stderr=%q, want exit 2 naming the step", code, stderr)
	}
}

// modelAgent is a writingAgent that keeps the model of each session.
type modelAgent struct {
	writingAgent
	models []string
}

func (m *modelAgent) Run(ctx context.Context, task agent.Task) (agent.Result, error) {
	m.models = append(m.models, task.Model)
	return m.writingAgent.Run(ctx, task)
}

// BR-0228, AC-0403-10: a model that the run is started with is the model of
// the agent of its step. One value may name several steps.
func TestProduceGivesAStepTheModelThatTheRunIsStartedWith(t *testing.T) {
	ws := workspace(t, passing)
	worker := &modelAgent{}

	code, stdout, stderr := produce(ws, worker, "produce", "--model", "inner/implement=opus,outer/specify=haiku", "Customers can cancel an order.")

	if code != 0 {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if !slices.Equal(worker.models, []string{"haiku"}) {
		t.Errorf("models of the sessions = %v, want [haiku]: only outer/specify has guidance", worker.models)
	}
}

// BR-0228, AC-0403-11: a model for a step that the factory does not have,
// or a value that names no step, is a configuration error, and no run starts.
func TestProduceRefusesAModelForAStepThatTheFactoryDoesNotHave(t *testing.T) {
	for value, want := range map[string]string{
		"inner/deploy=haiku": "inner/deploy",
		"haiku":              "loop/step=model",
		"outer/specify=":     "loop/step=model",
	} {
		ws := workspace(t, passing)

		code, _, stderr := produce(ws, &writingAgent{}, "produce", "--model", value, "x")

		if code != 2 || !strings.Contains(stderr, want) {
			t.Errorf("--model %s: code=%d stderr=%q, want exit 2 naming %s", value, code, stderr, want)
		}
		if entries, _ := os.ReadDir(filepath.Join(ws, ".factory", "runs")); len(entries) != 0 {
			t.Errorf("--model %s: %d run(s) recorded, want none", value, len(entries))
		}
	}
}

func TestProduceStopsWhereAskedAndResumes(t *testing.T) {
	ws := workspace(t, passing)
	worker := &writingAgent{}

	code, stdout, _ := produce(ws, worker, "produce", "x", "--until", "outer/specify")
	if code != 0 || !strings.Contains(stdout, ": stopped") {
		t.Fatalf("code=%d stdout=%q, want a stopped run", code, stdout)
	}

	code, stdout, _ = produce(ws, worker, "produce", "--resume", "latest")
	if code != 0 || !strings.Contains(stdout, ": completed") || worker.sessions != 1 {
		t.Errorf("code=%d sessions=%d stdout=%q, want the run completed without a second session", code, worker.sessions, stdout)
	}

	if code, _, stderr := produce(ws, worker, "produce", "--resume", "latest"); code != 2 || !strings.Contains(stderr, "nothing to resume") {
		t.Errorf("resuming a completed run: code=%d stderr=%q", code, stderr)
	}
}

func TestAnApprovalPausesTheRunUntilAPersonApproves(t *testing.T) {
	ws := workspace(t, passing)
	install(t, ws, withSignOff)
	worker := &writingAgent{}

	code, stdout, _ := produce(ws, worker, "produce", "Customers can cancel an order.")
	if code != 3 || !strings.Contains(stdout, ": awaiting-approval") || !strings.Contains(stdout, "pending demo/sign") {
		t.Fatalf("code=%d, want 3 with the run waiting:\n%s", code, stdout)
	}

	code, stdout, stderr := produce(ws, worker, "approve", "--by", "ana")
	if code != 0 || !strings.Contains(stdout, "approved demo/sign at gate outer/review for ana: 2 file(s)") || !strings.Contains(stdout, "factory produce --resume ") {
		t.Fatalf("approve: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	code, stdout, _ = produce(ws, worker, "produce", "--resume", "latest")
	if code != 0 || !strings.Contains(stdout, ": completed") || worker.sessions != 1 {
		t.Errorf("code=%d sessions=%d, want the run completed without new work:\n%s", code, worker.sessions, stdout)
	}
}

func TestARejectionNeedsAReasonAndFailsAGateWithoutWork(t *testing.T) {
	ws := workspace(t, passing)
	install(t, ws, withSignOff)
	worker := &writingAgent{}
	produce(ws, worker, "produce", "x")

	if code, _, stderr := produce(ws, worker, "approve", "--reject"); code != 2 || !strings.Contains(stderr, "--reason") {
		t.Errorf("reject without reason: code=%d stderr=%q", code, stderr)
	}

	code, stdout, _ := produce(ws, worker, "approve", "--reject", "--reason", "UC-002 has no test.", "--by", "ana")
	if code != 0 || !strings.Contains(stdout, "rejected demo/sign") {
		t.Fatalf("reject: code=%d stdout=%q", code, stdout)
	}

	code, stdout, _ = produce(ws, worker, "produce", "--resume", "latest")
	if code != 1 || !strings.Contains(stdout, "UC-002 has no test.") || !strings.Contains(stdout, "[rejected by ana]") {
		t.Errorf("code=%d, want the run failed with the reason shown:\n%s", code, stdout)
	}
}

func TestApproveNamesWhatItCannotDo(t *testing.T) {
	ws := workspace(t, passing)

	cases := map[string][]string{
		"no runs":                    {"approve"},
		"half an address":            {"approve", "--loop", "outer"},
		"an unknown gate":            {"approve", "--loop", "outer", "--step", "deploy"},
		"a gate without an approval": {"approve", "--loop", "outer", "--step", "review"},
	}
	for name, args := range cases {
		if code, _, stderr := produce(ws, nil, args...); code != 2 || stderr == "" {
			t.Errorf("%s: code=%d stderr=%q, want a configuration error", name, code, stderr)
		}
	}

	install(t, ws, withSignOff)
	if code, _, stderr := produce(ws, nil, "approve", "--loop", "outer", "--step", "review", "--check", "demo/other"); code != 2 || !strings.Contains(stderr, "demo/other") {
		t.Errorf("an unknown check: code=%d stderr=%q", code, stderr)
	}
}

func TestGateWaitsForAnApprovalWithExitCode3(t *testing.T) {
	ws := workspace(t, passing)
	install(t, ws, withSignOff)

	code, stdout, _ := produce(ws, nil, "gate", "--loop", "outer", "--step", "review")
	if code != 3 || !strings.Contains(stdout, "gate outer/review: PENDING") {
		t.Fatalf("code=%d stdout=%q, want a pending gate", code, stdout)
	}
	if code, stdout, _ := produce(ws, nil, "run"); code != 3 || !strings.Contains(stdout, "PENDING") {
		t.Errorf("run: code=%d, want 3 at the pending gate:\n%s", code, stdout)
	}

	if code, _, stderr := produce(ws, nil, "approve", "--loop", "outer", "--step", "review"); code != 0 {
		t.Fatalf("approve: code=%d stderr=%q", code, stderr)
	}
	if code, stdout, _ := produce(ws, nil, "gate", "--loop", "outer", "--step", "review"); code != 0 || !strings.Contains(stdout, "pass    demo/sign (approval, block)") {
		t.Errorf("after approval: code=%d stdout=%q", code, stdout)
	}

	// A change to the approved files makes the gate ask again.
	if err := os.WriteFile(filepath.Join(ws, "specs", "a.md"), []byte("# A, changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := produce(ws, nil, "gate", "--loop", "outer", "--step", "review"); code != 3 {
		t.Errorf("after a change: code=%d, want 3 again", code)
	}
}

func TestPlanShowsAnApprovalAsASignOff(t *testing.T) {
	ws := workspace(t, passing)
	install(t, ws, withSignOff)

	code, stdout, _ := produce(ws, nil, "plan")

	if code != 0 || !strings.Contains(stdout, "demo/sign  approval  block  sign-off by a person") {
		t.Errorf("code=%d stdout=%q", code, stdout)
	}
}

func TestStatusShowsTheLatestRun(t *testing.T) {
	ws := workspace(t, passing)

	if code, _, stderr := produce(ws, nil, "status"); code != 2 || !strings.Contains(stderr, "factory produce") {
		t.Errorf("without runs: code=%d stderr=%q", code, stderr)
	}

	produce(ws, &writingAgent{}, "produce", "Customers can cancel an order.")
	code, stdout, _ := produce(ws, nil, "status")

	for _, want := range []string{": completed", "request: Customers can cancel an order.", "passed            outer/specify  (1 agent session(s), $0.25)", "passed            outer/review\n"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("status lacks %q:\n%s", want, stdout)
		}
	}
	if code != 0 {
		t.Errorf("code=%d, want 0", code)
	}
}

// asPackage moves the factory of the workspace into an installed package
// called frame, so the workspace has no factory.yaml of its own.
func asPackage(t *testing.T, ws string) string {
	t.Helper()
	dir := filepath.Join(ws, "apm_modules", "_local", "frame")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(ws, "factory.yaml"), filepath.Join(dir, "factory.yaml")); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		filepath.Join(dir, "apm.yml"):      "name: frame\nversion: 0.1.0\n",
		filepath.Join(ws, "apm.lock.yaml"): "lockfile_version: '1'\ndependencies:\n- repo_url: _local/frame\n  source: local\n- repo_url: _local/demo\n  source: local\n",
	}
	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestTheFactoryComesFromAnInstalledPackage(t *testing.T) {
	ws := workspace(t, passing)
	asPackage(t, ws)

	code, stdout, stderr := run(ws, nil, "validate")
	if code != 0 || !strings.Contains(stdout, "factory demo (package frame) and 1 contract(s) are valid") {
		t.Errorf("validate: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	code, stdout, stderr = produce(ws, &writingAgent{}, "produce", "Customers can cancel an order.")
	if code != 0 || !strings.Contains(stdout, "completed") {
		t.Errorf("produce: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestTheRunnerSettingsComeFromTheFactoryPackageUnlessTheWorkspaceHasItsOwn(t *testing.T) {
	ws := workspace(t, passing)
	dir := asPackage(t, ws)
	unknownStep := "apiVersion: factory-runner/v1alpha1\nkind: Runner\nsteps:\n  inner/deploy:\n    max_attempts: 2\n"
	if err := os.WriteFile(filepath.Join(dir, "runner.yaml"), []byte(unknownStep), 0o644); err != nil {
		t.Fatal(err)
	}

	if code, _, stderr := produce(ws, &writingAgent{}, "produce", "x"); code != 2 || !strings.Contains(stderr, "inner/deploy") {
		t.Errorf("code=%d stderr=%q, want the settings of the factory package read and rejected", code, stderr)
	}

	own := "apiVersion: factory-runner/v1alpha1\nkind: Runner\nbudget_usd: 5\n"
	if err := os.WriteFile(filepath.Join(ws, "runner.yaml"), []byte(own), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, stderr := produce(ws, &writingAgent{}, "produce", "x"); code != 0 {
		t.Errorf("code=%d stderr=%q, want the settings of the workspace to come first", code, stderr)
	}
}

func TestAnInstallationWithAMissingPackageIsAConfigurationError(t *testing.T) {
	ws := workspace(t, passing)
	needs := strings.Replace(contractYAML, "package: demo\n", "package: demo\nrequires: [specs]\n", 1)
	install(t, ws, needs)

	for _, args := range [][]string{{"validate"}, {"plan"}, {"run"}, {"produce", "x"}} {
		if code, _, stderr := produce(ws, &writingAgent{}, args...); code != 2 || !strings.Contains(stderr, "package demo requires package specs") {
			t.Errorf("%v: code=%d stderr=%q, want exit 2 naming the missing package", args, code, stderr)
		}
	}
}

func TestPlanAndStepShowTheToolsThatGuidanceNeeds(t *testing.T) {
	ws := workspace(t, passing)
	install(t, ws, strings.Replace(contractYAML, "  writer:\n    type: skill\n", "  writer:\n    type: skill\n    tools: [\"Bash(go *)\"]\n", 1))

	if _, stdout, _ := run(ws, nil, "plan"); !strings.Contains(stdout, "  needs tools Bash(go *)\n") {
		t.Errorf("plan = %q, want the tools of outer/specify", stdout)
	}
	if _, stdout, _ := run(ws, nil, "step", "--loop", "outer", "--step", "specify"); !strings.Contains(stdout, "tools the agent needs: Bash(go *)\n") {
		t.Errorf("step = %q, want the tools in the brief", stdout)
	}
}

// commit makes the workspace a git repository with one commit of its files.
func commit(t *testing.T, ws string) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	for _, args := range [][]string{
		{"init", "--quiet"},
		{"add", "."},
		{"-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "--quiet", "-m", "start"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = ws
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
	cmd := exec.Command("git", "rev-parse", "HEAD")
	cmd.Dir = ws
	head, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(head))
}

type recordedOrigin struct {
	Origin struct {
		Commit string `json:"commit"`
		Dirty  bool   `json:"dirty"`
		Lock   string `json:"lock"`
		Engine string `json:"engine"`
	} `json:"origin"`
}

func TestProduceRecordsWhatTheRunStartedFrom(t *testing.T) {
	ws := workspace(t, passing)
	head := commit(t, ws)
	// The records of earlier runs and approvals are not changes of the work.
	if err := os.MkdirAll(filepath.Join(ws, ".factory", "approvals"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ws, ".factory", "approvals", "old.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := produce(ws, &writingAgent{}, "produce", "Customers can cancel an order.", "--json")

	var run recordedOrigin
	if err := json.Unmarshal([]byte(stdout), &run); code != 0 || err != nil {
		t.Fatalf("code=%d err=%v stdout=%q stderr=%q", code, err, stdout, stderr)
	}
	lock, _ := os.ReadFile(filepath.Join(ws, "apm.lock.yaml"))
	if want := fmt.Sprintf("sha256:%x", sha256.Sum256(lock)); run.Origin.Lock != want {
		t.Errorf("lock = %q, want %q", run.Origin.Lock, want)
	}
	if run.Origin.Commit != head || run.Origin.Dirty || run.Origin.Engine == "" {
		t.Errorf("origin = %+v, want commit %s, not dirty, and the version of the engine", run.Origin, head)
	}
}

func TestProduceRefusesAWorkspaceWithChangesThatAreNotCommitted(t *testing.T) {
	ws := workspace(t, passing)
	commit(t, ws)
	if err := os.WriteFile(filepath.Join(ws, "specs", "a.md"), []byte("# A, changed by hand\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	worker := &writingAgent{}

	code, _, stderr := produce(ws, worker, "produce", "Customers can cancel an order.")

	if code != 2 || !strings.Contains(stderr, "specs/a.md") || !strings.Contains(stderr, "--allow-dirty") {
		t.Errorf("code=%d stderr=%q; want a refusal that names the file and the flag", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(ws, ".factory", "runs")); err == nil || worker.sessions != 0 {
		t.Errorf("a run was started: %d session(s)", worker.sessions)
	}

	code, stdout, stderr := produce(ws, worker, "produce", "Customers can cancel an order.", "--allow-dirty", "--json")

	var run recordedOrigin
	if err := json.Unmarshal([]byte(stdout), &run); code != 0 || err != nil || !run.Origin.Dirty {
		t.Errorf("with --allow-dirty: code=%d err=%v origin=%+v stderr=%q; want a run that records the changes", code, err, run.Origin, stderr)
	}
}

func TestProduceRunsInAWorkspaceThatIsNotInARepository(t *testing.T) {
	ws := workspace(t, passing)

	code, stdout, stderr := produce(ws, &writingAgent{}, "produce", "Customers can cancel an order.", "--json")

	var run recordedOrigin
	if err := json.Unmarshal([]byte(stdout), &run); code != 0 || err != nil || run.Origin.Commit != "" || run.Origin.Lock == "" {
		t.Errorf("code=%d err=%v origin=%+v stderr=%q; want a run without a commit", code, err, run.Origin, stderr)
	}
}

func TestStatsSumsUpTheRunsOfTheWorkspace(t *testing.T) {
	ws := workspace(t, passing)
	if code, stdout, _ := produce(ws, nil, "stats"); code != 0 || !strings.Contains(stdout, "no runs") {
		t.Errorf("without runs: code=%d stdout=%q", code, stdout)
	}
	for range 2 {
		if code, _, stderr := produce(ws, &writingAgent{}, "produce", "Customers can cancel an order."); code != 0 {
			t.Fatalf("code=%d stderr=%q", code, stderr)
		}
	}

	code, stdout, _ := produce(ws, nil, "stats")

	for _, want := range []string{"2 run(s): 2 completed", "$0.50 in 2 agent session(s), $0.25 for each completed run", "outer/specify", "demo/format"} {
		if code != 0 || !strings.Contains(stdout, want) {
			t.Errorf("code=%d, stdout lacks %q:\n%s", code, want, stdout)
		}
	}

	code, stdout, _ = produce(ws, nil, "stats", "--json")

	var summary struct {
		Runs int `json:"runs"`
	}
	if err := json.Unmarshal([]byte(stdout), &summary); code != 0 || err != nil || summary.Runs != 2 {
		t.Errorf("--json: code=%d err=%v summary=%+v", code, err, summary)
	}
}

func TestSummaryPrintsTheLatestRun(t *testing.T) {
	ws := workspace(t, passing)
	produce(ws, &writingAgent{}, "produce", "Customers can cancel an order.")

	code, stdout, stderr := produce(ws, nil, "summary")

	if code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	for _, want := range []string{"## Request\n\nCustomers can cancel an order.", "## What changed", "## Checks"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("summary lacks %q:\n%s", want, stdout)
		}
	}
}

func TestProduceTakesAnIntentThatIsAPathOrAText(t *testing.T) {
	ws := workspace(t, passing)
	if err := os.MkdirAll(filepath.Join(ws, "intents", "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ws, "intents", "a", "intent.md"), []byte("# Cancel an order\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, value := range []string{"intents/a/intent.md", "Customers can cancel an order."} {
		code, stdout, stderr := produce(ws, &writingAgent{}, "produce", "--intent", value, "--allow-dirty")
		if code != 0 {
			t.Fatalf("--intent %q: code=%d stdout=%q stderr=%q", value, code, stdout, stderr)
		}
	}

	runs, err := journal.All(ws)
	if err != nil || len(runs) != 2 {
		t.Fatalf("runs %v, err %v; want two", runs, err)
	}
	files := []string{runs[0].RequestFile, runs[1].RequestFile}
	slices.Sort(files)
	if files[0] != "" || files[1] != "intents/a/intent.md" {
		t.Errorf("request files %q, want one empty and one intents/a/intent.md", files)
	}
	for _, r := range runs {
		if r.Status != journal.Completed {
			t.Errorf("run %s is %s", r.ID, r.Status)
		}
	}
}

func TestProduceRefusesAnIntentBesideARequest(t *testing.T) {
	ws := workspace(t, passing)

	for _, args := range [][]string{
		{"produce", "--intent", "x", "y"},
		{"produce", "--intent", "x", "--request-file", "f"},
		{"produce", "--intent", "x", "--resume", "latest"},
	} {
		code, _, stderr := produce(ws, &writingAgent{}, args...)
		if code != 2 || !strings.Contains(stderr, "--intent takes the place of the request: give one of them") {
			t.Errorf("%v: code=%d stderr=%q", args, code, stderr)
		}
	}
}

// command executes one command that needs no backend.
func command(ws string, args ...string) (code int, stdout, stderr string) {
	return produce(ws, nil, args...)
}

func TestProduceRecordsWhoStartedAndContinuedTheRun(t *testing.T) {
	ws := workspace(t, passing)

	code, _, stderr := produce(ws, &writingAgent{}, "produce", "Customers can cancel an order.", "--until", "outer/specify", "--by", "ana")
	if code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	code, _, stderr = produce(ws, &writingAgent{}, "produce", "--resume", "latest", "--by", "ben")
	if code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}

	rec, err := journal.Latest(ws)
	if err != nil {
		t.Fatal(err)
	}
	if len(rec.Acts) != 2 || rec.Acts[0].What != journal.ActStarted || rec.Acts[0].By != "ana" || rec.Acts[1].What != journal.ActContinued || rec.Acts[1].By != "ben" {
		t.Errorf("acts = %+v, want the start of ana and the continuation of ben", rec.Acts)
	}
}

func TestStopAsksTheLatestRunToStop(t *testing.T) {
	ws := workspace(t, passing)
	if code, _, stderr := produce(ws, &writingAgent{}, "produce", "Customers can cancel an order.", "--until", "outer/specify"); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	rec, err := journal.Latest(ws)
	if err != nil {
		t.Fatal(err)
	}
	// The run of another program is at work.
	rec.Status = journal.Running
	if err := rec.Save(); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := command(ws, "stop", "--by", "ana")

	if code != 0 || !strings.Contains(stdout, "was asked by ana to stop after its current step") || !strings.Contains(stdout, "factory produce --resume "+rec.ID) {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	req, err := rec.StopRequested()
	if err != nil || req == nil || req.By != "ana" || req.Now {
		t.Fatalf("request = %+v, %v: want the request of ana to stop after the step", req, err)
	}

	if code, stdout, _ = command(ws, "stop", rec.ID, "--now", "--by", "ana"); code != 0 || !strings.Contains(stdout, "to stop now") {
		t.Fatalf("code=%d stdout=%q", code, stdout)
	}
	if req, _ = rec.StopRequested(); req == nil || !req.Now {
		t.Errorf("request = %+v, want the request to stop now", req)
	}
}

func TestStopRefusesARunThatIsNotAtWork(t *testing.T) {
	ws := workspace(t, passing)
	if code, _, stderr := produce(ws, &writingAgent{}, "produce", "Customers can cancel an order."); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}

	code, stdout, stderr := command(ws, "stop")

	if code != 2 || stdout != "" || !strings.Contains(stderr, "is not at work: it is completed") {
		t.Errorf("code=%d stdout=%q stderr=%q, want a configuration error that says the run is completed", code, stdout, stderr)
	}
}

// callingAgent reports two tool calls and then does the work.
type callingAgent struct{ writingAgent }

func (c *callingAgent) Run(ctx context.Context, task agent.Task) (agent.Result, error) {
	task.OnCall(agent.Call{ID: "t1", Tool: "Read", Detail: "specs/a.md", Output: "# A\nsecond row"})
	task.OnCall(agent.Call{ID: "t2", Tool: "Bash", Detail: "go install x", Output: "denied", Failed: true})
	result, err := c.writingAgent.Run(ctx, task)
	result.Refused = []string{"t2"}
	return result, err
}

func TestConsolePrintsTheToolCallsOfTheNewestSession(t *testing.T) {
	ws := workspace(t, passing)
	if code, _, stderr := produce(ws, &callingAgent{}, "produce", "Customers can cancel an order."); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}

	code, stdout, stderr := command(ws, "console")

	if code != 0 || stderr != "" {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	for _, want := range []string{"attempt 1 at outer/specify (ended)", "Read   specs/a.md", "Bash   go install x  (refused)"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout = %q, want %q in it", stdout, want)
		}
	}
	if strings.Contains(stdout, "second row") {
		t.Errorf("stdout = %q, want no output without --output", stdout)
	}

	_, stdout, _ = command(ws, "console", "--attempt", "1", "--output")
	if !strings.Contains(stdout, "    # A\n    second row\n") {
		t.Errorf("stdout = %q, want the output of the first call", stdout)
	}

	_, stdout, _ = command(ws, "console", "--json")
	var got struct {
		Kept  bool                  `json:"kept"`
		Lines []journal.ConsoleLine `json:"lines"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil || !got.Kept || len(got.Lines) != 2 || !got.Lines[1].Refused {
		t.Errorf("json = %q, %v: want the two lines", stdout, err)
	}
}

// atWork makes the newest run of ws look like the run of another program
// whose first session is at work, and returns its record.
func atWork(t *testing.T, ws string) *journal.Run {
	t.Helper()
	rec, err := journal.Latest(ws)
	if err != nil {
		t.Fatal(err)
	}
	working := rec.Attempts[0]
	working.Agent, working.Gate = nil, nil
	rec.Status, rec.Working = journal.Running, &working
	if err := rec.Save(); err != nil {
		t.Fatal(err)
	}
	return rec
}

func TestPromptAsksTheSessionThatRuns(t *testing.T) {
	ws := workspace(t, passing)
	if code, _, stderr := produce(ws, &writingAgent{}, "produce", "Customers can cancel an order.", "--until", "outer/specify"); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	rec := atWork(t, ws)

	code, stdout, stderr := command(ws, "prompt", "Explain what", "you did so far", "--by", "ana")

	if code != 0 || !strings.Contains(stdout, "attempt 1: the session was asked to take the prompt of ana") || !strings.Contains(stdout, "factory console "+rec.ID+" --attempt 1") {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	asked, err := rec.PromptRequests(rec.Working.Dir)
	if err != nil || len(asked) != 1 || asked[0].By != "ana" || asked[0].Text != "Explain what you did so far" {
		t.Fatalf("requests = %+v, %v: want the prompt of ana", asked, err)
	}

	if code, _, stderr = command(ws, "prompt", "Hello", "--run", rec.ID, "--attempt", "9"); code != 2 || !strings.Contains(stderr, "attempt 9") {
		t.Errorf("code=%d stderr=%q, want a configuration error for an attempt whose session does not run", code, stderr)
	}
	if code, _, stderr = command(ws, "prompt", "  "); code != 2 || !strings.Contains(stderr, "The prompt has no text.") {
		t.Errorf("code=%d stderr=%q, want a configuration error for a prompt without a text", code, stderr)
	}
}

func TestPromptRefusesARunThatIsNotAtWork(t *testing.T) {
	ws := workspace(t, passing)
	if code, _, stderr := produce(ws, &writingAgent{}, "produce", "Customers can cancel an order."); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}

	code, stdout, stderr := command(ws, "prompt", "Hello")

	if code != 2 || stdout != "" || !strings.Contains(stderr, "is not at work: it is completed") {
		t.Errorf("code=%d stdout=%q stderr=%q, want a configuration error that says the run is completed", code, stdout, stderr)
	}
}

func TestConsolePrintsAPromptUnderTheNameOfThePersonAndTheAnswer(t *testing.T) {
	ws := workspace(t, passing)
	if code, _, stderr := produce(ws, &writingAgent{}, "produce", "Customers can cancel an order."); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	rec, err := journal.Latest(ws)
	if err != nil {
		t.Fatal(err)
	}
	if err := rec.WriteConsole(rec.Attempts[0].Dir, []journal.ConsoleLine{
		{N: 1, Tool: "Read", Detail: "specs/a.md"},
		{N: 2, Kind: journal.LinePrompt, By: "ana", Detail: "Explain what you did so far"},
		{N: 3, Kind: journal.LineAnswer, Detail: "So far I read the spec.", Output: "So far I read the spec.\nI changed no file."},
		{N: 4, Kind: journal.LinePrompt, By: "ben", Detail: "One more thing", Failed: true},
	}); err != nil {
		t.Fatal(err)
	}

	_, stdout, _ := command(ws, "console", "--attempt", "1", "--output")

	for _, want := range []string{"ana ›  Explain what you did so far\n", "agent  So far I read the spec.\n    So far I read the spec.\n    I changed no file.\n", "ben ›  One more thing  (the session ended before it took this prompt)"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout = %q, want %q in it", stdout, want)
		}
	}
}

func TestConsoleSaysWhenAnAttemptHasNone(t *testing.T) {
	ws := workspace(t, passing)
	if code, _, stderr := produce(ws, &writingAgent{}, "produce", "Customers can cancel an order."); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	rec, err := journal.Latest(ws)
	if err != nil {
		t.Fatal(err)
	}
	last := rec.Attempts[len(rec.Attempts)-1]

	code, stdout, _ := command(ws, "console", "--attempt", fmt.Sprint(last.Seq))

	if code != 0 || !strings.Contains(stdout, "has no console") {
		t.Errorf("code=%d stdout=%q, want that the attempt has no console", code, stdout)
	}
	if code, _, stderr := command(ws, "console", "--attempt", "99"); code != 2 || !strings.Contains(stderr, "has no attempt 99") {
		t.Errorf("code=%d stderr=%q, want a configuration error for an attempt that is not there", code, stderr)
	}
}
