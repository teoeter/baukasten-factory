package fixture

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/core/check"
	"github.com/teoeter/baukasten-factory/core/factorytest"
	"github.com/teoeter/baukasten-factory/core/gate"
	"github.com/teoeter/baukasten-factory/core/journal"
)

// The runs of the workspace of Inbox. Three wait for a person.
const (
	// ApprovalRunID waits for an approval at the gate of outer/review.
	ApprovalRunID = "20261219-121100-aaaa"
	// FailedRunID failed the gate of outer/review after three attempts.
	FailedRunID = "20261218-100000-bbbb"
	// LimitRunID stopped at its cost limit before a session of inner/verify.
	LimitRunID = "20261218-135000-cccc"
	// DoneRunID completed after an approval that was asked for twice.
	DoneRunID = "20261218-160000-dddd"
	// LeftRunID failed after a rejection, and a person left it.
	LeftRunID = "20261219-090000-eeee"
)

// Now is the moment at which a person looks at the inbox of the fixture.
var Now = time.Date(2026, 12, 19, 12, 34, 0, 0, time.UTC)

// inboxContract is the contract of the fixture with an approval check at the
// gate of outer/review, and with guidance for that step, so that an agent
// works there.
var inboxContract = strings.Replace(strings.Replace(contractYAML, "extends:\n",
	"  sign:\n    type: approval\n    description: A person releases the change.\n    artifacts: [\"specs/*.md\", \"app/*.go\"]\nextends:\n  - loop: outer\n    step: review\n    with: [sign, house-style]\n", 1),
	"artifacts: [\"specs/*.md\"]\n    judge:", "artifacts: [\"specs/*.md\"]\n    judge:\n      threshold: 0.8", 1)

const (
	ordersBefore = "package app\n\n// Order is one order of a customer.\ntype Order struct {\n\tID     string\n\tStatus string\n}\n"
	ordersAfter  = "package app\n\nimport \"errors\"\n\n// Order is one order of a customer.\ntype Order struct {\n\tID     string\n\tStatus string\n}\n\n// ErrDispatched says an order is on its way.\nvar ErrDispatched = errors.New(\"the order is dispatched\")\n\n// Cancel cancels an order that is not dispatched.\nfunc (o *Order) Cancel() error {\n\tif o.Status == \"dispatched\" {\n\t\treturn ErrDispatched\n\t}\n\to.Status = \"cancelled\"\n\treturn nil\n}\n"
	ordersTest   = "package app\n\nimport \"testing\"\n\nfunc TestCancel(t *testing.T) {\n\to := &Order{ID: \"1\", Status: \"open\"}\n\tif err := o.Cancel(); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n"
	specBefore   = "# A\n\n## Main flow\n1. The customer opens an order.\n"
	specAfter    = "# A\n\n## Main flow\n1. The customer opens an order.\n2. The customer cancels the order.\n3. The shop checks that the order is not dispatched.\n"
	specNew      = "# B\n\n## Main flow\n1. The shop refunds a cancelled order.\n"
)

// Inbox is a workspace in a git repository whose runs wait for a person in
// each of the three ways, with a log of three decisions. The change of the
// runs is four files: one spec that changed, one that is new, one file of
// code that changed and one test that is new.
func Inbox(t testing.TB) string {
	t.Helper()
	if !strings.Contains(inboxContract, "threshold: 0.8") || !strings.Contains(inboxContract, "with: [sign, house-style]") {
		t.Fatal("the contract of core/factorytest changed: the fixture no longer finds the place for its approval")
	}
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Install(t, ws, inboxContract)
	factorytest.Write(t, ws, "runner.yaml", runnerYAML)
	factorytest.Write(t, ws, ".gitignore", ".factory/\n")
	factorytest.Write(t, ws, "specs/a.md", specBefore)
	factorytest.Write(t, ws, "app/orders.go", ordersBefore)
	factorytest.Commit(t, ws)

	factorytest.Write(t, ws, "specs/a.md", specAfter)
	factorytest.Write(t, ws, "specs/b.md", specNew)
	factorytest.Write(t, ws, "app/orders.go", ordersAfter)
	factorytest.Write(t, ws, "app/orders_test.go", ordersTest)

	head, err := exec.Command("git", "-C", ws, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, run := range []*journal.Run{failedRun(), limitRun(), doneRun(), leftRun(), approvalRun()} {
		// Each run started from the one commit of the workspace.
		run.Origin = &journal.Origin{Commit: strings.TrimSpace(string(head)), Engine: "test"}
		Save(t, ws, run)
	}
	day := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)
	for _, d := range []check.Decided{
		{At: day.Add(16*time.Hour + 40*time.Minute), By: "ben", Decision: check.Approved, Run: DoneRunID, Loop: "outer", Step: "review", Check: "demo/sign", Files: 3, Digest: "sha256:77aa41f09c2be85d0a1e6f3b9d5c7e2f48a0b6c1d3e5f79a8b0c2d4e6f80d3c0"},
		{At: day.Add(16*time.Hour + 58*time.Minute), By: "ben", Decision: check.Approved, Run: DoneRunID, Loop: "outer", Step: "review", Check: "demo/sign", Files: 3, Digest: "sha256:c2e95b7d1f3a60c84e2a9b6d0f1c3e5a7b9d2f4c6e8a0b1d3f5a7c9e1b3d0b15"},
		{At: day.Add(33*time.Hour + 14*time.Minute), By: "ana", Decision: check.Rejected, Run: LeftRunID, Loop: "outer", Step: "review", Check: "demo/sign", Files: 4, Digest: "sha256:a07d3c5e7f9b1d2f4a6c8e0b2d4f6a8c0e1b3d5f7a9c1e3b5d7f9a0c2e4641f2", Reason: "UC-004 misses the empty list."},
	} {
		if err := check.LogDecision(ws, d); err != nil {
			t.Fatal(err)
		}
	}
	return ws
}

// InboxAgain is the workspace of Inbox after ana approved the run that
// waits, and two of the four files changed after that: the gate asks again.
func InboxAgain(t testing.TB) string {
	t.Helper()
	ws := Inbox(t)
	files := []string{"app/orders.go", "app/orders_test.go", "specs/a.md", "specs/b.md"}
	digest, err := check.ArtifactDigest(ws, files)
	if err != nil {
		t.Fatal(err)
	}
	each, err := check.FileDigests(ws, files)
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 12, 19, 12, 21, 0, 0, time.UTC)
	if err := check.SaveApproval(ws, "outer", "review", "demo", "sign", check.Approval{Decision: check.Approved, Digest: digest, By: "ana", At: at, Files: each}); err != nil {
		t.Fatal(err)
	}
	if err := check.LogDecision(ws, check.Decided{At: at, By: "ana", Decision: check.Approved, Run: ApprovalRunID, Loop: "outer", Step: "review", Check: "demo/sign", Files: 4, Digest: digest}); err != nil {
		t.Fatal(err)
	}
	changed := time.Date(2026, 12, 19, 12, 26, 0, 0, time.UTC)
	factorytest.Write(t, ws, "specs/b.md", specNew+"\n## Alternative flows\n- 1a. The order was paid by voucher: the shop gives the voucher back.\n")
	factorytest.Write(t, ws, "app/orders.go", strings.Replace(ordersAfter, "\to.Status = \"cancelled\"\n", "\tif o.Status == \"cancelled\" {\n\t\treturn nil\n\t}\n\to.Status = \"cancelled\"\n", 1))
	for _, name := range []string{"specs/b.md", "app/orders.go"} {
		if err := os.Chtimes(filepath.Join(ws, filepath.FromSlash(name)), changed, changed); err != nil {
			t.Fatal(err)
		}
	}
	return ws
}

func f64(v float64) *float64 { return &v }

func session(id string, cost float64, turns int) *journal.AgentRecord {
	return &journal.AgentRecord{SessionID: id, Model: "sonnet", CostUSD: cost, Turns: turns, DurationMS: 30000}
}

// refused gives a session a tool call that the permission rules refused.
func refused(a *journal.AgentRecord, call string) *journal.AgentRecord {
	a.Denied = []string{call}
	return a
}

func passed(loop, step string, checks ...gate.CheckResult) *gate.Result {
	return &gate.Result{Loop: loop, Step: step, Status: gate.StatusPass, Checks: checks}
}

var formatPassed = gate.CheckResult{Package: "demo", Check: "format", Type: "validator", OnFail: "block", Status: check.StatusPass, Findings: []check.Finding{}}

// upToReview are the attempts of a run whose steps before outer/review
// passed, each at its first attempt.
func upToReview() []journal.Attempt {
	return []journal.Attempt{
		{Seq: 1, Loop: "outer", Step: "specify", Attempt: 1, Dir: "001-outer-specify", DurationMS: 31000, Agent: session("s1", 0.16, 14), Gate: passed("outer", "specify")},
		{Seq: 2, Loop: "inner", Step: "implement", Attempt: 1, Dir: "002-inner-implement", DurationMS: 60000, Agent: session("s2", 0.22, 23), Gate: passed("inner", "implement")},
		{Seq: 3, Loop: "inner", Step: "verify", Attempt: 1, Dir: "003-inner-verify", DurationMS: 36000, Agent: session("s3", 0.06, 8), Gate: passed("inner", "verify", formatPassed)},
		{Seq: 4, Loop: "outer", Step: "build", Attempt: 1, Dir: "004-outer-build", DurationMS: 1000, Gate: passed("outer", "build")},
	}
}

func stepsUpToReview(review string, attempts int) []*journal.Step {
	return []*journal.Step{
		{Loop: "outer", Step: "specify", Status: journal.StepPassed, Attempts: 1, WorkDone: true, Report: "I wrote two use cases."},
		{Loop: "inner", Step: "implement", Status: journal.StepPassed, Attempts: 1, WorkDone: true, Report: "I wrote the code."},
		{Loop: "inner", Step: "verify", Status: journal.StepPassed, Attempts: 1, WorkDone: true, Report: "The tests pass."},
		{Loop: "outer", Step: "build", Status: journal.StepPassed, Attempts: 1, WorkDone: true},
		{Loop: "outer", Step: "review", Status: review, Attempts: attempts, WorkDone: true},
	}
}

// approvalRun waits at the gate of outer/review: its judge passed, and its
// approval check waits for a person.
func approvalRun() *journal.Run {
	start := time.Date(2026, 12, 19, 12, 11, 0, 0, time.UTC)
	review := journal.Attempt{Seq: 5, Loop: "outer", Step: "review", Attempt: 1, Dir: "005-outer-review", DurationMS: 42000, Agent: session("s5", 0.14, 11),
		Gate: &gate.Result{Loop: "outer", Step: "review", Status: gate.StatusPending, Checks: []gate.CheckResult{
			{Package: "demo", Check: "wording", Type: "judge", OnFail: "block", Status: check.StatusPass, Score: f64(0.95), Threshold: f64(0.8), Model: "sonnet", Findings: []check.Finding{}},
			{Package: "demo", Check: "sign", Type: "approval", OnFail: "block", Status: check.StatusPending, Findings: []check.Finding{{Message: "waiting for a person to approve 4 file(s)"}}},
		}}}
	return &journal.Run{
		ID:        ApprovalRunID,
		Request:   "# Intent: Cancel an order\nAuthor: ana. Status: draft.\n\n## Problem\nCustomers cannot cancel an order.\n\n## Proposed outcome\nA customer cancels an order that is not dispatched, and the shop refunds it.\n",
		Status:    journal.Awaiting,
		Message:   "gate outer/review waits for approval: run `factory approve`, then `factory produce --resume " + ApprovalRunID + "`",
		StartedAt: start,
		UpdatedAt: start.Add(6 * time.Minute),
		CostUSD:   0.58,
		Acts:      []journal.Act{{What: journal.ActStarted, By: "ben", At: start}},
		Steps:     stepsUpToReview(journal.StepAwaiting, 1),
		Attempts:  append(upToReview(), review),
	}
}

// wordingFindings are what the judge found at outer/review, with the
// attempts each came up in: five in all three, one in the last two, one in
// the first and the last, one only in the last, and two only in the first.
var wordingFindings = []struct {
	message string
	line    int
	in      [3]bool
}{
	{"“checks that the order is acceptable” is vague.", 5, [3]bool{true, true, true}},
	{"“the system handles the refund” does not say who does what.", 7, [3]bool{true, true, true}},
	{"“etc.” ends the list of reasons to refuse.", 12, [3]bool{true, true, true}},
	{"“in a timely manner” has no measure.", 14, [3]bool{true, true, true}},
	{"“valid order” is used and never defined.", 3, [3]bool{true, true, true}},
	{"The postcondition repeats step 5 and names no state.", 18, [3]bool{false, true, true}},
	{"Step 3 names “the user”. The actor is “customer”.", 6, [3]bool{true, false, true}},
	{"“should” is used for a rule that must hold.", 9, [3]bool{false, false, true}},
	{"The title does not say who acts.", 1, [3]bool{true, false, false}},
	{"Step 1 has two actions.", 4, [3]bool{true, false, false}},
}

// failedRun failed the gate of outer/review three times: the judge stays
// below its threshold.
func failedRun() *journal.Run {
	start := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	attempts := upToReview()
	scores, costs := []float64{0.48, 0.55, 0.52}, []float64{0.21, 0.19, 0.22}
	for i := range 3 {
		var findings []check.Finding
		for _, f := range wordingFindings {
			if f.in[i] {
				findings = append(findings, check.Finding{Artifact: "specs/b.md", Line: f.line, Criterion: "precise wording", Message: f.message})
			}
		}
		seq := 5 + i
		attempts = append(attempts, journal.Attempt{Seq: seq, Loop: "outer", Step: "review", Attempt: i + 1, Dir: "00" + string(rune('0'+seq)) + "-outer-review", DurationMS: 50000,
			Agent: session("r"+string(rune('1'+i)), costs[i], 9),
			Gate: &gate.Result{Loop: "outer", Step: "review", Status: gate.StatusFail, Checks: []gate.CheckResult{
				{Package: "demo", Check: "wording", Type: "judge", OnFail: "block", Status: check.StatusFail, Score: f64(scores[i]), Threshold: f64(0.8), Model: "sonnet", Findings: findings},
				{Package: "demo", Check: "sign", Type: "approval", OnFail: "block", Status: check.StatusSkipped, Findings: []check.Finding{}},
			}}})
	}
	return &journal.Run{
		ID:        FailedRunID,
		Request:   "Refund a cancelled order",
		Status:    journal.Failed,
		Reason:    journal.ReasonGate,
		Message:   "step outer/review did not pass its gate in 3 attempt(s)",
		StartedAt: start,
		UpdatedAt: start.Add(31 * time.Minute),
		CostUSD:   1.06,
		Acts:      []journal.Act{{What: journal.ActStarted, By: "ana", At: start}},
		Steps:     stepsUpToReview(journal.StepFailed, 3),
		Attempts:  attempts,
	}
}

// limitRun spent its limit of 10 dollars in the inner loop: the gate of
// inner/verify sent the work back twice, and no money was left for a third
// session.
func limitRun() *journal.Run {
	start := time.Date(2026, 12, 18, 13, 50, 0, 0, time.UTC)
	failed := func() *gate.Result {
		return &gate.Result{Loop: "inner", Step: "verify", Status: gate.StatusFail, Checks: []gate.CheckResult{
			{Package: "demo", Check: "format", Type: "validator", OnFail: "block", Status: check.StatusFail, Findings: []check.Finding{{Artifact: "specs/a.md", Line: 2, Rule: "missing-section", Message: "Section missing."}}},
		}}
	}
	return &journal.Run{
		ID:        LimitRunID,
		Request:   "List all orders of a customer",
		Status:    journal.Failed,
		Reason:    journal.ReasonBudget,
		Message:   "the run's budget of $10.00 is used up ($10.00 spent) before step inner/verify",
		StartedAt: start,
		UpdatedAt: start.Add(30 * time.Minute),
		CostUSD:   10,
		Acts:      []journal.Act{{What: journal.ActStarted, By: "ben", At: start}},
		Steps: []*journal.Step{
			{Loop: "outer", Step: "specify", Status: journal.StepPassed, Attempts: 1, WorkDone: true},
			{Loop: "inner", Step: "implement", Status: journal.StepPassed, Attempts: 1, WorkDone: true},
			{Loop: "inner", Step: "verify", Status: journal.StepFailed, Attempts: 2},
			{Loop: "outer", Step: "build", Status: journal.StepTodo, Attempts: 1},
			{Loop: "outer", Step: "review", Status: journal.StepTodo},
		},
		Attempts: []journal.Attempt{
			{Seq: 1, Loop: "outer", Step: "specify", Attempt: 1, Dir: "001-outer-specify", DurationMS: 31000, Agent: session("l1", 0.31, 14), Gate: passed("outer", "specify")},
			{Seq: 2, Loop: "inner", Step: "implement", Attempt: 1, Dir: "002-inner-implement", DurationMS: 600000, Agent: refused(session("l2", 4.10, 80), "Bash(go install *)"), Gate: passed("inner", "implement")},
			{Seq: 3, Loop: "inner", Step: "verify", Attempt: 1, Dir: "003-inner-verify", DurationMS: 400000, Agent: session("l3", 2.80, 61), Gate: failed()},
			{Seq: 4, Loop: "inner", Step: "verify", Attempt: 2, Dir: "004-inner-verify", DurationMS: 400000, Agent: session("l4", 2.79, 58), Gate: failed()},
		},
	}
}

// doneRun completed after ben approved it twice: a file changed between the
// two.
func doneRun() *journal.Run {
	start := time.Date(2026, 12, 18, 16, 0, 0, 0, time.UTC)
	review := journal.Attempt{Seq: 5, Loop: "outer", Step: "review", Attempt: 1, Dir: "005-outer-review", DurationMS: 42000, Agent: session("d5", 0.12, 10), Gate: passed("outer", "review")}
	return &journal.Run{
		ID:        DoneRunID,
		Request:   "Rename a customer",
		Status:    journal.Completed,
		StartedAt: start,
		UpdatedAt: start.Add(62 * time.Minute),
		CostUSD:   0.56,
		Acts: []journal.Act{
			{What: journal.ActStarted, By: "ben", At: start},
			{What: journal.ActContinued, By: "ben", At: start.Add(41 * time.Minute)},
			{What: journal.ActContinued, By: "ben", At: start.Add(59 * time.Minute)},
		},
		Steps:    stepsUpToReview(journal.StepPassed, 1),
		Attempts: append(upToReview(), review),
	}
}

// leftRun failed at outer/review after ana rejected it, and ana left it
// failed.
func leftRun() *journal.Run {
	start := time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC)
	review := journal.Attempt{Seq: 5, Loop: "outer", Step: "review", Attempt: 3, Dir: "005-outer-review", DurationMS: 42000, Agent: session("e5", 0.15, 12),
		Gate: &gate.Result{Loop: "outer", Step: "review", Status: gate.StatusFail, Checks: []gate.CheckResult{
			{Package: "demo", Check: "sign", Type: "approval", OnFail: "block", Status: check.StatusFail, Findings: []check.Finding{{Criterion: "rejected by ana", Message: "UC-004 misses the empty list."}}},
		}}}
	return &journal.Run{
		ID:        LeftRunID,
		Request:   "Export the orders as CSV",
		Status:    journal.Failed,
		Reason:    journal.ReasonGate,
		Message:   "step outer/review did not pass its gate in 3 attempt(s)",
		StartedAt: start,
		UpdatedAt: start.Add(16 * time.Minute),
		CostUSD:   0.59,
		Acts: []journal.Act{
			{What: journal.ActStarted, By: "ana", At: start},
			{What: journal.ActLeft, By: "ana", At: start.Add(20 * time.Minute), Step: "outer/review"},
		},
		Steps:    stepsUpToReview(journal.StepFailed, 3),
		Attempts: append(upToReview(), review),
	}
}
