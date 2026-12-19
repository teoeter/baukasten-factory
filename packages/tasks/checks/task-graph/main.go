// Command task-graph checks the task file of a change: the engine can run
// it, it covers every use case the change touched, it names only use cases
// that exist, and no task is too big. With a base, it checks the task file
// the change touched, and that each plan the change touched has a task
// file; without one, every task file, which together must cover every use
// case.
package main

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"tasks/internal/protocol"
	"tasks/internal/taskfile"
)

const (
	// maxFiles is how many files that are not tests one task may list.
	maxFiles = 5
	suffix   = ".tasks.yaml"
)

var useCaseFile = regexp.MustCompile(`^specs/use-cases/(UC-\d{3})`)

func main() { protocol.Main(check) }

func check(req protocol.Request) ([]protocol.Finding, error) {
	useCases := map[string]string{} // id to file
	var taskFiles, plans []string
	for _, a := range req.Artifacts {
		switch {
		case strings.HasSuffix(a, suffix):
			taskFiles = append(taskFiles, a)
		case strings.HasPrefix(a, "plans/") && strings.HasSuffix(a, ".md"):
			plans = append(plans, a)
		default:
			if m := useCaseFile.FindStringSubmatch(a); m != nil {
				useCases[m[1]] = a
			}
		}
	}
	withBase := req.Base != ""
	touched := map[string]bool{}
	for _, c := range req.Changed {
		touched[c] = true
	}
	existing := slices.Clone(taskFiles)
	var findings []protocol.Finding
	if withBase {
		inChange := func(f string) bool { return !touched[f] }
		taskFiles = slices.DeleteFunc(taskFiles, inChange)
		plans = slices.DeleteFunc(plans, inChange)
		// A plan the change touched needs a task file, whatever else the
		// change touched. An older plan whose task file exists keeps it as
		// it is.
		for _, p := range plans {
			want := strings.TrimSuffix(p, ".md") + suffix
			if slices.Contains(existing, want) {
				continue
			}
			msg := fmt.Sprintf("The plan %s has no task file. Write %s beside it, as the instruction task-split says.", p, want)
			if len(taskFiles) > 0 {
				// A second task file would only be reported as one-task-file.
				msg = fmt.Sprintf("The plan %s has no task file, and this change touched the task file %s. A change has one plan and one task file. If %s is the plan of this change, write %s and leave the other task file as it was. If it is an earlier plan, undo the change to %s and put what it adds in the plan of this change.", p, strings.Join(taskFiles, ", "), p, want, p)
			}
			findings = append(findings, protocol.Finding{Artifact: p, Rule: "no-task-file", Message: msg})
		}
	}

	switch {
	case len(taskFiles) == 0:
		return findings, nil
	case len(taskFiles) > 1 && withBase:
		for _, f := range taskFiles {
			findings = append(findings, protocol.Finding{Artifact: f, Rule: "one-task-file", Message: fmt.Sprintf("The change touched %d task files: %s. The factory runs one. Keep the task file of this change's plan and leave the others as they were.", len(taskFiles), strings.Join(taskFiles, ", "))})
		}
		return findings, nil
	}

	covered := map[string]bool{}
	readable := true
	for _, file := range taskFiles {
		src, err := os.ReadFile(filepath.Join(req.Workspace, filepath.FromSlash(file)))
		if err != nil {
			return nil, err
		}
		f, err := taskfile.Parse(src)
		if err != nil {
			finding := protocol.Finding{Artifact: file, Rule: "task-file-form", Message: err.Error()}
			var at *taskfile.Error
			if errors.As(err, &at) {
				finding.Line, finding.Message = at.Line, at.Message
			}
			finding.Message += ". Write the task file in the form that the instruction task-split shows."
			findings = append(findings, finding)
			readable = false
			continue
		}
		for _, p := range taskfile.Check(f) {
			findings = append(findings, protocol.Finding{Artifact: file, Line: p.Line, Rule: p.Rule, Message: p.Message})
		}
		for _, t := range f.Tasks {
			for _, ref := range t.Covers {
				covered[ref] = true
				if _, ok := useCases[ref]; !ok {
					findings = append(findings, protocol.Finding{Artifact: file, Line: t.Line, Rule: "unknown-use-case", Message: fmt.Sprintf("Task %s covers %s, which is not a use case under specs/use-cases/. Name use cases by their id, such as UC-001.", t.ID, ref)})
				}
			}
			if n := code(t.Files); n > maxFiles {
				findings = append(findings, protocol.Finding{Artifact: file, Line: t.Line, Rule: "task-too-big", Message: fmt.Sprintf("Task %s lists %d files that are not tests. A task has at most %d: split it into smaller tasks.", t.ID, n, maxFiles)})
			}
		}
	}
	if !readable {
		// What a file that cannot be read covers is not known. Its form
		// is the finding to repair first.
		return findings, nil
	}
	for _, id := range slices.Sorted(maps.Keys(useCases)) {
		file := useCases[id]
		if withBase && !touched[file] {
			continue
		}
		if !covered[id] {
			findings = append(findings, protocol.Finding{Artifact: file, Rule: "uncovered-use-case", Message: fmt.Sprintf("%s is not covered by any task. Name it under covers of the task that implements it.", id)})
		}
	}
	return findings, nil
}

// code counts the files that are not tests.
func code(files []string) int {
	n := 0
	for _, f := range files {
		if !strings.HasSuffix(f, "_test.go") {
			n++
		}
	}
	return n
}
