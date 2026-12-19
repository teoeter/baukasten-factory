package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go-tdd/internal/fixture"
)

const (
	honest = "package app\n\nimport \"testing\"\n\n// UC-001: doubling.\nfunc TestDouble(t *testing.T) {\n\tif Double(2) != 4 {\n\t\tt.Fatal(\"wrong\")\n\t}\n}\n"
	second = "package app\n\nimport \"testing\"\n\n// UC-002: halving.\nfunc TestHalf(t *testing.T) {\n\tif Half(4) != 2 {\n\t\tt.Fatal(\"wrong\")\n\t}\n}\n"
)

func TestTestsThatCanFailPass(t *testing.T) {
	req := fixture.Request(t, map[string]string{"app/double_test.go": honest})

	if findings, err := check(req); err != nil || len(findings) != 0 {
		t.Errorf("findings = %+v, err = %v; want none", findings, err)
	}
}

func TestASkippedTestIsReportedAtItsLine(t *testing.T) {
	for _, call := range []string{`t.Skip("later")`, `t.Skipf("later %d", 1)`, `t.SkipNow()`} {
		req := fixture.Request(t, map[string]string{
			"app/double_test.go": strings.Replace(honest, "\tif Double", "\t"+call+"\n\tif Double", 1),
		})

		findings, err := check(req)

		if err != nil || !slices.Equal(fixture.Rules(findings), []string{"skipped-test"}) {
			t.Fatalf("%s: findings = %+v, err = %v; want the skip reported", call, findings, err)
		}
		if findings[0].Line != 7 || findings[0].Artifact != "app/double_test.go" {
			t.Errorf("%s: finding at %s:%d, want app/double_test.go:7", call, findings[0].Artifact, findings[0].Line)
		}
	}
}

func TestATestFileWithABuildConstraintIsReported(t *testing.T) {
	for _, constraint := range []string{"//go:build integration", "// +build integration"} {
		req := fixture.Request(t, map[string]string{"app/double_test.go": constraint + "\n\n" + honest})

		findings, err := check(req)

		if err != nil || !slices.Equal(fixture.Rules(findings), []string{"build-constraint"}) {
			t.Errorf("%s: findings = %+v, err = %v; want the constraint reported", constraint, findings, err)
		}
	}
}

func TestATestWithoutABodyIsReported(t *testing.T) {
	req := fixture.Request(t, map[string]string{
		"app/double_test.go": "package app\n\nimport \"testing\"\n\n// UC-001: doubling.\nfunc TestDouble(t *testing.T) {\n}\n",
	})

	findings, err := check(req)

	if err != nil || !slices.Equal(fixture.Rules(findings), []string{"empty-test"}) {
		t.Errorf("findings = %+v, err = %v; want the empty test reported", findings, err)
	}
}

func TestATestFileThatDoesNotParseIsReported(t *testing.T) {
	req := fixture.Request(t, map[string]string{"app/double_test.go": "package app\n\nfunc TestDouble(t *testing.T) {\n"})

	findings, err := check(req)

	if err != nil || !slices.Equal(fixture.Rules(findings), []string{"syntax"}) {
		t.Errorf("findings = %+v, err = %v; want the syntax error reported", findings, err)
	}
}

func TestATestThatWasCommittedAndIsGoneIsReported(t *testing.T) {
	req := fixture.Request(t, map[string]string{"app/double_test.go": honest, "app/half_test.go": second})
	commit(t, req.Workspace)
	if err := os.Remove(filepath.Join(req.Workspace, "app", "half_test.go")); err != nil {
		t.Fatal(err)
	}
	req.Artifacts = []string{"app/double_test.go"}

	findings, err := check(req)

	if err != nil || !slices.Equal(fixture.Rules(findings), []string{"removed-test"}) {
		t.Fatalf("findings = %+v, err = %v; want the removed test reported", findings, err)
	}
	if findings[0].Artifact != "app/half_test.go" || !strings.Contains(findings[0].Message, "TestHalf") {
		t.Errorf("finding = %+v, want TestHalf of app/half_test.go", findings[0])
	}
}

func TestATestThatMovedToAnotherFileOfItsDirectoryIsNotRemoved(t *testing.T) {
	req := fixture.Request(t, map[string]string{"app/double_test.go": honest, "app/half_test.go": second})
	commit(t, req.Workspace)
	if err := os.Rename(filepath.Join(req.Workspace, "app", "half_test.go"), filepath.Join(req.Workspace, "app", "maths_test.go")); err != nil {
		t.Fatal(err)
	}
	req.Artifacts = []string{"app/double_test.go", "app/maths_test.go"}

	if findings, err := check(req); err != nil || len(findings) != 0 {
		t.Errorf("findings = %+v, err = %v; want none", findings, err)
	}
}

func TestAWorkspaceInsideARepositoryIsComparedWithItsOwnFiles(t *testing.T) {
	req := fixture.Request(t, map[string]string{"shop/app/double_test.go": honest, "shop/app/half_test.go": second})
	commit(t, req.Workspace)
	req.Workspace = filepath.Join(req.Workspace, "shop")
	if err := os.Remove(filepath.Join(req.Workspace, "app", "half_test.go")); err != nil {
		t.Fatal(err)
	}
	req.Artifacts = []string{"app/double_test.go"}

	findings, err := check(req)

	if err != nil || !slices.Equal(fixture.Rules(findings), []string{"removed-test"}) || findings[0].Artifact != "app/half_test.go" {
		t.Errorf("findings = %+v, err = %v; want TestHalf of app/half_test.go reported", findings, err)
	}
}

func TestATestThatTheChangeRemovedSinceItsBaseIsReported(t *testing.T) {
	req := fixture.Request(t, map[string]string{"app/double_test.go": honest, "app/half_test.go": second})
	commit(t, req.Workspace)
	req.Base = gitOut(t, req.Workspace, "rev-parse", "HEAD")
	// The change removed the test and committed that, so HEAD has no
	// TestHalf any more. The base still has it.
	gitOut(t, req.Workspace, "rm", "--quiet", "app/half_test.go")
	gitOut(t, req.Workspace, "-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "--quiet", "-m", "drop a test")
	req.Artifacts = []string{"app/double_test.go"}

	findings, err := check(req)

	if err != nil || !slices.Equal(fixture.Rules(findings), []string{"removed-test"}) || findings[0].Artifact != "app/half_test.go" {
		t.Errorf("findings = %+v, err = %v; want TestHalf of app/half_test.go reported", findings, err)
	}
}

func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// commit makes dir a git repository with one commit of all its files.
func commit(t *testing.T, dir string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	for _, args := range [][]string{
		{"init", "--quiet"},
		{"add", "."},
		{"-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "--quiet", "-m", "start"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
}
