package protocol

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

func TestARequestCarriesTheTaskOfTheStep(t *testing.T) {
	var out bytes.Buffer
	in := `{"task":{"id":"T1","title":"Add","covers":["UC-001"],"files":[],"needs":[],"index":1,"total":2,"base":"","changed":[],"due":["UC-001"],"pending":["UC-002"]}}`

	err := Run(strings.NewReader(in), &out, func(req Request) ([]Finding, error) {
		if req.Task == nil || req.Task.ID != "T1" || !slices.Equal(req.Task.Pending, []string{"UC-002"}) || !slices.Equal(req.Task.Due, []string{"UC-001"}) {
			t.Errorf("task = %+v", req.Task)
		}
		return nil, nil
	})

	if err != nil {
		t.Fatal(err)
	}
}
