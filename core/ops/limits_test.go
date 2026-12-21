package ops

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/core/factorytest"
	"github.com/teoeter/baukasten-factory/core/journal"
)

const limitsYAML = `apiVersion: factory-runner/v1alpha1
kind: Runner

# What one run may spend.
budget_usd: 10

defaults:
  tools: [Read, Edit]
  budget_usd: 1.5
`

// repository makes the workspace a repository with one commit, and gives it
// the identity that a commit needs.
func repository(t *testing.T, ws string) {
	t.Helper()
	factorytest.Commit(t, ws)
	for _, args := range [][]string{
		{"config", "user.name", "test"},
		{"config", "user.email", "test@example.com"},
		{"config", "commit.gpgsign", "false"},
	} {
		run(t, ws, args...)
	}
}

func run(t *testing.T, ws string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = ws
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimRight(string(out), "\n")
}

func withLimits(t *testing.T) *Session {
	t.Helper()
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Write(t, ws, "runner.yaml", limitsYAML)
	repository(t, ws)
	s, err := Open(ws, "")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func settings(t *testing.T, s *Session) string {
	t.Helper()
	src, err := os.ReadFile(filepath.Join(s.Workspace, "runner.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return string(src)
}

func TestLimitsGivesTheThreeLimitsOfTheSettingsInForce(t *testing.T) {
	s := withLimits(t)
	got, from, err := s.Limits()
	if err != nil {
		t.Fatal(err)
	}
	if got != (Limits{RunUSD: 10, SessionUSD: 1.5}) || from != LimitsFromWorkspace {
		t.Errorf("the limits are %+v from %q", got, from)
	}

	// A workspace without runner settings has no limit.
	bare, err := Open(factorytest.Workspace(t, factorytest.Passing), "")
	if err != nil {
		t.Fatal(err)
	}
	got, from, err = bare.Limits()
	if err != nil {
		t.Fatal(err)
	}
	if got != (Limits{}) || from != LimitsFromNone {
		t.Errorf("the limits are %+v from %q, want none", got, from)
	}
}

func TestSetLimitsWritesTheRunnerSettingsAndCommitsThatFileAlone(t *testing.T) {
	s := withLimits(t)
	// Work of a person that is not committed: one change staged, one not.
	factorytest.Write(t, s.Workspace, "specs/a.md", "# A, changed\n")
	factorytest.Write(t, s.Workspace, "specs/b.md", "# B\n")
	run(t, s.Workspace, "add", "specs/b.md")

	saved, err := s.SetLimits(Limits{RunUSD: 15, TaskUSD: 8, SessionUSD: 2}, "ana")
	if err != nil {
		t.Fatal(err)
	}

	want := strings.NewReplacer("budget_usd: 10", "budget_usd: 15\nbudget_usd_per_task: 8", "budget_usd: 1.5", "budget_usd: 2").Replace(limitsYAML)
	if got := settings(t, s); got != want {
		t.Errorf("the runner settings are\n%s\nwant\n%s", got, want)
	}
	if head := run(t, s.Workspace, "rev-parse", "HEAD"); saved.Commit != head || saved.File != "runner.yaml" {
		t.Errorf("saved %+v, and the newest commit is %s", saved, head)
	}
	// The person is the author, and the identity of version control commits.
	if who := run(t, s.Workspace, "log", "-1", "--format=%an|%cn|%s"); who != "ana|test|Set the cost limits of the factory" {
		t.Errorf("the commit is %q", who)
	}
	if body := run(t, s.Workspace, "log", "-1", "--format=%b"); !strings.Contains(body, "One run: $15. More for each task: $8. One agent session: $2.") || !strings.Contains(body, "Saved by ana with the factory.") {
		t.Errorf("the message of the commit is %q", body)
	}
	if files := run(t, s.Workspace, "show", "--name-only", "--format=", "HEAD"); files != "runner.yaml" {
		t.Errorf("the commit holds %q, want runner.yaml alone", files)
	}
	// The work of the person is as it was.
	if status := run(t, s.Workspace, "status", "--porcelain"); status != " M specs/a.md\nA  specs/b.md" {
		t.Errorf("the changes of the workspace are %q", status)
	}

	got, _, err := s.Limits()
	if err != nil || got != (Limits{RunUSD: 15, TaskUSD: 8, SessionUSD: 2}) {
		t.Errorf("the limits read back are %+v, %v", got, err)
	}
}

func TestSetLimitsOfThePersonOfVersionControlCommitsAsThatPerson(t *testing.T) {
	s := withLimits(t)
	if _, err := s.SetLimits(Limits{RunUSD: 12}, "test"); err != nil {
		t.Fatal(err)
	}
	if who := run(t, s.Workspace, "log", "-1", "--format=%an <%ae>"); who != "test <test@example.com>" {
		t.Errorf("the author is %q", who)
	}
	// The limit of a session was not named, so it is gone.
	if got := settings(t, s); strings.Contains(got, "1.5") || !strings.Contains(got, "budget_usd: 12") {
		t.Errorf("the runner settings are\n%s", got)
	}
}

func TestSetLimitsOutsideARepositoryWritesTheFileAndCommitsNothing(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	s, err := Open(ws, "")
	if err != nil {
		t.Fatal(err)
	}
	saved, err := s.SetLimits(Limits{RunUSD: 10, SessionUSD: 2}, "ana")
	if err != nil {
		t.Fatal(err)
	}
	if saved.Commit != "" {
		t.Errorf("a commit %q outside a repository", saved.Commit)
	}
	if got, want := settings(t, s), "apiVersion: factory-runner/v1alpha1\nkind: Runner\nbudget_usd: 10\ndefaults:\n  budget_usd: 2\n"; got != want {
		t.Errorf("the runner settings are\n%s\nwant\n%s", got, want)
	}
}

func TestSetLimitsDoesNotCommitAFileThatVersionControlIgnores(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Write(t, ws, ".gitignore", "runner.yaml\n")
	repository(t, ws)
	s, err := Open(ws, "")
	if err != nil {
		t.Fatal(err)
	}
	head := run(t, ws, "rev-parse", "HEAD")
	saved, err := s.SetLimits(Limits{RunUSD: 10}, "ana")
	if err != nil {
		t.Fatal(err)
	}
	if saved.Commit != "" || run(t, ws, "rev-parse", "HEAD") != head {
		t.Errorf("a commit was made for an ignored file: %+v", saved)
	}
	if !strings.Contains(settings(t, s), "budget_usd: 10") {
		t.Error("the runner settings were not written")
	}
}

func TestSetLimitsDoesNotWriteOverSettingsThatAreNotCommitted(t *testing.T) {
	s := withLimits(t)
	edited := strings.Replace(limitsYAML, "tools: [Read, Edit]", "tools: [Read]", 1)
	factorytest.Write(t, s.Workspace, "runner.yaml", edited)
	head := run(t, s.Workspace, "rev-parse", "HEAD")

	_, err := s.SetLimits(Limits{RunUSD: 15}, "ana")
	var uncommitted *UncommittedError
	if !errors.As(err, &uncommitted) || uncommitted.File != "runner.yaml" {
		t.Fatalf("the error is %v, want an UncommittedError for runner.yaml", err)
	}
	if settings(t, s) != edited || run(t, s.Workspace, "rev-parse", "HEAD") != head {
		t.Error("the runner settings or the history changed")
	}
}

func TestSetLimitsIsRefusedWhileARunIsAtWork(t *testing.T) {
	s := withLimits(t)
	rec, err := journal.Create(s.Workspace, "Cancel an order", s.Factory.Walk(), now)
	if err != nil {
		t.Fatal(err)
	}

	_, err = s.SetLimits(Limits{RunUSD: 15}, "ana")
	var atWork *AtWorkError
	if !errors.As(err, &atWork) || atWork.Run != rec.ID {
		t.Fatalf("the error is %v, want an AtWorkError for %s", err, rec.ID)
	}
	if settings(t, s) != limitsYAML {
		t.Error("the runner settings changed")
	}

	rec.Status = journal.Stopped
	if err := rec.Save(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetLimits(Limits{RunUSD: 15}, "ana"); err != nil {
		t.Fatalf("a stopped run must not keep the limits from being set: %v", err)
	}
}

func TestSetLimitsNamesEachValueThatIsNotValidAndWritesNothing(t *testing.T) {
	s := withLimits(t)
	head := run(t, s.Workspace, "rev-parse", "HEAD")
	for name, test := range map[string]struct {
		limits Limits
		fields []string
	}{
		"below zero":            {Limits{RunUSD: -1, SessionUSD: -0.5}, []string{"run", "session"}},
		"a task without a run":  {Limits{TaskUSD: 8}, []string{"task"}},
		"a task below zero too": {Limits{RunUSD: 10, TaskUSD: -8}, []string{"task"}},
	} {
		_, err := s.SetLimits(test.limits, "ana")
		var notValid *LimitsError
		if !errors.As(err, &notValid) {
			t.Errorf("%s: the error is %v, want a LimitsError", name, err)
			continue
		}
		var fields []string
		for _, e := range notValid.Errors {
			fields = append(fields, e.Field)
			if e.Message == "" {
				t.Errorf("%s: %s has no message", name, e.Field)
			}
		}
		if strings.Join(fields, ",") != strings.Join(test.fields, ",") {
			t.Errorf("%s: the fields are %v, want %v", name, fields, test.fields)
		}
	}
	if settings(t, s) != limitsYAML || run(t, s.Workspace, "rev-parse", "HEAD") != head {
		t.Error("the runner settings or the history changed")
	}
}

func TestSetLimitsPutsTheFileBackWhenTheCommitFails(t *testing.T) {
	s := withLimits(t)
	// The repository refuses every commit.
	hook := filepath.Join(s.Workspace, ".git", "hooks", "pre-commit")
	if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hook, []byte("#!/bin/sh\necho 'no commits today' >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	head := run(t, s.Workspace, "rev-parse", "HEAD")

	_, err := s.SetLimits(Limits{RunUSD: 15}, "ana")
	var failed *CommitError
	if !errors.As(err, &failed) || !strings.Contains(failed.Output, "no commits today") {
		t.Fatalf("the error is %v, want a CommitError with what version control said", err)
	}
	if settings(t, s) != limitsYAML {
		t.Errorf("the runner settings are\n%s\nwant them as before", settings(t, s))
	}
	if status := run(t, s.Workspace, "status", "--porcelain"); status != "" || run(t, s.Workspace, "rev-parse", "HEAD") != head {
		t.Errorf("the workspace has changes %q, or the history changed", status)
	}
}

func TestSetLimitsThatChangeNothingMakeNoCommit(t *testing.T) {
	s := withLimits(t)
	head := run(t, s.Workspace, "rev-parse", "HEAD")
	saved, err := s.SetLimits(Limits{RunUSD: 10, SessionUSD: 1.5}, "ana")
	if err != nil {
		t.Fatal(err)
	}
	if saved.Commit != "" || run(t, s.Workspace, "rev-parse", "HEAD") != head {
		t.Errorf("a commit was made for limits that are the same: %+v", saved)
	}
}
