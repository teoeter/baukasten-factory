package ops

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/core/factorytest"
	"github.com/teoeter/baukasten-factory/core/journal"
)

const rulesText = "apiVersion: factory-notifications/v1alpha1\nkind: Notifications\ngroups:\n  approvers: [ana]\n"

func repoWithSettings(t *testing.T) string {
	t.Helper()
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Write(t, ws, ".gitignore", ".factory/\nlocal.yaml\n")
	repository(t, ws)
	return ws
}

func TestSaveFileWritesASettingsFileAndCommitsItAloneWithThePersonAsAuthor(t *testing.T) {
	ws := repoWithSettings(t)
	factorytest.Write(t, ws, "specs/a.md", "# A, edited by a person\n")

	saved, err := SaveFile(ws, "notifications.json", []byte(rulesText), "ana", "Set who is told by the factory")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(ws, "notifications.json")); string(got) != rulesText {
		t.Errorf("the file holds %q", got)
	}
	message, author, files := lastCommit(t, ws)
	if saved.Commit == "" || saved.Commit != run(t, ws, "rev-parse", "HEAD") || saved.File != "notifications.json" {
		t.Errorf("saved %+v, want the head", saved)
	}
	if len(files) != 1 || files[0] != "notifications.json" || author != "ana" {
		t.Errorf("the commit holds %v by %q, want the one file by ana", files, author)
	}
	if !strings.Contains(message, "Set who is told by the factory") || !strings.Contains(message, "Saved by ana with the factory.") {
		t.Errorf("the message is\n%s", message)
	}
	if status := run(t, ws, "status", "--porcelain"); strings.TrimSpace(status) != "M specs/a.md" {
		t.Errorf("the status is %q, want the edit of the person alone", status)
	}

	// The same content again: nothing to do.
	again, err := SaveFile(ws, "notifications.json", []byte(rulesText), "ana", "Set who is told by the factory")
	if err != nil || again.Commit != "" {
		t.Errorf("a second save gave %+v, %v: want no commit", again, err)
	}
	// A change of the file is a second commit.
	if next, err := SaveFile(ws, "notifications.json", []byte(rulesText+"quiet_hours: {from: \"19:00\", to: \"07:00\"}\n"), "ben", "Set the quiet hours"); err != nil || next.Commit == "" {
		t.Errorf("a changed file gave %+v, %v: want a commit", next, err)
	}
}

func TestSaveFileRefusesWhatIsNoSettingsFileAndWritesNothing(t *testing.T) {
	ws := repoWithSettings(t)
	for _, name := range []string{"", "../outside.yaml", "sub/rules.yaml", ".hidden", "factory.yaml", "runner.yaml", "apm.yml", "apm.lock.yaml"} {
		_, err := SaveFile(ws, name, []byte("x\n"), "ana", "Save")
		var refused *SaveError
		if !errors.As(err, &refused) {
			t.Errorf("%q: the error is %v, want a SaveError", name, err)
		}
	}
	if status := run(t, ws, "status", "--porcelain"); strings.TrimSpace(status) != "" {
		t.Errorf("a refused save changed the workspace: %q", status)
	}
}

func TestSaveFileDoesNotWriteOverChangesThatAreNotCommittedOrUnderARunAtWork(t *testing.T) {
	ws := repoWithSettings(t)
	factorytest.Write(t, ws, "notifications.json", "edited by hand\n")
	_, err := SaveFile(ws, "notifications.json", []byte(rulesText), "ana", "Save")
	var uncommitted *UncommittedError
	if !errors.As(err, &uncommitted) || !strings.Contains(err.Error(), "then save it again") {
		t.Fatalf("the error is %v, want an UncommittedError", err)
	}
	if got, _ := os.ReadFile(filepath.Join(ws, "notifications.json")); string(got) != "edited by hand\n" {
		t.Error("the file of the person was written over")
	}
	if err := os.Remove(filepath.Join(ws, "notifications.json")); err != nil {
		t.Fatal(err)
	}

	s, err := Open(ws, "")
	if err != nil {
		t.Fatal(err)
	}
	rec, err := journal.Create(ws, "Cancel an order", s.Factory.Walk(), now)
	if err != nil {
		t.Fatal(err)
	}
	var atWork *AtWorkError
	if _, err := SaveFile(ws, "notifications.json", []byte(rulesText), "ana", "Save"); !errors.As(err, &atWork) || atWork.Run != rec.ID || !strings.Contains(err.Error(), "notifications.json is not written under a session") {
		t.Fatalf("the error is %v, want an AtWorkError", err)
	}
}

func TestSaveFilePutsTheFileBackWhenTheCommitFails(t *testing.T) {
	ws := repoWithSettings(t)
	if _, err := SaveFile(ws, "notifications.json", []byte(rulesText), "ana", "Save"); err != nil {
		t.Fatal(err)
	}
	hook := filepath.Join(ws, ".git", "hooks", "pre-commit")
	if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hook, []byte("#!/bin/sh\necho 'no commits today' >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	_, err := SaveFile(ws, "notifications.json", []byte("changed\n"), "ana", "Save")
	var refused *CommitError
	if !errors.As(err, &refused) || !strings.Contains(refused.Output, "no commits today") {
		t.Fatalf("the error is %v, want a CommitError", err)
	}
	if got, _ := os.ReadFile(filepath.Join(ws, "notifications.json")); string(got) != rulesText {
		t.Errorf("the file holds %q, want it as it was before", got)
	}
	// A new file that cannot be committed is taken away again.
	if _, err := SaveFile(ws, "other.yaml", []byte("new\n"), "ana", "Save"); !errors.As(err, &refused) {
		t.Fatalf("the error is %v, want a CommitError", err)
	}
	if _, err := os.Stat(filepath.Join(ws, "other.yaml")); err == nil {
		t.Error("the new file stayed")
	}
	if status := run(t, ws, "status", "--porcelain"); strings.TrimSpace(status) != "" {
		t.Errorf("the status is %q, want nothing left", status)
	}
}

func TestSaveFileMakesNoCommitOutsideARepositoryOrForAnIgnoredFile(t *testing.T) {
	plain := factorytest.Workspace(t, factorytest.Passing)
	saved, err := SaveFile(plain, "notifications.json", []byte(rulesText), "ana", "Save")
	if err != nil || saved.Commit != "" {
		t.Errorf("outside a repository: %+v, %v", saved, err)
	}
	if got, _ := os.ReadFile(filepath.Join(plain, "notifications.json")); string(got) != rulesText {
		t.Error("the file was not written")
	}

	ws := repoWithSettings(t)
	head := run(t, ws, "rev-parse", "HEAD")
	if saved, err := SaveFile(ws, "local.yaml", []byte("x\n"), "ana", "Save"); err != nil || saved.Commit != "" {
		t.Errorf("an ignored file: %+v, %v", saved, err)
	}
	if run(t, ws, "rev-parse", "HEAD") != head {
		t.Error("an ignored file made a commit")
	}
}

func TestSaveFileWithoutContentCommitsTheFileAsThePersonEditedIt(t *testing.T) {
	ws := repoWithSettings(t)
	var refused *SaveError
	if _, err := SaveFile(ws, "notifications.json", nil, "ana", "Save"); !errors.As(err, &refused) || !strings.Contains(err.Error(), "has no file notifications.json") {
		t.Fatalf("the error is %v, want a SaveError for a file that is not there", err)
	}

	factorytest.Write(t, ws, "notifications.json", rulesText)
	saved, err := SaveFile(ws, "notifications.json", nil, "ana", "Set who is told by the factory")
	if err != nil || saved.Commit == "" {
		t.Fatalf("saved %+v, %v: want a commit of the file as it is", saved, err)
	}
	if _, author, files := lastCommit(t, ws); author != "ana" || len(files) != 1 || files[0] != "notifications.json" {
		t.Errorf("the commit holds %v by %q", files, author)
	}
	if again, err := SaveFile(ws, "notifications.json", nil, "ana", "Save"); err != nil || again.Commit != "" {
		t.Errorf("a file without a change gave %+v, %v: want no commit", again, err)
	}

	// A commit that fails leaves the edit of the person.
	hook := filepath.Join(ws, ".git", "hooks", "pre-commit")
	if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hook, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	factorytest.Write(t, ws, "notifications.json", rulesText+"# edited\n")
	var failed *CommitError
	if _, err := SaveFile(ws, "notifications.json", nil, "ana", "Save"); !errors.As(err, &failed) {
		t.Fatalf("the error is %v, want a CommitError", err)
	}
	if got, _ := os.ReadFile(filepath.Join(ws, "notifications.json")); string(got) != rulesText+"# edited\n" {
		t.Error("the edit of the person was taken back")
	}
}
