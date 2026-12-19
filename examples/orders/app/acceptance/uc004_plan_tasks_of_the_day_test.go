package acceptance_test

import (
	"errors"
	"testing"

	"app"
)

// Main flow: the professional adds a task to a day as open, marks it done, and it stays in that day's list.
func TestUC004_Main(t *testing.T) {
	planner := app.NewPlanner()
	day := "2026-12-19"

	if _, err := planner.Add(day, "write the report"); err != nil {
		t.Fatalf("Add returned an error: %v", err)
	}
	list := planner.List(day)
	if len(list) != 1 {
		t.Fatalf("list has %d tasks, want 1", len(list))
	}
	if list[0].Description != "write the report" || list[0].Done {
		t.Errorf("task = %+v, want open task %q", list[0], "write the report")
	}

	if err := planner.Done(day, 0); err != nil {
		t.Fatalf("Done returned an error: %v", err)
	}
	list = planner.List(day)
	if len(list) != 1 {
		t.Fatalf("list has %d tasks after Done, want 1", len(list))
	}
	if !list[0].Done {
		t.Errorf("task = %+v, want it done", list[0])
	}

	// BR-005: the task is in the list of exactly one day.
	if got := len(planner.List("2026-12-20")); got != 0 {
		t.Errorf("another day has %d tasks, want 0", got)
	}
}

// Alternative flow 3a: the task has no description, so it is refused and no task is added.
func TestUC004_Alt3a(t *testing.T) {
	planner := app.NewPlanner()
	day := "2026-12-19"

	if _, err := planner.Add(day, ""); !errors.Is(err, app.ErrEmptyTask) {
		t.Errorf("Add with empty description error = %v, want ErrEmptyTask", err)
	}
	if got := len(planner.List(day)); got != 0 {
		t.Errorf("list has %d tasks after a refused task, want 0", got)
	}
}
