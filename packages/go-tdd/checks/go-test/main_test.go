package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go-tdd/internal/fixture"
)

const (
	goMod  = "module app\n\ngo 1.25\n"
	source = "package app\n\n// Double returns twice n.\nfunc Double(n int) int { return 2 * n }\n"
	test   = "package app\n\nimport \"testing\"\n\n// UC-001: doubling.\nfunc TestDouble(t *testing.T) {\n\tif Double(2) != WANT {\n\t\tt.Fatal(\"wrong\")\n\t}\n}\n"
)

func TestCodeThatPassesVetAndTestsPasses(t *testing.T) {
	req := fixture.Request(t, map[string]string{
		"app/go.mod":         goMod,
		"app/double.go":      source,
		"app/double_test.go": strings.Replace(test, "WANT", "4", 1),
	})

	findings, err := check(req)

	if err != nil || len(findings) != 0 {
		t.Errorf("findings = %+v, err = %v; want none", findings, err)
	}
}

func TestAFailingTestIsReportedWithTheOutput(t *testing.T) {
	req := fixture.Request(t, map[string]string{
		"app/go.mod":         goMod,
		"app/double.go":      source,
		"app/double_test.go": strings.Replace(test, "WANT", "5", 1),
	})

	findings, err := check(req)

	if err != nil || !slices.Equal(fixture.Rules(findings), []string{"go-test"}) {
		t.Fatalf("findings = %+v, err = %v; want the failed tests reported", findings, err)
	}
	if !strings.Contains(findings[0].Message, "TestDouble") {
		t.Errorf("message = %q, want the name of the failing test", findings[0].Message)
	}
}

func TestCodeThatDoesNotCompileIsReportedByVet(t *testing.T) {
	req := fixture.Request(t, map[string]string{
		"app/go.mod":         goMod,
		"app/double.go":      "package app\n\nfunc Double(n int) int { return undefined }\n",
		"app/double_test.go": strings.Replace(test, "WANT", "4", 1),
	})

	findings, _ := check(req)

	if !slices.Equal(fixture.Rules(findings), []string{"go-vet"}) {
		t.Errorf("findings = %+v, want vet to report the compile error", findings)
	}
}

func TestCodeThatGofmtWouldChangeIsReported(t *testing.T) {
	req := fixture.Request(t, map[string]string{
		"app/go.mod":         goMod,
		"app/double.go":      "package app\n\nfunc Double(n int) int {\nreturn 2 * n\n}\n",
		"app/double_test.go": strings.Replace(test, "WANT", "4", 1),
	})

	findings, err := check(req)

	if err != nil || !slices.Equal(fixture.Rules(findings), []string{"gofmt"}) {
		t.Fatalf("findings = %+v, err = %v; want the unformatted file reported", findings, err)
	}
	if !strings.Contains(findings[0].Message, "double.go") {
		t.Errorf("message = %q, want the name of the file", findings[0].Message)
	}
}

func TestADependencyIsReportedWithoutRunningGo(t *testing.T) {
	for name, mod := range map[string]string{
		"one line": goMod + "\nrequire example.com/lib v1.2.3\n",
		"a block":  goMod + "\nrequire (\n\texample.com/lib v1.2.3\n)\n",
	} {
		req := fixture.Request(t, map[string]string{
			"app/go.mod":         mod,
			"app/double.go":      source,
			"app/double_test.go": strings.Replace(test, "WANT", "4", 1),
		})

		findings, err := check(req)

		if err != nil || !slices.Equal(fixture.Rules(findings), []string{"dependency"}) {
			t.Errorf("%s: findings = %+v, err = %v; want the dependency reported", name, findings, err)
		}
	}
}

func TestAModuleThatOnlyMentionsRequireInACommentPasses(t *testing.T) {
	req := fixture.Request(t, map[string]string{
		"app/go.mod":         goMod + "\n// require nothing: the standard library is enough\n",
		"app/double.go":      source,
		"app/double_test.go": strings.Replace(test, "WANT", "4", 1),
	})

	if findings, err := check(req); err != nil || len(findings) != 0 {
		t.Errorf("findings = %+v, err = %v; want none", findings, err)
	}
}

func TestAMissingModuleOrMissingTestsAreReportedWithoutRunningGo(t *testing.T) {
	noModule := fixture.Request(t, map[string]string{"app/double.go": source})
	noTests := fixture.Request(t, map[string]string{"app/go.mod": goMod, "app/double.go": source})

	if findings, _ := check(noModule); !slices.Equal(fixture.Rules(findings), []string{"no-module"}) {
		t.Errorf("without go.mod: findings = %+v", findings)
	}
	if findings, _ := check(noTests); !slices.Equal(fixture.Rules(findings), []string{"no-tests"}) {
		t.Errorf("without tests: findings = %+v", findings)
	}
}

func TestTailKeepsTheEndOfLongOutput(t *testing.T) {
	out := strings.Repeat("a", maxOutput) + "the end"

	if got := tail(out); !strings.HasSuffix(got, "the end") || !strings.HasPrefix(got, "[...]") || len(got) > maxOutput+10 {
		t.Errorf("tail kept %d bytes starting %q", len(got), got[:10])
	}
}

// A run workspace is a worktree: its .git is a file that points at the
// repository. A copy that held it would let git in the copy work on the
// repository of the run (ADR-0064).
func TestTheCopyLeavesOutTheGitFileOfAWorktree(t *testing.T) {
	src := t.TempDir()
	for name, content := range map[string]string{
		".git":    "gitdir: /somewhere/.git/worktrees/run\n",
		"go.mod":  "module example.com/calc\n\ngo 1.22\n",
		"calc.go": "package calc\n",
	} {
		if err := os.WriteFile(filepath.Join(src, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	dst := filepath.Join(t.TempDir(), "copy")
	if err := copyModule(src, dst, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(dst, ".git")); err == nil {
		t.Error("the file .git of a worktree was copied")
	}
	if _, err := os.Stat(filepath.Join(dst, "calc.go")); err != nil {
		t.Errorf("the module was not copied: %v", err)
	}
}
