package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

const calcSrc = `package app

func Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
`

const calcTest = `package app

import "testing"

func TestMax(t *testing.T) {
	if Max(2, 1) != 2 || Max(1, 2) != 2 {
		t.Fatal("wrong")
	}
}
`

func module(t *testing.T, test string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range map[string]string{
		"go.mod":       "module app\n\ngo 1.25\n",
		"calc.go":      calcSrc,
		"calc_test.go": test,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func mutantOf(t *testing.T, operator string) Mutant {
	t.Helper()
	all, err := Mutants("app/calc.go", []byte(calcSrc))
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range all {
		if strings.Contains(m.Operator, operator) {
			return m
		}
	}
	t.Fatalf("no mutant with %q among %v", operator, all)
	return Mutant{}
}

func assertOriginalBack(t *testing.T, dir string) {
	t.Helper()
	got, err := os.ReadFile(filepath.Join(dir, "calc.go"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != calcSrc {
		t.Fatalf("the file in the copy was left changed:\n%s", got)
	}
}

func try(t *testing.T, dir string, m Mutant, limit time.Duration) Verdict {
	t.Helper()
	v, err := Try(context.Background(), dir, m, []byte(calcSrc), limit)
	if err != nil {
		t.Fatal(err)
	}
	assertOriginalBack(t, dir)
	return v
}

func TestAMutantThatATestNoticesIsKilled(t *testing.T) {
	dir := module(t, calcTest)
	m := mutantOf(t, "the condition is negated")
	if got := try(t, dir, m, time.Minute); got != Killed {
		t.Fatalf("got %v, want Killed", got)
	}
}

func TestAMutantThatNoTestNoticesSurvives(t *testing.T) {
	dir := module(t, calcTest)
	m := mutantOf(t, "`>` becomes `>=`")
	if got := try(t, dir, m, time.Minute); got != Survived {
		t.Fatalf("got %v, want Survived", got)
	}
}

func TestAMutantThatDoesNotBuildIsInvalid(t *testing.T) {
	dir := module(t, calcTest)
	m := Mutant{File: "app/calc.go", Line: 1, Operator: "broken", Source: []byte("package app\n\nfunc Max(a, b int) int { return \"x\" }\n")}
	if got := try(t, dir, m, time.Minute); got != Invalid {
		t.Fatalf("got %v, want Invalid", got)
	}
}

func TestAMutantWhoseTestsHangIsKilled(t *testing.T) {
	hang := calcTest + `
func TestHang(t *testing.T) {
	if Max(1, 1) == 1 && !Same {
		for {
		}
	}
}
`
	dir := module(t, hang)
	if err := os.WriteFile(filepath.Join(dir, "same.go"), []byte("package app\n\nvar Same = true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Same is true, so the original never hangs. The mutant sets it false.
	m := Mutant{File: "app/same.go", Line: 3, Operator: "hang", Source: []byte("package app\n\nvar Same = false\n")}
	orig := []byte("package app\n\nvar Same = true\n")
	start := time.Now()
	v, err := Try(context.Background(), dir, m, orig, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if v != Killed {
		t.Fatalf("got %v, want Killed", v)
	}
	if d := time.Since(start); d > 10*time.Second {
		t.Fatalf("took %s", d)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "same.go"))
	if !bytes.Equal(got, orig) {
		t.Fatalf("file left changed: %s", got)
	}
}

func TestTheOriginalFileIsBackAfterEveryTry(t *testing.T) {
	dir := module(t, calcTest)
	for _, op := range []string{"the condition is negated", "`>` becomes `>=`"} {
		try(t, dir, mutantOf(t, op), time.Minute)
	}
	try(t, dir, Mutant{File: "app/calc.go", Source: []byte("package app\nfunc Max() { x }\n")}, time.Minute)
}

func TestACancelledContextIsAnErrorAndStillRestoresTheFile(t *testing.T) {
	dir := module(t, calcTest)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := Try(ctx, dir, mutantOf(t, "`>` becomes `>=`"), []byte(calcSrc), time.Minute)
	if err == nil {
		t.Fatal("want an error")
	}
	assertOriginalBack(t, dir)
}

func TestCopyModuleCopiesTheTree(t *testing.T) {
	src := module(t, calcTest)
	if err := os.MkdirAll(filepath.Join(src, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "sub", "x.go"), []byte("package sub\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(t.TempDir(), "copy")
	if err := copyModule(src, dst); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dst, "sub", "x.go"))
	if err != nil || string(got) != "package sub\n" {
		t.Fatalf("got %q, %v", got, err)
	}
	if err := os.WriteFile(filepath.Join(dst, "calc.go"), []byte("changed"), 0o644); err != nil {
		t.Fatal(err)
	}
	assertOriginalBack(t, src)
}

func fake(n int, files ...string) []Mutant {
	var out []Mutant
	for i := 0; i < n; i++ {
		out = append(out, Mutant{File: files[i%len(files)], Line: i + 1, Operator: fmt.Sprintf("op%d", i%4)})
	}
	return out
}

func TestChooseKeepsEverythingBelowTheLimit(t *testing.T) {
	in := fake(5, "app/a.go")
	if got := Choose(in, 40); !reflect.DeepEqual(got, in) {
		t.Fatalf("got %v", got)
	}
}

func TestChooseIsTheSameEveryTimeAndKeepsFileOrder(t *testing.T) {
	in := fake(100, "app/c.go", "app/a.go", "app/b.go")
	sort.SliceStable(in, func(i, j int) bool {
		if in[i].File != in[j].File {
			return in[i].File < in[j].File
		}
		return in[i].Line < in[j].Line
	})
	a, b := Choose(in, 40), Choose(in, 40)
	if len(a) != 40 || !reflect.DeepEqual(a, b) {
		t.Fatalf("len %d, equal %v", len(a), reflect.DeepEqual(a, b))
	}
	if !sort.SliceIsSorted(a, func(i, j int) bool {
		if a[i].File != a[j].File {
			return a[i].File < a[j].File
		}
		return a[i].Line < a[j].Line
	}) {
		t.Fatal("not in file and line order")
	}
}

func TestCopyModuleSkipsVersionControlAndVendorFoldersButKeepsAcceptance(t *testing.T) {
	src := module(t, calcTest)
	for _, d := range []string{".git", "vendor", "node_modules", "acceptance"} {
		if err := os.MkdirAll(filepath.Join(src, d), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(src, d, "f.txt"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	dst := filepath.Join(t.TempDir(), "copy")
	if err := copyModule(src, dst); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{".git", "vendor", "node_modules"} {
		if _, err := os.Stat(filepath.Join(dst, d)); err == nil {
			t.Errorf("%s was copied", d)
		}
	}
	if _, err := os.Stat(filepath.Join(dst, "acceptance", "f.txt")); err != nil {
		t.Errorf("acceptance was not copied: %v", err)
	}
}

func TestCopyModuleKeepsTheModeOfEachFile(t *testing.T) {
	src := module(t, calcTest)
	if err := os.WriteFile(filepath.Join(src, "run.sh"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(t.TempDir(), "copy")
	if err := copyModule(src, dst); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(dst, "run.sh"))
	if err != nil || info.Mode().Perm() != 0o755 {
		t.Fatalf("mode %v, err %v", info.Mode(), err)
	}
}

func TestABuildThatRunsOutOfTimeIsAnErrorNotInvalid(t *testing.T) {
	dir := module(t, calcTest)
	_, err := Try(context.Background(), dir, mutantOf(t, "`>` becomes `>=`"), []byte(calcSrc), time.Nanosecond)
	if !errors.Is(err, errSlowBuild) {
		t.Fatalf("err = %v, want errSlowBuild", err)
	}
	assertOriginalBack(t, dir)
}

func TestAFileOutsideTheModuleIsAnErrorAndNothingIsWritten(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "mod")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"app/../evil.go", "app/../../evil.go", "evil.go"} {
		m := Mutant{File: file, Source: []byte("package app\n")}
		if _, err := Try(context.Background(), dir, m, []byte("orig"), time.Minute); err == nil {
			t.Errorf("%s: want an error", file)
		}
	}
	entries, _ := os.ReadDir(parent)
	if len(entries) != 1 {
		t.Fatalf("something was written next to the module: %v", entries)
	}
	if e, _ := os.ReadDir(dir); len(e) != 0 {
		t.Fatalf("something was written in the module: %v", e)
	}
}

// A run workspace is a worktree: its .git is a file that points at the
// repository. A copy that held it would let git in the copy work on the
// repository of the run (ADR-0064).
func TestTheCopyLeavesOutTheGitFileOfAWorktree(t *testing.T) {
	src := module(t, calcTest)
	if err := os.WriteFile(filepath.Join(src, ".git"), []byte("gitdir: /somewhere/.git/worktrees/run\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(t.TempDir(), "copy")
	if err := copyModule(src, dst); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(dst, ".git")); err == nil {
		t.Error("the file .git of a worktree was copied")
	}
	if _, err := os.Stat(filepath.Join(dst, "go.mod")); err != nil {
		t.Errorf("the module was not copied: %v", err)
	}
}
