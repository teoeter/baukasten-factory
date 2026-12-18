package action

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/teoeter/baukasten-factory/internal/check"
	"github.com/teoeter/baukasten-factory/internal/contract"
	"github.com/teoeter/baukasten-factory/internal/step"
)

func request(dir string, timeout int, command ...string) Request {
	return Request{
		Workspace: "/ws", Loop: "outer", Step: "build",
		Action: step.Action{
			Package: "demo", Name: "fix", PackageDir: dir, Command: command,
			Component: contract.Component{Type: contract.TypeAction, Run: &contract.Run{Exec: command, TimeoutSeconds: timeout}},
		},
		Artifacts: []string{"a.go"},
		Change:    check.ChangeContext{Request: "R", Base: "abc", Changed: []string{"a.go"}},
		RunID:     "run-1", RunDir: "/runs/run-1",
	}
}

func TestAnActionGetsTheRequestAndItsReplyIsRead(t *testing.T) {
	dir := t.TempDir()

	out := Exec{}.Run(context.Background(), request(dir, 10, "sh", "-c", `cat > seen.json; echo "{\"ok\":true,\"findings\":[]}"`))

	if !out.OK || out.Err != nil {
		t.Fatalf("outcome = %+v, want OK", out)
	}
	data, err := os.ReadFile(filepath.Join(dir, "seen.json"))
	if err != nil {
		t.Fatal(err)
	}
	var seen struct {
		Check, Package, Loop, Step, Workspace, Request, Base string
		Artifacts, Changed                                   []string
		Run                                                  struct{ ID, Dir string }
	}
	if err := json.Unmarshal(data, &seen); err != nil {
		t.Fatal(err)
	}
	if seen.Check != "fix" || seen.Package != "demo" || seen.Loop != "outer" || seen.Step != "build" || seen.Workspace != "/ws" ||
		seen.Request != "R" || seen.Base != "abc" || len(seen.Changed) != 1 || len(seen.Artifacts) != 1 ||
		seen.Run.ID != "run-1" || seen.Run.Dir != "/runs/run-1" {
		t.Errorf("request = %s", data)
	}
}

func TestAnActionThatSaysNoGivesItsFindings(t *testing.T) {
	out := Exec{}.Run(context.Background(), request(t.TempDir(), 10, "sh", "-c", `cat >/dev/null; echo '{"ok":false,"findings":[{"message":"m"}]}'`))

	if out.OK || out.Err != nil || len(out.Findings) != 1 || out.Findings[0].Message != "m" {
		t.Errorf("outcome = %+v, want not OK with one finding and no error", out)
	}
}

func TestAnActionThatBreaksIsAnError(t *testing.T) {
	tests := map[string]struct {
		timeout int
		script  string
	}{
		"exit 1":           {10, "cat >/dev/null; exit 1"},
		"reply without ok": {10, `cat >/dev/null; echo '{"findings":[]}'`},
		"not json":         {10, "cat >/dev/null; echo hello"},
		"timeout":          {1, "sleep 5"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			out := Exec{}.Run(context.Background(), request(t.TempDir(), tt.timeout, "sh", "-c", tt.script))

			if out.Err == nil || out.OK {
				t.Errorf("outcome = %+v, want an error", out)
			}
		})
	}
}
