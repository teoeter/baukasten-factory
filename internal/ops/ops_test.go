package ops

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/internal/check"
	"github.com/teoeter/baukasten-factory/internal/factory"
	"github.com/teoeter/baukasten-factory/internal/factorytest"
	"github.com/teoeter/baukasten-factory/internal/journal"
	"github.com/teoeter/baukasten-factory/internal/runner"
)

var (
	review = factory.Address{Loop: "outer", Step: "review"}
	now    = time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
)

func open(t *testing.T, ws string) *Session {
	t.Helper()
	s, err := Open(ws, "")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func engine(worker *factorytest.Agent) Engine {
	return Engine{Judge: factorytest.Judge{Score: 0.9}, Agent: worker}
}

func TestOpenAssemblesTheFactoryOfAWorkspace(t *testing.T) {
	s := open(t, factorytest.Workspace(t, factorytest.Passing))

	if s.Factory.Name != "demo" || len(s.Packages) != 1 || len(s.Warnings()) != 0 {
		t.Errorf("factory %q, %d package(s), warnings %v; want demo with one package and no warning", s.Factory.Name, len(s.Packages), s.Warnings())
	}
}

func TestWarningsNameAnExtensionOfAStepTheFactoryLacks(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Install(t, ws, strings.Replace(factorytest.ContractYAML, "step: review", "step: audit", 1))

	warnings := open(t, ws).Warnings()

	if len(warnings) == 0 || !strings.Contains(warnings[0], "outer/audit") {
		t.Errorf("warnings %v, want one that names outer/audit", warnings)
	}
}

func TestPlanListsEveryStepWithItsGuidanceAndChecks(t *testing.T) {
	plan, err := open(t, factorytest.Workspace(t, factorytest.Passing)).Plan()
	if err != nil {
		t.Fatal(err)
	}

	if len(plan) != 5 {
		t.Fatalf("%d steps, want the 5 of the factory", len(plan))
	}
	specify, verify := plan[0], plan[2]
	if specify.Addr.String() != "outer/specify" || len(specify.Brief.Skills) != 1 || len(specify.Brief.Instructions) != 1 || len(specify.Gate.Checks) != 0 {
		t.Errorf("specify: %+v, want one skill, one instruction and no check", specify)
	}
	if verify.Addr.String() != "inner/verify" || len(verify.Gate.Checks) != 1 || verify.Gate.Checks[0].ID != "format" {
		t.Errorf("verify: %+v, want the check format", verify)
	}
}

func TestStartRecordsARunAndWhatItStartedFrom(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Commit(t, ws)

	run, err := open(t, ws).Start("Customers can cancel an order.", false, now)

	if err != nil || run.Status != journal.Running || len(run.Steps) != 5 || run.Origin == nil || run.Origin.Commit == "" || run.Origin.Dirty {
		t.Errorf("run %+v, err %v; want a new run of 5 steps that names its commit", run, err)
	}
}

func TestStartRefusesAWorkspaceWithChangesThatAreNotCommitted(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Commit(t, ws)
	factorytest.Write(t, ws, "specs/a.md", "# A, changed\n")
	s := open(t, ws)

	_, err := s.Start("x", false, now)

	var dirty *DirtyError
	if !errors.As(err, &dirty) || len(dirty.Changed) != 1 || dirty.Changed[0] != "specs/a.md" {
		t.Fatalf("err %v, want a DirtyError that names specs/a.md", err)
	}
	if runs, _ := journal.All(ws); len(runs) != 0 {
		t.Errorf("%d run(s) recorded, want none", len(runs))
	}

	run, err := s.Start("x", true, now)
	if err != nil || !run.Origin.Dirty {
		t.Errorf("allowed: run %+v, err %v; want a run that records the changes", run, err)
	}
}

func TestStartNeedsARequest(t *testing.T) {
	if _, err := open(t, factorytest.Workspace(t, factorytest.Passing)).Start("  \n", true, now); err == nil {
		t.Error("an empty request started a run")
	}
}

func TestRunnerTakesARunThroughTheFactory(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	s := open(t, ws)
	worker := &factorytest.Agent{}
	run, err := s.Start("Customers can cancel an order.", true, now)
	if err != nil {
		t.Fatal(err)
	}

	r, err := s.Runner(engine(worker), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Run(context.Background(), run, runner.Options{}); err != nil {
		t.Fatal(err)
	}

	if run.Status != journal.Completed || worker.Sessions() != 1 {
		t.Errorf("status %q after %d session(s), want completed after 1", run.Status, worker.Sessions())
	}
}

func TestRunnerRejectsSettingsForAnUnknownStep(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Write(t, ws, "runner.yaml", "apiVersion: factory-runner/v1alpha1\nkind: Runner\nsteps:\n  inner/deploy:\n    max_attempts: 2\n")

	_, err := open(t, ws).Runner(engine(&factorytest.Agent{}), "", nil)

	if err == nil || !strings.Contains(err.Error(), "inner/deploy") {
		t.Errorf("err %v, want one that names inner/deploy", err)
	}
}

// awaiting runs a change up to the approval at outer/review.
func awaiting(t *testing.T) (*Session, *journal.Run) {
	t.Helper()
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Install(t, ws, factorytest.WithSignOff)
	s := open(t, ws)
	run, err := s.Start("Customers can cancel an order.", true, now)
	if err != nil {
		t.Fatal(err)
	}
	r, err := s.Runner(engine(&factorytest.Agent{}), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Run(context.Background(), run, runner.Options{}); err != nil {
		t.Fatal(err)
	}
	if run.Status != journal.Awaiting {
		t.Fatalf("status %q, want a run that waits for approval", run.Status)
	}
	return s, run
}

func TestWaitingNamesTheGateARunWaitsAt(t *testing.T) {
	_, run := awaiting(t)

	addr, ok := Waiting(run)

	if !ok || addr != review {
		t.Errorf("waits at %v (%v), want outer/review", addr, ok)
	}
}

func TestPendingListsTheFilesAnApprovalCovers(t *testing.T) {
	s, _ := awaiting(t)

	pending, err := s.Pending(review)

	if err != nil || len(pending) != 1 || pending[0].Check != "demo/sign" || strings.Join(pending[0].Files, " ") != "specs/a.md specs/b.md" {
		t.Errorf("pending %+v, err %v; want demo/sign for specs/a.md and specs/b.md", pending, err)
	}
}

func TestApproveRecordsTheDecisionOfAPerson(t *testing.T) {
	s, _ := awaiting(t)

	recorded, err := s.Approve(Decision{Addr: review, By: "ana", At: now})

	if err != nil || len(recorded) != 1 || recorded[0].Check != "demo/sign" || recorded[0].Files != 2 {
		t.Fatalf("recorded %+v, err %v; want demo/sign for 2 files", recorded, err)
	}
	saved, err := check.LoadApproval(s.Workspace, "outer", "review", "demo", "sign")
	if err != nil || saved == nil || saved.Decision != check.Approved || saved.By != "ana" {
		t.Errorf("saved %+v, err %v; want an approval by ana", saved, err)
	}
}

func TestAnApprovedRunCompletesWhenItIsResumed(t *testing.T) {
	s, run := awaiting(t)
	if _, err := s.Approve(Decision{Addr: review, By: "ana", At: now}); err != nil {
		t.Fatal(err)
	}

	r, err := s.Runner(engine(&factorytest.Agent{}), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Run(context.Background(), run, runner.Options{}); err != nil {
		t.Fatal(err)
	}

	if run.Status != journal.Completed {
		t.Errorf("status %q, want completed", run.Status)
	}
}

func TestARejectionNeedsAReason(t *testing.T) {
	s, _ := awaiting(t)

	if _, err := s.Approve(Decision{Addr: review, Reject: true, Reason: " ", By: "ana", At: now}); err == nil {
		t.Error("a rejection without a reason was recorded")
	}

	recorded, err := s.Approve(Decision{Addr: review, Reject: true, Reason: "UC-002 misses the refund.", By: "ana", At: now})
	saved, _ := check.LoadApproval(s.Workspace, "outer", "review", "demo", "sign")
	if err != nil || len(recorded) != 1 || saved == nil || saved.Decision != check.Rejected || saved.Reason != "UC-002 misses the refund." {
		t.Errorf("recorded %+v, saved %+v, err %v; want a rejection with its reason", recorded, saved, err)
	}
}

func TestApproveNamesWhatItCannotDo(t *testing.T) {
	s, _ := awaiting(t)

	for name, d := range map[string]Decision{
		"a gate the factory lacks":      {Addr: factory.Address{Loop: "outer", Step: "deploy"}},
		"a gate without approval check": {Addr: factory.Address{Loop: "outer", Step: "specify"}},
		"a check the gate lacks":        {Addr: review, Only: "demo/other"},
	} {
		d.By, d.At = "ana", now
		if recorded, err := s.Approve(d); err == nil || len(recorded) != 0 {
			t.Errorf("%s: recorded %+v, err %v; want an error", name, recorded, err)
		}
	}
}

func TestLoadRunTakesAnIDOrTheLatest(t *testing.T) {
	s, run := awaiting(t)

	byID, err1 := LoadRun(s.Workspace, run.ID)
	newest, err2 := LoadRun(s.Workspace, Latest)

	if err1 != nil || err2 != nil || byID.ID != run.ID || newest.ID != run.ID {
		t.Errorf("by id %v (%v), latest %v (%v); want run %s both times", byID, err1, newest, err2, run.ID)
	}
}

func TestAddressParsesAStepOfTheFactory(t *testing.T) {
	s := open(t, factorytest.Workspace(t, factorytest.Passing))

	addr, err := s.Address("until", "outer/review")
	if err != nil || addr == nil || *addr != review {
		t.Errorf("addr %v, err %v; want outer/review", addr, err)
	}
	if addr, err := s.Address("until", ""); err != nil || addr != nil {
		t.Errorf("empty value: addr %v, err %v; want neither", addr, err)
	}
	for _, value := range []string{"review", "outer/deploy"} {
		if _, err := s.Address("until", value); err == nil || !strings.Contains(err.Error(), "--until") {
			t.Errorf("%q: err %v, want an error that names the flag", value, err)
		}
	}
}

func TestChangeComparesWithTheCommitOfTheWorkspaceByDefault(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Write(t, ws, "specs/a.md", "# A\n")
	factorytest.Write(t, ws, "specs/b.md", "# B\n")
	factorytest.Commit(t, ws)
	factorytest.Write(t, ws, "specs/a.md", "# A changed\n")

	change, err := open(t, ws).Change("", "")

	if err != nil || change.Base == "" {
		t.Fatalf("change %+v, err %v; want a base", change, err)
	}
	if got := change.Touched([]string{"specs/a.md", "specs/b.md"}); len(got) != 1 || got[0] != "specs/a.md" {
		t.Errorf("touched %v, want specs/a.md only", got)
	}
}

func TestTheSummaryOfARunWhoseChangeCannotBeReadSaysSo(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Commit(t, ws)
	run, err := open(t, ws).Start("Customers can cancel an order.", false, now)
	if err != nil {
		t.Fatal(err)
	}
	run.Origin.Commit = "0000000000000000000000000000000000000000"

	got := open(t, ws).Summarise(run)

	if strings.Contains(got, "did not start from a commit") || !strings.Contains(got, "Not known: the change could not be read") {
		t.Errorf("summary =\n%s\nwant it to say that the change could not be read", got)
	}
}
