// Package factorytest builds a small factory in a temporary workspace, for
// the tests of the packages that drive the engine. It has stand-ins for the
// agent and the judge, so that no test starts a model.
package factorytest

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/core/agent"
	"github.com/teoeter/baukasten-factory/core/check"
	"github.com/teoeter/baukasten-factory/core/intent"
)

// FactoryYAML is a factory with an outer loop of three steps, of which
// build runs an inner loop of two.
const FactoryYAML = `apiVersion: fgc/v1alpha1
kind: Factory
name: demo
entry: outer
loops:
  outer:
    steps:
      - id: specify
      - id: build
        loop: inner
      - id: review
  inner:
    steps:
      - id: implement
      - id: verify
`

// ContractYAML is the contract of the one installed package. Its validator
// replies with whatever verdict.json in the package holds, so a test
// controls it by writing that file.
const ContractYAML = `apiVersion: fgc/v1alpha1
kind: Contract
package: demo
components:
  writer:
    type: skill
  house-style:
    type: instruction
  format:
    type: validator
    artifacts: ["specs/*.md"]
    run:
      exec: [sh, -c, "cat >/dev/null; cat verdict.json"]
  wording:
    type: judge
    artifacts: ["specs/*.md"]
    judge:
      rubric: rubric.md
extends:
  - loop: inner
    step: verify
    with: [format]
  - loop: outer
    step: review
    with: [wording]
  - loop: outer
    step: specify
    with: [writer, house-style]
`

// The verdicts of the validator.
const (
	Passing = `{"pass":true,"findings":[]}`
	Failing = `{"pass":false,"findings":[{"artifact":"specs/a.md","line":2,"rule":"missing-section","message":"Section missing."}]}`
)

// WithSignOff is ContractYAML with an approval check at the gate of
// outer/review.
var WithSignOff = strings.Replace(ContractYAML, "extends:\n",
	"  sign:\n    type: approval\n    artifacts: [\"specs/*.md\"]\nextends:\n  - loop: outer\n    step: review\n    with: [sign]\n", 1)

// Workspace writes the factory, the installed package and one specification
// into a new directory and returns it.
func Workspace(t testing.TB, validatorVerdict string) string {
	t.Helper()
	ws := t.TempDir()
	files := map[string]string{
		"factory.yaml":                                                          FactoryYAML,
		"apm.lock.yaml":                                                         "lockfile_version: '1'\ndependencies:\n- repo_url: _local/demo\n  source: local\n",
		"apm_modules/_local/demo/apm.yml":                                       "name: demo\nversion: 0.1.0\n",
		"apm_modules/_local/demo/contract.yaml":                                 ContractYAML,
		"apm_modules/_local/demo/rubric.md":                                     "# Rubric\n",
		"apm_modules/_local/demo/verdict.json":                                  validatorVerdict,
		"apm_modules/_local/demo/.apm/skills/writer/SKILL.md":                   "---\nname: writer\n---\nWrite one use case per file.\n",
		"apm_modules/_local/demo/.apm/instructions/house-style.instructions.md": "Write plainly.\n",
		"specs/a.md": "# A\n",
	}
	for name, content := range files {
		Write(t, ws, name, content)
	}
	return ws
}

// Write writes one file of the workspace.
func Write(t testing.TB, ws, name, content string) {
	t.Helper()
	path := filepath.Join(ws, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Install replaces the contract of the installed package.
func Install(t testing.TB, ws, contract string) {
	t.Helper()
	Write(t, ws, "apm_modules/_local/demo/contract.yaml", contract)
}

// Commit makes the workspace a git repository with one commit of all its
// files.
func Commit(t testing.TB, ws string) {
	t.Helper()
	for _, args := range [][]string{
		{"init", "--quiet"},
		{"add", "--all"},
		{"-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "--quiet", "--message", "start"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = ws
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
}

// Judge gives every artifact the same score.
type Judge struct{ Score float64 }

func (j Judge) Evaluate(context.Context, check.JudgeRequest) (check.JudgeVerdict, error) {
	return check.JudgeVerdict{Score: j.Score}, nil
}

// Agent does what the agent of the specify step would: it writes a
// specification. It counts its sessions.
type Agent struct {
	// Hold, when set, makes every session wait until the channel is closed
	// or the run is stopped. A session that waits takes the prompts of a
	// person and answers each.
	Hold chan struct{}

	mu       sync.Mutex
	sessions int
	holding  bool
}

// Holding says a session waits on Hold now.
func (a *Agent) Holding() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.holding
}

func (a *Agent) hold(on bool) {
	a.mu.Lock()
	a.holding = on
	a.mu.Unlock()
}

// Sessions is how many sessions the agent ran.
func (a *Agent) Sessions() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.sessions
}

func (a *Agent) Run(ctx context.Context, task agent.Task) (agent.Result, error) {
	a.mu.Lock()
	a.sessions++
	a.mu.Unlock()
	if task.OnCall != nil {
		// The session reads before it waits, so its console has a line while
		// it runs.
		task.OnCall(agent.Call{ID: "t-1", At: time.Now(), Tool: "Read", Detail: "specs/a.md", Output: "# A"})
	}
	if task.OnActivity != nil {
		task.OnActivity(agent.Activity{Turns: 1, Tool: "Write", Detail: "specs/b.md"})
	}
	if a.Hold != nil {
		a.hold(true)
		defer a.hold(false)
		for waiting := true; waiting; {
			select {
			case <-a.Hold:
				waiting = false
			case <-ctx.Done():
				return agent.Result{SessionID: "s-1", CostUSD: 0.05, Turns: 1}, ctx.Err()
			case p := <-task.Prompts:
				// A person prompts the session while it waits. The agent
				// takes the prompt and answers it.
				if task.OnPrompt != nil {
					task.OnPrompt(p)
				}
				if task.OnAnswer != nil {
					task.OnAnswer(agent.Answer{At: time.Now(), Text: "You asked: " + p.Text})
				}
			}
		}
	}
	path := filepath.Join(task.Workspace, "specs", "b.md")
	if err := os.WriteFile(path, []byte("# B\n"), 0o644); err != nil {
		return agent.Result{}, err
	}
	if task.OnCall != nil {
		task.OnCall(agent.Call{ID: "t-2", At: time.Now(), Tool: "Write", Detail: "specs/b.md"})
	}
	return agent.Result{SessionID: "s-1", Report: "Wrote specs/b.md.", CostUSD: 0.25, Turns: 4}, nil
}

// Intent is an intent that meets the rules.
const Intent = `# Intent: Cancel an order
Author: ana. Status: draft.

## Problem
Customers cannot cancel an order. They call the service desk, which cancels it by hand.

## Proposed outcome
A customer cancels an order in the shop, and the service desk gets no such calls.

## Affected users and systems
Customers, the service desk and the shop.

## Constraints
An order can be cancelled until it is dispatched.

## Open questions
None.
`

// Analyst asks the questions it was given, one per call, and then writes
// its Doc. It counts its calls.
type Analyst struct {
	// Questions are what an interview asks after the opening.
	Questions []string
	// Doc is the intent that a draft and the end of an interview give.
	Doc intent.Doc
	// Err, when set, is how every call ends.
	Err error
	// Hold, when set, makes every call wait until the channel is closed or
	// the call is cancelled.
	Hold chan struct{}

	mu      sync.Mutex
	calls   int
	holding bool
	sources []string
}

// Calls is how often the analyst was asked.
func (a *Analyst) Calls() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.calls
}

// Sources are the texts the analyst was asked to draft from.
func (a *Analyst) Sources() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]string(nil), a.sources...)
}

// Holding says a call waits on Hold now.
func (a *Analyst) Holding() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.holding
}

func (a *Analyst) call(ctx context.Context, source string) error {
	a.mu.Lock()
	a.calls++
	if source != "" {
		a.sources = append(a.sources, source)
	}
	a.holding = a.Hold != nil
	a.mu.Unlock()
	if a.Hold != nil {
		defer func() {
			a.mu.Lock()
			a.holding = false
			a.mu.Unlock()
		}()
		select {
		case <-a.Hold:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return a.Err
}

func (a *Analyst) Draft(ctx context.Context, source string) (intent.Draft, error) {
	if err := a.call(ctx, source); err != nil {
		return intent.Draft{}, err
	}
	return intent.Draft{Doc: a.Doc, CostUSD: 0.03}, nil
}

func (a *Analyst) Interview(ctx context.Context, turns []intent.Turn, finish bool) (intent.Reply, error) {
	if err := a.call(ctx, ""); err != nil {
		return intent.Reply{}, err
	}
	if asked := len(turns) - 1; !finish && asked < len(a.Questions) {
		return intent.Reply{Question: a.Questions[asked], Suggestion: "Until it is dispatched.", CostUSD: 0.01}, nil
	}
	doc := a.Doc
	return intent.Reply{Doc: &doc, CostUSD: 0.02}, nil
}
