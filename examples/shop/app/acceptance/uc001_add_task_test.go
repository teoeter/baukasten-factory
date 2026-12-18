package acceptance_test

import (
	"errors"
	"testing"

	"app"
)

// The user gives a description, and the task is added as an open task.
func TestUC001_Main(t *testing.T) {
	l := app.NewList()
	if _, err := l.Add("Buy milk"); err != nil {
		t.Fatalf("adding a task with a description failed: %v", err)
	}
	tasks := l.Tasks()
	if len(tasks) != 1 {
		t.Fatalf("the list has %d tasks, want 1", len(tasks))
	}
	if tasks[0].Description != "Buy milk" {
		t.Errorf("description = %q, want %q", tasks[0].Description, "Buy milk")
	}
	if tasks[0].Done {
		t.Error("a new task must be open (BR-002)")
	}
}

// The description is empty or only blank space: the task is refused and nothing is added.
func TestUC001_Alt2a(t *testing.T) {
	for _, description := range []string{"", " ", "   \t\n"} {
		l := app.NewList()
		_, err := l.Add(description)
		if !errors.Is(err, app.ErrEmptyDescription) {
			t.Errorf("Add(%q) error = %v, want ErrEmptyDescription", description, err)
		}
		if n := len(l.Tasks()); n != 0 {
			t.Errorf("Add(%q) left %d tasks, want 0", description, n)
		}
	}
	l := app.NewList()
	if _, err := l.Add("x"); err != nil {
		t.Errorf("a one character description must be accepted: %v", err)
	}
}
