package ledger

import (
	"os"
	"strings"
	"testing"
)

func TestTheTaskFileOfTheExampleIsValid(t *testing.T) {
	src, err := os.ReadFile("../../../examples/shop/plans/PLAN-001-todo-web-app.tasks.yaml")
	if err != nil {
		t.Fatal(err)
	}

	tasks, err := Parse(src)
	if err != nil || len(tasks) != 7 {
		t.Fatalf("tasks = %d, err = %v; want the seven tasks of PLAN-001", len(tasks), err)
	}
}

func TestTheExampleOfTheInstructionTaskSplitIsValidForTheEngine(t *testing.T) {
	text, err := os.ReadFile("../../../packages/tasks/.apm/instructions/task-split.instructions.md")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut(string(text), "```yaml\n")
	example, _, _ := strings.Cut(rest, "```")

	if tasks, err := Parse([]byte(example)); err != nil || len(tasks) != 2 {
		t.Errorf("tasks = %d, err = %v; want the two tasks of the example", len(tasks), err)
	}
}
