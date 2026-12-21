package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ownRun starts a run with a run workspace in the home workspace and
// returns its run workspace and its id.
func ownRun(t *testing.T, ws string, worker *writingAgent, wantCode int, args ...string) (dir, id string) {
	t.Helper()
	folder := t.TempDir()
	args = append([]string{"produce", "Customers can cancel an order.", "--run-workspace", "--runs-folder", folder}, args...)
	code, stdout, stderr := produce(ws, worker, args...)
	if code != wantCode {
		t.Fatalf("code=%d, want %d; stdout=%q stderr=%q", code, wantCode, stdout, stderr)
	}
	owns := runWorkspaces(t, folder)
	if len(owns) != 1 {
		t.Fatalf("%d run workspaces, want one", len(owns))
	}
	return owns[0], filepath.Base(owns[0])
}

func TestStatusAllListsTheRunsOfTheHomeWorkspaceAndItsRunWorkspaces(t *testing.T) {
	ws := homeWorkspace(t, nil)
	if code, _, stderr := produce(ws, &writingAgent{}, "produce", "Customers can change an order."); code != 0 {
		t.Fatalf("the run in the home workspace: %s", stderr)
	}
	_, id := ownRun(t, ws, &writingAgent{}, 0, "--until", "outer/specify")

	code, stdout, stderr := produce(ws, nil, "status", "--all")

	if code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	if len(lines) != 2 {
		t.Fatalf("%d lines, want one for each run:\n%s", len(lines), stdout)
	}
	if !strings.Contains(lines[0], id) || !strings.Contains(lines[0], "stopped") || !strings.Contains(lines[0], "run workspace") {
		t.Errorf("the first line is %q, want the newer run %s, stopped, with a run workspace", lines[0], id)
	}
	if !strings.Contains(lines[1], "completed") || strings.Contains(lines[1], "run workspace") {
		t.Errorf("the second line is %q, want the completed run of the home workspace", lines[1])
	}

	code, stdout, _ = produce(ws, nil, "status", "--all", "--json")
	var rows []struct {
		ID           string `json:"id"`
		Status       string `json:"status"`
		RunWorkspace bool   `json:"run_workspace"`
	}
	if err := json.Unmarshal([]byte(stdout), &rows); code != 0 || err != nil || len(rows) != 2 || rows[0].ID != id || !rows[0].RunWorkspace || rows[1].RunWorkspace {
		t.Errorf("--json: code=%d err=%v rows=%+v", code, err, rows)
	}
}

func TestStatusFindsARunOfARunWorkspaceByItsId(t *testing.T) {
	ws := homeWorkspace(t, nil)
	_, id := ownRun(t, ws, &writingAgent{}, 0, "--until", "outer/specify")

	code, stdout, stderr := produce(ws, nil, "status", id)

	if code != 0 || !strings.Contains(stdout, id) || !strings.Contains(stdout, "stopped") {
		t.Errorf("code=%d stdout=%q stderr=%q; want the status of the run of the run workspace", code, stdout, stderr)
	}
	// Without an id it is the newest run, wherever it works.
	if code, stdout, _ := produce(ws, nil, "status"); code != 0 || !strings.Contains(stdout, id) {
		t.Errorf("the newest run: code=%d stdout=%q", code, stdout)
	}
}

func TestResumeContinuesARunInItsRunWorkspace(t *testing.T) {
	ws := homeWorkspace(t, nil)
	worker := &writingAgent{}
	dir, id := ownRun(t, ws, worker, 0, "--until", "outer/specify")

	code, stdout, stderr := produce(ws, worker, "produce", "--resume", id)

	if code != 0 || !strings.Contains(stdout, ": completed") {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if _, err := os.Stat(filepath.Join(ws, ".factory", "runs")); err == nil {
		t.Error("the home workspace holds a record")
	}
	if _, err := os.Stat(filepath.Join(ws, "specs", "b.md")); err == nil {
		t.Error("the continued run worked in the home workspace")
	}
	if code, stdout, _ := produce(dir, nil, "status", id); code != 0 || !strings.Contains(stdout, "completed") {
		t.Errorf("the record in the run workspace: code=%d stdout=%q", code, stdout)
	}
}

func TestAnIdThatNoRunHasIsAConfigurationError(t *testing.T) {
	ws := homeWorkspace(t, nil)
	ownRun(t, ws, &writingAgent{}, 0)

	code, _, stderr := produce(ws, nil, "status", "20200101-000000-ffff")

	if code != 2 || !strings.Contains(stderr, "20200101-000000-ffff") {
		t.Errorf("code=%d stderr=%q; want a configuration error that names the id", code, stderr)
	}
}

func TestWaitingListsTheRunsOfRunWorkspaces(t *testing.T) {
	ws := workspace(t, passing)
	install(t, ws, withSignOff)
	writeFile(t, ws, ".gitignore", "apm_modules/\n.factory/\n")
	commit(t, ws)
	worker := &writingAgent{}
	_, id := ownRun(t, ws, worker, 3)

	code, stdout, stderr := produce(ws, nil, "waiting")
	if code != 0 || !strings.Contains(stdout, id) || !strings.Contains(stdout, "outer/review") {
		t.Fatalf("waiting: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	// The approval is given in the home workspace, for the run that waits
	// in its run workspace.
	code, stdout, stderr = produce(ws, nil, "approve", "--by", "ana")
	if code != 0 || !strings.Contains(stdout, "approved demo/sign") || !strings.Contains(stdout, id) {
		t.Fatalf("approve: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	code, stdout, stderr = produce(ws, worker, "produce", "--resume", id)
	if code != 0 || !strings.Contains(stdout, ": completed") {
		t.Errorf("the approved run: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if code, stdout, _ := produce(ws, nil, "decisions"); code != 0 || !strings.Contains(stdout, "ana") {
		t.Errorf("the decisions of the home workspace: code=%d stdout=%q", code, stdout)
	}
}

func TestCostsCountTheRunsOfRunWorkspaces(t *testing.T) {
	ws := homeWorkspace(t, nil)
	if code, _, stderr := produce(ws, &writingAgent{}, "produce", "Customers can change an order."); code != 0 {
		t.Fatalf("the run in the home workspace: %s", stderr)
	}
	ownRun(t, ws, &writingAgent{}, 0)

	code, stdout, stderr := produce(ws, nil, "costs", "--json")

	var costs struct {
		CostUSD float64 `json:"cost_usd"`
		Runs    []any   `json:"runs"`
	}
	if err := json.Unmarshal([]byte(stdout), &costs); code != 0 || err != nil || costs.CostUSD != 0.5 || len(costs.Runs) != 2 {
		t.Errorf("code=%d err=%v costs=%+v stderr=%q; want 0.5 for two runs", code, err, costs, stderr)
	}
	if code, stdout, _ := produce(ws, nil, "stats"); code != 0 || !strings.Contains(stdout, "2") {
		t.Errorf("stats: code=%d stdout=%q", code, stdout)
	}
}
