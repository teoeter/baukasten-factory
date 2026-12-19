// Package protocol implements the validator side of the Federated Gate
// Contracts interface: a JSON request on stdin, a JSON verdict on stdout.
package protocol

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
)

// Request is what the factory sends a validator.
type Request struct {
	Check     string `json:"check"`
	Package   string `json:"package"`
	Loop      string `json:"loop"`
	Step      string `json:"step"`
	Workspace string `json:"workspace"`
	// Artifacts are paths relative to Workspace, with forward slashes.
	Artifacts []string `json:"artifacts"`
	// Request is the change request, for a check whose contract asks for it
	// with `context: [request]`.
	Request string `json:"request,omitempty"`
	// Base is the commit the change started from. Empty when the factory
	// knows none: Changed then says nothing, and every artifact counts as
	// changed.
	Base string `json:"base,omitempty"`
	// Changed are the artifacts the change touched.
	Changed []string `json:"changed,omitempty"`
	// Run says where the run record is. Only set inside a run.
	Run *RunInfo `json:"run,omitempty"`
	// Task is the task of the plan that the step works on. Only set for a
	// gate inside a task.
	Task *Task `json:"task,omitempty"`
}

// RunInfo names the run that sends a request.
type RunInfo struct {
	ID  string `json:"id"`
	Dir string `json:"dir"`
}

// Task is the task of the plan that a step works on. Base is the snapshot
// of the workspace when the task started, and Changed holds the artifacts
// that differ from it; both are empty without git. Due use cases must pass
// now; pending ones belong to later tasks.
type Task struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Covers  []string `json:"covers"`
	Files   []string `json:"files"`
	Needs   []string `json:"needs"`
	Index   int      `json:"index"`
	Total   int      `json:"total"`
	Base    string   `json:"base"`
	Changed []string `json:"changed"`
	Due     []string `json:"due"`
	Pending []string `json:"pending"`
}

// Finding is one problem a validator found.
type Finding struct {
	Artifact string `json:"artifact,omitempty"`
	Line     int    `json:"line,omitempty"`
	Rule     string `json:"rule,omitempty"`
	Message  string `json:"message"`
}

// Verdict is what a validator returns to the factory.
type Verdict struct {
	Pass     bool      `json:"pass"`
	Findings []Finding `json:"findings"`
}

// CheckFunc inspects the artifacts of a request and returns what is wrong
// with them. An error means the check could not decide.
type CheckFunc func(req Request) ([]Finding, error)

// Run reads a request from in, applies check and writes the verdict to out.
// Findings are sorted so the same input always produces the same output.
func Run(in io.Reader, out io.Writer, check CheckFunc) error {
	var req Request
	if err := json.NewDecoder(in).Decode(&req); err != nil {
		return fmt.Errorf("reading request: %w", err)
	}
	findings, err := check(req)
	if err != nil {
		return err
	}
	if findings == nil {
		findings = []Finding{}
	}
	slices.SortStableFunc(findings, func(a, b Finding) int {
		return cmp.Or(cmp.Compare(a.Artifact, b.Artifact), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Rule, b.Rule))
	})

	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	return enc.Encode(Verdict{Pass: len(findings) == 0, Findings: findings})
}

// Main runs check against stdin and stdout and exits non-zero on error, which
// the factory records as a failed check.
func Main(check CheckFunc) {
	if err := Run(os.Stdin, os.Stdout, check); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// ActionFunc does deterministic work on the workspace and returns what it
// could not do. An error means the action could not run.
type ActionFunc func(req Request) ([]Finding, error)

// reply is what an action returns to the factory.
type reply struct {
	OK       bool      `json:"ok"`
	Findings []Finding `json:"findings"`
}

// RunAction reads a request from in, applies action and writes the reply to
// out.
func RunAction(in io.Reader, out io.Writer, action ActionFunc) error {
	var req Request
	if err := json.NewDecoder(in).Decode(&req); err != nil {
		return fmt.Errorf("reading request: %w", err)
	}
	findings, err := action(req)
	if err != nil {
		return err
	}
	if findings == nil {
		findings = []Finding{}
	}
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	return enc.Encode(reply{OK: len(findings) == 0, Findings: findings})
}

// ActionMain runs action against stdin and stdout and exits non-zero on
// error, which the factory records as a failed action.
func ActionMain(action ActionFunc) {
	if err := RunAction(os.Stdin, os.Stdout, action); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
