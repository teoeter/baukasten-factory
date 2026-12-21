package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const toolsAndALimit = "apiVersion: factory-runner/v1alpha1\nkind: Runner\nbudget_usd: 5\ndefaults:\n  tools: [Read, Edit, Write]\n"

// repository commits the workspace and gives the repository the identity
// that a commit of the factory needs.
func repository(t *testing.T, ws string) {
	t.Helper()
	commit(t, ws)
	git(t, ws, "config", "user.name", "test")
	git(t, ws, "config", "user.email", "test@example.com")
	git(t, ws, "config", "commit.gpgsign", "false")
}

func TestCostsPrintsWhatTheRunsSpentEachAgainstItsLimit(t *testing.T) {
	ws := workspace(t, passing)
	if code, stdout, _ := command(ws, "costs"); code != 0 || !strings.Contains(stdout, "no run was recorded") {
		t.Errorf("code=%d stdout=%q, want a workspace without runs to say so", code, stdout)
	}
	if err := os.WriteFile(filepath.Join(ws, "runner.yaml"), []byte(toolsAndALimit), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, stderr := produce(ws, &writingAgent{}, "produce", "Customers can cancel an order."); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}

	code, stdout, stderr := command(ws, "costs")
	if code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	for _, want := range []string{"$0.25 spent in 1 run(s) and 1 agent session(s)", "$0.25 of $5.00, 1 agent session(s), completed", "Customers can cancel an order."} {
		if !strings.Contains(stdout, want) {
			t.Errorf("costs lacks %q:\n%s", want, stdout)
		}
	}

	_, stdout, _ = command(ws, "costs", "--json")
	var got struct {
		CostUSD  float64 `json:"cost_usd"`
		Sessions int     `json:"sessions"`
		Runs     []struct {
			Run      string  `json:"run"`
			LimitUSD float64 `json:"limit_usd"`
			Status   string  `json:"status"`
		} `json:"runs"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("%v\n%s", err, stdout)
	}
	if got.CostUSD != 0.25 || got.Sessions != 1 || len(got.Runs) != 1 || got.Runs[0].LimitUSD != 5 || got.Runs[0].Status != "completed" {
		t.Errorf("costs --json = %+v", got)
	}
}

func TestLimitsPrintsTheLimitsOfTheSettingsInForce(t *testing.T) {
	ws := workspace(t, passing)
	if code, stdout, _ := command(ws, "limits"); code != 0 || !strings.Contains(stdout, "one run:            no limit") || !strings.Contains(stdout, "no runner.yaml") {
		t.Errorf("code=%d stdout=%q, want no limit without runner settings", code, stdout)
	}
	if err := os.WriteFile(filepath.Join(ws, "runner.yaml"), []byte(toolsAndALimit), 0o644); err != nil {
		t.Fatal(err)
	}
	code, stdout, _ := command(ws, "limits")
	for _, want := range []string{"one run:            $5.00", "more for each task: nothing", "one agent session:  no limit", "runner.yaml of the workspace"} {
		if code != 0 || !strings.Contains(stdout, want) {
			t.Errorf("code=%d, limits lacks %q:\n%s", code, want, stdout)
		}
	}
}

func TestLimitsWritesTheCostLimitsAndCommitsTheRunnerSettingsAlone(t *testing.T) {
	// The gate of the first step fails, so its work is done again.
	ws := workspace(t, failing)
	install(t, ws, formatAtSpecify)
	if err := os.WriteFile(filepath.Join(ws, "runner.yaml"), []byte(toolsAndALimit), 0o644); err != nil {
		t.Fatal(err)
	}
	repository(t, ws)

	code, stdout, stderr := command(ws, "limits", "--run", "0.3", "--session", "2", "--by", "ana")
	if code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	for _, want := range []string{"one run:            $0.30", "one agent session:  $2.00", "wrote runner.yaml and committed it alone as "} {
		if !strings.Contains(stdout, want) {
			t.Errorf("limits lacks %q:\n%s", want, stdout)
		}
	}
	// The new limits, and the tools as they were.
	src, err := os.ReadFile(filepath.Join(ws, "runner.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "apiVersion: factory-runner/v1alpha1\nkind: Runner\nbudget_usd: 0.3\ndefaults:\n  budget_usd: 2\n  tools: [Read, Edit, Write]\n"; string(src) != want {
		t.Errorf("runner.yaml is\n%s\nwant\n%s", src, want)
	}
	if who := git(t, ws, "log", "-1", "--format=%an: %s"); who != "ana: Set the cost limits of the factory" {
		t.Errorf("the commit is %q", who)
	}
	if files := git(t, ws, "show", "--name-only", "--format=", "HEAD"); files != "runner.yaml" {
		t.Errorf("the commit holds %q, want runner.yaml alone", files)
	}

	// The workspace has no change that is not committed, so a run starts.
	// It stops at the new limit: two sessions spent it, and the work that
	// the gate sends back gets no third one.
	worker := &writingAgent{}
	code, _, stderr = produce(ws, worker, "produce", "Customers can cancel an order.")
	_, status, _ := command(ws, "status")
	if code == 0 || worker.sessions != 2 || !strings.Contains(status, "failed") || !strings.Contains(stderr+status, "budget") {
		t.Errorf("code=%d stderr=%q, want the run to fail at its cost limit:\n%s", code, stderr, status)
	}
	if strings.Contains(stderr, "not committed") {
		t.Errorf("the run was refused for changes that are not committed: %q", stderr)
	}
}

func TestLimitsStartFromTheSettingsOfTheFactoryPackage(t *testing.T) {
	ws := workspace(t, passing)
	dir := asPackage(t, ws)
	if err := os.WriteFile(filepath.Join(dir, "runner.yaml"), []byte(toolsAndALimit), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, stdout, _ := command(ws, "limits"); !strings.Contains(stdout, "runner.yaml of the package of the factory") {
		t.Errorf("limits does not say that the package ships the settings:\n%s", stdout)
	}

	if code, _, stderr := command(ws, "limits", "--run", "9"); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	src, err := os.ReadFile(filepath.Join(ws, "runner.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.Replace(toolsAndALimit, "budget_usd: 5", "budget_usd: 9", 1); string(src) != want {
		t.Errorf("runner.yaml of the workspace is\n%s\nwant the settings of the package with the new limit\n%s", src, want)
	}
	if kept, _ := os.ReadFile(filepath.Join(dir, "runner.yaml")); string(kept) != toolsAndALimit {
		t.Error("the settings of the package changed")
	}
}

func TestLimitsWritesNothingForAValueThatIsNotValidOrOverSettingsThatAreNotCommitted(t *testing.T) {
	ws := workspace(t, passing)
	if err := os.WriteFile(filepath.Join(ws, "runner.yaml"), []byte(toolsAndALimit), 0o644); err != nil {
		t.Fatal(err)
	}
	repository(t, ws)
	head := git(t, ws, "rev-parse", "HEAD")

	if code, _, stderr := command(ws, "limits", "--run", "-1"); code != 2 || !strings.Contains(stderr, "The limit of one run must not be below zero") {
		t.Errorf("code=%d stderr=%q, want exit 2 naming the limit of one run", code, stderr)
	}
	if code, _, stderr := command(ws, "limits", "--run", "0", "--task", "8"); code != 2 || !strings.Contains(stderr, "What each task adds needs a limit of one run") {
		t.Errorf("code=%d stderr=%q, want exit 2 naming what each task adds", code, stderr)
	}

	edited := strings.Replace(toolsAndALimit, "Write", "Glob", 1)
	if err := os.WriteFile(filepath.Join(ws, "runner.yaml"), []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, stderr := command(ws, "limits", "--run", "9"); code != 2 || !strings.Contains(stderr, "runner.yaml has changes that are not committed") {
		t.Errorf("code=%d stderr=%q, want exit 2 for settings that are not committed", code, stderr)
	}
	if src, _ := os.ReadFile(filepath.Join(ws, "runner.yaml")); string(src) != edited || git(t, ws, "rev-parse", "HEAD") != head {
		t.Error("the runner settings or the history changed")
	}
}
