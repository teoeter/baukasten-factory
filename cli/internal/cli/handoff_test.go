package cli

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// shopDir is the example workspace, and packagesDir the packages it installs.
const (
	shopDir     = "../../../examples/shop"
	packagesDir = "../../../packages"
)

// shopWorkspace copies the example shop into a new directory, with the
// packages of this repository installed in apm_modules/ as APM installs
// them. The records of earlier runs and the deployed copies are left out.
func shopWorkspace(t *testing.T) string {
	t.Helper()
	ws := t.TempDir()
	skip := map[string]bool{"apm_modules": true, ".factory": true, ".claude": true}
	copyTree(t, shopDir, ws, skip)
	for _, name := range []string{"go-factory", "spec-as-code", "go-tdd", "go-acceptance", "tasks", "go-security", "code-review", "sign-off"} {
		copyTree(t, filepath.Join(packagesDir, name), filepath.Join(ws, "apm_modules", "_local", name), nil)
	}
	return ws
}

// copyTree copies the files below src to dst. It leaves out the entries
// of src whose top-level name is in skip.
func copyTree(t *testing.T, src, dst string, skip map[string]bool) {
	t.Helper()
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if first, _, _ := strings.Cut(filepath.ToSlash(rel), "/"); skip[first] {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

// git runs git in dir and returns what it printed.
func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	args = append([]string{"-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false"}, args...)
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// The job factory-gates runs this command for a branch that a run made. The
// change is finished, so a check that holds one step of a run to its own
// part of the work must not fail it.
func TestTheValidatorsOfTheShippedPackagesPassAFinishedChangeOnABranch(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the tests of the shop many times")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	ws := shopWorkspace(t)
	git(t, ws, "init", "--quiet", "--initial-branch", "main")
	git(t, ws, "add", "--all")
	git(t, ws, "commit", "--quiet", "--message", "start")
	base := git(t, ws, "rev-parse", "HEAD")
	git(t, ws, "switch", "--quiet", "--create", "factory/20261219-101500-a1b2")
	list := filepath.Join(ws, "app", "list.go")
	src, err := os.ReadFile(list)
	if err != nil {
		t.Fatal(err)
	}
	changed := strings.Replace(string(src), "// NewList returns an empty list.", "// NewList returns an empty list. Its first task gets the id 1.", 1)
	if changed == string(src) {
		t.Fatal("app/list.go of the shop has no comment on NewList to change")
	}
	if err := os.WriteFile(list, []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, ws, "commit", "--quiet", "--all", "--message", "Say which id the first task gets")

	code, stdout, stderr := run(ws, nil, "run", "--checks", "validators", "--base", base)

	if code != 0 {
		t.Errorf("code = %d, want 0\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "gate outer/scenarios: PASS") {
		t.Errorf("the gate outer/scenarios did not pass:\n%s", stdout)
	}
}
