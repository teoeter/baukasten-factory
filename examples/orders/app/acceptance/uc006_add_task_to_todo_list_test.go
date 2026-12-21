package acceptance_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// uc006Run runs a script against the todo logic of the React app (app/web/src/todos.js)
// and returns what the script prints.
func uc006Run(t *testing.T, script string) []byte {
	t.Helper()
	path, err := filepath.Abs("../web/src/todos.js")
	if err != nil {
		t.Fatalf("path: %v", err)
	}
	src := "import {addTask} from \"file://" + path + "\";\n" + script
	out, err := exec.Command("node", "--input-type=module", "-e", src).CombinedOutput()
	if err != nil {
		t.Fatalf("node failed: %v\n%s", err, out)
	}
	return out
}

// uc006Vitest runs a Vitest spec against the screen of the React app (app/web/src/App.jsx).
// The body is the code of one test; it can use App, render, screen, fireEvent and expect,
// and the helper add(text) that types a description in the only text box and clicks the
// button outside the list items (the add button, wherever it sits). Controls are found
// by role, not by wording, because the specs leave the wording open.
func uc006Vitest(t *testing.T, body string) {
	t.Helper()
	web, err := filepath.Abs("../web")
	if err != nil {
		t.Fatalf("path: %v", err)
	}
	dir, err := os.MkdirTemp(web, "uc006-")
	if err != nil {
		t.Fatalf("temp dir: %v", err)
	}
	defer os.RemoveAll(dir)
	spec := `import { it, expect, afterEach } from 'vitest'
import { render, screen, fireEvent, cleanup } from '@testing-library/react'
import App from '` + filepath.ToSlash(filepath.Join(web, "src", "App.jsx")) + `'

afterEach(cleanup)

function add(text) {
  const box = screen.getByRole('textbox')
  fireEvent.change(box, { target: { value: text } })
  const outside = screen.getAllByRole('button').filter((b) => !b.closest('li'))
  const form = box.closest('form')
  const own = form ? outside.filter((b) => form.contains(b)) : []
  fireEvent.click((own.length ? own : outside)[0])
}

it('scenario', () => {
` + body + `
})
`
	if err := os.WriteFile(filepath.Join(dir, "scenario.test.jsx"), []byte(spec), 0o644); err != nil {
		t.Fatalf("write spec: %v", err)
	}
	cmd := exec.Command("npx", "vitest", "run", "--root", web, filepath.Base(dir))
	cmd.Dir = web
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the screen does not show what the flow says: %v\n%s", err, strings.TrimSpace(string(out)))
	}
}

// Main flow: the professional writes a description, asks to add the task, and it is added to the list as open.
func TestUC006_Main(t *testing.T) {
	out := uc006Run(t, `
let l = addTask([], "first");
l = addTask(l, "write report");
console.log(JSON.stringify(l));
`)
	var tasks []struct {
		Description string `json:"description"`
		Done        bool   `json:"done"`
	}
	if err := json.Unmarshal(out, &tasks); err != nil {
		t.Fatalf("output is not a list of tasks: %v\n%s", err, out)
	}
	if len(tasks) != 2 {
		t.Fatalf("list has %d tasks, want 2", len(tasks))
	}
	if tasks[0].Description != "first" {
		t.Errorf("tasks[0] = %+v, want %q unchanged", tasks[0], "first")
	}
	if tasks[1].Description != "write report" || tasks[1].Done {
		t.Errorf("tasks[1] = %+v, want open task %q", tasks[1], "write report")
	}
}

// Alternative flow 2a: the task has no description, so the professional is told that a task needs a description and no task is added.
func TestUC006_Alt2a(t *testing.T) {
	out := uc006Run(t, `
const results = [];
for (const d of ["", "   "]) {
  const before = addTask([], "first");
  const snapshot = JSON.stringify(before);
  let message = null;
  let returned = null;
  try { returned = addTask(before, d); } catch (e) { message = String(e && e.message); }
  // refused with the message, the given list is not changed, and no longer list came back
  results.push(message !== null && /a task needs a description/i.test(message)
    && JSON.stringify(before) === snapshot && returned === null);
}
// BR-006 at its limit: the shortest description is accepted.
let ok = true;
try { ok = addTask([], "a").length === 1; } catch (e) { ok = false; }
results.push(ok);
console.log(JSON.stringify(results));
`)
	var got []bool
	if err := json.Unmarshal(out, &got); err != nil || len(got) != 3 {
		t.Fatalf("unexpected output %q: %v", out, err)
	}
	if !got[0] {
		t.Error("an empty description was not refused with 'a task needs a description'")
	}
	if !got[1] {
		t.Error("a description of only spaces was not refused with 'a task needs a description'")
	}
	if !got[2] {
		t.Error("a one-character description was refused, want it accepted")
	}

	// The screen tells the professional and the list stays as it was.
	for _, d := range []string{"", "   "} {
		uc006Vitest(t, `
  render(<App />)
  add('first')
  expect(screen.getAllByRole('listitem').length).toBe(1)
  expect(document.body.textContent).not.toMatch(/needs a description/i)
  add(`+"`"+d+"`"+`)
  expect(document.body.textContent).toMatch(/a task needs a description/i)
  expect(screen.getAllByRole('listitem').length).toBe(1)
  expect(screen.getAllByRole('listitem')[0].textContent).toContain('first')
`)
	}
}
