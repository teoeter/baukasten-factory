package gate

import (
	"context"
	"reflect"
	"testing"

	"github.com/teoeter/baukasten-factory/internal/check"
	"github.com/teoeter/baukasten-factory/internal/factorytest"
)

func TestAGateInsideATaskTellsEachCheckTheTaskAndWhatTheTaskChanged(t *testing.T) {
	ws, base := committed(t)
	snap, err := Snapshot(ws, base, "refs/factory/r1/T1/base")
	if err != nil {
		t.Fatal(err)
	}
	factorytest.Write(t, ws, "specs/c.md", "# C\n")
	scope, err := LoadScope(ws, snap)
	if err != nil {
		t.Fatal(err)
	}
	validators := &fakeRunner{outcomes: map[string]check.Outcome{"v": pass}}
	plan := Plan{Address: verify, Checks: []PlannedCheck{planned("v", "validator", "block")}, Task: &Task{
		Info:  check.TaskContext{ID: "T1", Title: "Add C", Index: 1, Total: 2, Base: snap, Pending: []string{"UC-002"}},
		Scope: scope,
	}}

	Run(context.Background(), ws, plan, Runners{Validator: validators})

	got := validators.requests[0].Task
	if got == nil || got.ID != "T1" || got.Base != snap || !reflect.DeepEqual(got.Changed, []string{"specs/c.md"}) || !reflect.DeepEqual(got.Pending, []string{"UC-002"}) {
		t.Errorf("task = %+v, want T1 with specs/c.md as its only change", got)
	}
	if plan.Task.Info.Changed != nil {
		t.Error("the gate wrote the changed files of one check into the plan")
	}
}

func TestAGateInsideATaskWithoutGitTellsNoChangedFiles(t *testing.T) {
	validators := &fakeRunner{outcomes: map[string]check.Outcome{"v": pass}}
	plan := Plan{Address: verify, Checks: []PlannedCheck{planned("v", "validator", "block")}, Task: &Task{Info: check.TaskContext{ID: "T1"}}}

	Run(context.Background(), workspaceWithSpecs(t), plan, Runners{Validator: validators})

	got := validators.requests[0].Task
	if got == nil || got.Changed == nil || len(got.Changed) != 0 {
		t.Errorf("task = %#v, want T1 with an empty list of changed files", got)
	}
}

func TestAGateOutsideATaskTellsNoTask(t *testing.T) {
	validators := &fakeRunner{outcomes: map[string]check.Outcome{"v": pass}}
	plan := Plan{Address: verify, Checks: []PlannedCheck{planned("v", "validator", "block")}}

	Run(context.Background(), workspaceWithSpecs(t), plan, Runners{Validator: validators})

	if got := validators.requests[0].Task; got != nil {
		t.Errorf("task = %+v, want none", got)
	}
}
