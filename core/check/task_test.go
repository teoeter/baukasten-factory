package check

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestAValidatorInsideATaskGetsTheTask(t *testing.T) {
	s := validatorSpec(t, 5, sh(`cat > request.json; echo '{"pass":true,"findings":[]}'`)...)
	req := validatorRequestFor(s)
	req.Task = &TaskContext{ID: "T2", Title: "Mark a task as done", Covers: []string{"UC-002"}, Needs: []string{"T1"}, Index: 2, Total: 7, Base: "abc", Due: []string{"UC-001", "UC-002"}, Pending: []string{"UC-003"}}

	if out := (ValidatorRunner{}).Run(context.Background(), req); out.Err != nil {
		t.Fatal(out.Err)
	}

	raw, err := os.ReadFile(filepath.Join(s.PackageDir, "request.json"))
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Task *WireTask `json:"task"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	task := got.Task
	if task == nil || task.ID != "T2" || task.Title != "Mark a task as done" || task.Index != 2 || task.Total != 7 || task.Base != "abc" ||
		!slices.Equal(task.Covers, []string{"UC-002"}) || !slices.Equal(task.Needs, []string{"T1"}) ||
		!slices.Equal(task.Due, []string{"UC-001", "UC-002"}) || !slices.Equal(task.Pending, []string{"UC-003"}) {
		t.Errorf("task = %+v", task)
	}
	for _, key := range []string{`"files":[]`, `"changed":[]`} {
		if !strings.Contains(string(raw), key) {
			t.Errorf("the request lacks %s: a list without entries is sent empty\n%s", key, raw)
		}
	}
}

func TestAValidatorOutsideATaskGetsNoTask(t *testing.T) {
	s := validatorSpec(t, 5, sh(`cat > request.json; echo '{"pass":true,"findings":[]}'`)...)

	if out := (ValidatorRunner{}).Run(context.Background(), validatorRequestFor(s)); out.Err != nil {
		t.Fatal(out.Err)
	}

	raw, err := os.ReadFile(filepath.Join(s.PackageDir, "request.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"task"`) {
		t.Errorf("the request has a task key outside a task:\n%s", raw)
	}
}
