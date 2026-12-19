package acceptance_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"app"
)

// uc001Post sends a form to the list as the user does.
func uc001Post(l *app.List, path string, form url.Values) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	app.NewHandler(l).ServeHTTP(w, r)
	return w
}

// uc001Page gets the page of the list as the user sees it.
func uc001Page(t *testing.T, l *app.List) string {
	t.Helper()
	w := httptest.NewRecorder()
	app.NewHandler(l).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want 200", w.Code)
	}
	return w.Body.String()
}

// The user gives a description, and the task is added as an open task.
func TestUC001_Main(t *testing.T) {
	l := app.NewList()
	if _, err := l.Add("Buy milk"); err != nil {
		t.Fatalf("adding a task with a description failed: %v", err)
	}
	tasks := l.Tasks()
	if len(tasks) != 1 {
		t.Fatalf("the list has %d tasks, want 1", len(tasks))
	}
	if tasks[0].Description != "Buy milk" {
		t.Errorf("description = %q, want %q", tasks[0].Description, "Buy milk")
	}
	if tasks[0].Done {
		t.Error("a new task must be open (BR-002)")
	}
	{
		l := app.NewList()
		w := uc001Post(l, "/tasks", url.Values{"description": {"Buy milk"}})
		if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/" {
			t.Fatalf("POST /tasks = %d to %q, want a redirect to /", w.Code, w.Header().Get("Location"))
		}
		if body := uc001Page(t, l); !strings.Contains(body, "Buy milk") || !strings.Contains(body, "open") {
			t.Errorf("the page must show the new task as open, got:\n%s", body)
		}
	}
}

// The description is empty or only blank space: the task is refused and nothing is added.
func TestUC001_Alt2a(t *testing.T) {
	for _, description := range []string{"", " ", "   \t\n"} {
		l := app.NewList()
		_, err := l.Add(description)
		if !errors.Is(err, app.ErrEmptyDescription) {
			t.Errorf("Add(%q) error = %v, want ErrEmptyDescription", description, err)
		}
		if n := len(l.Tasks()); n != 0 {
			t.Errorf("Add(%q) left %d tasks, want 0", description, n)
		}
	}
	l := app.NewList()
	if _, err := l.Add("x"); err != nil {
		t.Errorf("a one character description must be accepted: %v", err)
	}
	{
		for _, description := range []string{"", "   "} {
			l := app.NewList()
			w := uc001Post(l, "/tasks", url.Values{"description": {description}})
			if w.Code != http.StatusBadRequest {
				t.Errorf("POST /tasks with %q = %d, want 400", description, w.Code)
			}
			if !strings.Contains(w.Body.String(), app.ErrEmptyDescription.Error()) {
				t.Errorf("the page must tell the user that a task needs a description, got:\n%s", w.Body.String())
			}
			if n := len(l.Tasks()); n != 0 {
				t.Errorf("nothing may be added, the list has %d tasks", n)
			}
		}
	}
}
