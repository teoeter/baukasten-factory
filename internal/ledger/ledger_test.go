package ledger

import (
	"slices"
	"strings"
	"testing"
)

const file = `apiVersion: fgc/v1alpha1
kind: Tasks
tasks:
  - id: T3
    title: See all tasks
    covers: [UC-003]
    needs: [T1]
  - id: T2
    title: Mark a task as done
    covers: [UC-002, UC-001]
    files: [app/list.go]
    needs: [T1]
  - id: T1
    title: Add a task
    covers: [UC-001]
    files: [app/list.go, app/list_test.go]
`

func ids(tasks []Task) string {
	var out []string
	for _, t := range tasks {
		out = append(out, t.ID)
	}
	return strings.Join(out, " ")
}

func TestTasksRunInTheOrderOfTheirNeedsAndThenOfTheFile(t *testing.T) {
	tasks, err := Parse([]byte(file))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	if got := ids(tasks); got != "T1 T3 T2" {
		t.Errorf("order = %s, want T1 T3 T2: T1 first, which both need, then the file's order", got)
	}
	if got := tasks[0]; got.Title != "Add a task" || !slices.Equal(got.Files, []string{"app/list.go", "app/list_test.go"}) || len(got.Needs) != 0 {
		t.Errorf("T1 = %+v, want its title and files and no needs", got)
	}
}

func TestATaskFileThatBreaksARuleIsRejected(t *testing.T) {
	cases := map[string]struct{ src, want string }{
		"no tasks":                     {"apiVersion: fgc/v1alpha1\nkind: Tasks\ntasks: []\n", ""},
		"an id with a digit":           {strings.Replace(file, "id: T3", "id: 3T", 1), ""},
		"no title":                     {strings.Replace(file, "    title: See all tasks\n", "", 1), ""},
		"an unknown key":               {strings.Replace(file, "    title: See all tasks\n", "    title: See all tasks\n    owner: ana\n", 1), ""},
		"an id used twice":             {strings.Replace(file, "id: T3", "id: T2", 1), "more than once"},
		"ids that differ only in case": {strings.Replace(file, "id: T3", "id: t2", 1), "the task id T2 is used more than once"},
		"a need that is none":          {strings.Replace(file, "needs: [T1]\n  - id: T2", "needs: [T9]\n  - id: T2", 1), "T9"},
		"a cycle": {strings.Replace(strings.Replace(file, "needs: [T1]\n  - id: T2", "needs: [T2]\n  - id: T2", 1),
			"needs: [T1]\n  - id: T1", "needs: [T3]\n  - id: T1", 1), "cycle"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := Parse([]byte(tc.src))

			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %v, want an error that says %q", err, tc.want)
			}
		})
	}
}

func TestATaskThatNeedsItselfFormsACycle(t *testing.T) {
	_, err := Order([]Task{{ID: "T1", Title: "One", Needs: []string{"T1"}}})

	if err == nil || !strings.Contains(err.Error(), "cycle") {
		t.Errorf("err = %v, want a cycle", err)
	}
}

func TestAReferenceIsDueWhenEveryTaskThatCoversItPassedOrIsThisOne(t *testing.T) {
	tasks, err := Parse([]byte(file))
	if err != nil {
		t.Fatal(err)
	}

	due, pending := Due(tasks, "T1", map[string]bool{})
	if len(due) != 0 || !slices.Equal(pending, []string{"UC-001", "UC-002", "UC-003"}) {
		t.Errorf("T1: due %v, pending %v; want nothing due, because T2 also covers UC-001", due, pending)
	}

	due, pending = Due(tasks, "T2", map[string]bool{"T1": true, "T3": true})
	if !slices.Equal(due, []string{"UC-001", "UC-002", "UC-003"}) || len(pending) != 0 {
		t.Errorf("T2: due %v, pending %v; want everything due", due, pending)
	}

	due, pending = Due(tasks, "T3", map[string]bool{"T1": true})
	if !slices.Equal(due, []string{"UC-003"}) || !slices.Equal(pending, []string{"UC-001", "UC-002"}) {
		t.Errorf("T3: due %v, pending %v; want UC-003 due and the rest pending", due, pending)
	}
}

func TestAReferenceNoTaskCoversIsNeitherDueNorPending(t *testing.T) {
	tasks := []Task{{ID: "T1", Title: "Add"}}

	due, pending := Due(tasks, "T1", nil)

	if len(due)+len(pending) != 0 {
		t.Errorf("due %v, pending %v; want neither", due, pending)
	}
}
