package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go-tdd/internal/fixture"
	"go-tdd/internal/protocol"
)

const (
	// tripleScenario is the scenario of UC-002. It calls a function that
	// does not exist yet, so it does not compile.
	tripleScenario = "package acceptance_test\n\nimport (\n\t\"testing\"\n\n\t\"app\"\n)\n\n// UC-002: tripling.\nfunc TestUC002_Main(t *testing.T) {\n\tif app.Triple(2) != 6 {\n\t\tt.Fatal(\"wrong\")\n\t}\n}\n"
	// laterTest is a test of UC-003 beside the code. It fails.
	laterTest = "package app\n\nimport \"testing\"\n\n// UC-003: later.\nfunc TestUC003_Main(t *testing.T) {\n\tt.Fatal(\"not built yet\")\n}\n"
)

func withPendingWork(t *testing.T) protocol.Request {
	t.Helper()
	return fixture.Request(t, map[string]string{
		"app/go.mod":                          goMod,
		"app/double.go":                       source,
		"app/double_test.go":                  strings.Replace(test, "WANT", "4", 1),
		"app/acceptance/uc002_triple_test.go": tripleScenario,
		"app/later_test.go":                   laterTest,
	})
}

func TestInsideATaskTheScenariosAndTestsOfPendingUseCasesDoNotRun(t *testing.T) {
	req := withPendingWork(t)
	req.Task = &protocol.Task{ID: "T1", Due: []string{"UC-001"}, Pending: []string{"UC-002", "UC-003"}}

	findings, err := check(req)

	if err != nil || len(findings) != 0 {
		t.Errorf("findings = %+v, err = %v; want none", findings, err)
	}
	if _, err := os.Stat(filepath.Join(req.Workspace, "app", "acceptance", "uc002_triple_test.go")); err != nil {
		t.Errorf("the scenario is gone from the workspace: %v", err)
	}
}

func TestOutsideATaskEveryScenarioRuns(t *testing.T) {
	findings, _ := check(withPendingWork(t))

	if !slices.Equal(fixture.Rules(findings), []string{"go-vet"}) {
		t.Errorf("findings = %+v, want vet to report the scenario that does not compile", findings)
	}
}

func TestInsideATaskTheScenariosOfDueUseCasesRun(t *testing.T) {
	req := withPendingWork(t)
	req.Task = &protocol.Task{ID: "T3", Due: []string{"UC-002", "UC-003"}}

	findings, _ := check(req)

	if !slices.Equal(fixture.Rules(findings), []string{"go-vet"}) {
		t.Errorf("findings = %+v, want vet to report the scenario of UC-002, which is due", findings)
	}
}

func TestAFailureInsideATaskSaysWhatWasLeftOut(t *testing.T) {
	req := withPendingWork(t)
	if err := os.WriteFile(filepath.Join(req.Workspace, "app", "double_test.go"), []byte(strings.Replace(test, "WANT", "5", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	req.Task = &protocol.Task{ID: "T1", Pending: []string{"UC-002", "UC-003"}}

	findings, _ := check(req)

	if len(findings) != 1 || findings[0].Rule != "go-test" || !strings.Contains(findings[0].Message, "without the scenarios of the pending use cases UC-002, UC-003") {
		t.Errorf("findings = %+v, want the failed test, with what was left out", findings)
	}
}
