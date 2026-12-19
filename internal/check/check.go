// Package check runs one check of a Federated Gate Contract: a validator
// (deterministic code) or a judge (a model scoring against a rubric).
package check

import (
	"context"

	"github.com/teoeter/baukasten-factory/internal/contract"
)

// Status is the result of one check at a gate.
type Status string

const (
	StatusPass    Status = "pass"
	StatusFail    Status = "fail"
	StatusWarn    Status = "warn"    // failed under on_fail: warn
	StatusSkipped Status = "skipped" // a judge not run because a blocking validator failed
	StatusError   Status = "error"   // the check itself could not produce a verdict
	StatusPending Status = "pending" // an approval no person has given yet
)

// Finding is one problem a check reports. Validators set Rule and usually
// Line; judges set Criterion.
type Finding struct {
	Artifact  string `json:"artifact,omitempty"`
	Line      int    `json:"line,omitempty"`
	Rule      string `json:"rule,omitempty"`
	Criterion string `json:"criterion,omitempty"`
	Message   string `json:"message"`
}

// Spec identifies a check and the installed package that owns it. Check is
// the validator or judge component of that package's contract.
type Spec struct {
	Package    string
	PackageDir string
	ID         string
	Check      contract.Component
}

// Request asks a Runner to run one check at one gate.
type Request struct {
	Workspace string
	Loop      string
	Step      string
	Spec      Spec
	// Artifacts are the files the check reads, relative to Workspace.
	Artifacts []string
	// Change is what the gate knows about the change it checks.
	Change ChangeContext
	// Run names the run the gate belongs to. Nil outside a run, for
	// example in `factory gate` or `factory run`.
	Run *RunInfo
}

// RunInfo names a run and the directory of its record.
type RunInfo struct {
	ID  string
	Dir string
}

// ChangeContext is what a check is told about the change it checks. A check
// gets the request and the diff only when its contract asks for them.
type ChangeContext struct {
	// Request is the text of the change request.
	Request string
	// Base is the commit the change started from. Empty without one.
	Base string
	// Changed are the files of Artifacts the change touched. Nil without a base.
	Changed []string
	// Diff is what the change did to Artifacts.
	Diff string
}

// Outcome is what a Runner returns. A non-nil Err means the check produced no
// verdict, which a gate treats as a failure. Pending means the check waits
// for a person: it has neither passed nor failed.
type Outcome struct {
	Passed   bool
	Pending  bool
	Score    *float64
	Findings []Finding
	// Model names the model that judged. Only a judge sets it.
	Model string
	Err   error
}

// Runner runs one kind of check.
type Runner interface {
	Run(ctx context.Context, req Request) Outcome
}
