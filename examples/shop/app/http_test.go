package app

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

func do(h http.Handler, method, path string, form url.Values) *httptest.ResponseRecorder {
	var r *http.Request
	if form != nil {
		r = httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		r = httptest.NewRequest(method, path, nil)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// donePath is the address that marks the task done.
func donePath(t Task) string {
	return "/tasks/" + strconv.Itoa(t.ID) + "/done"
}

// rowOf returns the page row of the task with the given description.
func rowOf(t *testing.T, h http.Handler, description string) string {
	t.Helper()
	body := do(h, "GET", "/", nil).Body.String()
	for _, row := range strings.Split(body, "</li>") {
		if strings.Contains(row, description) {
			return row
		}
	}
	t.Fatalf("no row for %q: %s", description, body)
	return ""
}

// UC-001: posting a description adds an open task and the page shows it (BR-002).
func TestHTTPAddTask(t *testing.T) {
	l := NewList()
	h := NewHandler(l)
	w := do(h, "POST", "/tasks", url.Values{"description": {"Buy milk"}})
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/" {
		t.Fatalf("code %d location %q", w.Code, w.Header().Get("Location"))
	}
	if row := rowOf(t, h, "Buy milk"); !strings.Contains(row, " - open") {
		t.Fatalf("row: %s", row)
	}
}

// UC-001: a blank description gives 400 with the message and adds nothing (BR-001).
func TestHTTPAddEmpty(t *testing.T) {
	l := NewList()
	w := do(NewHandler(l), "POST", "/tasks", url.Values{"description": {"  "}})
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "A task needs a description") {
		t.Fatalf("code %d body %s", w.Code, w.Body.String())
	}
	if len(l.Tasks()) != 0 {
		t.Fatal("list should be unchanged")
	}
}

// UC-002: marking a task done redirects and the page shows it as done (BR-003).
func TestHTTPMarkDone(t *testing.T) {
	l := NewList()
	a, _ := l.Add("Buy milk")
	h := NewHandler(l)
	w := do(h, "POST", donePath(a), nil)
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/" {
		t.Fatalf("code %d location %q", w.Code, w.Header().Get("Location"))
	}
	if row := rowOf(t, h, "Buy milk"); !strings.Contains(row, " - done") {
		t.Fatalf("row: %s", row)
	}
}

// UC-002 (1b): marking an already done task redirects again and it stays done.
func TestHTTPMarkDoneTwice(t *testing.T) {
	l := NewList()
	a, _ := l.Add("Buy milk")
	h := NewHandler(l)
	do(h, "POST", donePath(a), nil)
	w := do(h, "POST", donePath(a), nil)
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/" {
		t.Fatalf("code %d location %q", w.Code, w.Header().Get("Location"))
	}
	if row := rowOf(t, h, "Buy milk"); !strings.Contains(row, " - done") {
		t.Fatalf("row: %s", row)
	}
}

// UC-002 (1a): an unknown or non-numeric task gives 404 "task not found" and the open task stays open.
func TestHTTPMarkDoneNotFound(t *testing.T) {
	l := NewList()
	l.Add("Buy milk")
	h := NewHandler(l)
	for _, p := range []string{"/tasks/42/done", "/tasks/abc/done"} {
		w := do(h, "POST", p, nil)
		if w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), "task not found") {
			t.Fatalf("%s: code %d body %s", p, w.Code, w.Body.String())
		}
	}
	if row := rowOf(t, h, "Buy milk"); !strings.Contains(row, " - open") {
		t.Fatalf("row: %s", row)
	}
}

// UC-003: the page shows every task, in the order added, with its state (BR-003, BR-004).
func TestHTTPPageListsAll(t *testing.T) {
	l := NewList()
	l.Add("alpha")
	b, _ := l.Add("beta")
	l.Add("gamma")
	l.MarkDone(b.ID)
	w := do(NewHandler(l), "GET", "/", nil)
	body := w.Body.String()
	if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("code %d", w.Code)
	}
	ia, ib, ig := strings.Index(body, "alpha"), strings.Index(body, "beta"), strings.Index(body, "gamma")
	if ia < 0 || !(ia < ib && ib < ig) {
		t.Fatalf("order wrong: %s", body)
	}
	h := NewHandler(l)
	for desc, state := range map[string]string{"alpha": " - open", "beta": " - done", "gamma": " - open"} {
		if row := rowOf(t, h, desc); !strings.Contains(row, state) {
			t.Fatalf("%s should show %q: %s", desc, state, row)
		}
	}
}

// UC-003: with no tasks the page says the list is empty, and viewing changes nothing.
func TestHTTPPageEmpty(t *testing.T) {
	l := NewList()
	w := do(NewHandler(l), "GET", "/", nil)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "empty") {
		t.Fatalf("code %d body %s", w.Code, w.Body.String())
	}
	if len(l.Tasks()) != 0 {
		t.Fatal("GET must not change the list")
	}
}

// UC-003: descriptions containing HTML are escaped on the page.
func TestHTTPPageEscapes(t *testing.T) {
	l := NewList()
	l.Add("<b>x</b>")
	body := do(NewHandler(l), "GET", "/", nil).Body.String()
	if strings.Contains(body, "<b>x</b>") || !strings.Contains(body, "&lt;b&gt;x") {
		t.Fatalf("not escaped: %s", body)
	}
}
