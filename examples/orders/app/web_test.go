package app

import (
	"os"
	"strings"
	"testing"
)

// UC-005: removing a task. UC-006: adding a task. UC-007: finishing a task.
// UC-008: viewing the todo list. The React app in web/ shows these flows in
// its Vitest tests; this test checks that those tests exist and name each use case.
func TestWebTestsNameTheTodoUseCases(t *testing.T) {
	data, err := os.ReadFile("web/src/App.test.jsx")
	if err != nil {
		t.Fatalf("the web unit tests are missing: %v", err)
	}
	text := string(data)
	for _, id := range []string{"UC-005", "UC-006", "UC-007", "UC-008"} {
		if !strings.Contains(text, id) {
			t.Errorf("web/src/App.test.jsx does not name %s", id)
		}
	}
}
