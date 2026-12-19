package taskfile

import (
	"os"
	"strings"
	"testing"
)

func TestTheExampleOfTheInstructionTaskSplitIsValid(t *testing.T) {
	text, err := os.ReadFile("../../.apm/instructions/task-split.instructions.md")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, ok := strings.Cut(string(text), "```yaml\n")
	example, _, closed := strings.Cut(rest, "```")
	if !ok || !closed {
		t.Fatal("the instruction has no example in a yaml block")
	}

	f, err := Parse([]byte(example))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if problems := Check(f); len(problems) > 0 || len(f.Tasks) != 2 {
		t.Errorf("problems = %+v, tasks = %d; want a valid file of two tasks", problems, len(f.Tasks))
	}
}

// The example workspace of the repository installs this package. Its task
// file must read here as it reads in the engine.
func TestTheTaskFileOfTheExampleWorkspaceIsValid(t *testing.T) {
	src, err := os.ReadFile("../../../../examples/shop/plans/PLAN-001-todo-web-app.tasks.yaml")
	if err != nil {
		t.Fatal(err)
	}

	f, err := Parse(src)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if problems := Check(f); len(problems) > 0 || len(f.Tasks) != 7 {
		t.Errorf("problems = %+v, tasks = %d; want a valid file of seven tasks", problems, len(f.Tasks))
	}
}
