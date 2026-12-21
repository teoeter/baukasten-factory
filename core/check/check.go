// Package check runs one check of a Federated Gate Contract: a validator
// (deterministic code) or a judge (a model scoring against a rubric).
package check

import (
	"context"

	"github.com/teoeter/baukasten-factory/fgc/contract"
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
	// Task is the task of a plan that the gate runs inside. Nil outside
	// one. Judges and approvals do not read it.
	Task *TaskContext
}

// RunInfo names a run and the directory of its record.
type RunInfo struct {
	ID  string
	Dir string
	// Rework says the step of the gate runs again because a later gate of
	// its loop sent the run back (ADR-0061). The workspace then holds what
	// the later steps wrote in the earlier pass, so a check cannot take
	// every changed file for the work of this step.
	Rework bool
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

// TaskContext is what a check or an action inside a task is told about the
// task. Base is the snapshot of the workspace when the task started, and
// Changed holds the check's artifacts that differ from it. Both are empty
// without git. Due and Pending are references of covers: due ones must
// pass now, pending ones belong to later tasks.
type TaskContext struct {
	ID      string
	Title   string
	Covers  []string
	Files   []string
	Needs   []string
	Index   int // counts from 1
	Total   int
	Base    string
	Changed []string
	Due     []string
	Pending []string
}

// WireTask is the task as a validator or an action reads it: the key `task`
// of its request. Every key is there; a list without entries is empty.
type WireTask struct {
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

// Wire returns the task as the protocol sends it, or nil outside a task.
func (t *TaskContext) Wire() *WireTask {
	if t == nil {
		return nil
	}
	list := func(s []string) []string {
		if s == nil {
			return []string{}
		}
		return s
	}
	return &WireTask{
		ID: t.ID, Title: t.Title,
		Covers: list(t.Covers), Files: list(t.Files), Needs: list(t.Needs),
		Index: t.Index, Total: t.Total,
		Base: t.Base, Changed: list(t.Changed),
		Due: list(t.Due), Pending: list(t.Pending),
	}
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
