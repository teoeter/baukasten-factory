// Package ledger reads a task file: the tasks of a plan that one step of
// the factory works through, one pass of its loop per task. It checks the
// file, puts the tasks in the order the engine runs them, and says which
// references are due and which are pending for a task. It runs no git and
// keeps no record.
package ledger

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/teoeter/baukasten-factory/internal/schema"
	"github.com/teoeter/baukasten-factory/schemas"
)

// Task is one task of a task file.
type Task struct {
	ID    string `yaml:"id"`
	Title string `yaml:"title"`
	// Covers are references to the specs, such as use case ids. The format
	// does not interpret them.
	Covers []string `yaml:"covers"`
	// Files are the files the task creates or edits.
	Files []string `yaml:"files"`
	// Needs are the ids of the tasks that must pass before this one.
	Needs []string `yaml:"needs"`
}

type taskFile struct {
	Tasks []Task `yaml:"tasks"`
}

// Parse checks src against the task file specification and against the
// rules a schema cannot express, and returns the tasks in the order the
// engine runs them.
func Parse(src []byte) ([]Task, error) {
	if err := schema.Validate(schemas.Tasks, src); err != nil {
		return nil, err
	}
	var f taskFile
	if err := yaml.Unmarshal(src, &f); err != nil {
		return nil, err
	}
	return Order(f.Tasks)
}

// Order checks that the ids are unique, that every need names a task, and
// that the needs form no cycle. Ids that differ only in case are the same
// id, because a task's id names a git ref and a directory, and some file
// systems do not tell them apart. It returns the tasks in the order the
// engine runs them: a task comes after the tasks it needs, and among the
// tasks that are ready, the one that comes first in the list goes first.
func Order(tasks []Task) ([]Task, error) {
	index := map[string]int{}
	folded := map[string]string{}
	for i, t := range tasks {
		if _, ok := index[t.ID]; ok {
			return nil, fmt.Errorf("the task id %s is used more than once", t.ID)
		}
		if other, ok := folded[strings.ToLower(t.ID)]; ok {
			return nil, fmt.Errorf("the task id %s is used more than once, as %s: ids that differ only in case are the same id", t.ID, other)
		}
		index[t.ID] = i
		folded[strings.ToLower(t.ID)] = t.ID
	}
	for _, t := range tasks {
		for _, need := range t.Needs {
			if _, ok := index[need]; !ok {
				return nil, fmt.Errorf("task %s needs %s, which is not a task of the file", t.ID, need)
			}
		}
	}

	done := make([]bool, len(tasks))
	out := make([]Task, 0, len(tasks))
	for len(out) < len(tasks) {
		next := -1
		for i, t := range tasks {
			waiting := slices.ContainsFunc(t.Needs, func(need string) bool { return !done[index[need]] })
			if !done[i] && !waiting {
				next = i
				break
			}
		}
		if next < 0 {
			var left []string
			for i, t := range tasks {
				if !done[i] {
					left = append(left, t.ID)
				}
			}
			return nil, fmt.Errorf("the needs of these tasks form a cycle, or wait on one: %s", strings.Join(left, ", "))
		}
		done[next] = true
		out = append(out, tasks[next])
	}
	return out, nil
}

// Due says which references are due and which are pending for the task
// with id, given the ids of the tasks that passed. A reference is due when
// every task that covers it has passed or is this task. It is pending when
// a task covers it and it is not due. A reference no task covers is
// neither. Both lists are sorted.
func Due(tasks []Task, id string, passed map[string]bool) (due, pending []string) {
	coveredBy := map[string][]string{}
	for _, t := range tasks {
		for _, ref := range t.Covers {
			coveredBy[ref] = append(coveredBy[ref], t.ID)
		}
	}
	for _, ref := range slices.Sorted(maps.Keys(coveredBy)) {
		open := slices.ContainsFunc(coveredBy[ref], func(by string) bool { return by != id && !passed[by] })
		if open {
			pending = append(pending, ref)
		} else {
			due = append(due, ref)
		}
	}
	return due, pending
}
