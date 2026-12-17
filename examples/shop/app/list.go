// Package app is a to-do list: a library and an HTTP layer on top of it.
package app

import (
	"errors"
	"strings"
	"sync"
)

// Task is one entry on the list.
type Task struct {
	ID          int
	Description string
	Done        bool
}

// ErrEmptyDescription is returned when a task has no description (BR-001).
var ErrEmptyDescription = errors.New("A task needs a description.")

// ErrTaskNotFound is returned when a task is not on the list (UC-002 1a).
var ErrTaskNotFound = errors.New("task not found")

// List holds tasks in the order they were added.
type List struct {
	mu     sync.Mutex
	tasks  []Task
	nextID int
}

// NewList returns an empty list.
func NewList() *List { return &List{nextID: 1} }

// Add adds an open task. A blank description is refused (BR-001, BR-002).
func (l *List) Add(description string) (Task, error) {
	if strings.TrimSpace(description) == "" {
		return Task{}, ErrEmptyDescription
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	t := Task{ID: l.nextID, Description: description}
	l.nextID++
	l.tasks = append(l.tasks, t)
	return t, nil
}

// MarkDone marks a task done. Marking a done task again succeeds.
func (l *List) MarkDone(id int) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i := range l.tasks {
		if l.tasks[i].ID == id {
			l.tasks[i].Done = true
			return nil
		}
	}
	return ErrTaskNotFound
}

// Tasks returns a copy of all tasks, oldest first (BR-003, BR-004).
func (l *List) Tasks() []Task {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]Task(nil), l.tasks...)
}
