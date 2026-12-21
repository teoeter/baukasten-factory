package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/core/journal"
)

// homeWorkspace is a workspace under version control, as a project has it:
// git ignores the installed packages and the run store.
func homeWorkspace(t *testing.T, files map[string]string) string {
	t.Helper()
	ws := workspace(t, passing)
	writeFile(t, ws, ".gitignore", "apm_modules/\n.factory/\n")
	for name, content := range files {
		writeFile(t, ws, name, content)
	}
	commit(t, ws)
	return ws
}

func writeFile(t *testing.T, ws, name, content string) {
	t.Helper()
	path := filepath.Join(ws, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func worktreeCount(t *testing.T, ws string) int {
	t.Helper()
	return strings.Count(git(t, ws, "worktree", "list", "--porcelain")+"\n", "worktree ")
}

// runWorkspaces names the run workspaces below a folder: one for each run.
func runWorkspaces(t *testing.T, folder string) []string {
	t.Helper()
	entries, err := os.ReadDir(folder)
	if err != nil {
		t.Fatal(err)
	}
	var dirs []string
	for _, entry := range entries {
		dirs = append(dirs, filepath.Join(folder, entry.Name()))
	}
	return dirs
}

func TestProduceWithARunWorkspaceLeavesTheWorkspaceAsItWas(t *testing.T) {
	ws := homeWorkspace(t, nil)
	writeFile(t, ws, "specs/a.md", "# A, changed by the person\n")
	folder := t.TempDir()
	worker := &writingAgent{}

	code, stdout, stderr := produce(ws, worker, "produce", "Customers can cancel an order.", "--run-workspace", "--runs-folder", folder)

	if code != 0 || !strings.Contains(stdout, ": completed") {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	owns := runWorkspaces(t, folder)
	if len(owns) != 1 {
		t.Fatalf("%d run workspaces in %s, want one", len(owns), folder)
	}
	id := filepath.Base(owns[0])
	if !strings.Contains(stdout, "run workspace "+owns[0]) && !strings.Contains(stdout, "run workspace") {
		t.Errorf("stdout does not name the run workspace:\n%s", stdout)
	}
	if !strings.Contains(stdout, "factory workspaces remove "+id) {
		t.Errorf("stdout does not say how to remove the run workspace:\n%s", stdout)
	}
	if _, err := os.Stat(filepath.Join(owns[0], ".factory", "runs", id, "run.json")); err != nil {
		t.Errorf("the record of the run is not in its run workspace: %v", err)
	}
	if _, err := os.Stat(filepath.Join(ws, ".factory", "runs")); err == nil {
		t.Error("the home workspace holds a record")
	}
	if got := readFile(t, filepath.Join(ws, "specs", "a.md")); got != "# A, changed by the person\n" {
		t.Errorf("the home workspace lost the change of the person: %q", got)
	}
	if _, err := os.Stat(filepath.Join(ws, "specs", "b.md")); err == nil {
		t.Error("the agent wrote into the home workspace")
	}
	if got := readFile(t, filepath.Join(owns[0], "specs", "b.md")); got != "# B\n" {
		t.Errorf("the run workspace does not hold the work of the agent: %q", got)
	}
}

func TestProduceWithoutTheFlagMakesNoWorktree(t *testing.T) {
	ws := homeWorkspace(t, map[string]string{
		"runner.yaml": "apiVersion: factory-runner/v1alpha1\nkind: Runner\nmax_runs: 3\n",
	})

	code, stdout, stderr := produce(ws, &writingAgent{}, "produce", "Customers can cancel an order.", "--progress", "plain")

	if code != 0 || !strings.Contains(stdout, ": completed") {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if n := worktreeCount(t, ws); n != 1 {
		t.Errorf("the repository has %d worktrees, want only the checkout: a job of a pipeline pushes from it", n)
	}
	if entries, err := os.ReadDir(filepath.Join(ws, ".factory", "runs")); err != nil || len(entries) != 1 {
		t.Errorf("the record is not in the workspace the run was started in: %v, %v", entries, err)
	}
	if _, err := os.Stat(filepath.Join(ws, "specs", "b.md")); err != nil {
		t.Errorf("the run did not work in the workspace it was started in: %v", err)
	}
}

func TestProduceSaysWhenTheLimitIsReached(t *testing.T) {
	ws := homeWorkspace(t, nil)
	lock, err := journal.Acquire(ws, "20261218-090000-aaaa")
	if err != nil {
		t.Skip("this system has no lock that ends with its program")
	}
	defer lock.Release()
	folder := t.TempDir()
	worker := &writingAgent{}

	code, _, stderr := produce(ws, worker, "produce", "Customers can cancel an order.", "--run-workspace", "--runs-folder", folder)

	if code != 2 || !strings.Contains(stderr, "1 run is at work") || !strings.Contains(stderr, "limit of the runs at once is 1") {
		t.Errorf("code=%d stderr=%q; want a refusal that names the runs at work and the limit", code, stderr)
	}
	if owns := runWorkspaces(t, folder); len(owns) != 0 || worker.sessions != 0 {
		t.Errorf("%d run workspace(s) made and %d session(s) started", len(owns), worker.sessions)
	}
	if n := worktreeCount(t, ws); n != 1 {
		t.Errorf("the repository has %d worktrees, want only the checkout", n)
	}
}

func TestProduceRefusesASecondRunInTheWorkspace(t *testing.T) {
	ws := homeWorkspace(t, nil)
	lock, err := journal.Acquire(ws, "20261218-090000-aaaa")
	if err != nil {
		t.Skip("this system has no lock that ends with its program")
	}
	defer lock.Release()
	worker := &writingAgent{}

	code, _, stderr := produce(ws, worker, "produce", "Customers can cancel an order.")

	if code != 2 || !strings.Contains(stderr, "run 20261218-090000-aaaa is at work in this workspace") || !strings.Contains(stderr, "run workspace") {
		t.Errorf("code=%d stderr=%q; want a refusal that names the run at work and the run workspace", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(ws, ".factory", "runs")); err == nil || worker.sessions != 0 {
		t.Errorf("a run was recorded or started: %d session(s)", worker.sessions)
	}
}

func TestProduceWithARunWorkspaceTakesAnIntentThatIsNotCommitted(t *testing.T) {
	ws := homeWorkspace(t, nil)
	writeFile(t, ws, "intents/cancel.md", "# Intent: Cancel an order\n\nCustomers can cancel an order.\n")
	folder := t.TempDir()

	code, stdout, stderr := produce(ws, &writingAgent{}, "produce", "--intent", "intents/cancel.md", "--run-workspace", "--runs-folder", folder)

	if code != 0 {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	owns := runWorkspaces(t, folder)
	if len(owns) != 1 {
		t.Fatalf("%d run workspaces, want one", len(owns))
	}
	if got := readFile(t, filepath.Join(owns[0], "intents", "cancel.md")); !strings.Contains(got, "Cancel an order") {
		t.Errorf("the run workspace does not hold the intent: %q", got)
	}
	if _, err := os.Stat(filepath.Join(ws, "intents", "cancel.md")); err != nil {
		t.Errorf("the home workspace lost its intent: %v", err)
	}
}

func TestARunWorkspaceWhoseRunCannotStartLeavesNoWorktree(t *testing.T) {
	ws := homeWorkspace(t, nil)
	folder := t.TempDir()

	code, _, stderr := produce(ws, &writingAgent{}, "produce", "--intent", "intents/none.md", "--run-workspace", "--runs-folder", folder)

	if code != 2 || !strings.Contains(stderr, "intents/none.md") {
		t.Errorf("code=%d stderr=%q; want a configuration error that names the path", code, stderr)
	}
	if n := worktreeCount(t, ws); n != 1 {
		t.Errorf("the repository has %d worktrees, want only the checkout", n)
	}
	if owns := runWorkspaces(t, folder); len(owns) != 0 {
		t.Errorf("%d run workspace(s) left behind", len(owns))
	}

	if code, _, stderr := produce(ws, &writingAgent{}, "produce", "--resume", "latest", "--run-workspace"); code != 2 || !strings.Contains(stderr, "--run-workspace") {
		t.Errorf("a continued run with a run workspace: code=%d stderr=%q", code, stderr)
	}
}
