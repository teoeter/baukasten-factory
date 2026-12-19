// Package action runs an action: deterministic work a package gives to a
// step. It speaks the protocol of a validator and replies with ok instead of
// pass.
package action

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/teoeter/baukasten-factory/internal/check"
	"github.com/teoeter/baukasten-factory/internal/step"
)

// Request is one run of one action. The caller expands the artifacts.
type Request struct {
	Workspace, Loop, Step string
	Action                step.Action
	Artifacts             []string // nil when the action names none
	Change                check.ChangeContext
	RunID, RunDir         string
	// Task is the task of a plan the action runs inside. Nil outside one.
	Task *check.TaskContext
}

// Outcome is how an action ended. Err is set when it broke: a non-zero
// exit, a bad reply or a timeout. An action that says no is not OK and has
// no Err.
type Outcome struct {
	OK       bool
	Skipped  bool
	Findings []check.Finding
	Err      error
}

// Runner runs one action.
type Runner interface {
	Run(ctx context.Context, req Request) Outcome
}

// Exec runs the command of an action.
type Exec struct{}

type runInfo struct {
	ID  string `json:"id"`
	Dir string `json:"dir"`
}

type wireRequest struct {
	Check     string          `json:"check"`
	Package   string          `json:"package"`
	Loop      string          `json:"loop"`
	Step      string          `json:"step"`
	Workspace string          `json:"workspace"`
	Artifacts []string        `json:"artifacts"`
	Request   string          `json:"request,omitempty"`
	Base      string          `json:"base,omitempty"`
	Changed   []string        `json:"changed,omitempty"`
	Run       *runInfo        `json:"run,omitempty"`
	Task      *check.WireTask `json:"task,omitempty"`
}

// reply uses a pointer for OK so that a reply without the field is told
// apart from ok: false.
type reply struct {
	OK       *bool           `json:"ok"`
	Findings []check.Finding `json:"findings"`
}

// Run executes the action in its package directory, with the request on
// stdin, and stops it when its timeout passes.
func (Exec) Run(ctx context.Context, req Request) Outcome {
	run := req.Action.Component.Run
	if run == nil || len(run.Exec) == 0 {
		return Outcome{Err: errors.New("action has no run.exec")}
	}
	timeout := time.Duration(run.TimeoutSeconds) * time.Second
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	wire := wireRequest{
		Check:     req.Action.Name,
		Package:   req.Action.Package,
		Loop:      req.Loop,
		Step:      req.Step,
		Workspace: req.Workspace,
		Artifacts: req.Artifacts,
		Request:   req.Change.Request,
		Base:      req.Change.Base,
		Changed:   req.Change.Changed,
		Task:      req.Task.Wire(),
	}
	if req.RunID != "" || req.RunDir != "" {
		wire.Run = &runInfo{ID: req.RunID, Dir: req.RunDir}
	}
	input, err := json.Marshal(wire)
	if err != nil {
		return Outcome{Err: err}
	}

	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, run.Exec[0], run.Exec[1:]...)
	cmd.Dir = req.Action.PackageDir
	cmd.Stdin = bytes.NewReader(input)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	// A killed action may leave children holding its pipes open; do not wait on them.
	cmd.WaitDelay = time.Second

	if err := cmd.Run(); err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return Outcome{Err: fmt.Errorf("action timed out after %s", timeout)}
		}
		return Outcome{Err: fmt.Errorf("action %s failed: %w: %s", run.Exec[0], err, strings.TrimSpace(stderr.String()))}
	}

	var r reply
	if err := json.Unmarshal(stdout.Bytes(), &r); err != nil || r.OK == nil {
		return Outcome{Err: fmt.Errorf("action printed an invalid reply: %q", strings.TrimSpace(stdout.String()))}
	}
	return Outcome{OK: *r.OK, Findings: r.Findings}
}
