package ui

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/core/check"
	"github.com/teoeter/baukasten-factory/core/gate"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/progress"
	"github.com/teoeter/baukasten-factory/fgc/factory"
)

var (
	specify   = factory.Address{Loop: "outer", Step: "specify"}
	build     = factory.Address{Loop: "outer", Step: "build"}
	review    = factory.Address{Loop: "outer", Step: "review"}
	implement = factory.Address{Loop: "inner", Step: "implement"}
	verify    = factory.Address{Loop: "inner", Step: "verify"}
)

// tree is a small factory: specify, build (which runs implement and verify)
// and review.
var tree = []progress.Node{
	{Addr: specify},
	{Addr: build, Loop: "inner", Children: []progress.Node{{Addr: implement}, {Addr: verify}}},
	{Addr: review},
}

var t0 = time.Date(2026, 12, 17, 7, 0, 0, 0, time.UTC)

// at is the time s seconds into the run.
func at(s float64) time.Time { return t0.Add(time.Duration(s * float64(time.Second))) }

func newRun() progress.RunState {
	state := progress.RunState{ID: "20261217-064647-e1ad", Request: "Customers can cancel an order.\nSecond line.", Status: journal.Running, Dir: "/ws/.factory/runs/20261217-064647-e1ad"}
	for _, addr := range []factory.Address{specify, implement, verify, build, review} {
		state.Steps = append(state.Steps, journal.Step{Loop: addr.Loop, Step: addr.Step, Status: journal.StepTodo})
	}
	return state
}

func started() *Model {
	m := &Model{}
	m.Apply(progress.RunStarted{Run: newRun(), Factory: "demo", Tree: tree, BudgetUSD: 10}, at(0))
	return m
}

func passed(addr factory.Address, checks ...string) gate.Result {
	r := gate.Result{Loop: addr.Loop, Step: addr.Step, Status: gate.StatusPass}
	for _, id := range checks {
		r.Checks = append(r.Checks, gate.CheckResult{Package: "demo", Check: id, Type: "validator", OnFail: "block", Status: check.StatusPass})
	}
	return r
}

func failed(addr factory.Address, id string) gate.Result {
	return gate.Result{Loop: addr.Loop, Step: addr.Step, Status: gate.StatusFail, Checks: []gate.CheckResult{{
		Package: "demo", Check: id, Type: "validator", OnFail: "block", Status: check.StatusFail,
		Findings: []check.Finding{{Artifact: "specs/a.md", Line: 3, Rule: "format", Message: "not good"}},
	}}}
}

func planned(ids ...string) []gate.PlannedCheck {
	var out []gate.PlannedCheck
	for _, id := range ids {
		pc := gate.PlannedCheck{OnFail: "block"}
		pc.Package, pc.ID, pc.Check.Type = "demo", id, "validator"
		out = append(out, pc)
	}
	return out
}

// work plays an agent session and a passing gate at addr, from second from
// for ten seconds.
func work(m *Model, addr factory.Address, from float64, checks ...string) {
	m.Apply(progress.AgentStarted{Addr: addr, Attempt: 1, MaxAttempts: 3}, at(from))
	m.Apply(progress.AgentFinished{Addr: addr, Attempt: 1, MaxAttempts: 3, Turns: 4, CostUSD: 0.25, Duration: 8 * time.Second}, at(from+8))
	m.Apply(progress.GateStarted{Addr: addr, Checks: planned(checks...)}, at(from+8))
	m.Apply(progress.GateFinished{Addr: addr, Result: passed(addr, checks...), Attempt: 1, MaxAttempts: 3}, at(from+10))
}

// summary lists every row as its depth, step, phase and numbers.
func summary(m *Model) string {
	var lines []string
	for _, r := range m.Rows {
		lines = append(lines, fmt.Sprintf("%d %s %s turns=%d cost=%.2f time=%s", r.Depth, r.Addr, r.Phase, r.Turns, r.CostUSD, r.Elapsed))
	}
	return strings.Join(lines, "\n")
}

func TestTheRowsFollowTheTreeOfTheFactory(t *testing.T) {
	m := started()

	want := strings.Join([]string{
		"0 outer/specify todo turns=0 cost=0.00 time=0s",
		"0 outer/build todo turns=0 cost=0.00 time=0s",
		"1 inner/implement todo turns=0 cost=0.00 time=0s",
		"1 inner/verify todo turns=0 cost=0.00 time=0s",
		"0 outer/review todo turns=0 cost=0.00 time=0s",
	}, "\n")
	if got := summary(m); got != want {
		t.Errorf("rows =\n%s\n\nwant\n%s", got, want)
	}
	if m.Request != "Customers can cancel an order." || m.RunID != "20261217-064647-e1ad" || m.BudgetUSD != 10 {
		t.Errorf("model = %+v, want the id, the first line of the request and the budget", m)
	}
}

func TestAStepShowsItsAgentThenItsGateThenItsVerdict(t *testing.T) {
	m := started()

	m.Apply(progress.AgentStarted{Addr: specify, Attempt: 1, MaxAttempts: 3}, at(1))
	m.Apply(progress.AgentActivity{Addr: specify, Turns: 2, Tool: "Write", Detail: "specs/a.md"}, at(3))
	row := m.Row(specify)
	if row.Phase != Agent || row.Turns != 2 || row.Tool != "Write" || row.Detail != "specs/a.md" || row.Time(at(5)) != 4*time.Second {
		t.Errorf("while the agent works: %+v, time %s", row, row.Time(at(5)))
	}

	m.Apply(progress.AgentFinished{Addr: specify, Attempt: 1, MaxAttempts: 3, Turns: 5, CostUSD: 0.16}, at(9))
	m.Apply(progress.GateStarted{Addr: specify, Checks: planned("format", "refs")}, at(9))
	m.Apply(progress.CheckStarted{Addr: specify, Index: 0}, at(9))
	m.Apply(progress.CheckFinished{Addr: specify, Index: 0, Result: passed(specify, "format").Checks[0]}, at(10))
	m.Apply(progress.CheckStarted{Addr: specify, Index: 1}, at(10))
	row = m.Row(specify)
	if row.Phase != Gate || row.Turns != 5 || row.CostUSD != 0.16 || len(row.Checks) != 2 ||
		row.Checks[0].Status != check.StatusPass || !row.Checks[1].Running || row.Checks[1].Name != "demo/refs" {
		t.Errorf("while the gate runs: %+v", row)
	}

	m.Apply(progress.CheckFinished{Addr: specify, Index: 1, Result: passed(specify, "refs").Checks[0]}, at(11))
	m.Apply(progress.GateFinished{Addr: specify, Result: passed(specify, "format", "refs"), Attempt: 1, MaxAttempts: 3}, at(11))
	row = m.Row(specify)
	if row.Phase != Passed || row.ChecksPassed != 2 || row.Elapsed != 10*time.Second || row.Time(at(60)) != 10*time.Second || len(row.Checks) != 0 {
		t.Errorf("after the gate: %+v", row)
	}
	if m.CostUSD != 0.16 || m.Sessions != 1 {
		t.Errorf("run cost = %v in %d session(s), want 0.16 in 1", m.CostUSD, m.Sessions)
	}
}

func TestAFailedGateWithAttemptsLeftPutsTheStepBackToWork(t *testing.T) {
	m := started()
	m.Apply(progress.AgentStarted{Addr: specify, Attempt: 1, MaxAttempts: 3}, at(0))
	m.Apply(progress.AgentFinished{Addr: specify, Attempt: 1, MaxAttempts: 3, Turns: 5, CostUSD: 0.1}, at(5))
	m.Apply(progress.GateStarted{Addr: specify, Checks: planned("format")}, at(5))
	m.Apply(progress.GateFinished{Addr: specify, Result: failed(specify, "format"), Attempt: 1, MaxAttempts: 3, Next: progress.NextRetry}, at(6))
	m.Apply(progress.AgentStarted{Addr: specify, Attempt: 2, MaxAttempts: 3}, at(6))
	m.Apply(progress.AgentActivity{Addr: specify, Turns: 1, Tool: "Edit", Detail: "specs/a.md"}, at(7))

	row := m.Row(specify)
	if row.Phase != Agent || row.Attempt != 2 || row.MaxAttempts != 3 || row.Turns != 6 || row.Time(at(8)) != 8*time.Second {
		t.Errorf("row = %+v, time %s; want the second attempt with the turns and the time of both", row, row.Time(at(8)))
	}
}

func TestAGateThatSendsTheRunBackPutsItsStepsBackToTheStart(t *testing.T) {
	m := started()
	work(m, specify, 0, "format")
	m.Apply(progress.LoopStarted{Addr: build, Loop: "inner", Pass: 1, MaxPasses: 3}, at(10))
	work(m, implement, 10)
	m.Apply(progress.GateStarted{Addr: build, Checks: planned("built")}, at(20))
	m.Apply(progress.GateFinished{Addr: build, Result: passed(build, "built"), Attempt: 1, MaxAttempts: 3}, at(22))
	m.Apply(progress.AgentStarted{Addr: review, Attempt: 1, MaxAttempts: 3}, at(22))
	m.Apply(progress.AgentFinished{Addr: review, Attempt: 1, MaxAttempts: 3, Turns: 2, CostUSD: 0.5, Duration: 8 * time.Second}, at(30))
	m.Apply(progress.GateStarted{Addr: review, Checks: planned("wording")}, at(30))

	m.Apply(progress.GateFinished{Addr: review, Result: failed(review, "wording"), Attempt: 1, MaxAttempts: 3, Next: progress.NextBack, Back: build}, at(32))

	// The run goes back to build: build, the steps of its loop and the
	// review start over. Specify comes before build and keeps its row.
	want := strings.Join([]string{
		"0 outer/specify passed turns=4 cost=0.25 time=10s",
		"0 outer/build todo turns=0 cost=0.00 time=2s",
		"1 inner/implement todo turns=4 cost=0.25 time=10s",
		"1 inner/verify todo turns=0 cost=0.00 time=0s",
		"0 outer/review todo turns=2 cost=0.50 time=10s",
	}, "\n")
	if got := summary(m); got != want {
		t.Errorf("rows =\n%s\n\nwant\n%s", got, want)
	}
	if row := m.Row(review); row.Tries != 0 || row.Attempt != 0 {
		t.Errorf("review has %d tries and attempt %d, want a row that starts over", row.Tries, row.Attempt)
	}
}

func TestALoopThatIsSentBackStartsOverAndKeepsWhatItCost(t *testing.T) {
	m := started()
	work(m, specify, 0, "format")
	m.Apply(progress.LoopStarted{Addr: build, Loop: "inner", Pass: 1, MaxPasses: 3}, at(10))
	work(m, implement, 10)
	m.Apply(progress.NoGuidance{Addr: verify}, at(20))
	m.Apply(progress.GateStarted{Addr: verify, Checks: planned("tests")}, at(20))
	m.Apply(progress.GateFinished{Addr: verify, Result: passed(verify, "tests")}, at(22))
	m.Apply(progress.GateStarted{Addr: build, Checks: planned("built")}, at(22))
	m.Apply(progress.GateFinished{Addr: build, Result: failed(build, "built"), Attempt: 1, MaxAttempts: 3, Next: progress.NextLoop}, at(25))
	m.Apply(progress.LoopStarted{Addr: build, Loop: "inner", Pass: 2, MaxPasses: 3}, at(25))

	want := strings.Join([]string{
		"0 outer/specify passed turns=4 cost=0.25 time=10s",
		"0 outer/build loop turns=0 cost=0.00 time=3s",
		"1 inner/implement todo turns=4 cost=0.25 time=10s",
		"1 inner/verify todo turns=0 cost=0.00 time=2s",
		"0 outer/review todo turns=0 cost=0.00 time=0s",
	}, "\n")
	if got := summary(m); got != want {
		t.Errorf("rows =\n%s\n\nwant\n%s", got, want)
	}
	if row := m.Row(build); row.Attempt != 2 || row.MaxAttempts != 3 {
		t.Errorf("build = %+v, want pass 2 of 3", row)
	}
	if done, total := m.Progress(); done != 1 || total != 5 {
		t.Errorf("progress = %d of %d, want 1 of 5: the loop is open again", done, total)
	}
}

func TestTheEndOfARunSetsEveryRowToWhatTheRecordSays(t *testing.T) {
	m := started()
	work(m, specify, 0, "format")
	m.Apply(progress.LoopStarted{Addr: build, Loop: "inner", Pass: 1, MaxPasses: 3}, at(10))
	m.Apply(progress.AgentStarted{Addr: implement, Attempt: 3, MaxAttempts: 3}, at(10))
	m.Apply(progress.AgentFinished{Addr: implement, Attempt: 3, MaxAttempts: 3, Turns: 2, CostUSD: 0.5}, at(14))
	m.Apply(progress.GateStarted{Addr: implement, Checks: planned("tests")}, at(14))
	m.Apply(progress.GateFinished{Addr: implement, Result: failed(implement, "tests"), Attempt: 3, MaxAttempts: 3, Next: progress.NextEnd}, at(15))

	end := newRun()
	end.Status, end.Reason, end.CostUSD = journal.Failed, journal.ReasonGate, 0.75
	end.Steps[0].Status, end.Steps[1].Status = journal.StepPassed, journal.StepFailed
	m.Apply(progress.RunFinished{Run: end}, at(15))

	if row := m.Row(implement); row.Phase != Failed || row.Reason != "gate failed · 3 of 3 attempts" {
		t.Errorf("implement = %+v, want failed after 3 of 3 attempts", row)
	}
	if row := m.Row(build); row.Phase != Todo {
		t.Errorf("build = %s, want todo: its loop did not pass", row.Phase)
	}
	if m.Final == nil || m.CostUSD != 0.75 {
		t.Errorf("final = %v, cost = %v; want the record and its cost", m.Final, m.CostUSD)
	}
}

func TestAnInterruptedRunMarksTheStepItStoppedAt(t *testing.T) {
	m := started()
	m.Apply(progress.AgentStarted{Addr: specify, Attempt: 1, MaxAttempts: 3}, at(0))
	m.Apply(progress.AgentFinished{Addr: specify, Attempt: 1, MaxAttempts: 3, Err: errors.New("signal: killed")}, at(4))
	end := newRun()
	end.Status, end.Message = journal.Stopped, "interrupted at step outer/specify"

	m.Apply(progress.RunFinished{Run: end}, at(4))

	if row := m.Row(specify); row.Phase != Interrupted || row.Elapsed != 4*time.Second {
		t.Errorf("specify = %+v, want interrupted after 4s", row)
	}
}

func TestAResumedRunStartsWithWhatWasRecorded(t *testing.T) {
	record := newRun()
	record.CostUSD = 0.4
	record.Steps[0].Status, record.Steps[0].Attempts = journal.StepPassed, 2
	first, second := failed(specify, "format"), passed(specify, "format", "refs")
	record.Attempts = []journal.Attempt{
		{Seq: 1, Loop: "outer", Step: "specify", Attempt: 1, Agent: &journal.AgentRecord{Turns: 5, CostUSD: 0.1, DurationMS: 4000}, Gate: &first, DurationMS: 6000},
		{Seq: 2, Loop: "outer", Step: "specify", Attempt: 2, Agent: &journal.AgentRecord{Turns: 7, CostUSD: 0.3, DurationMS: 9000}, Gate: &second},
	}
	m := &Model{}

	m.Apply(progress.RunStarted{Run: record, Factory: "demo", Tree: tree, Resumed: true}, at(0))

	row := m.Row(specify)
	// An attempt recorded before attempts had a duration counts the time of its agent.
	if row.Phase != Passed || row.Turns != 12 || row.CostUSD != 0.4 || row.Elapsed != 15*time.Second || row.Tries != 2 || row.ChecksPassed != 2 {
		t.Errorf("specify = %+v, want the sums of both recorded attempts", row)
	}
	if !m.Resumed || m.CostUSD != 0.4 || m.Sessions != 2 {
		t.Errorf("model: resumed %v, cost %v, sessions %d", m.Resumed, m.CostUSD, m.Sessions)
	}
}
