package app

import (
	"errors"
	"testing"
)

// UC-004: a task is added open to a day, marked done, and stays in that day only (BR-005).
func TestPlannerMainFlow(t *testing.T) {
	p := NewPlanner()
	if _, err := p.Add("2026-12-19", "write the report"); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Add("2026-12-19", "call the client"); err != nil {
		t.Fatal(err)
	}
	if err := p.Done("2026-12-19", 1); err != nil {
		t.Fatal(err)
	}
	list := p.List("2026-12-19")
	if len(list) != 2 || list[0].Done || !list[1].Done {
		t.Errorf("list = %+v, want first open and second done", list)
	}
	if got := len(p.List("2026-12-20")); got != 0 {
		t.Errorf("other day has %d tasks, want 0", got)
	}
}

// UC-004: alternative flow 3a, a task without description is refused and nothing is added.
func TestPlannerRefusesEmptyTask(t *testing.T) {
	p := NewPlanner()
	for _, d := range []string{"", "   "} {
		if _, err := p.Add("2026-12-19", d); !errors.Is(err, ErrEmptyTask) {
			t.Errorf("Add(%q) error = %v, want ErrEmptyTask", d, err)
		}
	}
	if got := len(p.List("2026-12-19")); got != 0 {
		t.Errorf("list has %d tasks, want 0", got)
	}
}

// UC-004 and BR-005: a task is planned for a real day.
func TestPlannerAddRefusesNotADay(t *testing.T) {
	p := NewPlanner()
	for _, day := range []string{"", "someday", "2026-13-40"} {
		if _, err := p.Add(day, "x"); !errors.Is(err, ErrNoDay) {
			t.Errorf("Add(%q) error = %v, want ErrNoDay", day, err)
		}
	}
}

// UC-004: marking a task that is not in the day's list is refused.
func TestPlannerDoneUnknownTask(t *testing.T) {
	p := NewPlanner()
	if err := p.Done("2026-12-19", 0); !errors.Is(err, ErrNoTask) {
		t.Errorf("Done error = %v, want ErrNoTask", err)
	}
	if _, err := p.Add("2026-12-19", "x"); err != nil {
		t.Fatal(err)
	}
	if err := p.Done("2026-12-19", -1); !errors.Is(err, ErrNoTask) {
		t.Errorf("Done(-1) error = %v, want ErrNoTask", err)
	}
}
