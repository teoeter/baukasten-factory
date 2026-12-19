package prompt

import (
	"strings"
	"testing"
)

func TestASessionInsideATaskIsToldItsTaskAndWhatIsDueAndPending(t *testing.T) {
	in := input()
	in.Task = &TaskBrief{ID: "T2", Title: "Mark a task as done", Index: 2, Total: 3, Covers: []string{"UC-002"}, Files: []string{"app/list.go", "app/list_test.go"}, Due: []string{"UC-001", "UC-002"}, Pending: []string{"UC-003"}}

	task := Task(in)

	for _, want := range []string{
		"# Your task\n\nTask 2 of 3: `T2` Mark a task as done\n",
		"- Covers: `UC-002`\n",
		"- Files: `app/list.go`, `app/list_test.go`\n",
		"- Due: `UC-001`, `UC-002`. Their tests and acceptance scenarios must pass when this task ends.\n",
		"- Pending: `UC-003`. Later tasks cover these.",
	} {
		if !strings.Contains(task, want) {
			t.Errorf("task lacks %q:\n%s", want, task)
		}
	}
	if strings.Index(task, "# Your step") > strings.Index(task, "# Your task") {
		t.Error("the task section comes before the step")
	}
}

func TestATaskWithNothingDueOrPendingSaysNone(t *testing.T) {
	in := input()
	in.Task = &TaskBrief{ID: "T1", Title: "Set up", Index: 1, Total: 1}

	task := Task(in)

	for _, want := range []string{"- Covers: none\n", "- Files: none\n", "- Due: none.\n", "- Pending: none.\n"} {
		if !strings.Contains(task, want) {
			t.Errorf("task lacks %q:\n%s", want, task)
		}
	}
	if strings.Contains(task, "# Handoffs") {
		t.Error("a task without handoffs got the section of handoffs")
	}
}

func TestASessionInsideATaskGetsTheHandoffsOfTheTasksItNeeds(t *testing.T) {
	in := input()
	in.Reports = []Report{{Step: "outer/plan", Text: "Planned."}}
	in.Task = &TaskBrief{ID: "T2", Title: "Mark a task as done", Index: 2, Total: 2, Handoffs: []Handoff{
		{Task: "T1", Text: HandoffText("T1", "Add a task", []string{"app/list.go"}, []Report{{Step: "inner/implement", Text: "Added Add."}})},
	}}

	task := Task(in)

	for _, want := range []string{
		"# Handoffs of the tasks this one needs\n\n### Handoff of task T1: Add a task\n\n#### Files changed\n\n- `app/list.go`\n",
		"#### Report of inner/implement\n\nAdded Add.\n",
	} {
		if !strings.Contains(task, want) {
			t.Errorf("task lacks %q:\n%s", want, task)
		}
	}
	if strings.Index(task, "# Handoffs") > strings.Index(task, "# Reports of earlier steps") {
		t.Error("the handoffs come after the reports of earlier steps")
	}
}

func TestASessionOutsideATaskGetsNoTaskSection(t *testing.T) {
	if task := Task(input()); strings.Contains(task, "# Your task") {
		t.Errorf("task has a task section:\n%s", task)
	}
}

func TestAHandoffListsTheFilesAndCutsTheReports(t *testing.T) {
	long := strings.Repeat("x", maxReport+10)

	text := HandoffText("T1", "Add a task", []string{"app/list.go", "app/list_test.go"}, []Report{{Step: "inner/implement", Text: long}, {Step: "inner/verify", Text: "All green."}})

	for _, want := range []string{
		"# Handoff of task T1: Add a task\n\n## Files changed\n\n- `app/list.go`\n- `app/list_test.go`\n",
		"## Report of inner/implement\n\n" + strings.Repeat("x", maxReport) + "\n[report cut here]\n",
		"## Report of inner/verify\n\nAll green.\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("handoff lacks %q:\n%s", want[:min(len(want), 80)], text[:min(len(text), 400)])
		}
	}
}

func TestAHandoffSaysWhenTheFilesAreNotKnownOrNone(t *testing.T) {
	if text := HandoffText("T1", "Add", nil, nil); !strings.Contains(text, "## Files changed\n\nNot known: the run did not start from a git commit.\n") {
		t.Errorf("handoff without git:\n%s", text)
	}
	if text := HandoffText("T1", "Add", []string{}, nil); !strings.Contains(text, "## Files changed\n\nNone.\n") {
		t.Errorf("handoff of a task that changed nothing:\n%s", text)
	}
}
