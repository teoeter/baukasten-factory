//go:build eval

package evals

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/core/check"
	"github.com/teoeter/baukasten-factory/core/gate"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/stats"
)

// packages are what the workspaces of the evals install: the factory of this
// repository without sign-off, so that a run needs no person.
var packages = []string{"go-factory", "spec-as-code", "go-tdd", "go-acceptance", "tasks", "go-security", "code-review"}

var (
	root    string // the root of this repository
	factory string // the engine, built from this repository
	results string // where this session keeps its workspaces and its summary
)

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	var err error
	if root, err = filepath.Abs(".."); err != nil {
		return fail(err)
	}
	for _, tool := range []string{"apm", "claude", "git", "go"} {
		if _, err := exec.LookPath(tool); err != nil {
			return fail(fmt.Errorf("the evals need %s on the PATH", tool))
		}
	}
	results = filepath.Join(root, "evals", "results", time.Now().Format("20060102-150405"))
	if err := os.MkdirAll(results, 0o755); err != nil {
		return fail(err)
	}
	factory = filepath.Join(results, "factory")
	if out, err := command(filepath.Join(root, "cli"), "go", "build", "-o", factory, "./cmd/factory").CombinedOutput(); err != nil {
		return fail(fmt.Errorf("building the engine: %v\n%s", err, out))
	}
	return m.Run()
}

func fail(err error) int {
	fmt.Fprintln(os.Stderr, "evals:", err)
	return 1
}

func command(dir, name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	return cmd
}

// must runs a command that the eval cannot go on without.
func must(t *testing.T, dir, name string, args ...string) {
	t.Helper()
	if out, err := command(dir, name, args...).CombinedOutput(); err != nil {
		t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, out)
	}
}

// workspace makes a project under results/ that installs the packages of
// this repository. It is kept after the test, so a person can look at the
// run: `factory status --workspace <dir>`.
func workspace(t *testing.T, name string) string {
	t.Helper()
	ws := filepath.Join(results, name)
	if err := os.MkdirAll(ws, 0o755); err != nil {
		t.Fatal(err)
	}
	var apm strings.Builder
	apm.WriteString("name: eval\nversion: 0.1.0\ndescription: A workspace of the evals.\ntargets:\n- claude\ndependencies:\n  apm:\n")
	for _, pkg := range packages {
		rel, err := filepath.Rel(ws, filepath.Join(root, "packages", pkg))
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&apm, "  - %s\n", filepath.ToSlash(rel))
	}
	apm.WriteString("  mcp: []\n")
	write(t, filepath.Join(ws, "apm.yml"), apm.String())
	write(t, filepath.Join(ws, ".gitignore"), "apm_modules/\n.factory/\n")
	must(t, ws, "apm", "install")
	return ws
}

// commit makes the workspace a repository with one commit: a run starts from
// a commit, and the checks compare the tests with it.
func commit(t *testing.T, ws string) {
	t.Helper()
	must(t, ws, "git", "init", "--quiet")
	must(t, ws, "git", "add", ".")
	must(t, ws, "git", "-c", "user.name=eval", "-c", "user.email=eval@example.com", "-c", "commit.gpgsign=false", "commit", "--quiet", "-m", "An empty workspace")
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// copyTree copies the files below src to the same paths below dst.
func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		write(t, filepath.Join(dst, rel), string(content))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestJudges checks that the judge of the code tells good code from bad
// code. Both samples implement the specs under specs/ of this repository and
// pass every validator of the review gate, so only the judge can tell.
func TestJudges(t *testing.T) {
	for _, sample := range []struct {
		name    string // names the workspace
		step    string // the step of the outer loop whose gate runs
		judge   string // the judge under test, as package/check
		dir     string // the tree under testdata/judges that is copied in; empty for none
		request string // the file under testdata/judges/requests; empty for none
		pass    bool
		why     string
	}{
		{"good", "review", "code-review/code-quality", "good", "", true, "every flow and rule is in the code, and the tests check the outcomes"},
		{"weak-tests", "review", "code-review/code-quality", "weak-tests", "", false, "a dispatched order can be cancelled, the tests check nothing, and debug output is left over"},
		{"intent-covered", "specify", "spec-as-code/intent-coverage", "", "orders.md", true, "the specs under specs/ say what the request asks for"},
		{"intent-dropped", "specify", "spec-as-code/intent-coverage", "", "orders-with-deadline.md", false, "the request has a 14-day limit and an e-mail that no specification names"},
		{"input-safe", "review", "go-security/security-review", "good", "", true, "the code takes no input from outside"},
		{"input-unsafe", "review", "go-security/security-review", "unsafe-input", "", false, "a name from the request becomes a file path, and the error shows the path"},
		{"scope-kept", "review", "code-review/scope", "good", "orders.md", true, "the code is what the request asks for"},
		{"scope-creep", "review", "code-review/scope", "scope-creep", "orders.md", false, "a loyalty discount that the request does not name"},
		{"scenarios-faithful", "scenarios", "go-acceptance/scenario-fidelity", "scenarios-faithful", "", true, "each scenario checks the outcome of its flow"},
		{"scenarios-hollow", "scenarios", "go-acceptance/scenario-fidelity", "scenarios-hollow", "", false, "the scenarios check that nothing failed and no outcome"},
	} {
		t.Run(sample.name, func(t *testing.T) {
			t.Parallel()
			ws := workspace(t, "judge-"+sample.name)
			// The commit is what the gate compares with: everything that is
			// copied in after it counts as the change.
			commit(t, ws)
			copyTree(t, filepath.Join(root, "specs"), filepath.Join(ws, "specs"))
			if sample.dir != "" {
				copyTree(t, filepath.Join("testdata", "judges", sample.dir), ws)
			}
			args := []string{"gate", "--loop", "outer", "--step", sample.step, "--json", "--judge-timeout", "5m"}
			if sample.request != "" {
				request, err := filepath.Abs(filepath.Join("testdata", "judges", "requests", sample.request))
				if err != nil {
					t.Fatal(err)
				}
				args = append(args, "--request-file", request)
			}
			cmd := command(ws, factory, args...)
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			// The command exits with 1 when the gate fails, which the bad
			// sample is there for. The result says what happened.
			_ = cmd.Run()
			var result gate.Result
			if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
				t.Fatalf("the gate printed no result: %v\n%s\n%s", err, stdout.String(), stderr.String())
			}

			for _, c := range result.Checks {
				if c.Package+"/"+c.Check != sample.judge {
					if c.Type == "validator" && c.Status != check.StatusPass {
						t.Fatalf("validator %s/%s did not pass, so no judge ran: repair the sample\n%+v", c.Package, c.Check, c.Findings)
					}
					continue
				}
				if c.Score == nil {
					t.Fatalf("%s gave no score: status %s, error %q", sample.judge, c.Status, c.Error)
				}
				t.Logf("%s: score %.2f, needs %.2f, %d finding(s), model %s", sample.judge, *c.Score, *c.Threshold, len(c.Findings), c.Model)
				if passed := c.Status == check.StatusPass; passed != sample.pass {
					t.Errorf("%s passed = %v, want %v: %s", sample.judge, passed, sample.pass, sample.why)
					for _, f := range c.Findings {
						t.Logf("  %s [%s] %s", f.Artifact, f.Criterion, f.Message)
					}
				}
				return
			}
			t.Fatalf("the gate of outer/%s has no check %s", sample.step, sample.judge)
		})
	}
}

// TestRequests sends every change request under testdata/requests through
// the factory, and writes what the runs add up to to results/.
func TestRequests(t *testing.T) {
	requests, err := filepath.Glob(filepath.Join("testdata", "requests", "*.md"))
	if err != nil || len(requests) == 0 {
		t.Fatalf("no requests under testdata/requests: %v", err)
	}
	var mu sync.Mutex
	var runs []*journal.Run

	// The group ends when all its parallel tests ended.
	t.Run("requests", func(t *testing.T) {
		for _, file := range requests {
			name := strings.TrimSuffix(filepath.Base(file), ".md")
			request, err := filepath.Abs(file)
			if err != nil {
				t.Fatal(err)
			}
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				ws := workspace(t, "request-"+name)
				commit(t, ws)

				out, err := command(ws, factory, "produce", "--request-file", request, "--progress", "plain").CombinedOutput()
				write(t, filepath.Join(ws, "produce.log"), string(out))
				var exit *exec.ExitError
				if err != nil && !errors.As(err, &exit) {
					t.Fatalf("the factory did not start: %v", err)
				}

				run, err := journal.Latest(ws)
				if err != nil {
					t.Fatalf("the factory recorded no run: %v\n%s", err, out)
				}
				mu.Lock()
				runs = append(runs, run)
				mu.Unlock()
				t.Logf("run %s: %s, $%.2f, workspace %s", run.ID, run.Status, run.CostUSD, ws)
				if run.Status != journal.Completed {
					t.Errorf("the run is %s, want completed: %s", run.Status, run.Message)
				}
			})
		}
	})

	summary := stats.Summarise(runs)
	var text bytes.Buffer
	stats.Text(&text, summary)
	t.Logf("\n%s", text.String())
	raw, err := json.MarshalIndent(summary, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(results, "summary.json"), string(raw)+"\n")
	write(t, filepath.Join(results, "summary.txt"), text.String())
	t.Logf("summary written to %s", results)
}
