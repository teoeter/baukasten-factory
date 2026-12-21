package server

import (
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/api/internal/fixture"
	"github.com/teoeter/baukasten-factory/api/internal/view"
	"github.com/teoeter/baukasten-factory/core/journal"
)

// git runs version control in a workspace and gives what it prints.
func git(t *testing.T, ws string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = ws
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimRight(string(out), "\n")
}

// inRepository is the workspace of the inbox, whose repository has the
// identity that a commit needs.
func inRepository(t *testing.T) string {
	t.Helper()
	ws := fixture.Inbox(t)
	git(t, ws, "config", "user.name", "service")
	git(t, ws, "config", "user.email", "service@example.com")
	git(t, ws, "config", "commit.gpgsign", "false")
	return ws
}

func settingsOf(t *testing.T, ws string) string {
	t.Helper()
	src, err := os.ReadFile(filepath.Join(ws, "runner.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return string(src)
}

func TestCostsGivesWhatEveryRunSpentAndMarksTheRunAtItsLimit(t *testing.T) {
	ts := serve(t, fixture.Inbox(t))

	var costs view.Costs
	if res := get(t, ts, "/api/v1/costs", &costs); res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	if costs.CostUSD != 12.79 || costs.Sessions != 22 || costs.AtLimit != 1 || len(costs.Runs) != 5 {
		t.Fatalf("the costs are %v in %d sessions, %d at their limit, %d runs", costs.CostUSD, costs.Sessions, costs.AtLimit, len(costs.Runs))
	}
	if costs.Runs[0].ID != fixture.ApprovalRunID {
		t.Errorf("the first run is %s, want the newest", costs.Runs[0].ID)
	}
	for _, run := range costs.Runs {
		if run.LimitUSD != 10 {
			t.Errorf("%s has the limit %v, want 10", run.ID, run.LimitUSD)
		}
		switch run.ID {
		case fixture.LimitRunID:
			if run.CostUSD != 10 || run.Wait != view.WaitBudget || run.Step != "verify" {
				t.Errorf("the run at its limit: %+v", run)
			}
		case fixture.LeftRunID:
			// A person left it: it failed, and it waits for nobody.
			if run.Wait != "" || run.Status != journal.Failed {
				t.Errorf("the run that was left: %+v", run)
			}
		case fixture.DoneRunID:
			if run.Step != "" || run.Wait != "" {
				t.Errorf("the run that completed: %+v", run)
			}
		}
	}

	// A workspace without a run has no costs.
	var none view.Costs
	get(t, serve(t, fixture.Empty(t)), "/api/v1/costs", &none)
	if none.CostUSD != 0 || none.Runs == nil || len(none.Runs) != 0 {
		t.Errorf("the costs of a workspace without runs: %+v", none)
	}
}

func TestTheLimitsAreSavedAndCommittedAloneWithThePersonAsAuthor(t *testing.T) {
	ws := inRepository(t)
	ts := serve(t, ws)
	var before view.Limits
	get(t, ts, "/api/v1/limits", &before)
	if before.RunUSD != 10 || before.TaskUSD != 8 || before.SessionUSD != 0 || before.From != "workspace" {
		t.Fatalf("the limits of the fixture: %+v", before)
	}
	// The work of the runs is not committed, and stays so.
	changed := git(t, ws, "status", "--porcelain")

	var saved SavedLimits
	res := send(t, ts, "PUT", "/api/v1/limits", "ana", `{"run_usd":15,"task_usd":8,"session_usd":2}`, &saved)

	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	if saved.RunUSD != 15 || saved.TaskUSD != 8 || saved.SessionUSD != 2 || saved.Commit == "" || saved.Commit != git(t, ws, "rev-parse", "HEAD") {
		t.Errorf("saved %+v, want the new limits and the newest commit", saved)
	}
	if who := git(t, ws, "log", "-1", "--format=%an|%cn|%s"); who != "ana|service|Set the cost limits of the factory" {
		t.Errorf("the commit is %q", who)
	}
	if files := git(t, ws, "show", "--name-only", "--format=", "HEAD"); files != "runner.yaml" {
		t.Errorf("the commit holds %q, want runner.yaml alone", files)
	}
	if now := git(t, ws, "status", "--porcelain"); now != changed {
		t.Errorf("the changes of the workspace are\n%s\nwant them as before\n%s", now, changed)
	}
	// Every other setting stays.
	if src := settingsOf(t, ws); !strings.Contains(src, "max_attempts: 3") || !strings.Contains(src, "budget_usd: 15") {
		t.Errorf("the runner settings are\n%s", src)
	}
	// The limit holds for the runs at once.
	var costs view.Costs
	get(t, ts, "/api/v1/costs", &costs)
	for _, run := range costs.Runs {
		if run.LimitUSD != 15 {
			t.Errorf("%s has the limit %v, want 15", run.ID, run.LimitUSD)
		}
	}
}

func TestAHigherLimitLetsARunThatStoppedAtItGoOn(t *testing.T) {
	ws := inRepository(t)
	ts, manager, worker := serveRuns(t, ws)

	if res := send(t, ts, "PUT", "/api/v1/limits", "ana", `{"run_usd":15,"task_usd":8,"session_usd":0}`, nil); res.StatusCode != http.StatusOK {
		t.Fatalf("save the limits: status %d", res.StatusCode)
	}
	if res := post(t, ts, "/api/v1/runs/"+fixture.LimitRunID+"/continue", "ana", "", nil); res.StatusCode != http.StatusAccepted {
		t.Fatalf("continue the run: status %d", res.StatusCode)
	}
	manager.Wait()

	var run view.Run
	get(t, ts, "/api/v1/runs/"+fixture.LimitRunID, &run)
	if run.Reason == journal.ReasonBudget || worker.Sessions() == 0 {
		t.Fatalf("run %s (%s, %s) after %d new session(s): want the run to go on at the step it stopped at", run.Status, run.Reason, run.Message, worker.Sessions())
	}
	if run.LimitUSD != 15 || !strings.HasSuffix(acts(run), "continued ana") {
		t.Errorf("the limit is %v and the acts are %q, want 15 and a continuation by ana", run.LimitUSD, acts(run))
	}
	for _, step := range run.Steps {
		if step.Step == "verify" && step.State != view.StatePassed {
			t.Errorf("verify is %s, want the step that the run stopped at to pass", step.State)
		}
	}
}

func TestLimitsThatAreNotValidAreNotWritten(t *testing.T) {
	ws := inRepository(t)
	ts := serve(t, ws)
	before, head := settingsOf(t, ws), git(t, ws, "rev-parse", "HEAD")

	var refusal Error
	res := send(t, ts, "PUT", "/api/v1/limits", "ana", `{"run_usd":-1,"task_usd":8,"session_usd":2}`, &refusal)
	if res.StatusCode != http.StatusUnprocessableEntity || refusal.Kind != KindNotValid || len(refusal.Errors) != 1 || !strings.Contains(refusal.Errors[0], "The limit of one run") {
		t.Errorf("status %d, %+v: want 422 that names the limit of one run", res.StatusCode, refusal)
	}
	refusal = Error{}
	res = send(t, ts, "PUT", "/api/v1/limits", "ana", `{"run_usd":0,"task_usd":8,"session_usd":0}`, &refusal)
	if res.StatusCode != http.StatusUnprocessableEntity || len(refusal.Errors) != 1 || !strings.Contains(refusal.Errors[0], "What each task adds") {
		t.Errorf("status %d, %+v: want 422 that names what each task adds", res.StatusCode, refusal)
	}
	if settingsOf(t, ws) != before || git(t, ws, "rev-parse", "HEAD") != head {
		t.Error("the runner settings or the history changed")
	}
}

func TestRunnerSettingsWithChangesThatAreNotCommittedAreNotWrittenOver(t *testing.T) {
	ws := inRepository(t)
	ts := serve(t, ws)
	edited := strings.Replace(settingsOf(t, ws), "max_attempts: 3", "max_attempts: 2", 1)
	if err := os.WriteFile(filepath.Join(ws, "runner.yaml"), []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	head := git(t, ws, "rev-parse", "HEAD")

	var refusal Error
	res := send(t, ts, "PUT", "/api/v1/limits", "ana", `{"run_usd":15,"task_usd":8,"session_usd":2}`, &refusal)

	if res.StatusCode != http.StatusConflict || refusal.Kind != KindConflict || !strings.Contains(refusal.Message, "runner.yaml has changes that are not committed") {
		t.Errorf("status %d, %+v: want a conflict that names runner.yaml", res.StatusCode, refusal)
	}
	if settingsOf(t, ws) != edited || git(t, ws, "rev-parse", "HEAD") != head {
		t.Error("the runner settings or the history changed")
	}
}

func TestTheLimitsAreNotSavedWithoutAPersonOrWhileARunIsAtWork(t *testing.T) {
	ws := inRepository(t)
	ts := serve(t, ws)
	before := settingsOf(t, ws)
	var refusal Error
	if res := send(t, ts, "PUT", "/api/v1/limits", "", `{"run_usd":15}`, &refusal); res.StatusCode != http.StatusUnauthorized || refusal.Kind != KindNoPerson {
		t.Errorf("without a person: status %d, %+v", res.StatusCode, refusal)
	}
	if settingsOf(t, ws) != before {
		t.Error("the runner settings changed")
	}

	// The record of a run of the fixture says that it is at work.
	busy := fixture.Workspace(t)
	refusal = Error{}
	res := send(t, serve(t, busy), "PUT", "/api/v1/limits", "ana", `{"run_usd":15}`, &refusal)
	if res.StatusCode != http.StatusConflict || !strings.Contains(refusal.Message, "is at work") {
		t.Errorf("while a run is at work: status %d, %+v", res.StatusCode, refusal)
	}
	if src := settingsOf(t, busy); !strings.Contains(src, "budget_usd: 10") {
		t.Errorf("the runner settings changed:\n%s", src)
	}
}

func TestACommitThatVersionControlRefusesLeavesTheLimitsAsTheyWere(t *testing.T) {
	ws := inRepository(t)
	ts := serve(t, ws)
	before := settingsOf(t, ws)
	hook := filepath.Join(ws, ".git", "hooks", "pre-commit")
	if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hook, []byte("#!/bin/sh\necho 'no commits today' >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	var refusal Error
	res := send(t, ts, "PUT", "/api/v1/limits", "ana", `{"run_usd":15,"task_usd":8}`, &refusal)

	if res.StatusCode != http.StatusBadGateway || refusal.Kind != KindToolFailed || !strings.Contains(refusal.Message, "no commits today") {
		t.Errorf("status %d, %+v: want 502 with what version control said", res.StatusCode, refusal)
	}
	if settingsOf(t, ws) != before {
		t.Error("the runner settings changed")
	}
}
