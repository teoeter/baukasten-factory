package acceptance_test

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"app"
)

func donePath(id int) string { return "/tasks/" + strconv.Itoa(id) + "/done" }

func addTask(t *testing.T, l *app.List, description string) app.Task {
	t.Helper()
	task, err := l.Add(description)
	if err != nil {
		t.Fatal(err)
	}
	return task
}

// The user says which open task is done, and the task is shown as done.
func TestUC002_Main(t *testing.T) {
	l := app.NewList()
	first := addTask(t, l, "Buy milk")
	second := addTask(t, l, "Call mum")
	w := post(l, donePath(first.ID), url.Values{})
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/" {
		t.Fatalf("POST done = %d to %q, want a redirect to /", w.Code, w.Header().Get("Location"))
	}
	tasks := l.Tasks()
	if len(tasks) != 2 {
		t.Fatalf("the list has %d tasks, want 2 (BR-003)", len(tasks))
	}
	if !tasks[0].Done {
		t.Error("the named task must be done")
	}
	if tasks[1].ID != second.ID || tasks[1].Done {
		t.Error("the other task must stay open")
	}
	body := getPage(t, l)
	a, b := strings.Index(body, "Buy milk"), strings.Index(body, "Call mum")
	if a < 0 || b < 0 {
		t.Fatalf("the page must show both tasks, got:\n%s", body)
	}
	if !strings.Contains(body[a:b], "done") || strings.Contains(body[a:b], "open") {
		t.Errorf("the page must show the named task as done, got:\n%s", body)
	}
}

// The named task does not exist: the user is told, and nothing changes.
func TestUC002_Alt1a(t *testing.T) {
	l := app.NewList()
	task := addTask(t, l, "Buy milk")
	if err := l.MarkDone(task.ID + 100); !errors.Is(err, app.ErrTaskNotFound) {
		t.Errorf("error = %v, want ErrTaskNotFound", err)
	}
	for _, path := range []string{donePath(task.ID + 100), "/tasks/abc/done"} {
		w := post(l, path, url.Values{})
		if w.Code != http.StatusNotFound {
			t.Errorf("POST %s = %d, want 404", path, w.Code)
		}
		if !strings.Contains(w.Body.String(), app.ErrTaskNotFound.Error()) {
			t.Errorf("POST %s must tell the user that the task was not found, got:\n%s", path, w.Body.String())
		}
	}
	if tasks := l.Tasks(); len(tasks) != 1 || tasks[0].Done {
		t.Errorf("the list must be unchanged, got %+v", tasks)
	}
}

// The named task is already done: it stays done.
func TestUC002_Alt1b(t *testing.T) {
	l := app.NewList()
	task := addTask(t, l, "Buy milk")
	if err := l.MarkDone(task.ID); err != nil {
		t.Fatal(err)
	}
	if err := l.MarkDone(task.ID); err != nil {
		t.Errorf("marking a done task again failed: %v", err)
	}
	if w := post(l, donePath(task.ID), url.Values{}); w.Code != http.StatusSeeOther {
		t.Errorf("marking a done task again on the page = %d, want a redirect to /", w.Code)
	}
	tasks := l.Tasks()
	if len(tasks) != 1 || !tasks[0].Done {
		t.Errorf("the task must stay on the list as done, got %+v", tasks)
	}
	if body := getPage(t, l); !strings.Contains(body, "done") || strings.Contains(body, "open") {
		t.Errorf("the page must show the task as done, got:\n%s", body)
	}
}
