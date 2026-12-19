package acceptance_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"app"
)

// uc003Page gets the page of the list as the user sees it.
func uc003Page(t *testing.T, l *app.List) string {
	t.Helper()
	w := httptest.NewRecorder()
	app.NewHandler(l).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want 200", w.Code)
	}
	return w.Body.String()
}

// The user sees all tasks in the order they were added, each with its state.
func TestUC003_Main(t *testing.T) {
	l := app.NewList()
	var second app.Task
	for _, description := range []string{"Buy milk", "Call mum", "Pay rent"} {
		task, err := l.Add(description)
		if err != nil {
			t.Fatal(err)
		}
		if description == "Call mum" {
			second = task
		}
	}
	if err := l.MarkDone(second.ID); err != nil {
		t.Fatal(err)
	}

	body := uc003Page(t, l)
	a := strings.Index(body, "Buy milk")
	b := strings.Index(body, "Call mum")
	c := strings.Index(body, "Pay rent")
	if a < 0 || b < 0 || c < 0 {
		t.Fatalf("the page must show every task, got:\n%s", body)
	}
	if !(a < b && b < c) {
		t.Error("tasks must be shown oldest first (BR-004)")
	}
	if !strings.Contains(body[b:c], "done") || strings.Contains(body[b:c], "open") {
		t.Error("the done task must be shown as done and not as open")
	}
	if !strings.Contains(body[a:b], "open") || strings.Contains(body[a:b], "- done") {
		t.Error("an open task must be shown as open and not as done")
	}
	if got := len(l.Tasks()); got != 3 {
		t.Errorf("seeing the list must not change it, it has %d tasks", got)
	}
}

// The list has no tasks: the user is told that it is empty.
func TestUC003_Alt2a(t *testing.T) {
	l := app.NewList()
	body := uc003Page(t, l)
	if !strings.Contains(strings.ToLower(body), "empty") {
		t.Errorf("the page must say the list is empty, got:\n%s", body)
	}
	if n := len(l.Tasks()); n != 0 {
		t.Errorf("the list must stay empty, it has %d tasks", n)
	}
}
