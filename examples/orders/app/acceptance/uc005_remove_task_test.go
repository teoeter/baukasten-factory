package acceptance_test

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"testing"
)

// uc005Task is a task of the todo list as the product returns it.
type uc005Task struct {
	Description string `json:"description"`
	Done        bool   `json:"done"`
}

// uc005Tasks runs a script against the todo logic of the React app (app/web/src/todos.js)
// and reads the list of tasks that the script prints as JSON.
func uc005Tasks(t *testing.T, script string) []uc005Task {
	t.Helper()
	path, err := filepath.Abs("../web/src/todos.js")
	if err != nil {
		t.Fatalf("path: %v", err)
	}
	src := "import {addTask, markDone, removeTask} from \"file://" + path + "\";\n" + script
	out, err := exec.Command("node", "--input-type=module", "-e", src).CombinedOutput()
	if err != nil {
		t.Fatalf("node failed: %v\n%s", err, out)
	}
	var tasks []uc005Task
	if err := json.Unmarshal(out, &tasks); err != nil {
		t.Fatalf("output is not a list of tasks: %v\n%s", err, out)
	}
	return tasks
}

// Main flow: the professional chooses a task to remove, and the list shows the other tasks without it, unchanged.
func TestUC005_Main(t *testing.T) {
	tasks := uc005Tasks(t, `
let l = [];
l = addTask(l, "first");
l = addTask(l, "second");
l = addTask(l, "third");
l = markDone(l, l[2].id);
l = removeTask(l, l[1].id);
console.log(JSON.stringify(l));
`)
	if len(tasks) != 2 {
		t.Fatalf("list has %d tasks after removal, want 2", len(tasks))
	}
	if tasks[0].Description != "first" || tasks[0].Done {
		t.Errorf("tasks[0] = %+v, want open task %q", tasks[0], "first")
	}
	if tasks[1].Description != "third" || !tasks[1].Done {
		t.Errorf("tasks[1] = %+v, want done task %q", tasks[1], "third")
	}
}
