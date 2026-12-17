package gate

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/internal/check"
	"github.com/teoeter/baukasten-factory/internal/contract"
)

// watcher records what a gate tells its observer.
type watcher struct{ calls []string }

func (w *watcher) CheckStarted(index int) { w.calls = append(w.calls, fmt.Sprintf("start %d", index)) }
func (w *watcher) CheckFinished(index int, r CheckResult) {
	w.calls = append(w.calls, fmt.Sprintf("end %d %s=%s", index, r.Check, r.Status))
}

func TestTheObserverHearsEveryCheckStartAndEndInRunOrder(t *testing.T) {
	validators := &fakeRunner{outcomes: map[string]check.Outcome{"v1": fail, "v2": pass}}
	judges := &fakeRunner{outcomes: map[string]check.Outcome{"j": pass}}
	plan := Plan{Address: verify, Checks: []PlannedCheck{
		planned("v1", "validator", "block"), planned("v2", "validator", "block"), planned("j", "judge", "block"),
	}}
	w := &watcher{}

	result := RunObserved(context.Background(), workspaceWithSpecs(t), plan, Runners{Validator: validators, Judge: judges}, w)

	// The judge is skipped after a blocking validator failed: it ends without a start.
	want := "start 0, end 0 v1=fail, start 1, end 1 v2=pass, end 2 j=skipped"
	if got := strings.Join(w.calls, ", "); got != want {
		t.Errorf("calls = %s\nwant    %s", got, want)
	}
	if result.Passed() {
		t.Error("the observed gate passed despite a blocking failure")
	}
}

func TestAJudgeResultCarriesTheScoreItNeeds(t *testing.T) {
	score, needs := 0.52, 0.7
	judges := &fakeRunner{outcomes: map[string]check.Outcome{"j": {Score: &score}}}
	validators := &fakeRunner{outcomes: map[string]check.Outcome{"v": pass}}
	judge := planned("j", "judge", "block")
	judge.Check.Judge = &contract.Judge{Rubric: "rubric.md", Threshold: &needs}
	plan := Plan{Address: verify, Checks: []PlannedCheck{planned("v", "validator", "block"), judge}}

	result := Run(context.Background(), workspaceWithSpecs(t), plan, Runners{Validator: validators, Judge: judges})

	if got := result.Checks[1].Threshold; got == nil || *got != 0.7 {
		t.Errorf("threshold of the judge = %v, want 0.7", got)
	}
	if got := result.Checks[0].Threshold; got != nil {
		t.Errorf("threshold of the validator = %v, want none", *got)
	}
}
