package ops

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/core/factorytest"
	"github.com/teoeter/baukasten-factory/core/intent"
	"github.com/teoeter/baukasten-factory/core/journal"
)

func TestSaveIntentWritesTheFileNamedAfterTheDayAndTheTitle(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	s := open(t, ws)
	draft := strings.Replace(factorytest.Intent, "None.", "<!-- nothing yet -->\nNone.", 1)

	file, err := s.SaveIntent(draft, "", now)

	if err != nil || file != "intents/2026-12-18-cancel-an-order/intent.md" {
		t.Fatalf("SaveIntent = %q, %v", file, err)
	}
	if saved, _ := os.ReadFile(filepath.Join(ws, file)); string(saved) != factorytest.Intent {
		t.Errorf("saved:\n%s\nwant the intent without its comments", saved)
	}
}

func TestSaveIntentKeepsTheFileOfAnotherIntentAndWritesItsOwnAgain(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	s := open(t, ws)
	first, _ := s.SaveIntent(factorytest.Intent, "", now)

	second, err := s.SaveIntent(strings.Replace(factorytest.Intent, "until it is dispatched", "within an hour", 1), "", now)
	if err != nil || second != "intents/2026-12-18-cancel-an-order-2/intent.md" {
		t.Fatalf("a second intent of the same title was saved as %q, %v", second, err)
	}

	again, err := s.SaveIntent(strings.Replace(factorytest.Intent, "Cancel an order", "Cancel", 1), first, now)
	if err != nil || again != first {
		t.Fatalf("an intent that was saved before was saved as %q, %v; want %q", again, err, first)
	}
	if saved, _ := os.ReadFile(filepath.Join(ws, first)); !strings.HasPrefix(string(saved), "# Intent: Cancel\n") {
		t.Errorf("the file was not written again:\n%s", saved)
	}
}

func TestSaveIntentWritesOnlyBelowTheFolderOfTheIntents(t *testing.T) {
	s := open(t, factorytest.Workspace(t, factorytest.Passing))

	for _, file := range []string{"../intent.md", "factory.yaml", "/tmp/intent.md"} {
		if _, err := s.SaveIntent(factorytest.Intent, file, now); err == nil {
			t.Errorf("SaveIntent wrote %s", file)
		}
	}
	if _, err := s.SaveIntent(" \n", "", now); err == nil {
		t.Error("SaveIntent wrote an intent without text")
	}
}

func TestStartFromRecordsTheFileOfTheRequest(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	s := open(t, ws)
	file, _ := s.SaveIntent(factorytest.Intent, "", now)

	run, err := s.StartFrom(filepath.Join(ws, file), false, now)

	if err != nil {
		t.Fatal(err)
	}
	if run.Request != strings.TrimSpace(factorytest.Intent) || run.RequestFile != file {
		t.Errorf("request %q from %q", run.Request, run.RequestFile)
	}
}

func TestTheFileOfTheRequestIsNoChangeThatStopsARun(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Commit(t, ws)
	s := open(t, ws)
	file, _ := s.SaveIntent(factorytest.Intent, "", now)

	run, err := s.StartFrom(filepath.Join(ws, file), false, now)
	if err != nil || run.Origin == nil || run.Origin.Dirty {
		t.Fatalf("run %+v, %v; want a run that started clean", run, err)
	}

	factorytest.Write(t, ws, "specs/a.md", "# A, changed\n")
	_, err = s.StartFrom(filepath.Join(ws, file), false, now)
	var dirty *DirtyError
	if !errors.As(err, &dirty) || len(dirty.Changed) != 1 || dirty.Changed[0] != "specs/a.md" {
		t.Errorf("err = %v, want the changed specification and not the intent", err)
	}
}

func TestTheFileOfTheRequestIsNoChangeInAWorkspaceBelowTheRootOfTheRepository(t *testing.T) {
	repo := t.TempDir()
	ws := filepath.Join(repo, "examples", "my orders")
	if err := os.MkdirAll(filepath.Dir(ws), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(factorytest.Workspace(t, factorytest.Passing), ws); err != nil {
		t.Fatal(err)
	}
	factorytest.Commit(t, repo)
	s := open(t, ws)
	file, _ := s.SaveIntent(factorytest.Intent, "", now)

	run, err := s.StartFrom(filepath.Join(ws, file), false, now)
	if err != nil || run.Origin == nil || run.Origin.Dirty {
		t.Fatalf("run %+v, %v; want a run that started clean", run, err)
	}

	factorytest.Write(t, ws, "specs/a.md", "# A, changed\n")
	_, err = s.StartFrom(filepath.Join(ws, file), false, now)
	var dirty *DirtyError
	if !errors.As(err, &dirty) || len(dirty.Changed) != 1 || dirty.Changed[0] != "specs/a.md" {
		t.Errorf("err = %v, want the changed specification, named from the workspace, and not the intent", err)
	}
}

func TestStartFromTakesAFileFromOutsideTheWorkspaceWithoutRecordingIt(t *testing.T) {
	s := open(t, factorytest.Workspace(t, factorytest.Passing))
	outside := filepath.Join(t.TempDir(), "request.md")
	if err := os.WriteFile(outside, []byte("Customers can cancel an order.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	run, err := s.StartFrom(outside, false, now)

	if err != nil || run.Request != "Customers can cancel an order." || run.RequestFile != "" {
		t.Errorf("run %+v, %v", run, err)
	}
	if _, err := s.StartFrom(filepath.Join(t.TempDir(), "none.md"), false, now); err == nil {
		t.Error("a run started from a file that does not exist")
	}
}

func TestReviewScoresAnIntentAgainstTheRubric(t *testing.T) {
	verdict, err := engine(&factorytest.Agent{}).Review(context.Background(), factorytest.Intent)

	if err != nil || verdict.Score != 0.9 {
		t.Errorf("verdict %+v, %v", verdict, err)
	}
}

func TestTheEngineAsksItsAnalyst(t *testing.T) {
	analyst := &factorytest.Analyst{Questions: []string{"Until when?"}, Doc: intent.Parse(factorytest.Intent)}
	e := Engine{Analyst: analyst}

	draft, err := e.Draft(context.Background(), "SHOP-412 Cancel order")
	if err != nil || draft.Doc.Title != "Cancel an order" {
		t.Errorf("draft %+v, %v", draft, err)
	}
	reply, err := e.Interview(context.Background(), []intent.Turn{{Question: intent.Opening, Answer: "x"}}, false)
	if err != nil || reply.Question != "Until when?" {
		t.Errorf("reply %+v, %v", reply, err)
	}
	if _, err := e.Draft(context.Background(), "  "); err == nil || analyst.Calls() != 2 {
		t.Errorf("a draft from nothing: %v after %d call(s)", err, analyst.Calls())
	}
}

func TestAnIntentThatIsAFileStartsTheRunFromIt(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	s := open(t, ws)
	file, _ := s.SaveIntent(factorytest.Intent, "intents/a/intent.md", now)

	for _, value := range []string{file, filepath.Join(ws, file)} {
		run, err := s.StartIntent(value, false, now)
		if err != nil {
			t.Fatalf("StartIntent(%q): %v", value, err)
		}
		if run.Request != strings.TrimSpace(factorytest.Intent) || run.RequestFile != file {
			t.Errorf("StartIntent(%q): request %q from %q", value, run.Request, run.RequestFile)
		}
	}
}

func TestAnIntentThatIsTextIsTheRequest(t *testing.T) {
	s := open(t, factorytest.Workspace(t, factorytest.Passing))

	run, err := s.StartIntent("Customers can cancel an order.", false, now)

	if err != nil || run.Request != "Customers can cancel an order." || run.RequestFile != "" {
		t.Errorf("run %+v, %v", run, err)
	}
}

func TestAnIntentThatLooksLikeAMissingFileIsRefused(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	s := open(t, ws)

	for _, value := range []string{"intents/x/intent.md", "notes.md", "request.txt"} {
		_, err := s.StartIntent(value, false, now)
		want := "no file " + value + ": give the path of an intent, or the request as text"
		if err == nil || err.Error() != want {
			t.Errorf("StartIntent(%q) error = %v, want %q", value, err, want)
		}
	}
	if runs, _ := journal.All(ws); len(runs) != 0 {
		t.Errorf("%d run(s) recorded, want none", len(runs))
	}
}

func TestAnIntentOfOneWordIsText(t *testing.T) {
	s := open(t, factorytest.Workspace(t, factorytest.Passing))

	run, err := s.StartIntent("Refactor", false, now)

	if err != nil || run.Request != "Refactor" {
		t.Errorf("run %+v, %v", run, err)
	}
}

func TestAnEmptyIntentIsRefused(t *testing.T) {
	s := open(t, factorytest.Workspace(t, factorytest.Passing))

	if _, err := s.StartIntent("  ", false, now); err == nil {
		t.Error("a run started from an empty intent")
	}
}
