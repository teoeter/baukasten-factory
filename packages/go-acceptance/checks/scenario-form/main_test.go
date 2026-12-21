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

func TestCodeOfAnEarlierPassIsNoChangeOfTheScenariosStep(t *testing.T) {
	// A later gate sent the run back, so the step runs again. The code of the
	// first pass is in the workspace, and the build wrote it, not this step.
	req := changeRequest(t, "abc", "app/list.go", "app/acceptance/uc001_test.go")
	req.Run.Rework = true

	findings, err := check(req)

	wantRules(t, findings, err)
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

// lender is a scenario of UC-001 that declares a type, a variable, a
// constant and a function, and uses them itself.
const lender = `package acceptance_test

import (
	"testing"

	"app"
)

type uc001Case struct{ in, want int }

var uc001Cases = []uc001Case{{2, 4}}

const uc001Limit = 2

func uc001Two() int { return 2 }

func TestUC001_Main(t *testing.T) {
	for _, c := range uc001Cases {
		if c.in > uc001Limit || app.Double(c.in) != c.want || uc001Two() != 2 {
			t.Fatal("wrong")
		}
	}
}
`

func TestAScenarioFileThatUsesItsOwnTypesVariablesAndConstantsPasses(t *testing.T) {
	findings, err := check(fixture.Request(t, map[string]string{
		"app/acceptance/uc001_test.go": lender,
		"app/acceptance/uc002_test.go": strings.ReplaceAll(lender, "001", "002"),
	}))

	wantRules(t, findings, err)
}

func TestAScenarioFileThatUsesATypeVariableConstantOrFunctionValueOfAnotherFileIsReported(t *testing.T) {
	for _, tc := range []struct {
		name, use, borrowed string
	}{
		{"type", "var c uc001Case\n\tif app.Double(c.in) != c.want {", "uc001Case"},
		{"variable", "if app.Double(len(uc001Cases)) != 2 {", "uc001Cases"},
		{"constant", "if app.Double(uc001Limit) != 4 {", "uc001Limit"},
		{"function value", "f := uc001Two\n\tif app.Double(f()) != 4 {", "uc001Two"},
		{"map key", "m := map[int]bool{uc001Limit: true}\n\tif !m[app.Double(1)] {", "uc001Limit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			borrower := "package acceptance_test\n\nimport (\n\t\"testing\"\n\n\t\"app\"\n)\n\nfunc TestUC002_Main(t *testing.T) {\n\t" + tc.use + "\n\t\tt.Fatal(\"wrong\")\n\t}\n}\n"

			findings, err := check(fixture.Request(t, map[string]string{
				"app/acceptance/uc001_test.go": lender,
				"app/acceptance/uc002_test.go": borrower,
			}))

			wantRules(t, findings, err, "shared-helper")
			if f := findings[0]; f.Artifact != "app/acceptance/uc002_test.go" || !strings.Contains(f.Message, tc.borrowed) || !strings.Contains(f.Message, "app/acceptance/uc001_test.go") {
				t.Errorf("finding = %+v, want the use in uc002_test.go, naming %s and the file that declares it", f, tc.borrowed)
			}
		})
	}
}

func TestAMethodOnATypeOfAnotherFileIsReported(t *testing.T) {
	borrower := "package acceptance_test\n\nimport (\n\t\"testing\"\n\n\t\"app\"\n)\n\nfunc (c uc001Case) double() int { return app.Double(c.in) }\n\nfunc TestUC002_Main(t *testing.T) {\n\tif (uc002Value{}).in != 0 {\n\t\tt.Fatal(\"wrong\")\n\t}\n}\n\ntype uc002Value struct{ in int }\n"

	findings, err := check(fixture.Request(t, map[string]string{
		"app/acceptance/uc001_test.go": lender,
		"app/acceptance/uc002_test.go": borrower,
	}))

	wantRules(t, findings, err, "shared-helper")
}

func TestALocalOrAParameterThatHidesANameOfAnotherFileIsNotReported(t *testing.T) {
	shadow := `package acceptance_test

import (
	"testing"

	"app"
)

func uc002Check(t *testing.T, uc001Limit int) {
	type uc001Case struct{ in int }
	var uc001Cases = []uc001Case{{uc001Limit}}
	if app.Double(uc001Cases[0].in) != 4 {
		t.Fatal("wrong")
	}
}

func TestUC002_Main(t *testing.T) {
	uc002Check(t, 2)
}
`

	findings, err := check(fixture.Request(t, map[string]string{
		"app/acceptance/uc001_test.go": lender,
		"app/acceptance/uc002_test.go": shadow,
	}))

	wantRules(t, findings, err)
}
