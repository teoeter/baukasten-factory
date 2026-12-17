package app

import (
	"errors"
	"testing"
)

// UC-001: the user adds a task and it appears on the list, open (BR-002).
func TestAddTask(t *testing.T) {
	l := NewList()
	task, err := l.Add("Buy milk")
	if err != nil {
		t.Fatal(err)
	}
	if task.Description != "Buy milk" || task.Done {
		t.Fatalf("unexpected task %+v", task)
	}
	got := l.Tasks()
	if len(got) != 1 || got[0] != task {
		t.Fatalf("Tasks() = %+v", got)
	}
}

// UC-001: the shop refuses an empty or blank description and adds nothing (BR-001).
func TestAddEmptyDescription(t *testing.T) {
	l := NewList()
	for _, d := range []string{"", "   ", "\t\n"} {
		if _, err := l.Add(d); !errors.Is(err, ErrEmptyDescription) {
			t.Fatalf("Add(%q) err = %v", d, err)
		}
	}
	if len(l.Tasks()) != 0 {
		t.Fatal("list should be empty")
	}
}

// UC-001: a description with one non-blank character is accepted (BR-001).
func TestAddOneCharacter(t *testing.T) {
	l := NewList()
	task, err := l.Add(" x ")
	if err != nil {
		t.Fatal(err)
	}
	tasks := l.Tasks()
	if len(tasks) != 1 || tasks[0].ID != task.ID || tasks[0].Done {
		t.Fatalf("want one open task %+v, got %+v", task, tasks)
	}
}

// UC-002: the user marks a task done; other tasks stay open (BR-002, BR-003).
func TestMarkDone(t *testing.T) {
	l := NewList()
	a, _ := l.Add("a")
	b, _ := l.Add("b")
	if err := l.MarkDone(a.ID); err != nil {
		t.Fatal(err)
	}
	got := l.Tasks()
	if len(got) != 2 || !got[0].Done || got[1].Done || got[1].ID != b.ID {
		t.Fatalf("Tasks() = %+v", got)
	}
}

// UC-002: marking an unknown task gives "task not found" and changes nothing.
func TestMarkDoneNotFound(t *testing.T) {
	l := NewList()
	l.Add("a")
	if err := l.MarkDone(99); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("err = %v", err)
	}
	if l.Tasks()[0].Done {
		t.Fatal("nothing should change")
	}
}

// UC-002: marking an already done task succeeds and it stays done.
func TestMarkDoneTwice(t *testing.T) {
	l := NewList()
	a, _ := l.Add("a")
	l.MarkDone(a.ID)
	if err := l.MarkDone(a.ID); err != nil {
		t.Fatal(err)
	}
	if !l.Tasks()[0].Done {
		t.Fatal("should stay done")
	}
}

// UC-003: the user sees all tasks, oldest first, done ones included (BR-003, BR-004).
func TestTasksOrderAndCopy(t *testing.T) {
	l := NewList()
	l.Add("first")
	b, _ := l.Add("second")
	l.Add("third")
	l.MarkDone(b.ID)
	got := l.Tasks()
	if len(got) != 3 || got[0].Description != "first" || got[1].Description != "second" || !got[1].Done || got[2].Description != "third" {
		t.Fatalf("Tasks() = %+v", got)
	}
	got[0].Description = "changed"
	if l.Tasks()[0].Description != "first" {
		t.Fatal("Tasks() must return a copy")
	}
}

// UC-003: an empty list gives no tasks.
func TestTasksEmpty(t *testing.T) {
	if len(NewList().Tasks()) != 0 {
		t.Fatal("expected no tasks")
	}
}
