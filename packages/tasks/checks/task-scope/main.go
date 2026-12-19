// Command task-scope reports the files that a step inside a task changed
// and that the task does not name. A test file is always in scope. Outside
// a task it passes. The contract runs it under on_fail: warn: a file
// outside the task is worth a look, not a stop.
package main

import (
	"fmt"
	"slices"
	"strings"

	"tasks/internal/protocol"
)

func main() { protocol.Main(check) }

func check(req protocol.Request) ([]protocol.Finding, error) {
	task := req.Task
	if task == nil {
		return nil, nil
	}
	var findings []protocol.Finding
	for _, file := range task.Changed {
		if strings.HasSuffix(file, "_test.go") || slices.Contains(task.Files, file) {
			continue
		}
		findings = append(findings, protocol.Finding{
			Artifact: file,
			Rule:     "outside-task",
			Message:  fmt.Sprintf("Task %s does not name %s under files, and this step changed it. Keep the work in the files of the task, or say in your report why the task needs this file.", task.ID, file),
		})
	}
	return findings, nil
}
