// Package fixture builds the workspace that the tests and the examples of the
// web API use: the small factory of core/factorytest, the runner settings and
// the record of one run at work.
package fixture

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/core/check"
	"github.com/teoeter/baukasten-factory/core/factorytest"
	"github.com/teoeter/baukasten-factory/core/gate"
	"github.com/teoeter/baukasten-factory/core/journal"
)

// RunID is the id of the run of the fixture.
const RunID = "20261219-123000-a1b2"

// OlderRunID is the id of a run that completed before it.
const OlderRunID = "20261218-090000-c3d4"

// Start is when the run of the fixture started.
var Start = time.Date(2026, 12, 19, 12, 30, 0, 0, time.UTC)

const runnerYAML = `apiVersion: factory-runner/v1alpha1
kind: Runner
budget_usd: 10
budget_usd_per_task: 8
defaults:
  max_attempts: 3
`

// contractYAML is the contract of the one installed package. It is the
// contract of core/factorytest with guidance for the steps of the inner
// loop, so that an agent works at each step that the record has a session
// for.
var contractYAML = strings.Replace(factorytest.ContractYAML, `extends:
  - loop: inner
    step: verify
    with: [format]
`, `extends:
  - loop: inner
    step: implement
    with: [writer]
  - loop: inner
    step: verify
    with: [format, house-style]
`, 1)

// Workspace is a workspace with the demo factory and two runs: an older one
// that completed and the run of Record.
func Workspace(t testing.TB) string {
	t.Helper()
	ws := Empty(t)
	factorytest.Write(t, ws, "runner.yaml", runnerYAML)
	Save(t, ws, Older())
	Save(t, ws, Record())
	return ws
}

// Empty is a workspace with the demo factory and no run.
func Empty(t testing.TB) string {
	t.Helper()
	if !strings.Contains(contractYAML, "step: implement") {
		t.Fatal("the contract of core/factorytest changed: the fixture no longer finds the place for its guidance")
	}
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Install(t, ws, contractYAML)
	return ws
}

// Record is a run at work. Specify passed at its second attempt. Build runs
// its loop for the second of three tasks: implement passed with a refused
// tool call, and verify is next.
func Record() *journal.Run {
	pass := func(loop, step string, checks ...gate.CheckResult) *gate.Result {
		return &gate.Result{Loop: loop, Step: step, Status: gate.StatusPass, Checks: checks}
	}
	format := gate.CheckResult{Package: "demo", Check: "format", Type: "validator", OnFail: "block", Status: check.StatusPass, Findings: []check.Finding{}}
	return &journal.Run{
		ID:          RunID,
		Request:     "# Intent: Cancel an order\nAuthor: ana. Status: draft.\n\n## Problem\nCustomers cannot cancel an order.\n",
		RequestFile: "intents/2026-12-19-cancel-an-order/intent.md",
		Status:      journal.Running,
		StartedAt:   Start,
		UpdatedAt:   Start.Add(6*time.Minute + 12*time.Second),
		CostUSD:     0.64,
		Acts:        []journal.Act{{What: journal.ActStarted, By: "ana", At: Start}},
		// The session of verify for the second task runs now.
		Working: &journal.Attempt{Seq: 6, Loop: "inner", Step: "verify", Attempt: 1, Task: "T2", Dir: "006-inner-verify", StartedAt: Start.Add(5*time.Minute + 36*time.Second)},
		Ledger: &journal.Ledger{
			Step: "outer/build",
			File: "plans/PLAN-001-cancel-an-order.tasks.yaml",
			Tasks: []journal.LedgerTask{
				{ID: "T1", Title: "Cancel an order that is not dispatched", Status: journal.TaskPassed},
				{ID: "T2", Title: "Refuse to cancel a dispatched order", Status: journal.TaskRunning},
				{ID: "T3", Title: "Tell the service desk", Status: journal.TaskTodo},
			},
		},
		Steps: []*journal.Step{
			{Loop: "outer", Step: "specify", Status: journal.StepPassed, Attempts: 2, WorkDone: true, Report: "I wrote one use case."},
			{Loop: "inner", Step: "implement", Status: journal.StepPassed, Attempts: 1, WorkDone: true, Report: "I wrote the code of task T2."},
			{Loop: "inner", Step: "verify", Status: journal.StepTodo, Attempts: 1},
			{Loop: "outer", Step: "build", Status: journal.StepTodo},
			{Loop: "outer", Step: "review", Status: journal.StepTodo},
		},
		Attempts: []journal.Attempt{
			{Seq: 1, Loop: "outer", Step: "specify", Attempt: 1, Dir: "001-outer-specify", DurationMS: 31000,
				Agent: &journal.AgentRecord{SessionID: "s1", Model: "sonnet", CostUSD: 0.16, Turns: 14, DurationMS: 30000},
				Gate:  &gate.Result{Loop: "outer", Step: "specify", Status: gate.StatusFail, Checks: []gate.CheckResult{}}},
			{Seq: 2, Loop: "outer", Step: "specify", Attempt: 2, Dir: "002-outer-specify", DurationMS: 20000,
				Agent: &journal.AgentRecord{SessionID: "s2", Model: "sonnet", CostUSD: 0.10, Turns: 6, DurationMS: 19000},
				Gate:  pass("outer", "specify")},
			{Seq: 3, Loop: "inner", Step: "implement", Attempt: 1, Task: "T1", Dir: "003-inner-implement", DurationMS: 60000,
				Agent: &journal.AgentRecord{SessionID: "s3", Model: "sonnet", CostUSD: 0.11, Turns: 9, DurationMS: 60000},
				Gate:  pass("inner", "implement")},
			{Seq: 4, Loop: "inner", Step: "verify", Attempt: 1, Task: "T1", Dir: "004-inner-verify", DurationMS: 36000,
				Agent: &journal.AgentRecord{SessionID: "s4", Model: "sonnet", CostUSD: 0.05, Turns: 8, DurationMS: 30000},
				Gate:  pass("inner", "verify", format)},
			{Seq: 5, Loop: "inner", Step: "implement", Attempt: 1, Task: "T2", Dir: "005-inner-implement", DurationMS: 91000,
				Agent: &journal.AgentRecord{SessionID: "s5", Model: "sonnet", CostUSD: 0.22, Turns: 23, DurationMS: 90000, Denied: []string{"Bash(go install *)"}},
				Gate:  pass("inner", "implement")},
		},
	}
}

// Older is a run that completed the day before.
func Older() *journal.Run {
	start := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	return &journal.Run{
		ID:        OlderRunID,
		Request:   "Let a customer see the state of an order",
		Status:    journal.Completed,
		StartedAt: start,
		UpdatedAt: start.Add(21 * time.Minute),
		CostUSD:   2.4,
		Steps: []*journal.Step{
			{Loop: "outer", Step: "specify", Status: journal.StepPassed, Attempts: 1, WorkDone: true},
			{Loop: "inner", Step: "implement", Status: journal.StepPassed, Attempts: 1, WorkDone: true},
			{Loop: "inner", Step: "verify", Status: journal.StepPassed, Attempts: 1, WorkDone: true},
			{Loop: "outer", Step: "build", Status: journal.StepPassed},
			{Loop: "outer", Step: "review", Status: journal.StepPassed, Attempts: 1, WorkDone: true},
		},
		Attempts: []journal.Attempt{},
	}
}

// Save writes the record of run into the run store of ws, as the engine
// keeps it, and gives the folder of each attempt the time it ended at: one
// minute after the one before.
func Save(t testing.TB, ws string, run *journal.Run) {
	t.Helper()
	dir := filepath.Join(ws, ".factory", "runs", run.ID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	raw, err := json.MarshalIndent(run, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "run.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	saved, err := journal.Load(ws, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	for i, a := range run.Attempts {
		at := filepath.Join(dir, a.Dir)
		if err := os.MkdirAll(at, 0o755); err != nil {
			t.Fatal(err)
		}
		if a.Agent != nil {
			files(t, saved, a, "I did the work of "+a.Step+".")
		}
		if a.Seq == 5 {
			// The one session that ended and has a console.
			console(t, saved, a.Dir, run.StartedAt.Add(3*time.Minute+30*time.Second), ImplementLines)
		}
		ended := run.StartedAt.Add(time.Duration(i+1) * time.Minute)
		if err := os.Chtimes(at, ended, ended); err != nil {
			t.Fatal(err)
		}
	}
	if w := run.Working; w != nil {
		files(t, saved, *w, "")
		console(t, saved, w.Dir, w.StartedAt.Add(4*time.Second), VerifyLines)
	}
}

// ImplementLines is the console of the session of implement that ended: its
// second tool call was refused.
var ImplementLines = []journal.ConsoleLine{
	{Tool: "Read", Detail: "plans/PLAN-001-cancel-an-order.tasks.yaml", Output: "T1  Cancel an order that is not dispatched   passed\nT2  Refuse to cancel a dispatched order      this task"},
	{Tool: "Bash", Detail: "go install golang.org/x/tools/cmd/goimports@latest", Output: "This command is not allowed here.", Failed: true, Refused: true},
	{Tool: "Edit", Detail: "app/orders.go"},
	{Tool: "Bash", Detail: "go -C app build ./...", Output: "exit 0, no output"},
}

// VerifyLines is the console of the session of verify that runs.
var VerifyLines = []journal.ConsoleLine{
	{Tool: "Read", Detail: "app/orders_test.go", Output: "package app\n\nfunc TestCancel(t *testing.T) {}"},
	{Tool: "Grep", Detail: "TestUC002", Output: "app/acceptance/uc002_test.go:  func TestUC002_Main(t *testing.T)"},
	{Tool: "Bash", Detail: "go -C app vet ./...", Output: "exit 0, no output"},
}

// PromptLines is what a prompt of ana adds to the console of the session of
// verify: the prompt, and what the agent said first after it.
var PromptLines = []journal.ConsoleLine{
	{Kind: journal.LinePrompt, By: "ana", Detail: "Explain what you did so far"},
	{Kind: journal.LineAnswer, Detail: "So far I read the tests of task T2 and ran vet. I changed no file in this session.", Output: "So far I read the tests of task T2 and ran vet.\nI changed no file in this session."},
}

// Prompted is Workspace after ana prompted the session of verify, which
// runs.
func Prompted(t testing.TB) string {
	t.Helper()
	ws := Workspace(t)
	run, err := journal.Load(ws, RunID)
	if err != nil {
		t.Fatal(err)
	}
	console(t, run, run.Working.Dir, run.Working.StartedAt.Add(4*time.Second), append(append([]journal.ConsoleLine{}, VerifyLines...), PromptLines...))
	return ws
}

// files writes what the engine keeps for a session: what the agent was
// given and, when the session ended, its report.
func files(t testing.TB, run *journal.Run, a journal.Attempt, report string) {
	t.Helper()
	brief := "# Software factory: step " + a.Loop + "/" + a.Step + "\n\n## Your instructions\nDo the work of this step.\n\n## The gate of this step\n- demo/format (validator)\n"
	task := "## Change request\nCustomers cannot cancel an order.\n"
	if a.Task != "" {
		task += "\n## Your task\n" + a.Task + "\n"
	}
	for name, content := range map[string]string{"system.md": brief, "task.md": task, "report.md": report} {
		if name == "report.md" && report == "" {
			continue
		}
		if err := run.WriteFile(a.Dir+"/"+name, content); err != nil {
			t.Fatal(err)
		}
	}
}

// console writes the console of a session. The first line is at from, and
// the lines are three seconds apart.
func console(t testing.TB, run *journal.Run, dir string, at time.Time, lines []journal.ConsoleLine) {
	t.Helper()
	out := []journal.ConsoleLine{}
	for i, line := range lines {
		line.N, line.At = i+1, at.Add(time.Duration(i*3)*time.Second)
		if line.Kind == "" {
			line.DurationMS = 1200
		}
		out = append(out, line)
	}
	if err := run.WriteConsole(dir, out); err != nil {
		t.Fatal(err)
	}
}
