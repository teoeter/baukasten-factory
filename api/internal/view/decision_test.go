package view

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/api/internal/fixture"
)

func fileOf(t *testing.T, a *Approvals, path string) File {
	t.Helper()
	for _, f := range a.Checks[0].Files {
		if f.Path == path {
			return f
		}
	}
	t.Fatalf("the approval does not cover %s: %+v", path, a.Checks[0].Files)
	return File{}
}

func TestApprovalsGivesTheFilesOfTheGateThatARunWaitsAt(t *testing.T) {
	a, err := Workspace{Dir: fixture.Inbox(t)}.Approvals(fixture.ApprovalRunID)
	if err != nil {
		t.Fatal(err)
	}

	if a.Loop != "outer" || a.Step != "review" || !a.Agent || a.Sessions != 4 || a.CostUSD != 0.58 {
		t.Errorf("approvals: %+v", a)
	}
	if len(a.Checks) != 1 || a.Checks[0].Check != "demo/sign" || a.Checks[0].Description != "A person releases the change." || !strings.HasPrefix(a.Checks[0].Digest, "sha256:") || a.Checks[0].Decided != nil {
		t.Fatalf("checks: %+v", a.Checks)
	}
	if len(a.Checks[0].Files) != 4 {
		t.Fatalf("files: %+v", a.Checks[0].Files)
	}
	// One file changed, one is new, against the commit the run started from.
	if f := fileOf(t, a, "specs/a.md"); f.State != "changed" || f.Added != 2 || f.Removed != 0 || f.ChangedSince {
		t.Errorf("specs/a.md: %+v", f)
	}
	if f := fileOf(t, a, "app/orders_test.go"); f.State != "new" || f.Added != 10 || f.Removed != 0 {
		t.Errorf("app/orders_test.go: %+v", f)
	}
	// The judge of review and the validator of verify read the specs.
	spec := fileOf(t, a, "specs/b.md")
	if len(spec.Checks) != 2 || spec.Checks[0].Check != "format" || spec.Checks[0].Status != "pass" || spec.Checks[1].Check != "wording" || spec.Checks[1].Score == nil || *spec.Checks[1].Score != 0.95 {
		t.Errorf("checks of specs/b.md: %+v", spec.Checks)
	}
	if code := fileOf(t, a, "app/orders.go"); len(code.Checks) != 0 {
		t.Errorf("no check reads app/orders.go: %+v", code.Checks)
	}
	// The judge of the gate passed before the approval was asked for.
	if a.Before != (Tally{Passed: 1, Total: 1}) || len(a.Scores) != 1 || a.Scores[0] != 0.95 {
		t.Errorf("before %+v, scores %v", a.Before, a.Scores)
	}
}

func TestApprovalsSaysWhichFilesChangedAfterADecision(t *testing.T) {
	ws := fixture.InboxAgain(t)
	a, err := Workspace{Dir: ws}.Approvals(fixture.ApprovalRunID)
	if err != nil {
		t.Fatal(err)
	}

	d := a.Checks[0].Decided
	if d == nil || d.Decision != "approved" || d.By != "ana" || d.Holds || d.Digest == a.Checks[0].Digest || !d.At.Equal(time.Date(2026, 12, 19, 12, 21, 0, 0, time.UTC)) {
		t.Fatalf("decided: %+v, digest now %s", d, a.Checks[0].Digest)
	}
	changed := map[string]bool{}
	for _, f := range a.Checks[0].Files {
		changed[f.Path] = f.ChangedSince
		if f.ChangedSince && (f.ChangedAt == nil || !f.ChangedAt.Equal(time.Date(2026, 12, 19, 12, 26, 0, 0, time.UTC))) {
			t.Errorf("%s: changed at %v", f.Path, f.ChangedAt)
		}
		if !f.ChangedSince && f.ChangedAt != nil {
			t.Errorf("%s did not change and has a time", f.Path)
		}
	}
	if !changed["specs/b.md"] || !changed["app/orders.go"] || changed["specs/a.md"] || changed["app/orders_test.go"] {
		t.Errorf("changed since the approval: %v", changed)
	}
}

func TestApprovalsOfARunThatDoesNotWaitForOneIsRefused(t *testing.T) {
	ws := Workspace{Dir: fixture.Inbox(t)}
	for _, id := range []string{fixture.FailedRunID, fixture.DoneRunID} {
		if _, err := ws.Approvals(id); !errors.Is(err, ErrNotWaiting) {
			t.Errorf("run %s: %v, want not waiting", id, err)
		}
	}
	if _, err := ws.Approvals("20260101-000000-ffff"); !errors.Is(err, ErrNotFound) {
		t.Errorf("a run that is not there: %v", err)
	}
}

func TestFileGivesTheChangesOfAFileLineByLine(t *testing.T) {
	ws := Workspace{Dir: fixture.Inbox(t)}

	changed, err := ws.File(fixture.ApprovalRunID, "specs/a.md")
	if err != nil {
		t.Fatal(err)
	}
	if changed.State != "changed" || changed.Added != 2 || !strings.HasSuffix(changed.Content, "not dispatched.\n") {
		t.Errorf("specs/a.md: %+v", changed)
	}
	// Git shows three lines around a change: the part starts at line 2. Two
	// lines are added at the end, as lines 5 and 6.
	want := []DiffLine{
		{N: 2, Sign: " ", Text: ""},
		{N: 3, Sign: " ", Text: "## Main flow"},
		{N: 4, Sign: " ", Text: "1. The customer opens an order."},
		{N: 5, Sign: "+", Text: "2. The customer cancels the order."},
		{N: 6, Sign: "+", Text: "3. The shop checks that the order is not dispatched."},
	}
	if len(changed.Diff) != len(want) {
		t.Fatalf("diff of specs/a.md: %+v", changed.Diff)
	}
	for i := range want {
		if changed.Diff[i] != want[i] {
			t.Errorf("line %d: %+v, want %+v", i, changed.Diff[i], want[i])
		}
	}
	if len(changed.Checks) != 2 {
		t.Errorf("checks of specs/a.md: %+v", changed.Checks)
	}

	fresh, err := ws.File(fixture.ApprovalRunID, "specs/b.md")
	if err != nil {
		t.Fatal(err)
	}
	if fresh.State != "new" || len(fresh.Diff) != 4 || fresh.Diff[0] != (DiffLine{N: 1, Sign: "+", Text: "# B"}) || fresh.Diff[3].N != 4 {
		t.Errorf("specs/b.md: %s, diff %+v", fresh.State, fresh.Diff)
	}

	code, err := ws.File(fixture.ApprovalRunID, "app/orders.go")
	if err != nil {
		t.Fatal(err)
	}
	// The import comes in after line 2, and the rest at the end.
	if code.Added != 14 || code.Removed != 0 || code.Diff[2] != (DiffLine{N: 3, Sign: "+", Text: `import "errors"`}) {
		t.Errorf("app/orders.go: +%d -%d, diff %+v", code.Added, code.Removed, code.Diff)
	}
}

func TestFileRefusesAFileThatTheApprovalDoesNotCover(t *testing.T) {
	ws := Workspace{Dir: fixture.Inbox(t)}
	for _, path := range []string{"runner.yaml", "../x", "", ".factory/approvals/decisions.jsonl"} {
		if _, err := ws.File(fixture.ApprovalRunID, path); !errors.Is(err, ErrNoFile) {
			t.Errorf("%q: %v, want no such file", path, err)
		}
	}
	if _, err := ws.File(fixture.FailedRunID, "specs/a.md"); !errors.Is(err, ErrNotWaiting) {
		t.Errorf("a run that waits for no approval: %v", err)
	}
}

func TestFindingsGivesEachAttemptAndWhereAFindingCameUp(t *testing.T) {
	f, err := Workspace{Dir: fixture.Inbox(t)}.Findings(fixture.FailedRunID)
	if err != nil {
		t.Fatal(err)
	}

	if f.Loop != "outer" || f.Step != "review" || !f.Agent || f.MaxAttempts != 3 || f.Sessions != 3 {
		t.Errorf("findings: %+v", f)
	}
	if f.CostUSD < 0.6199 || f.CostUSD > 0.6201 {
		t.Errorf("cost %v, want 0.62", f.CostUSD)
	}
	if len(f.Attempts) != 3 {
		t.Fatalf("attempts: %+v", f.Attempts)
	}
	scores, counts := []float64{0.48, 0.55, 0.52}, []int{8, 6, 8}
	for i, a := range f.Attempts {
		judge := a.Checks[0]
		if a.Attempt != i+1 || a.Seq != 5+i || a.Findings != counts[i] || judge.Check != "wording" || judge.Score == nil || *judge.Score != scores[i] || *judge.Threshold != 0.8 || judge.Status != "fail" {
			t.Errorf("attempt %d: %+v", i+1, a)
		}
	}
	if f.Judge == nil || f.Judge.Check != "wording" || *f.Judge.Threshold != 0.8 {
		t.Errorf("judge: %+v", f.Judge)
	}
	// The approval check was skipped: it is no check beside the judge.
	if f.Others != (Tally{}) {
		t.Errorf("others: %+v", f.Others)
	}

	if len(f.Findings) != 8 {
		t.Fatalf("findings of the last attempt: %+v", f.Findings)
	}
	every, fresh := 0, 0
	for _, finding := range f.Findings {
		switch len(finding.Attempts) {
		case 3:
			every++
		case 1:
			fresh++
			if finding.Attempts[0] != 3 || !strings.Contains(finding.Message, "should") {
				t.Errorf("new in the last attempt: %+v", finding)
			}
		}
	}
	if every != 5 || fresh != 1 {
		t.Errorf("%d findings came back every time and %d are new, want 5 and 1", every, fresh)
	}
	first := f.Findings[0]
	if first.Package != "demo" || first.Check != "wording" || first.Artifact != "specs/b.md" || first.Line != 5 || first.Criterion != "precise wording" {
		t.Errorf("first finding: %+v", first)
	}
}

func TestFindingsOfARunThatDidNotFailAtAGateIsRefused(t *testing.T) {
	ws := Workspace{Dir: fixture.Inbox(t)}
	for _, id := range []string{fixture.ApprovalRunID, fixture.LimitRunID, fixture.DoneRunID} {
		if _, err := ws.Findings(id); !errors.Is(err, ErrNotWaiting) {
			t.Errorf("run %s: %v, want not waiting", id, err)
		}
	}
}

func TestDecisionsGivesEveryDecisionTheNewestFirst(t *testing.T) {
	log, err := Workspace{Dir: fixture.Inbox(t)}.Decisions()
	if err != nil {
		t.Fatal(err)
	}

	if len(log.Decisions) != 3 || log.Approved != 2 || log.Rejected != 1 || log.Lapsed != 1 {
		t.Fatalf("log: %+v", log)
	}
	rejected, again, first := log.Decisions[0], log.Decisions[1], log.Decisions[2]
	if rejected.By != "ana" || rejected.Decision != "rejected" || rejected.Reason != "UC-004 misses the empty list." || rejected.Run != fixture.LeftRunID || rejected.Title != "Export the orders as CSV" || rejected.RunStatus != "failed" || rejected.Files != 4 {
		t.Errorf("the rejection: %+v", rejected)
	}
	if rejected.Loop != "outer" || rejected.Step != "review" || rejected.Check != "demo/sign" || !strings.HasPrefix(rejected.Digest, "sha256:a07d") {
		t.Errorf("the rejection: %+v", rejected)
	}
	// Both approvals of ben at the same check are kept. The first no longer
	// counted: the second was for other content.
	if first.By != "ben" || !first.Lapsed || first.Again || first.RunStatus != "completed" {
		t.Errorf("the first approval: %+v", first)
	}
	if again.By != "ben" || again.Lapsed || !again.Again || again.Digest == first.Digest || again.Title != "Rename a customer" {
		t.Errorf("the second approval: %+v", again)
	}
}

func TestDecisionsSaysThatAnApprovalNoLongerCountsWhenTheGateAsksAgain(t *testing.T) {
	log, err := Workspace{Dir: fixture.InboxAgain(t)}.Decisions()
	if err != nil {
		t.Fatal(err)
	}

	newest := log.Decisions[0]
	if len(log.Decisions) != 4 || newest.By != "ana" || newest.Run != fixture.ApprovalRunID || !newest.Lapsed || newest.RunStatus != "awaiting-approval" || log.Lapsed != 2 {
		t.Fatalf("log: %+v", log)
	}
}

func TestDecisionsOfAWorkspaceWithoutADecisionIsAnEmptyList(t *testing.T) {
	log, err := Workspace{Dir: fixture.Workspace(t)}.Decisions()

	if err != nil || log.Decisions == nil || len(log.Decisions) != 0 || log.Approved != 0 || log.Rejected != 0 {
		t.Fatalf("log: %+v, err %v", log, err)
	}
}
