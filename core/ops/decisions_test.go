package ops

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/core/check"
	"github.com/teoeter/baukasten-factory/core/factorytest"
	"github.com/teoeter/baukasten-factory/core/gate"
)

func TestEveryDecisionIsAddedToTheLogAlsoASecondAtTheSameCheck(t *testing.T) {
	s, run := awaiting(t)

	first, err := s.Approve(Decision{Addr: review, By: "ben", At: now, Run: run.ID})
	if err != nil {
		t.Fatal(err)
	}
	// A file of the approval changes, and another person rejects the new
	// content.
	factorytest.Write(t, s.Workspace, "specs/a.md", "# A, changed\n")
	later := now.Add(12 * time.Minute)
	if _, err := s.Approve(Decision{Addr: review, Reject: true, Reason: "UC-002 misses the refund.", By: "ana", At: later, Run: run.ID}); err != nil {
		t.Fatal(err)
	}

	log, err := Decisions(s.Workspace)
	if err != nil {
		t.Fatal(err)
	}
	if len(log) != 2 {
		t.Fatalf("the log has %d decisions, want both: %+v", len(log), log)
	}
	a, b := log[0], log[1]
	if a.By != "ben" || a.Decision != check.Approved || !a.At.Equal(now) || a.Run != run.ID || a.Loop != "outer" || a.Step != "review" || a.Check != "demo/sign" || a.Files != 2 || a.Digest != first[0].Digest || a.Reason != "" {
		t.Errorf("the first line = %+v, want the approval of ben for 2 files with its digest", a)
	}
	if b.By != "ana" || b.Decision != check.Rejected || !b.At.Equal(later) || b.Reason != "UC-002 misses the refund." || b.Digest == a.Digest {
		t.Errorf("the second line = %+v, want the rejection of ana with its reason and another digest", b)
	}
	// The gate reads the newest decision only.
	newest, err := Decided(s.Workspace, review, "demo/sign")
	if err != nil || newest == nil || newest.Decision != check.Rejected || newest.By != "ana" {
		t.Errorf("the decision of the check = %+v (%v), want the rejection of ana", newest, err)
	}
}

func TestAWorkspaceWithoutADecisionHasAnEmptyLog(t *testing.T) {
	log, err := Decisions(factorytest.Workspace(t, factorytest.Passing))

	if err != nil || log == nil || len(log) != 0 {
		t.Fatalf("log = %#v, err %v: want an empty log", log, err)
	}
}

func TestADecisionThatIsRefusedIsNotInTheLog(t *testing.T) {
	s, _ := awaiting(t)

	if _, err := s.Approve(Decision{Addr: review, Reject: true, By: "ana", At: now}); err == nil {
		t.Fatal("a rejection without a reason was recorded")
	}

	if log, _ := Decisions(s.Workspace); len(log) != 0 {
		t.Errorf("the log holds %+v", log)
	}
}

func TestTheFileOfADecisionNamesEachFileWithItsOwnDigest(t *testing.T) {
	s, _ := awaiting(t)

	if _, err := s.Approve(Decision{Addr: review, By: "ana", At: now}); err != nil {
		t.Fatal(err)
	}

	saved, err := Decided(s.Workspace, review, "demo/sign")
	if err != nil || saved == nil || len(saved.Files) != 2 {
		t.Fatalf("saved = %+v (%v), want two files", saved, err)
	}
	if saved.Files[0].Path != "specs/a.md" || saved.Files[1].Path != "specs/b.md" || len(saved.Files[0].SHA256) != 64 || saved.Files[0].SHA256 == saved.Files[1].SHA256 {
		t.Errorf("files = %+v, want specs/a.md and specs/b.md, each with a digest of its own", saved.Files)
	}
	now, err := check.FileDigests(s.Workspace, []string{"specs/a.md", "specs/b.md"})
	if err != nil || now[0] != saved.Files[0] || now[1] != saved.Files[1] {
		t.Errorf("the files as they are now = %+v (%v), want the digests of the decision", now, err)
	}
}

func TestADecisionForFilesThatChangedSinceThePersonReadThemIsNotRecorded(t *testing.T) {
	s, _ := awaiting(t)
	pending, err := s.Pending(review)
	if err != nil || len(pending) != 1 || pending[0].Digest == "" {
		t.Fatalf("pending = %+v (%v), want one check with a digest", pending, err)
	}
	seen := map[string]string{"demo/sign": pending[0].Digest}

	// A file changes after the person read the files.
	factorytest.Write(t, s.Workspace, "specs/a.md", "# A, changed\n")
	recorded, err := s.Approve(Decision{Addr: review, By: "ana", At: now, Expect: seen})

	var stale *StaleError
	if !errors.As(err, &stale) || stale.Check != "demo/sign" || len(recorded) != 0 {
		t.Fatalf("recorded %+v, err %v: want a StaleError for demo/sign and nothing recorded", recorded, err)
	}
	if saved, _ := Decided(s.Workspace, review, "demo/sign"); saved != nil {
		t.Errorf("a decision was saved: %+v", saved)
	}
	if log, _ := Decisions(s.Workspace); len(log) != 0 {
		t.Errorf("the log holds %+v", log)
	}

	// With the digest of the files as they are now, the decision counts.
	pending, _ = s.Pending(review)
	if _, err := s.Approve(Decision{Addr: review, By: "ana", At: now, Expect: map[string]string{"demo/sign": pending[0].Digest}}); err != nil {
		t.Errorf("a decision for the files as they are now: %v", err)
	}
}

func TestFileChangeGivesTheChangesOfOneFileAgainstTheCommitOfTheRun(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Write(t, ws, "specs/a.md", "# A\n\nOne.\nTwo.\n")
	factorytest.Write(t, ws, "specs/same.md", "# Same\n")
	factorytest.Commit(t, ws)
	s := open(t, ws)
	run, err := s.Start("Customers can cancel an order.", false, now)
	if err != nil {
		t.Fatal(err)
	}
	factorytest.Write(t, ws, "specs/a.md", "# A\n\nOne.\nTwo, changed.\nThree.\n")
	factorytest.Write(t, ws, "specs/b.md", "# B\nNew.\n")

	changed, err := s.FileChange(run, "specs/a.md")
	if err != nil {
		t.Fatal(err)
	}
	if changed.State != gate.FileChanged || changed.Added != 2 || changed.Removed != 1 {
		t.Errorf("specs/a.md: %s +%d -%d, want changed +2 -1", changed.State, changed.Added, changed.Removed)
	}
	if !strings.Contains(changed.Diff, "-Two.\n+Two, changed.\n+Three.") || changed.Content != "# A\n\nOne.\nTwo, changed.\nThree.\n" {
		t.Errorf("specs/a.md: diff\n%s\ncontent %q", changed.Diff, changed.Content)
	}

	fresh, err := s.FileChange(run, "specs/b.md")
	if err != nil {
		t.Fatal(err)
	}
	if fresh.State != gate.FileNew || fresh.Added != 2 || fresh.Removed != 0 || !strings.Contains(fresh.Diff, "+# B\n+New.") {
		t.Errorf("specs/b.md: %s +%d -%d, diff\n%s\nwant a new file with two added lines", fresh.State, fresh.Added, fresh.Removed, fresh.Diff)
	}

	same, err := s.FileChange(run, "specs/same.md")
	if err != nil {
		t.Fatal(err)
	}
	if same.State != gate.FileUnchanged || same.Diff != "" || same.Added != 0 || same.Content != "# Same\n" {
		t.Errorf("specs/same.md: %+v, want an unchanged file with its content and no diff", same)
	}
}

func TestFileChangeOfARunWithoutACommitGivesTheFileOnly(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	s := open(t, ws)
	run, err := s.Start("Customers can cancel an order.", true, now)
	if err != nil {
		t.Fatal(err)
	}

	got, err := s.FileChange(run, "specs/a.md")

	if err != nil || got.State != "" || got.Diff != "" || got.Content != "# A\n" {
		t.Errorf("got %+v, err %v: want the content, no state and no diff", got, err)
	}
}

func TestFileChangeRefusesAPathOutsideTheWorkspaceAndAFileThatIsNotThere(t *testing.T) {
	s, run := awaiting(t)

	for _, path := range []string{"../secret", "/etc/hosts", "", "specs/../../x"} {
		if _, err := s.FileChange(run, path); err == nil || !strings.Contains(err.Error(), "not a file inside the workspace") {
			t.Errorf("%q: err %v, want a refusal", path, err)
		}
	}
	if _, err := s.FileChange(run, "specs/none.md"); err == nil {
		t.Error("a file that is not there was read")
	}
}

func TestFileChangeSaysThatAFileIsNotText(t *testing.T) {
	s, run := awaiting(t)
	factorytest.Write(t, s.Workspace, "specs/logo.md", "\xff\xfe\x00binary")

	got, err := s.FileChange(run, "specs/logo.md")

	if err != nil || !got.Binary || got.Content != "" {
		t.Errorf("got %+v, err %v: want a file that is not text, without content", got, err)
	}
}
