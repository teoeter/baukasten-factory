package acceptance_test

import (
	"errors"
	"testing"

	"app"
)

// The user says which open task is done, and the task is shown as done.
func TestUC002_Main(t *testing.T) {
	l := app.NewList()
	first, _ := l.Add("Buy milk")
	second, _ := l.Add("Call mum")
	if err := l.MarkDone(first.ID); err != nil {
		t.Fatalf("marking an open task done failed: %v", err)
	}
	tasks := l.Tasks()
	if len(tasks) != 2 {
		t.Fatalf("the list has %d tasks, want 2 (BR-003)", len(tasks))
	}
	if !tasks[0].Done {
		t.Error("the named task must be done")
	}
	if tasks[1].ID != second.ID || tasks[1].Done {
		t.Error("the other task must stay open")
	}
}

// The named task does not exist: the user is told, and nothing changes.
func TestUC002_Alt1a(t *testing.T) {
	l := app.NewList()
	task, _ := l.Add("Buy milk")
	err := l.MarkDone(task.ID + 100)
	if !errors.Is(err, app.ErrTaskNotFound) {
		t.Errorf("error = %v, want ErrTaskNotFound", err)
	}
	tasks := l.Tasks()
	if len(tasks) != 1 || tasks[0].Done {
		t.Errorf("the list must be unchanged, got %+v", tasks)
	}
}

// The named task is already done: it stays done.
func TestUC002_Alt1b(t *testing.T) {
	l := app.NewList()
	task, _ := l.Add("Buy milk")
	if err := l.MarkDone(task.ID); err != nil {
		t.Fatal(err)
	}
	if err := l.MarkDone(task.ID); err != nil {
		t.Errorf("marking a done task again failed: %v", err)
	}
	tasks := l.Tasks()
	if len(tasks) != 1 || !tasks[0].Done {
		t.Errorf("the task must stay on the list as done, got %+v", tasks)
	}
}
