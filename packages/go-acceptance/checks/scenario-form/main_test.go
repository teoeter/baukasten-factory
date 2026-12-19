package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go-acceptance/internal/fixture"
	"go-acceptance/internal/protocol"
)

const good = "package acceptance_test\n\nimport (\n\t\"testing\"\n\n\t\"app\"\n)\n\nfunc TestUC001_Main(t *testing.T) {\n\tif app.Double(2) != 4 {\n\t\tt.Fatal(\"wrong\")\n\t}\n}\n"

func wantRules(t *testing.T, findings []protocol.Finding, err error, want ...string) {
	t.Helper()
	if want == nil {
		want = []string{}
	}
	if err != nil || !slices.Equal(fixture.Rules(findings), want) {
		t.Fatalf("findings = %+v, err = %v; want rules %v", findings, err, want)
	}
}

func TestAWellFormedScenarioPasses(t *testing.T) {
	findings, err := check(fixture.Request(t, map[string]string{"app/acceptance/uc001_test.go": good}))

	wantRules(t, findings, err)
}

func TestEachFormRuleIsReported(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		rule  string
	}{
		{"package app", map[string]string{"app/acceptance/uc001_test.go": strings.Replace(good, "package acceptance_test", "package app", 1)}, "package-name"},
		{"package acceptance", map[string]string{"app/acceptance/uc001_test.go": strings.Replace(good, "package acceptance_test", "package acceptance", 1)}, "package-name"},
		{"foreign import", map[string]string{"app/acceptance/uc001_test.go": strings.Replace(good, "\"app\"", "\"app\"\n\t\"github.com/x/y\"", 1)}, "import"},
		{"internal import", map[string]string{"app/acceptance/uc001_test.go": strings.Replace(good, "\"app\"", "\"app\"\n\t\"app/internal/store\"", 1)}, "import"},
		{"unsafe import", map[string]string{"app/acceptance/uc001_test.go": strings.Replace(good, "\"app\"", "\"app\"\n\t\"unsafe\"", 1)}, "import"},
		{"empty body", map[string]string{"app/acceptance/uc001_test.go": "package acceptance_test\n\nimport \"testing\"\n\nfunc TestUC001_Main(t *testing.T) {\n}\n"}, "empty-scenario"},
		{"skip", map[string]string{"app/acceptance/uc001_test.go": strings.Replace(good, "\tif app", "\tt.Skip(\"later\")\n\tif app", 1)}, "skipped-scenario"},
		{"unformatted", map[string]string{"app/acceptance/uc001_test.go": strings.Replace(good, "2) != 4", "2)   !=   4", 1)}, "gofmt"},
		{"does not parse", map[string]string{"app/acceptance/uc001_test.go": "package acceptance_test\n\nfunc (\n"}, "syntax"},
		{"helper file", map[string]string{"app/acceptance/uc001_test.go": good, "app/acceptance/helper.go": "package acceptance_test\n\nfunc helper() {}\n"}, "not-a-test-file"},
		{"no scenario", map[string]string{"app/acceptance/uc001_test.go": "package acceptance_test\n\nfunc helper() {}\n"}, "no-scenario"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			findings, err := check(fixture.Request(t, c.files))

			wantRules(t, findings, err, c.rule)
		})
	}
}

func TestTheModulePathComesFromGoMod(t *testing.T) {
	shop := strings.Replace(good, "\"app\"", "\"shop\"", 1)
	findings, err := check(fixture.Request(t, map[string]string{
		"app/go.mod":                   "module shop\n\ngo 1.25\n",
		"app/acceptance/uc001_test.go": shop,
	}))
	wantRules(t, findings, err)

	findings, err = check(fixture.Request(t, map[string]string{
		"app/go.mod":                   "module shop\n\ngo 1.25\n",
		"app/acceptance/uc001_test.go": good,
	}))
	wantRules(t, findings, err, "import")
}

func TestAnUnreadableGoModIsAnError(t *testing.T) {
	req := fixture.Request(t, map[string]string{"app/acceptance/uc001_test.go": good})
	if err := os.MkdirAll(filepath.Join(req.Workspace, "app", "go.mod"), 0o755); err != nil {
		t.Fatal(err)
	}

	if _, err := check(req); err == nil {
		t.Fatal("want an error for a go.mod that cannot be read")
	}
}

func changeRequest(t *testing.T, base string, changed ...string) protocol.Request {
	req := fixture.Request(t, map[string]string{
		"app/list.go":                  "package app\n",
		"app/acceptance/uc001_test.go": good,
	})
	req.Base, req.Changed = base, changed
	req.Run = &protocol.RunInfo{ID: "r1", Dir: "/w/.factory/runs/r1"}
	return req
}

func TestAChangeOutsideTheScenariosIsReported(t *testing.T) {
	findings, err := check(changeRequest(t, "abc", "app/list.go", "app/acceptance/uc001_test.go"))

	wantRules(t, findings, err, "outside-acceptance")
	if findings[0].Artifact != "app/list.go" {
		t.Errorf("artifact = %q, want app/list.go", findings[0].Artifact)
	}
}

func TestCodeThatDidNotChangeIsLeftAlone(t *testing.T) {
	findings, err := check(changeRequest(t, "abc", "app/acceptance/uc001_test.go"))

	wantRules(t, findings, err)
}

func TestAFinishedChangeOutsideARunMayChangeTheCode(t *testing.T) {
	req := changeRequest(t, "abc", "app/list.go", "app/acceptance/uc001_test.go")
	req.Run = nil

	findings, err := check(req)

	wantRules(t, findings, err)
}

func TestWithoutABaseNoChangeIsJudged(t *testing.T) {
	findings, err := check(changeRequest(t, "", "app/list.go"))

	wantRules(t, findings, err)
}

// ownHelper is a scenario of UC-001 that declares and calls its own helper.
const ownHelper = "package acceptance_test\n\nimport (\n\t\"testing\"\n\n\t\"app\"\n)\n\nfunc uc001Two() int { return 2 }\n\nfunc TestUC001_Main(t *testing.T) {\n\tif app.Double(uc001Two()) != 4 {\n\t\tt.Fatal(\"wrong\")\n\t}\n}\n"

func TestAScenarioFileThatCallsItsOwnHelperPasses(t *testing.T) {
	findings, err := check(fixture.Request(t, map[string]string{
		"app/acceptance/uc001_test.go": ownHelper,
		"app/acceptance/uc002_test.go": strings.ReplaceAll(ownHelper, "001", "002"),
	}))

	wantRules(t, findings, err)
}

func TestAScenarioFileThatCallsAHelperOfAnotherFileIsReported(t *testing.T) {
	borrower := "package acceptance_test\n\nimport (\n\t\"testing\"\n\n\t\"app\"\n)\n\nfunc TestUC002_Main(t *testing.T) {\n\tif app.Double(uc001Two()) != 4 {\n\t\tt.Fatal(\"wrong\")\n\t}\n}\n"

	findings, err := check(fixture.Request(t, map[string]string{
		"app/acceptance/uc001_test.go": ownHelper,
		"app/acceptance/uc002_test.go": borrower,
	}))

	wantRules(t, findings, err, "shared-helper")
	f := findings[0]
	if f.Artifact != "app/acceptance/uc002_test.go" || f.Line != 10 || !strings.Contains(f.Message, "uc001Two") || !strings.Contains(f.Message, "app/acceptance/uc001_test.go") {
		t.Errorf("finding = %+v, want the call in uc002_test.go, naming uc001Two and the file that declares it", f)
	}
}

func TestALocalNameThatHidesAHelperOfAnotherFileIsNotReported(t *testing.T) {
	shadow := "package acceptance_test\n\nimport (\n\t\"testing\"\n\n\t\"app\"\n)\n\nfunc TestUC002_Main(t *testing.T) {\n\tuc001Two := func() int { return 2 }\n\tif app.Double(uc001Two()) != 4 {\n\t\tt.Fatal(\"wrong\")\n\t}\n}\n"

	findings, err := check(fixture.Request(t, map[string]string{
		"app/acceptance/uc001_test.go": ownHelper,
		"app/acceptance/uc002_test.go": shadow,
	}))

	wantRules(t, findings, err)
}
