package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/api/internal/fixture"
	"github.com/teoeter/baukasten-factory/api/internal/intents"
	"github.com/teoeter/baukasten-factory/api/internal/person"
	"github.com/teoeter/baukasten-factory/api/internal/runs"
	"github.com/teoeter/baukasten-factory/api/internal/view"
	"github.com/teoeter/baukasten-factory/core/check"
	"github.com/teoeter/baukasten-factory/core/factorytest"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/ops"
)

// swayed is a judge whose score a test changes.
type swayed struct {
	mu    sync.Mutex
	score float64
}

func (s *swayed) set(score float64) {
	s.mu.Lock()
	s.score = score
	s.mu.Unlock()
}

func (s *swayed) Evaluate(context.Context, check.JudgeRequest) (check.JudgeVerdict, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return check.JudgeVerdict{Score: s.score}, nil
}

// failedAtReview serves a workspace whose one run failed the gate of
// outer/review after three attempts: an agent works there, and the judge
// scores below its threshold.
func failedAtReview(t *testing.T) (ts *httptest.Server, manager *runs.Manager, worker *factorytest.Agent, judge *swayed, id string) {
	t.Helper()
	ws := fixture.Empty(t)
	contract := strings.Replace(factorytest.ContractYAML, "with: [wording]", "with: [wording, house-style]", 1)
	if contract == factorytest.ContractYAML {
		t.Fatal("the contract of core/factorytest changed: the test no longer finds the gate of review")
	}
	factorytest.Install(t, ws, contract)
	worker, judge = &factorytest.Agent{}, &swayed{score: 0.1}
	engine := ops.Engine{Judge: judge, Agent: worker}
	manager = &runs.Manager{Workspace: ws, Engine: engine, StopEvery: 2 * time.Millisecond}
	s := &Server{Workspace: view.Workspace{Dir: ws}, Person: person.Resolver{Header: "X-Forwarded-User"}, Runs: manager, Intents: intents.Desk{Workspace: ws, Engine: engine}, Every: time.Millisecond}
	ts = httptest.NewServer(s.Handler())
	t.Cleanup(func() {
		ts.Close()
		manager.Close()
	})

	var started Started
	if res := post(t, ts, "/api/v1/runs", "ben", `{"request":"Customers can cancel an order."}`, &started); res.StatusCode != http.StatusCreated {
		t.Fatalf("start: status %d", res.StatusCode)
	}
	manager.Wait()
	var run view.Run
	get(t, ts, "/api/v1/runs/"+started.ID, &run)
	if run.Status != journal.Failed || run.Reason != journal.ReasonGate || worker.Sessions() != 4 {
		t.Fatalf("run %s (%s) after %d sessions: want it failed at the gate of review after 4", run.Status, run.Message, worker.Sessions())
	}
	return ts, manager, worker, judge, started.ID
}

type waiting struct {
	Waiting []view.Wait `json:"waiting"`
}

func TestWaitingGivesTheRunsThatWaitForAPerson(t *testing.T) {
	ts := serve(t, fixture.Inbox(t))

	var got waiting
	res := get(t, ts, "/api/v1/waiting", &got)

	if res.StatusCode != http.StatusOK || len(got.Waiting) != 3 {
		t.Fatalf("status %d, %+v", res.StatusCode, got)
	}
	kinds := got.Waiting[0].Kind + " " + got.Waiting[1].Kind + " " + got.Waiting[2].Kind
	if kinds != "approval gate budget" || got.Waiting[0].ID != fixture.ApprovalRunID || got.Waiting[0].Files != 4 {
		t.Errorf("waiting: %s, first %+v", kinds, got.Waiting[0])
	}

	// A workspace whose runs wait for nobody gives an empty list.
	var none waiting
	get(t, serve(t, fixture.Workspace(t)), "/api/v1/waiting", &none)
	if none.Waiting == nil || len(none.Waiting) != 0 {
		t.Errorf("a workspace where nothing waits: %#v", none.Waiting)
	}
}

func TestAnApprovalIsRecordedUnderTheNameOfThePersonAndTheRunGoesOn(t *testing.T) {
	ts, manager, worker := serveRuns(t, fixture.Inbox(t))
	var seen view.Approvals
	if res := get(t, ts, "/api/v1/runs/"+fixture.ApprovalRunID+"/approvals", &seen); res.StatusCode != http.StatusOK || len(seen.Checks) != 1 {
		t.Fatalf("approvals: status %d, %+v", res.StatusCode, seen)
	}
	digest := seen.Checks[0].Digest

	var decided runs.Decided
	res := post(t, ts, "/api/v1/runs/"+fixture.ApprovalRunID+"/approvals", "ana", `{"reject":false,"digests":{"demo/sign":"`+digest+`"}}`, &decided)

	if res.StatusCode != http.StatusCreated || !decided.Continued || len(decided.Recorded) != 1 || decided.Recorded[0].Check != "demo/sign" || decided.Recorded[0].Files != 4 || decided.Recorded[0].Digest != digest {
		t.Fatalf("status %d, %+v", res.StatusCode, decided)
	}
	manager.Wait()

	var run view.Run
	get(t, ts, "/api/v1/runs/"+fixture.ApprovalRunID, &run)
	if run.Status != journal.Completed || worker.Sessions() != 0 {
		t.Fatalf("run %s (%s) after %d new session(s): want it completed without new work", run.Status, run.Message, worker.Sessions())
	}
	if newest := run.Events[0]; newest.Kind != view.EventGate || newest.Status != "pass" {
		t.Errorf("newest event: %+v, want the gate of review passed", newest)
	}
	var log view.DecisionLog
	get(t, ts, "/api/v1/decisions", &log)
	if len(log.Decisions) != 4 || log.Decisions[0].By != "ana" || log.Decisions[0].Decision != "approved" || log.Decisions[0].Run != fixture.ApprovalRunID || log.Decisions[0].Digest != digest || log.Decisions[0].Files != 4 || log.Decisions[0].RunStatus != journal.Completed {
		t.Errorf("the record of decisions: %+v", log.Decisions)
	}
	var left waiting
	get(t, ts, "/api/v1/waiting", &left)
	if len(left.Waiting) != 2 {
		t.Errorf("the run still waits: %+v", left.Waiting)
	}
}

func TestARejectionNeedsAReasonAndFailsARunAtAStepWithoutAnAgent(t *testing.T) {
	ws := fixture.Empty(t)
	// The approval is at outer/review, where no package gives guidance.
	factorytest.Install(t, ws, factorytest.WithSignOff)
	ts, manager, worker := serveRuns(t, ws)
	var started Started
	post(t, ts, "/api/v1/runs", "ben", `{"request":"Customers can cancel an order."}`, &started)
	manager.Wait()
	var seen view.Approvals
	if res := get(t, ts, "/api/v1/runs/"+started.ID+"/approvals", &seen); res.StatusCode != http.StatusOK || seen.Agent || len(seen.Checks) != 1 {
		t.Fatalf("approvals: status %d, %+v: want a run that waits at a step without an agent", res.StatusCode, seen)
	}
	sessions := worker.Sessions()

	var refusal Error
	res := post(t, ts, "/api/v1/runs/"+started.ID+"/approvals", "ana", `{"reject":true,"reason":"  "}`, &refusal)
	if res.StatusCode != http.StatusUnprocessableEntity || refusal.Kind != KindNotValid || !strings.Contains(refusal.Message, "A rejection needs a reason. Nothing was recorded.") {
		t.Fatalf("a rejection without a reason: status %d, %+v", res.StatusCode, refusal)
	}
	var log view.DecisionLog
	get(t, ts, "/api/v1/decisions", &log)
	if len(log.Decisions) != 0 {
		t.Fatalf("a decision was recorded: %+v", log.Decisions)
	}

	var decided runs.Decided
	res = post(t, ts, "/api/v1/runs/"+started.ID+"/approvals", "ana", `{"reject":true,"reason":"UC-002 misses the refund."}`, &decided)
	if res.StatusCode != http.StatusCreated || !decided.Continued {
		t.Fatalf("a rejection with a reason: status %d, %+v", res.StatusCode, decided)
	}
	manager.Wait()

	var run view.Run
	get(t, ts, "/api/v1/runs/"+started.ID, &run)
	if run.Status != journal.Failed || worker.Sessions() != sessions || run.Steps[len(run.Steps)-1].State != view.StateFailed {
		t.Errorf("run %s (%s), %d new session(s): want it failed at review without new work", run.Status, run.Message, worker.Sessions()-sessions)
	}
	get(t, ts, "/api/v1/decisions", &log)
	if len(log.Decisions) != 1 || log.Decisions[0].Decision != "rejected" || log.Decisions[0].Reason != "UC-002 misses the refund." || log.Decisions[0].By != "ana" || log.Decisions[0].RunStatus != journal.Failed {
		t.Errorf("the record of decisions: %+v", log.Decisions)
	}
}

func TestAnApprovalForFilesThatChangedMeanwhileIsNotRecorded(t *testing.T) {
	ws := fixture.Inbox(t)
	ts, manager, _ := serveRuns(t, ws)
	var seen view.Approvals
	get(t, ts, "/api/v1/runs/"+fixture.ApprovalRunID+"/approvals", &seen)
	digest := seen.Checks[0].Digest

	// A file of the approval changes while the person reads.
	factorytest.Write(t, ws, "specs/b.md", "# B\n\nChanged meanwhile.\n")
	var refusal Error
	res := post(t, ts, "/api/v1/runs/"+fixture.ApprovalRunID+"/approvals", "ana", `{"digests":{"demo/sign":"`+digest+`"}}`, &refusal)

	if res.StatusCode != http.StatusConflict || refusal.Kind != KindConflict || !strings.Contains(refusal.Message, "changed after you opened them, so nothing was recorded") {
		t.Fatalf("status %d, %+v", res.StatusCode, refusal)
	}
	manager.Wait()
	var log view.DecisionLog
	get(t, ts, "/api/v1/decisions", &log)
	var run view.Run
	get(t, ts, "/api/v1/runs/"+fixture.ApprovalRunID, &run)
	if len(log.Decisions) != 3 || run.Status != journal.Awaiting {
		t.Errorf("%d decisions, run %s: want the three of before and a run that still waits", len(log.Decisions), run.Status)
	}
	// The files as they are now have another digest, and that one counts.
	get(t, ts, "/api/v1/runs/"+fixture.ApprovalRunID+"/approvals", &seen)
	if seen.Checks[0].Digest == digest {
		t.Fatal("the digest did not change with the file")
	}
	if res := post(t, ts, "/api/v1/runs/"+fixture.ApprovalRunID+"/approvals", "ana", `{"digests":{"demo/sign":"`+seen.Checks[0].Digest+`"}}`, nil); res.StatusCode != http.StatusCreated {
		t.Errorf("an approval for the files as they are now: status %d", res.StatusCode)
	}
}

func TestAFileOfAnApprovalIsGivenWithItsChanges(t *testing.T) {
	ts := serve(t, fixture.Inbox(t))
	base := "/api/v1/runs/" + fixture.ApprovalRunID

	var file view.FileView
	res := get(t, ts, base+"/files?path="+url.QueryEscape("specs/a.md"), &file)
	if res.StatusCode != http.StatusOK || file.Path != "specs/a.md" || file.State != "changed" || file.Added != 2 || len(file.Diff) == 0 || file.Content == "" {
		t.Errorf("status %d, %+v", res.StatusCode, file)
	}

	var got Error
	res = get(t, ts, base+"/files?path=runner.yaml", &got)
	if res.StatusCode != http.StatusNotFound || got.Kind != KindNotFound || !strings.Contains(got.Message, "does not cover the file runner.yaml") {
		t.Errorf("a file that the approval does not cover: status %d, %+v", res.StatusCode, got)
	}
	res = get(t, ts, base+"/files", &got)
	if res.StatusCode != http.StatusBadRequest || got.Kind != KindBadRequest {
		t.Errorf("no path: status %d, %+v", res.StatusCode, got)
	}
	res = get(t, ts, "/api/v1/runs/"+fixture.FailedRunID+"/approvals", &got)
	if res.StatusCode != http.StatusConflict || !strings.Contains(got.Message, "does not wait for an approval") {
		t.Errorf("a run that waits for no approval: status %d, %+v", res.StatusCode, got)
	}
	res = get(t, ts, "/api/v1/runs/"+fixture.ApprovalRunID+"/findings", &got)
	if res.StatusCode != http.StatusConflict || !strings.Contains(got.Message, "after a gate that failed") {
		t.Errorf("the findings of a run that did not fail: status %d, %+v", res.StatusCode, got)
	}
	res = get(t, ts, "/api/v1/runs/20260101-000000-ffff/approvals", &got)
	if res.StatusCode != http.StatusNotFound {
		t.Errorf("a run that is not there: status %d", res.StatusCode)
	}
}

func TestARepairByHandLetsAFailedRunGoOnAtItsGate(t *testing.T) {
	ts, manager, worker, judge, id := failedAtReview(t)
	var got waiting
	get(t, ts, "/api/v1/waiting", &got)
	if len(got.Waiting) != 1 || got.Waiting[0].Kind != view.WaitGate || got.Waiting[0].Check != "demo/wording" || got.Waiting[0].Step != "review" {
		t.Fatalf("waiting: %+v", got.Waiting)
	}
	var findings view.Findings
	get(t, ts, "/api/v1/runs/"+id+"/findings", &findings)
	if len(findings.Attempts) != 3 || findings.Judge == nil || findings.Judge.Check != "wording" || !findings.Agent {
		t.Fatalf("findings: %+v", findings)
	}
	sessions := worker.Sessions()

	// The repair: the judge now finds the files good.
	judge.set(0.9)
	if res := post(t, ts, "/api/v1/runs/"+id+"/continue", "ana", `{}`, nil); res.StatusCode != http.StatusAccepted {
		t.Fatalf("continue: status %d", res.StatusCode)
	}
	manager.Wait()

	var run view.Run
	get(t, ts, "/api/v1/runs/"+id, &run)
	if run.Status != journal.Completed || worker.Sessions() != sessions {
		t.Fatalf("run %s (%s), %d new session(s): want the gate passed without a new session", run.Status, run.Message, worker.Sessions()-sessions)
	}
	if got := acts(run); got != "started ben, continued ana" {
		t.Errorf("acts = %q", got)
	}
}

func TestARepairThatDoesNotPassSendsTheFindingsBackToTheWork(t *testing.T) {
	ts, manager, worker, _, id := failedAtReview(t)
	sessions := worker.Sessions()

	// Nothing was repaired: the judge still scores low.
	post(t, ts, "/api/v1/runs/"+id+"/continue", "ana", `{}`, nil)
	manager.Wait()

	var run view.Run
	get(t, ts, "/api/v1/runs/"+id, &run)
	if run.Status != journal.Failed || worker.Sessions() != sessions+3 {
		t.Fatalf("run %s, %d new session(s): want the gate failed and the agent of review at work three more times", run.Status, worker.Sessions()-sessions)
	}
	var got waiting
	get(t, ts, "/api/v1/waiting", &got)
	if len(got.Waiting) != 1 || got.Waiting[0].ID != id {
		t.Errorf("the run does not wait again: %+v", got.Waiting)
	}
}

func TestNewAttemptsStartTheAgentWithTheFindingsOfTheLastGate(t *testing.T) {
	ts, manager, worker, judge, id := failedAtReview(t)
	sessions := worker.Sessions()
	var before view.Run
	get(t, ts, "/api/v1/runs/"+id, &before)
	review := before.Steps[len(before.Steps)-1]

	judge.set(0.9)
	if res := post(t, ts, "/api/v1/runs/"+id+"/continue", "ana", `{"work":true}`, nil); res.StatusCode != http.StatusAccepted {
		t.Fatalf("continue with the work: status %d", res.StatusCode)
	}
	manager.Wait()

	var run view.Run
	get(t, ts, "/api/v1/runs/"+id, &run)
	// With the gate first the run would complete without a session.
	if run.Status != journal.Completed || worker.Sessions() != sessions+1 {
		t.Fatalf("run %s (%s), %d new session(s): want one session of the agent of review", run.Status, run.Message, worker.Sessions()-sessions)
	}
	var attempt view.Attempt
	get(t, ts, "/api/v1/runs/"+id+"/attempts/"+strconv.Itoa(review.LastAttempt+1), &attempt)
	if attempt.Step != "review" || attempt.Attempt != 1 || !strings.Contains(attempt.Prompt, "gate outer/review: FAIL") || !strings.Contains(attempt.Prompt, "demo/wording") {
		t.Errorf("the new session: step %s, attempt %d, task:\n%s", attempt.Step, attempt.Attempt, attempt.Prompt)
	}

	// A run that did not fail at a gate has no findings to give.
	var refusal Error
	res := post(t, ts, "/api/v1/runs/"+id+"/continue", "ana", `{"work":true}`, &refusal)
	if res.StatusCode != http.StatusConflict {
		t.Errorf("the work of a completed run: status %d, %+v", res.StatusCode, refusal)
	}
}

func TestARunThatIsLeftFailedWaitsForNobody(t *testing.T) {
	ts, manager, worker, _, id := failedAtReview(t)
	sessions := worker.Sessions()

	var left Started
	res := post(t, ts, "/api/v1/runs/"+id+"/leave", "ana", "", &left)
	manager.Wait()

	if res.StatusCode != http.StatusOK || left.ID != id {
		t.Fatalf("status %d, %+v", res.StatusCode, left)
	}
	var run view.Run
	get(t, ts, "/api/v1/runs/"+id, &run)
	if run.Status != journal.Failed || worker.Sessions() != sessions {
		t.Errorf("run %s after %d new session(s): want it failed as before, and nothing started", run.Status, worker.Sessions()-sessions)
	}
	if newest := run.Events[0]; newest.Kind != "left" || newest.Detail != "ana" || newest.Step != "review" {
		t.Errorf("newest event: %+v, want that ana left the run at review", newest)
	}
	var got waiting
	get(t, ts, "/api/v1/waiting", &got)
	if len(got.Waiting) != 0 {
		t.Errorf("the run still waits: %+v", got.Waiting)
	}
	var refusal Error
	res = post(t, ts, "/api/v1/runs/"+id+"/leave", "ben", "", &refusal)
	if res.StatusCode != http.StatusConflict || !strings.Contains(refusal.Message, "does not wait for a person to take it over") {
		t.Errorf("a second leave: status %d, %+v", res.StatusCode, refusal)
	}
}

func TestARunAtItsCostLimitThatIsLeftStoppedWaitsForNobody(t *testing.T) {
	ts := serve(t, fixture.Inbox(t))

	res := post(t, ts, "/api/v1/runs/"+fixture.LimitRunID+"/leave", "ana", "", nil)

	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	var run view.Run
	get(t, ts, "/api/v1/runs/"+fixture.LimitRunID, &run)
	if run.Status != journal.Failed || run.Reason != journal.ReasonBudget || run.Events[0].Kind != "left" || run.Events[0].Detail != "ana" {
		t.Errorf("run %s (%s), newest event %+v: want the run as it was, left by ana", run.Status, run.Reason, run.Events[0])
	}
	var got waiting
	get(t, ts, "/api/v1/waiting", &got)
	for _, w := range got.Waiting {
		if w.ID == fixture.LimitRunID {
			t.Errorf("the run still waits: %+v", w)
		}
	}
	// A run that waits for an approval is decided, not left.
	var refusal Error
	res = post(t, ts, "/api/v1/runs/"+fixture.ApprovalRunID+"/leave", "ana", "", &refusal)
	if res.StatusCode != http.StatusConflict {
		t.Errorf("leave a run that waits for an approval: status %d, %+v", res.StatusCode, refusal)
	}
}

func TestADecisionWithoutAPersonIsRefused(t *testing.T) {
	ts := serve(t, fixture.Inbox(t))

	for _, path := range []string{"/runs/" + fixture.ApprovalRunID + "/approvals", "/runs/" + fixture.LimitRunID + "/leave"} {
		var got Error
		res := post(t, ts, "/api/v1"+path, "", `{}`, &got)
		if res.StatusCode != http.StatusUnauthorized || got.Kind != KindNoPerson {
			t.Errorf("POST %s without a person: status %d, %+v", path, res.StatusCode, got)
		}
	}
	var log view.DecisionLog
	get(t, ts, "/api/v1/decisions", &log)
	var got waiting
	get(t, ts, "/api/v1/waiting", &got)
	if len(log.Decisions) != 3 || len(got.Waiting) != 3 {
		t.Errorf("%d decisions and %d runs that wait: something was recorded", len(log.Decisions), len(got.Waiting))
	}
}

func TestDecisionsGivesTheRecordWithEachPersonAndDigest(t *testing.T) {
	ts := serve(t, fixture.InboxAgain(t))

	var log view.DecisionLog
	res := get(t, ts, "/api/v1/decisions", &log)

	if res.StatusCode != http.StatusOK || len(log.Decisions) != 4 || log.Approved != 3 || log.Rejected != 1 || log.Lapsed != 2 {
		t.Fatalf("status %d, %+v", res.StatusCode, log)
	}
	for i, d := range log.Decisions {
		if d.By == "" || d.At.IsZero() || d.Run == "" || d.Loop != "outer" || d.Step != "review" || d.Files == 0 || !strings.HasPrefix(d.Digest, "sha256:") {
			t.Errorf("decision %d: %+v", i, d)
		}
		if i > 0 && d.At.After(log.Decisions[i-1].At) {
			t.Errorf("decision %d is newer than the one before it", i)
		}
	}
}
