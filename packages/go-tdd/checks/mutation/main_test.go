package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"go-tdd/internal/fixture"
	"go-tdd/internal/protocol"
)

const goMod = "module app\n\ngo 1.25\n"

// greaterSrc has no mutant that behaves like the original: each one changes
// the result for some pair of numbers.
const greaterSrc = `package app

// Greater says whether a is greater than b.
func Greater(a, b int) bool {
	if a > b {
		return true
	}
	return false
}
`

const greaterStrong = `package app

import "testing"

func TestGreater(t *testing.T) {
	if !Greater(2, 1) {
		t.Error("2 is greater than 1")
	}
	if Greater(1, 2) {
		t.Error("1 is not greater than 2")
	}
	if Greater(1, 1) {
		t.Error("1 is not greater than 1")
	}
}
`

const greaterWeak = `package app

import "testing"

func TestGreater(t *testing.T) {
	Greater(1, 2)
}
`

const lessSrc = `package app

// Less says whether a is less than b.
func Less(a, b int) bool {
	if a < b {
		return true
	}
	return false
}
`

const lessWeak = `package app

import "testing"

func TestLess(t *testing.T) {
	Less(1, 2)
}
`

func run(t *testing.T, req protocol.Request) []protocol.Finding {
	t.Helper()
	findings, err := check(req)
	if err != nil {
		t.Fatal(err)
	}
	return findings
}

func TestStrongTestsPass(t *testing.T) {
	req := fixture.Request(t, map[string]string{
		"app/go.mod":       goMod,
		"app/calc.go":      greaterSrc,
		"app/calc_test.go": greaterStrong,
	})
	if got := run(t, req); len(got) != 0 {
		t.Fatalf("findings = %+v, want none", got)
	}
}

func TestTestsThatCheckNothingFail(t *testing.T) {
	// Greater and Less have four mutants each: enough for the score to count.
	req := fixture.Request(t, map[string]string{
		"app/go.mod":       goMod,
		"app/calc.go":      greaterSrc,
		"app/calc_test.go": greaterWeak,
		"app/less.go":      lessSrc,
		"app/less_test.go": lessWeak,
	})
	got := run(t, req)
	rules := fixture.Rules(got)
	if !slices.Contains(rules, "survived-mutant") || rules[len(rules)-1] != "mutation-score" {
		t.Fatalf("rules = %v, want survived-mutant findings and mutation-score last", rules)
	}
	if got[0].Artifact != "app/calc.go" || got[0].Line == 0 {
		t.Errorf("first finding = %+v, want app/calc.go with a line", got[0])
	}
	last := got[len(got)-1]
	if last.Artifact != "app" || last.Line != 0 {
		t.Errorf("score finding = %+v, want app without a line", last)
	}
	b, err := os.ReadFile(filepath.Join(req.Workspace, "app", "calc.go"))
	if err != nil || string(b) != greaterSrc {
		t.Errorf("the check changed the file in the workspace: %v\n%s", err, b)
	}
}

func TestASmallChangeDoesNotFailOnItsScore(t *testing.T) {
	// Greater has four mutants, fewer than minMutants: too few for a score.
	req := fixture.Request(t, map[string]string{
		"app/go.mod":       goMod,
		"app/calc.go":      greaterSrc,
		"app/calc_test.go": greaterWeak,
	})
	if got := run(t, req); len(got) != 0 {
		t.Fatalf("findings = %+v, want none", got)
	}
}

func TestOnlyChangedFilesAreMutated(t *testing.T) {
	req := fixture.Request(t, map[string]string{
		"app/go.mod":       goMod,
		"app/calc.go":      greaterSrc,
		"app/calc_test.go": greaterStrong,
		"app/less.go":      lessSrc,
		"app/less_test.go": lessWeak,
	})
	req.Base = "abc"
	req.Changed = []string{"app/calc.go"}
	if got := run(t, req); len(got) != 0 {
		t.Fatalf("findings = %+v, want none", got)
	}
}

func TestNothingChangedPasses(t *testing.T) {
	req := fixture.Request(t, map[string]string{
		"app/go.mod":       goMod,
		"app/calc.go":      greaterSrc,
		"app/calc_test.go": greaterWeak,
		"app/less.go":      lessSrc,
		"app/less_test.go": lessWeak,
	})
	req.Base = "abc"
	if got := run(t, req); len(got) != 0 {
		t.Fatalf("findings = %+v, want none", got)
	}
}

func TestScenariosAndTestsAreNotMutated(t *testing.T) {
	req := fixture.Request(t, map[string]string{
		"app/go.mod":       goMod,
		"app/calc.go":      greaterSrc,
		"app/calc_test.go": greaterStrong,
		"app/acceptance/helper.go": `package acceptance

func Positive(n int) bool {
	if n > 0 {
		return true
	}
	return false
}
`,
		"app/acceptance/x_test.go": `package acceptance

import "testing"

func small(n int) bool {
	if n < 10 {
		return true
	}
	return false
}

func TestUC001_Main(t *testing.T) {
	Positive(1)
	small(1)
}
`,
	})
	if got := run(t, req); len(got) != 0 {
		t.Fatalf("findings = %+v, want none", got)
	}
}

func TestAModuleWithoutGoModIsLeftToGoTest(t *testing.T) {
	req := fixture.Request(t, map[string]string{
		"app/calc.go":      greaterSrc,
		"app/calc_test.go": greaterWeak,
	})
	if got := run(t, req); len(got) != 0 {
		t.Fatalf("findings = %+v, want none", got)
	}
}

func TestTestsThatFailInACopyAreReported(t *testing.T) {
	req := fixture.Request(t, map[string]string{
		"specs/x.md":  "x",
		"app/go.mod":  goMod,
		"app/calc.go": greaterSrc,
		"app/calc_test.go": `package app

import (
	"os"
	"testing"
)

func TestGreater(t *testing.T) {
	if _, err := os.ReadFile("../specs/x.md"); err != nil {
		t.Fatal(err)
	}
	if !Greater(2, 1) || Greater(1, 2) || Greater(1, 1) {
		t.Error("wrong")
	}
}
`,
	})
	got := run(t, req)
	if rules := fixture.Rules(got); !slices.Equal(rules, []string{"tests-fail-in-copy"}) {
		t.Fatalf("rules = %v, want [tests-fail-in-copy]", rules)
	}
	if got[0].Artifact != "app" || got[0].Line != 0 {
		t.Errorf("finding = %+v, want app without a line", got[0])
	}
}

// greaterModule copies a module with Greater and strong tests to a new
// directory, as check does before the warm-up.
func greaterModule(t *testing.T) string {
	t.Helper()
	req := fixture.Request(t, map[string]string{
		"app/go.mod":       goMod,
		"app/calc.go":      greaterSrc,
		"app/calc_test.go": greaterStrong,
	})
	return filepath.Join(req.Workspace, "app")
}

func TestAWarmUpThatRunsOutOfTimeIsAnError(t *testing.T) {
	if _, _, err := warm(greaterModule(t), time.Nanosecond); err == nil {
		t.Fatal("want an error")
	}
}

func TestMutantsThatAllRanOutOfTimeAreAnError(t *testing.T) {
	dir := greaterModule(t)
	ms, err := Mutants("app/calc.go", []byte(greaterSrc))
	if err != nil {
		t.Fatal(err)
	}
	originals := map[string][]byte{"app/calc.go": []byte(greaterSrc)}
	if got, err := judge(dir, ms, originals, time.Now(), time.Nanosecond); err == nil {
		t.Fatalf("findings = %+v, want an error", got)
	}
}
