// Command go-test checks that the product code in app/ is formatted, uses the
// standard library only, and passes go vet and its own tests. It runs the
// commands itself, so a passing gate does not rest on what an agent reported.
package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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

	for _, step := range []struct {
		rule string
		args []string
	}{
		{"go-vet", []string{"vet", "./..."}},
		{"go-test", []string{"test", "./..."}},
	} {
		if out, err := run(dir, "go", step.args...); err != nil {
			return []protocol.Finding{{
				Artifact: module,
				Rule:     step.rule,
				Message:  fmt.Sprintf("`go %s` failed in app/: %v\n%s", strings.Join(step.args, " "), err, tail(out)),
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

// run executes a command of the Go toolchain in the product module. The
// module is built on its own, cut off from any Go workspace file above it,
// and nothing is downloaded: the code under test cannot pull in a module or
// a different toolchain.
func run(dir, name string, args ...string) (string, error) {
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
