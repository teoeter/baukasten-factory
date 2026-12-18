package ui

import (
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/internal/check"
	"github.com/teoeter/baukasten-factory/internal/factory"
	"github.com/teoeter/baukasten-factory/internal/gate"
	"github.com/teoeter/baukasten-factory/internal/journal"
	"github.com/teoeter/baukasten-factory/internal/progress"
)

func joined(lines []string) string { return strings.Join(lines, "\n") }

func TestTheSelectedStepIsMarkedInTheTree(t *testing.T) {
	m := midRun()
	m.Selected = &verify

	got := joined(m.Steps(60, at(110), Plain()))

	wantLines(t, got,
		"✓ specify 2 checks ✓ $0.25 10s",
		"❯ │ ⠋ verify agent · attempt 2 of 3 1m 30s",
		"○ review",
	)
	if strings.Count(got, "❯") != 1 {
		t.Errorf("want one cursor:\n%s", got)
	}
}

func TestStepsListsEveryStepAlsoWhenTheRunIsOver(t *testing.T) {
	m := ended(journal.Completed, "", "", all(journal.StepPassed))

	lines := m.Steps(80, at(130), Plain())

	if len(lines) != 5 || !m.Over() {
		t.Errorf("%d lines, over=%v; want the 5 steps of a run that is over:\n%s", len(lines), m.Over(), joined(lines))
	}
}

func TestTheModelKeepsEveryGateResultOfTheRun(t *testing.T) {
	m := started()
	m.Apply(progress.GateFinished{Addr: verify, Result: failed(verify, "go-test"), Attempt: 1, MaxAttempts: 3, Next: progress.NextRetry}, at(5))
	m.Apply(progress.GateFinished{Addr: verify, Result: passed(verify, "go-test"), Attempt: 2, MaxAttempts: 3}, at(9))

	if len(m.Gates) != 2 || m.Gates[0].Attempt != 1 || m.Gates[1].Result.Status != gate.StatusPass {
		t.Fatalf("gates %+v, want the failed and the passed result of verify", m.Gates)
	}
	if last := m.LastGate(verify); last == nil || last.Attempt != 2 {
		t.Errorf("last gate of verify %+v, want attempt 2", last)
	}
	if m.LastGate(review) != nil {
		t.Error("review has a gate result before its gate ran")
	}
}

func TestAResumedRunStartsWithTheGateResultsOfItsRecord(t *testing.T) {
	run := newRun()
	result := failed(verify, "go-test")
	run.Attempts = []journal.Attempt{{Seq: 1, Loop: "inner", Step: "verify", Attempt: 3, Gate: &result}}
	run.Steps[2].Report = "Ran the tests."
	m := &Model{}

	m.Apply(progress.RunStarted{Run: run, Factory: "demo", Tree: tree, Resumed: true}, at(0))

	if last := m.LastGate(verify); last == nil || last.Attempt != 3 || last.Result.Status != gate.StatusFail {
		t.Errorf("last gate of verify %+v, want the failed result of attempt 3", last)
	}
	wantLines(t, joined(m.Detail(verify, 80, at(0), Plain())), "report", "Ran the tests.")
}

func TestTheDetailOfAWorkingStepSaysWhatItsAgentDoes(t *testing.T) {
	m := midRun()

	got := joined(m.Detail(verify, 80, at(110), Plain()))

	wantLines(t, got,
		"inner/verify",
		"agent · attempt 2 of 3 · 3 turns · 1m 30s",
		"⎿ Bash go -C app test ./...",
	)
}

func TestTheDetailOfAStepShowsItsNewestGateResultInFull(t *testing.T) {
	m := started()
	m.Apply(progress.AgentStarted{Addr: verify, Attempt: 1, MaxAttempts: 3}, at(0))
	m.Apply(progress.AgentFinished{Addr: verify, Attempt: 1, MaxAttempts: 3, Turns: 4, CostUSD: 0.25}, at(8))
	result := failed(verify, "go-test")
	result.Checks = append(result.Checks, passed(verify, "use-case-tests").Checks...)
	m.Apply(progress.GateFinished{Addr: verify, Result: result, Attempt: 1, MaxAttempts: 3, Next: progress.NextRetry}, at(10))

	got := joined(m.Detail(verify, 80, at(12), Plain()))

	wantLines(t, got,
		"✗ gate failed · attempt 1 of 3",
		"✗ demo/go-test validator",
		"specs/a.md",
		"● format",
		"line 3: not good",
		"✓ demo/use-case-tests validator",
	)
	golden(t, "detail-80", got)
}

func TestTheDetailOfAPassedStepListsItsChecksAndItsReport(t *testing.T) {
	m := started()
	work(m, specify, 0, "use-case-template", "rule-references")
	end := newRun()
	end.Status = journal.Completed
	end.Steps[0].Status, end.Steps[0].Report = journal.StepPassed, "Wrote two use cases and one business rule."
	m.Apply(progress.RunFinished{Run: end}, at(20))

	got := joined(m.Detail(specify, 80, at(20), Plain()))

	wantLines(t, got,
		"outer/specify",
		"2 checks ✓ · 4 turns · $0.25 · 10s",
		"✓ gate passed",
		"✓ demo/use-case-template validator",
		"✓ demo/rule-references validator",
		"report",
		"Wrote two use cases and one business rule.",
	)
}

func TestTheDetailOfAStepThatDidNotStartSaysSo(t *testing.T) {
	m := midRun()

	wantLines(t, joined(m.Detail(review, 80, at(110), Plain())), "outer/review", "not started")
	if m.Detail(factory.Address{Loop: "outer", Step: "deploy"}, 80, at(110), Plain()) != nil {
		t.Error("a step the factory lacks has a detail")
	}
}

func TestNoLineOfADetailIsWiderThanItsPane(t *testing.T) {
	m := started()
	m.Apply(progress.GateFinished{Addr: review, Result: reviewGate(t), Attempt: 1, MaxAttempts: 3, Next: progress.NextRetry}, at(10))

	for w := 20; w <= 120; w += 7 {
		for _, line := range m.Detail(review, w, at(12), Plain()) {
			if width(line) > w {
				t.Fatalf("width %d: line of %d cells: %q", w, width(line), line)
			}
		}
	}
}

func TestTheOutcomeSaysHowTheRunEndedWithoutCommandsToType(t *testing.T) {
	if started().Outcome(80, Plain()) != nil {
		t.Error("a run that goes on has an outcome")
	}

	completed := ended(journal.Completed, "", "", all(journal.StepPassed))
	completed.Base = "/ws"
	wantLines(t, joined(completed.Outcome(80, Plain())),
		"✓ completed 5 steps · 2 agent sessions · $0.73 · 2m 00s",
		"record .factory/runs/20261217-064647-e1ad",
	)

	steps := all(journal.StepPassed)
	steps[review] = journal.StepAwaiting
	waiting := ended(journal.Awaiting, "", "gate outer/review waits for approval", steps)
	pending := gate.Result{Loop: "outer", Step: "review", Status: gate.StatusPending, Checks: []gate.CheckResult{{
		Package: "sign-off", Check: "release-sign-off", Type: "approval", OnFail: "block", Status: check.StatusPending,
		Findings: []check.Finding{{Message: "waiting for a person to approve 12 file(s)"}},
	}}}
	waiting.Final.Attempts = []journal.Attempt{{Seq: 1, Loop: "outer", Step: "review", Gate: &pending, Dir: "009-outer-review"}}
	got := joined(waiting.Outcome(80, Plain()))
	wantLines(t, got,
		"⏸ waits for approval at outer/review · $0.73 so far",
		"sign-off/release-sign-off · waiting for a person to approve 12 file(s)",
	)

	broken := ended(journal.Failed, journal.ReasonGate, "step inner/verify did not pass its gate in 3 attempt(s)",
		map[factory.Address]string{specify: journal.StepPassed, implement: journal.StepPassed, verify: journal.StepFailed})
	got += "\n" + joined(broken.Outcome(80, Plain()))
	wantLines(t, got,
		"✗ failed at inner/verify · $0.73",
		"step inner/verify did not pass its gate in 3 attempt(s)",
	)

	stopped := ended(journal.Stopped, "", "interrupted at step inner/verify", map[factory.Address]string{specify: journal.StepPassed})
	got += "\n" + joined(stopped.Outcome(80, Plain()))
	wantLines(t, got, "■ interrupted at step inner/verify · $0.73")

	if strings.Contains(got, "factory approve") || strings.Contains(got, "factory produce") {
		t.Errorf("the outcome names commands to type:\n%s", got)
	}
}

func TestAPaintLeavesTextAsItIsWithoutColour(t *testing.T) {
	if got := Plain().Bold().On("factory"); got != "factory" {
		t.Errorf("plain: %q", got)
	}
	if got := Colours().Bold().On("factory"); !strings.Contains(got, "factory") || got == "factory" {
		t.Errorf("colours: %q, want the text with a style around it", got)
	}
}
