package app

import (
	"errors"
	"strings"
	"time"
)

// DayLayout is how a day is written, for example "2026-12-19".
const DayLayout = "2006-01-02"

// ErrNoDay is returned when a task is planned for something that is not a day (BR-005).
var ErrNoDay = errors.New("a task needs a day written as year-month-day")

// ErrEmptyTask is returned when a task has no description (UC-004, flow 3a).
var ErrEmptyTask = errors.New("a task needs a description")

// ErrNoTask is returned when no task is at the given position of a day.
var ErrNoTask = errors.New("there is no such task in that day")

// Task is a task of one day.
type Task struct {
	Description string
	Done        bool
}

// Planner keeps the tasks of each day in memory. A task is in exactly one day (BR-005).
type Planner struct {
	days map[string][]Task
}

// NewPlanner returns an empty planner.
func NewPlanner() *Planner {
	return &Planner{days: make(map[string][]Task)}
}

// Add puts an open task in the list of a day. It refuses a task without description.
func (p *Planner) Add(day, description string) (Task, error) {
	if strings.TrimSpace(description) == "" {
		return Task{}, ErrEmptyTask
	}
	if _, err := time.Parse(DayLayout, day); err != nil {
		return Task{}, ErrNoDay
	}
	task := Task{Description: description}
	p.days[day] = append(p.days[day], task)
	return task, nil
}

// Done marks the task at the position index of a day as done.
func (p *Planner) Done(day string, index int) error {
	tasks := p.days[day]
	if index < 0 || index >= len(tasks) {
		return ErrNoTask
	}
	tasks[index].Done = true
	return nil
}

// List returns a copy of the tasks of a day, in the order they were added.
func (p *Planner) List(day string) []Task {
	return append([]Task(nil), p.days[day]...)
}
