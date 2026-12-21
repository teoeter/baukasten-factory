// Command go-test checks that the product code in app/ is formatted, uses the
// standard library only, and passes go vet and its own tests. It runs the
// commands itself, so a passing gate does not rest on what an agent reported.
// Inside a task, the acceptance scenarios of the use cases that later tasks
// cover do not run. When the whole module passes vet, the tests skip every
// test that their files declare. Else vet and the tests run in a copy of the
// module without their files, because a scenario of a later task may call
// code that does not exist yet.
package main

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"go-tdd/internal/protocol"
)

// module is where a workspace keeps the product's Go module.
const module = "app"

// maxOutput is how much of a failed command's output a finding carries. The
// end is kept, because that is where go reports what failed.
const maxOutput = 4000

// limit stops a command before the factory's own timeout for this check, so
// the agent gets a finding it can act on in place of a bare timeout.
const limit = 4 * time.Minute

func main() { protocol.Main(check) }

func check(req protocol.Request) ([]protocol.Finding, error) {
	if !slices.Contains(req.Artifacts, module+"/go.mod") {
		return []protocol.Finding{{Artifact: module, Rule: "no-module", Message: "app/go.mod is missing: the product must be a Go module in app/."}}, nil
	}
	if !slices.ContainsFunc(req.Artifacts, func(a string) bool { return strings.HasSuffix(a, "_test.go") }) {
		return []protocol.Finding{{Artifact: module, Rule: "no-tests", Message: "app/ has no _test.go file: the code is not tested."}}, nil
	}

	dir := filepath.Join(req.Workspace, module)
	mod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return nil, err
	}
	if line := requireLine(string(mod)); line > 0 {
		return []protocol.Finding{{
			Artifact: module + "/go.mod",
			Line:     line,
			Rule:     "dependency",
			Message:  "app/go.mod requires a module: the product uses the standard library only. Remove the `require` and the code that needs it.",
		}}, nil
	}

	out, err := run(dir, "gofmt", "-l", ".")
	if err != nil {
		return []protocol.Finding{{Artifact: module, Rule: "gofmt", Message: fmt.Sprintf("`gofmt -l .` failed in app/: %v\n%s", err, tail(out))}}, nil
	}
	if files := strings.Fields(out); len(files) > 0 {
		return []protocol.Finding{{
			Artifact: module,
			Rule:     "gofmt",
			Message:  "gofmt would change these files in app/: " + strings.Join(files, ", ") + ". Run `gofmt -w app`.",
		}}, nil
	}

	runDir, where := dir, "app/"
	testArgs := []string{"test", "./..."}
	vetted := false
	if nums := pendingNumbers(req.Task); len(nums) > 0 {
		ids := make([]string, len(nums))
		for i, n := range nums {
			ids[i] = "UC-" + n
		}
		where = "app/, skipping the scenarios of the pending use cases " + strings.Join(ids, ", ")
		testArgs = []string{"test", "-skip", "^TestUC(" + strings.Join(nums, "|") + ")_", "./..."}
		// A scenario that is due may call a helper in the file of a pending
		// one. So the files stay when the whole module passes vet, and every
		// test that the pending files declare is skipped by its name.
		if _, err := run(dir, "go", "vet", "./..."); err == nil {
			vetted = true
			names, err := pendingTests(dir, nums)
			if err != nil {
				return nil, err
			}
			testArgs = []string{"test", "-skip", skipPattern(nums, names), "./..."}
		} else {
			copyDir, err := os.MkdirTemp("", "go-test-")
			if err != nil {
				return nil, err
			}
			defer os.RemoveAll(copyDir)
			if err := copyModule(dir, copyDir, nums); err != nil {
				return nil, err
			}
			runDir = copyDir
			where = "a copy of app/ without the scenarios of the pending use cases " + strings.Join(ids, ", ")
		}
	}

	for _, step := range []struct {
		rule string
		args []string
	}{
		{"go-vet", []string{"vet", "./..."}},
		{"go-test", testArgs},
	} {
		if step.rule == "go-vet" && vetted {
			continue
		}
		if out, err := run(runDir, "go", step.args...); err != nil {
			return []protocol.Finding{{
				Artifact: module,
				Rule:     step.rule,
				Message:  fmt.Sprintf("`go %s` failed in %s: %v\n%s", strings.Join(step.args, " "), where, err, tail(out)),
			}}, nil
		}
	}
	return nil, nil
}

// requireLine returns the number of the first line of a go.mod that starts
// a require directive, or 0 when the module requires nothing.
func requireLine(mod string) int {
	for i, line := range strings.Split(mod, "\n") {
		if fields := strings.Fields(line); len(fields) > 0 && (fields[0] == "require" || strings.HasPrefix(fields[0], "require(")) {
			return i + 1
		}
	}
	return 0
}

var useCaseID = regexp.MustCompile(`^UC-(\d{3})$`)

// pendingNumbers returns the numbers of the use cases that later tasks
// cover, as 002 for UC-002. Outside a task there are none.
func pendingNumbers(task *protocol.Task) []string {
	if task == nil {
		return nil
	}
	var nums []string
	for _, ref := range task.Pending {
		if m := useCaseID.FindStringSubmatch(ref); m != nil {
			nums = append(nums, m[1])
		}
	}
	return nums
}

// leftOut reports whether rel, a slash path inside the module, is the
// scenario file of a pending use case: acceptance/uc<nnn>_<slug>_test.go.
func leftOut(rel string, nums []string) bool {
	dir, name := path.Split(rel)
	if dir != "acceptance/" || !strings.HasSuffix(name, "_test.go") {
		return false
	}
	return slices.ContainsFunc(nums, func(n string) bool { return strings.HasPrefix(name, "uc"+n+"_") })
}

// pendingTests returns the names of the functions that go test runs in the
// scenario files of the pending use cases: Test, Fuzz and Example
// functions, whatever their names say. The files compile, so they parse.
func pendingTests(dir string, nums []string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(dir, "acceptance"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() || !leftOut("acceptance/"+e.Name(), nums) {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, "acceptance", e.Name()), nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil {
				continue
			}
			for _, prefix := range []string{"Test", "Fuzz", "Example"} {
				if strings.HasPrefix(fn.Name.Name, prefix) {
					names = append(names, fn.Name.Name)
					break
				}
			}
		}
	}
	slices.Sort(names)
	return slices.Compact(names), nil
}

// skipPattern matches the tests of the pending use cases: those whose
// names start with TestUC<nnn>_ and those named in names.
func skipPattern(nums, names []string) string {
	alternatives := []string{"TestUC(" + strings.Join(nums, "|") + ")_.*"}
	for _, name := range names {
		alternatives = append(alternatives, regexp.QuoteMeta(name))
	}
	return "^(" + strings.Join(alternatives, "|") + ")$"
}

// copyModule copies the module at src to dst, without the scenario files
// of the pending use cases.
func copyModule(src, dst string, nums []string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return os.MkdirAll(target, 0o755)
		}
		// The .git of a worktree is a file that points at its repository.
		if !d.Type().IsRegular() || d.Name() == ".git" || leftOut(filepath.ToSlash(rel), nums) {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}

// run executes a command of the Go toolchain in the product module. The
// tests replace it to see which commands ran.
var run = execute

// execute runs a command in dir. The module is built on its own, cut off
// from any Go workspace file above it, and nothing is downloaded: the code
// under test cannot pull in a module or a different toolchain.
func execute(dir, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=readonly", "GOPROXY=off", "GOTOOLCHAIN=local")
	cmd.WaitDelay = time.Second
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return string(out), fmt.Errorf("stopped after %s", limit)
	}
	return string(out), err
}

func tail(out string) string {
	out = strings.TrimSpace(out)
	if len(out) <= maxOutput {
		return out
	}
	return "[...]\n" + strings.ToValidUTF8(out[len(out)-maxOutput:], "")
}
