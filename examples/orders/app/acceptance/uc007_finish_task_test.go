package acceptance_test

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"testing"
)

// uc007Task is a task of the todo list as the product returns it.
type uc007Task struct {
	Description string `json:"description"`
	Done        bool   `json:"done"`
}

// uc007Tasks runs a script against the todo logic of the React app (app/web/src/todos.js)
// and reads the list of tasks that the script prints as JSON.
func uc007Tasks(t *testing.T, script string) []uc007Task {
	t.Helper()
	path, err := filepath.Abs("../web/src/todos.js")
	if err != nil {
		t.Fatalf("path: %v", err)
	}
	src := "import {addTask, markDone} from \"file://" + path + "\";\n" + script
	out, err := exec.Command("node", "--input-type=module", "-e", src).CombinedOutput()
	if err != nil {
		t.Fatalf("node failed: %v\n%s", err, out)
	}
	var tasks []uc007Task
	if err := json.Unmarshal(out, &tasks); err != nil {
		t.Fatalf("output is not a list of tasks: %v\n%s", err, out)
	}
	return tasks
}

// Main flow: the professional marks an open task as done, and it stays in the list while the others are unchanged.
func TestUC007_Main(t *testing.T) {
	tasks := uc007Tasks(t, `
let l = [];
l = addTask(l, "first");
l = addTask(l, "second");
l = addTask(l, "third");
l = markDone(l, l[1].id);
console.log(JSON.stringify(l));
`)
	if len(tasks) != 3 {
		t.Fatalf("list has %d tasks after marking done, want 3", len(tasks))
	}
	want := []uc007Task{{"first", false}, {"second", true}, {"third", false}}
	for i, w := range want {
		if tasks[i] != w {
			t.Errorf("tasks[%d] = %+v, want %+v", i, tasks[i], w)
		}
	}
}
