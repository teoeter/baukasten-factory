package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWorkspacesListsEachRunWorkspaceWithItsRun(t *testing.T) {
	ws := homeWorkspace(t, nil)
	if code, stdout, _ := produce(ws, nil, "workspaces"); code != 0 || !strings.Contains(stdout, "no run workspace") {
		t.Errorf("a home workspace without run workspaces: code=%d stdout=%q", code, stdout)
	}
	dir, id := ownRun(t, ws, &writingAgent{}, 0)

	code, stdout, stderr := produce(ws, nil, "workspaces")

	if code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	for _, want := range []string{id, "completed", "changes that are not committed", dir} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout lacks %q:\n%s", want, stdout)
		}
	}
}

func TestWorkspacesRemoveRefusesAChangeThatIsNotCommitted(t *testing.T) {
	ws := homeWorkspace(t, nil)
	dir, id := ownRun(t, ws, &writingAgent{}, 0)

	code, _, stderr := produce(ws, nil, "workspaces", "remove", id)

	if code != 2 || !strings.Contains(stderr, "specs/b.md") || !strings.Contains(stderr, "--discard") {
		t.Errorf("code=%d stderr=%q; want a refusal that names the file and the flag", code, stderr)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Errorf("the run workspace: %v", err)
	}
}

func TestWorkspacesRemoveKeepsTheRecord(t *testing.T) {
	ws := homeWorkspace(t, nil)
	dir, id := ownRun(t, ws, &writingAgent{}, 0)

	code, stdout, stderr := produce(ws, nil, "workspaces", "remove", id, "--discard")

	if code != 0 || !strings.Contains(stdout, id) {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("the folder of the run workspace is still there: %v", err)
	}
	if _, err := os.Stat(filepath.Join(ws, ".factory", "runs", id, "run.json")); err != nil {
		t.Errorf("the home workspace does not hold the record: %v", err)
	}
	if code, stdout, _ := produce(ws, nil, "status", id); code != 0 || !strings.Contains(stdout, "completed") {
		t.Errorf("the status of the run after the removal: code=%d stdout=%q", code, stdout)
	}
	if code, _, stderr := produce(ws, nil, "workspaces", "remove", id); code != 2 || !strings.Contains(stderr, "removed before") {
		t.Errorf("a second removal: code=%d stderr=%q", code, stderr)
	}
}
