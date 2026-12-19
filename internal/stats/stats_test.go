package stats

import (
	"bytes"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/internal/check"
	"github.com/teoeter/baukasten-factory/internal/gate"
	"github.com/teoeter/baukasten-factory/internal/journal"
)

func session(loop, step string, cost float64, denied ...string) journal.Attempt {
	return journal.Attempt{Loop: loop, Step: step, Agent: &journal.AgentRecord{CostUSD: cost, Denied: denied}}
}

func gated(a journal.Attempt, status string, checks ...gate.CheckResult) journal.Attempt {
	a.Gate = &gate.Result{Loop: a.Loop, Step: a.Step, Status: status, Checks: checks}
	return a
}

func result(name, kind string, status check.Status, score float64) gate.CheckResult {
	c := gate.CheckResult{Package: "demo", Check: name, Type: kind, Status: status}
	if kind == "judge" && status != check.StatusSkipped {
		c.Score = &score
	}
	return c
}

// Two runs: one that needed a second attempt at the review and completed, and
// one that failed at the specification.
func runs() []*journal.Run {
	return []*journal.Run{
		{
			ID: "1", Status: journal.Completed, CostUSD: 1.5,
			Attempts: []journal.Attempt{
				gated(session("outer", "specify", 0.5), gate.StatusPass, result("format", "validator", check.StatusPass, 0)),
				gated(session("outer", "review", 0.5, "Bash: curl example.com"), gate.StatusFail,
					result("tests", "validator", check.StatusPass, 0), result("quality", "judge", check.StatusFail, 0.5)),
				gated(session("outer", "review", 0.5), gate.StatusPass,
					result("tests", "validator", check.StatusPass, 0), result("quality", "judge", check.StatusPass, 0.9)),
			},
		},
		{
			ID: "2", Status: journal.Failed, CostUSD: 0.5,
			Attempts: []journal.Attempt{
				gated(session("outer", "specify", 0.5, "Bash: curl example.com", "WebFetch"), gate.StatusFail,
					result("format", "validator", check.StatusFail, 0), result("quality", "judge", check.StatusSkipped, 0)),
			},
		},
	}
}

func TestSummaryCountsRunsCostAndSessions(t *testing.T) {
	s := Summarise(runs())

	if s.Runs != 2 || s.ByStatus[journal.Completed] != 1 || s.ByStatus[journal.Failed] != 1 {
		t.Errorf("runs = %d, by status = %v", s.Runs, s.ByStatus)
	}
	if s.CostUSD != 2 || s.Sessions != 4 || s.CostPerCompletedUSD != 2 {
		t.Errorf("cost = %v in %d session(s), %v for each completed run; want 2, 4 and 2: the failed run is paid for too", s.CostUSD, s.Sessions, s.CostPerCompletedUSD)
	}
}

func TestSummaryShowsEachStepInTheOrderOfTheFactory(t *testing.T) {
	s := Summarise(runs())

	if len(s.Steps) != 2 || s.Steps[0].Step != "outer/specify" || s.Steps[1].Step != "outer/review" {
		t.Fatalf("steps = %+v", s.Steps)
	}
	specify, review := s.Steps[0], s.Steps[1]
	if specify.Runs != 2 || specify.Sessions != 2 || specify.Gates != 2 || specify.GateFails != 1 || specify.CostUSD != 1 {
		t.Errorf("specify = %+v", specify)
	}
	if review.Runs != 1 || review.Sessions != 2 || review.Gates != 2 || review.GateFails != 1 {
		t.Errorf("review = %+v", review)
	}
}

func TestSummaryRanksTheChecksThatFailedAndLeavesOutSkippedOnes(t *testing.T) {
	s := Summarise(runs())

	if len(s.Checks) != 3 {
		t.Fatalf("checks = %+v", s.Checks)
	}
	// quality and format failed once in two verdicts each, so the name
	// decides their order.
	first, second, last := s.Checks[0], s.Checks[1], s.Checks[2]
	if first.Check != "demo/format" || first.Ran != 2 || first.Failed != 1 {
		t.Errorf("first = %+v, want format with 1 of 2", first)
	}
	if second.Check != "demo/quality" || second.Ran != 2 || second.Failed != 1 || second.MeanScore == nil || *second.MeanScore != 0.7 {
		t.Errorf("second = %+v, want quality with 1 of 2 and a mean score of 0.7: the skipped call does not count", second)
	}
	if last.Check != "demo/tests" || last.Failed != 0 || last.MeanScore != nil {
		t.Errorf("last = %+v, want tests without a failure", last)
	}
}

func TestSummaryCountsTheRefusedToolCalls(t *testing.T) {
	s := Summarise(runs())

	if s.Refused != 3 || len(s.RefusedCalls) != 2 || s.RefusedCalls[0].Call != "Bash: curl example.com" || s.RefusedCalls[0].Count != 2 {
		t.Errorf("refused = %d, calls = %+v", s.Refused, s.RefusedCalls)
	}
}

func TestTextNamesWhatAPersonSteersBy(t *testing.T) {
	var out bytes.Buffer
	Text(&out, Summarise(runs()))

	for _, want := range []string{
		"2 run(s): 1 completed, 1 failed",
		"$2.00 in 4 agent session(s)",
		"$2.00 for each completed run",
		"outer/review",
		"demo/quality",
		"1 of 2",
		"mean score 0.70",
		"3 tool call(s) were refused",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("text lacks %q:\n%s", want, out.String())
		}
	}
}

func TestTextOfNoRunsSaysSo(t *testing.T) {
	var out bytes.Buffer
	Text(&out, Summarise(nil))

	if !strings.Contains(out.String(), "no runs") {
		t.Errorf("text = %q", out.String())
	}
}

func withFindings(c gate.CheckResult, findings ...check.Finding) gate.CheckResult {
	c.Findings = findings
	return c
}

func TestARunThatGaveUpAtAGateOrOnAnActionIsEscalated(t *testing.T) {
	s := Summarise([]*journal.Run{
		{ID: "1", Status: journal.Failed, Reason: journal.ReasonGate},
		{ID: "2", Status: journal.Failed, Reason: journal.ReasonBudget},
		{ID: "3", Status: journal.Completed},
		{ID: "4", Status: journal.Failed, Reason: journal.ReasonAction},
	})

	if s.Escalated != 2 {
		t.Errorf("escalated = %d, want 2: the run that gave up at a gate and the one whose action failed", s.Escalated)
	}
}

func TestAStepWhoseFirstGatePassedCountsAsFirstPass(t *testing.T) {
	s := Summarise([]*journal.Run{
		{ID: "A", Attempts: []journal.Attempt{gated(session("inner", "verify", 0), gate.StatusPass)}},
		{ID: "B", Attempts: []journal.Attempt{
			gated(session("inner", "verify", 0), gate.StatusFail),
			gated(session("inner", "verify", 0), gate.StatusPass),
		}},
	})

	if len(s.Steps) != 1 || s.Steps[0].Runs != 2 || s.Steps[0].FirstPass != 1 {
		t.Errorf("steps = %+v, want 2 runs and 1 first pass", s.Steps)
	}
}

func TestAGateThatWaitsCountsAsFirstPass(t *testing.T) {
	s := Summarise([]*journal.Run{
		{ID: "A", Attempts: []journal.Attempt{gated(session("outer", "review", 0), gate.StatusPending)}},
	})

	if s.Steps[0].FirstPass != 1 {
		t.Errorf("first pass = %d, want 1: a gate that waits did not fail", s.Steps[0].FirstPass)
	}
}

func TestTheMostFrequentFindingsComeFirst(t *testing.T) {
	failed := func(findings ...check.Finding) *journal.Run {
		return &journal.Run{Attempts: []journal.Attempt{gated(session("inner", "verify", 0), gate.StatusFail,
			withFindings(result("fmt", "validator", check.StatusFail, 0), findings...))}}
	}
	s := Summarise([]*journal.Run{
		failed(check.Finding{Rule: "gofmt", Message: "a"}, check.Finding{Message: "no key"}),
		failed(check.Finding{Rule: "gofmt", Message: "b"}),
		failed(check.Finding{Criterion: "A person can read it", Message: "c"}),
	})

	want := []FindingCount{
		{Check: "demo/fmt", Key: "gofmt", Count: 2},
		{Check: "demo/fmt", Key: "", Count: 1},
		{Check: "demo/fmt", Key: "A person can read it", Count: 1},
	}
	if len(s.TopFindings) != len(want) {
		t.Fatalf("top findings = %+v", s.TopFindings)
	}
	for i := range want {
		if s.TopFindings[i] != want[i] {
			t.Errorf("top findings[%d] = %+v, want %+v", i, s.TopFindings[i], want[i])
		}
	}
}

func TestFindingsOfPassedChecksAreNotCounted(t *testing.T) {
	s := Summarise([]*journal.Run{{Attempts: []journal.Attempt{gated(session("outer", "review", 0), gate.StatusPass,
		withFindings(result("quality", "judge", check.StatusPass, 0.9), check.Finding{Criterion: "x", Message: "minor"}))}}})

	if len(s.TopFindings) != 0 {
		t.Errorf("top findings = %+v, want none", s.TopFindings)
	}
}

func TestAtMostTenFindingsAreListed(t *testing.T) {
	var findings []check.Finding
	for _, r := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l"} {
		findings = append(findings, check.Finding{Rule: r, Message: r})
	}
	s := Summarise([]*journal.Run{{Attempts: []journal.Attempt{gated(session("inner", "verify", 0), gate.StatusFail,
		withFindings(result("fmt", "validator", check.StatusFail, 0), findings...))}}})

	if len(s.TopFindings) != 10 {
		t.Errorf("top findings = %d, want 10", len(s.TopFindings))
	}
}

func TestTheTextNamesEscalationsFirstPassAndFindings(t *testing.T) {
	rs := append(runs(), &journal.Run{ID: "3", Status: journal.Failed, Reason: journal.ReasonGate})
	rs[1].Attempts[0].Gate.Checks[0] = withFindings(rs[1].Attempts[0].Gate.Checks[0], check.Finding{Rule: "gofmt", Message: "m"})
	var out bytes.Buffer
	Text(&out, Summarise(rs))

	for _, want := range []string{"escalated to a person: 1 of 3 run(s)", "first pass", "1/2", "most frequent findings", "1x  demo/format  gofmt"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("text lacks %q:\n%s", want, out.String())
		}
	}
}
