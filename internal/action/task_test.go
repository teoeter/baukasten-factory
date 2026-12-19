package action

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/internal/check"
)

func TestAnActionInsideATaskGetsTheTask(t *testing.T) {
	dir := t.TempDir()
	req := request(dir, 10, "sh", "-c", `cat > seen.json; echo "{\"ok\":true,\"findings\":[]}"`)
	req.Task = &check.TaskContext{ID: "T1", Title: "Add a task", Index: 1, Total: 2, Base: "abc", Changed: []string{"a.go"}, Pending: []string{"UC-002"}}

	if out := (Exec{}).Run(context.Background(), req); !out.OK {
		t.Fatalf("outcome = %+v, want OK", out)
	}

	data, err := os.ReadFile(filepath.Join(dir, "seen.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"task":{"id":"T1","title":"Add a task"`, `"index":1,"total":2,"base":"abc","changed":["a.go"],"due":[],"pending":["UC-002"]}`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("request lacks %s:\n%s", want, data)
		}
	}
}

func TestAnActionOutsideATaskGetsNoTask(t *testing.T) {
	dir := t.TempDir()

	Exec{}.Run(context.Background(), request(dir, 10, "sh", "-c", `cat > seen.json; echo "{\"ok\":true,\"findings\":[]}"`))

	data, err := os.ReadFile(filepath.Join(dir, "seen.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), `"task"`) {
		t.Errorf("request has a task key outside a task:\n%s", data)
	}
}
