package protocol

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

func TestARequestInsideATaskCarriesTheTask(t *testing.T) {
	var out bytes.Buffer
	in := `{"artifacts":["app/a.go"],"task":{"id":"T2","title":"Mark","covers":["UC-002"],"files":["app/a.go"],"needs":["T1"],"index":2,"total":3,"base":"abc","changed":["app/a.go"],"due":["UC-001","UC-002"],"pending":["UC-003"]}}`

	err := Run(strings.NewReader(in), &out, func(req Request) ([]Finding, error) {
		task := req.Task
		if task == nil || task.ID != "T2" || task.Index != 2 || task.Total != 3 || task.Base != "abc" ||
			!slices.Equal(task.Changed, []string{"app/a.go"}) || !slices.Equal(task.Pending, []string{"UC-003"}) {
			t.Errorf("task = %+v", task)
		}
		return nil, nil
	})

	if err != nil || strings.TrimSpace(out.String()) != `{"pass":true,"findings":[]}` {
		t.Errorf("verdict = %q, err = %v", out.String(), err)
	}
}

func TestARequestOutsideATaskHasNoTask(t *testing.T) {
	var out bytes.Buffer

	_ = Run(strings.NewReader(`{"artifacts":[]}`), &out, func(req Request) ([]Finding, error) {
		if req.Task != nil {
			t.Errorf("task = %+v, want none", req.Task)
		}
		return nil, nil
	})
}
