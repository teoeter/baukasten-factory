package main

import (
	"fmt"
	"go/format"
	"go/parser"
	"go/token"
	"slices"
	"strings"
	"testing"
)

func body(code string) []byte {
	return []byte("package app\n\n" + code + "\n")
}

func mutate(t *testing.T, code string) []Mutant {
	t.Helper()
	ms, err := Mutants("app/f.go", body(code))
	if err != nil {
		t.Fatal(err)
	}
	return ms
}

func operators(t *testing.T, code string) []string {
	t.Helper()
	var out []string
	for _, m := range mutate(t, code) {
		out = append(out, fmt.Sprintf("%d:%s", m.Line, m.Operator))
	}
	return out
}

func contains(m Mutant, s string) bool { return strings.Contains(string(m.Source), s) }

func TestEachComparisonIsSwappedWithItsNeighbour(t *testing.T) {
	ms := mutate(t, "func f(a, b int) bool { return a < b }")
	if len(ms) != 1 || !contains(ms[0], "a <= b") {
		t.Fatalf("got %v", operators(t, "func f(a, b int) bool { return a < b }"))
	}
	if ms[0].File != "app/f.go" || ms[0].Operator != "`<` becomes `<=`" {
		t.Errorf("got file %q operator %q", ms[0].File, ms[0].Operator)
	}
	for op, want := range map[string]string{"<": "<=", "<=": "<", ">": ">=", ">=": ">", "==": "!=", "!=": "=="} {
		ms := mutate(t, "func f(a, b int) bool { return a "+op+" b }")
		if len(ms) != 1 || !contains(ms[0], "a "+want+" b") {
			t.Errorf("%s: got %d mutants", op, len(ms))
		}
	}
}

func TestAndAndOrAreSwapped(t *testing.T) {
	ms := mutate(t, "func f(a, b bool) bool { return a && b }")
	if len(ms) != 1 || !contains(ms[0], "a || b") {
		t.Fatalf("got %d mutants", len(ms))
	}
	ms = mutate(t, "func f(a, b bool) bool { return a || b }")
	if len(ms) != 1 || !contains(ms[0], "a && b") {
		t.Fatalf("got %d mutants", len(ms))
	}
}

func TestPlusAndMinusAreSwapped(t *testing.T) {
	ms := mutate(t, "func f(a, b int) int { return a + b }")
	if len(ms) != 1 || !contains(ms[0], "a - b") {
		t.Fatalf("got %d mutants", len(ms))
	}
	ms = mutate(t, "func f(a, b int) int { return a - b }")
	if len(ms) != 1 || !contains(ms[0], "a + b") {
		t.Fatalf("got %d mutants", len(ms))
	}
}

func TestTheConditionOfAnIfIsNegated(t *testing.T) {
	code := "func f(a, b int) int {\n\tif a > b {\n\t\treturn a\n\t}\n\treturn b\n}"
	ms := mutate(t, code)
	if len(ms) != 2 {
		t.Fatalf("got %v", operators(t, code))
	}
	if ms[0].Line != 4 || ms[1].Line != 4 {
		t.Errorf("lines %d %d", ms[0].Line, ms[1].Line)
	}
	if ms[0].Operator != "`>` becomes `>=`" || !contains(ms[0], "a >= b") {
		t.Errorf("first: %q", ms[0].Operator)
	}
	if ms[1].Operator != "the condition is negated" || !contains(ms[1], "!(a > b)") {
		t.Errorf("second: %q", ms[1].Operator)
	}
}

func TestAReturnedBooleanIsFlipped(t *testing.T) {
	ms := mutate(t, "func f() bool { return true }")
	if len(ms) != 1 || !contains(ms[0], "return false") || ms[0].Operator != "`true` becomes `false`" {
		t.Fatalf("got %v", operators(t, "func f() bool { return true }"))
	}
	ms = mutate(t, "func f() bool { return false }")
	if len(ms) != 1 || !contains(ms[0], "return true") {
		t.Fatalf("got %d mutants", len(ms))
	}
}

func TestACallAnAssignmentAndAnIncrementAreRemoved(t *testing.T) {
	code := "func f(x int) int {\n\tlog(x)\n\ty = x\n\ty++\n\treturn y\n}"
	ms := mutate(t, code)
	if len(ms) != 3 {
		t.Fatalf("got %v", operators(t, code))
	}
	stmts := []string{"log(x)", "y = x", "y++"}
	for i, m := range ms {
		if m.Operator != "the statement is removed" {
			t.Errorf("operator %q", m.Operator)
		}
		for j, s := range stmts {
			if contains(m, s) == (i == j) {
				t.Errorf("mutant %d: statement %q present=%v", i, s, contains(m, s))
			}
		}
		if !contains(m, "return y") {
			t.Errorf("mutant %d lost the return", i)
		}
	}
}

func TestADeclarationIsNotRemoved(t *testing.T) {
	for _, m := range mutate(t, "func f(x int) int {\n\ty := x\n\treturn y\n}") {
		if !contains(m, "y := x") {
			t.Errorf("%s removed a declaration", m.Operator)
		}
	}
}

func TestADeferAndAGoStatementAreNotRemoved(t *testing.T) {
	code := "func f(x int) {\n\tdefer log(x)\n\tgo log(x)\n}"
	if got := operators(t, code); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestCodeOutsideAFunctionIsNotMutated(t *testing.T) {
	if got := operators(t, "var ok = 1 < 2"); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestEveryMutantIsFormattedGoThatDiffersFromTheOriginal(t *testing.T) {
	code := `func f(a, b int, ok bool) bool {
	c := a + b
	if a < b && ok {
		log(c)
		c++
	}
	if a == b {
		return true
	}
	return false
}`
	orig := body(code)
	ms, err := Mutants("app/f.go", orig)
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) < 6 {
		t.Fatalf("got %d mutants", len(ms))
	}
	for _, m := range ms {
		if _, err := parser.ParseFile(token.NewFileSet(), "f.go", m.Source, 0); err != nil {
			t.Errorf("%s: %v", m.Operator, err)
		}
		formatted, err := format.Source(m.Source)
		if err != nil || string(formatted) != string(m.Source) {
			t.Errorf("%s is not formatted", m.Operator)
		}
		if string(m.Source) == string(orig) {
			t.Errorf("%s: no change", m.Operator)
		}
	}
}

func TestMutantsComeInTheOrderOfTheFile(t *testing.T) {
	code := "func f(a, b int) bool {\n\tx := a + b\n\ty := a - b\n\t_ = y\n\tz := a * b\n\t_ = z\n\tif a < b {\n\t\treturn x > 0\n\t}\n\treturn false\n}\n\nfunc g(a int) bool {\n\treturn a == 1\n}"
	ms := mutate(t, code)
	var lines []int
	for _, m := range ms {
		lines = append(lines, m.Line)
	}
	if len(lines) < 4 || !slices.IsSorted(lines) {
		t.Fatalf("lines %v", lines)
	}
}

func TestAFileThatDoesNotParseIsAnError(t *testing.T) {
	if _, err := Mutants("app/f.go", []byte("package app\nfunc (")); err == nil {
		t.Fatal("want an error")
	}
}

func TestTheBodyOfFuncMainIsNotMutatedButOtherFunctionsOfPackageMainAre(t *testing.T) {
	src := []byte(`package main

func main() {
	if err := run(); err != nil {
		panic(err)
	}
}

func run() error {
	if 1 < 2 {
		return nil
	}
	return nil
}

type T struct{}

func (T) main() {
	println(1 < 2)
}
`)
	ms, err := Mutants("app/cmd/x/main.go", src)
	if err != nil {
		t.Fatal(err)
	}
	var lines []int
	for _, m := range ms {
		lines = append(lines, m.Line)
	}
	for _, l := range lines {
		if l >= 3 && l <= 7 {
			t.Errorf("a mutant at line %d is in func main: %v", l, lines)
		}
	}
	if !slices.Contains(lines, 10) || !slices.Contains(lines, 19) {
		t.Errorf("lines = %v, want mutants in run (10) and in the method main (19)", lines)
	}
}

func TestFuncMainOfAnotherPackageIsMutated(t *testing.T) {
	if got := operators(t, "func main() { println(1 < 2) }"); len(got) == 0 {
		t.Fatal("want mutants of main outside package main")
	}
}
