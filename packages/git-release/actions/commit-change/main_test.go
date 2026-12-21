package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"git-release/internal/protocol"
)

const runID = "20261219-101500-ab12"

// git runs git in dir and returns its trimmed output.
func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// repo makes a git repository with one commit on main. With ignore, the
// records of the factory are in .gitignore.
func repo(t *testing.T, ignore bool) string {
	t.Helper()
	// The developer's own git config must not change what the tests see.
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	ws := t.TempDir()
	git(t, ws, "init", "--quiet", "--initial-branch=main")
	git(t, ws, "config", "user.name", "test")
	git(t, ws, "config", "user.email", "test@example.com")
	git(t, ws, "config", "commit.gpgsign", "false")
	write(t, filepath.Join(ws, "app.txt"), "one\n")
	if ignore {
		write(t, filepath.Join(ws, ".gitignore"), ".factory/\n")
	}
	git(t, ws, "add", "--all")
	git(t, ws, "commit", "--quiet", "--message", "start")
	return ws
}

// fullRun is a run.json that knows everything a trailer can say.
func fullRun(t *testing.T, ws string) map[string]any {
	return map[string]any{
		"id":           runID,
		"request":      "Add a search box to the shop",
		"request_file": "intents/search.md",
		"status":       "running",
		"origin": map[string]any{
			"commit": git(t, ws, "rev-parse", "HEAD"),
			"lock":   "3f2a",
			"engine": "v0.4.0",
		},
		"attempts": []map[string]any{
			{"seq": 1, "loop": "outer", "step": "specify", "agent": map[string]any{"model": "claude-sonnet-5-5"}},
			{"seq": 2, "loop": "inner", "step": "implement", "agent": map[string]any{"model": "claude-haiku-5-5, claude-sonnet-5-5"}},
			{"seq": 3, "loop": "outer", "step": "build"},
		},
	}
}

// request writes run as the run.json of the run and returns a request
// from inside that run.
func request(t *testing.T, ws string, run map[string]any) protocol.Request {
	t.Helper()
	dir := filepath.Join(ws, ".factory", "runs", runID)
	raw, err := json.Marshal(run)
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "run.json"), string(raw))
	return protocol.Request{Workspace: ws, Run: &protocol.RunInfo{ID: runID, Dir: dir}}
}

func change(t *testing.T, ws string) {
	t.Helper()
	write(t, filepath.Join(ws, "app.txt"), "two\n")
	write(t, filepath.Join(ws, "search.txt"), "new\n")
}

func done(t *testing.T, req protocol.Request) {
	t.Helper()
	findings, err := act(req)
	if err != nil || len(findings) != 0 {
		t.Fatalf("findings = %+v, err = %v; want none", findings, err)
	}
}

func refused(t *testing.T, req protocol.Request, want string) {
	t.Helper()
	findings, err := act(req)
	if err != nil {
		t.Fatalf("err = %v, want a finding", err)
	}
	if len(findings) != 1 || !strings.Contains(findings[0].Message, want) {
		t.Fatalf("findings = %+v, want one that says %q", findings, want)
	}
}

func lastMessage(t *testing.T, ws string) string {
	t.Helper()
	return git(t, ws, "log", "-1", "--format=%B")
}

func trailers(t *testing.T, ws string) string {
	t.Helper()
	cmd := exec.Command("git", "interpret-trailers", "--parse")
	cmd.Dir = ws
	cmd.Stdin = strings.NewReader(lastMessage(t, ws) + "\n")
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

func TestTheChangeIsCommittedOnABranchOfTheRun(t *testing.T) {
	ws := repo(t, true)
	req := request(t, ws, fullRun(t, ws))
	change(t, ws)

	done(t, req)

	if got := git(t, ws, "branch", "--show-current"); got != "factory/"+runID {
		t.Errorf("branch = %q, want factory/%s", got, runID)
	}
	msg := lastMessage(t, ws)
	if subject, _, _ := strings.Cut(msg, "\n"); subject != "Add a search box to the shop" {
		t.Errorf("subject = %q, want the request", subject)
	}
	want := strings.Join([]string{
		"Factory-Run: " + runID,
		"Factory-Request-File: intents/search.md",
		"Factory-Engine: v0.4.0",
		"Factory-Lock: 3f2a",
		"Factory-Models: claude-haiku-5-5, claude-sonnet-5-5",
	}, "\n")
	if got := trailers(t, ws); got != want {
		t.Errorf("trailers =\n%s\nwant\n%s\nin message\n%s", got, want, msg)
	}
	if got := git(t, ws, "status", "--porcelain"); got != "" {
		t.Errorf("status = %q, want a clean working copy", got)
	}
	if got := git(t, ws, "show", "--name-only", "--format=", "HEAD"); got != "app.txt\nsearch.txt" {
		t.Errorf("files of the commit = %q, want app.txt and search.txt", got)
	}
}

func TestALongRequestIsCutInTheSubjectAndKeptInTheBody(t *testing.T) {
	ws := repo(t, true)
	run := fullRun(t, ws)
	first := strings.Repeat("Add a search box that finds products by name ", 3)
	run["request"] = first + "\n\n# Why\nShoppers cannot find what they look for.\n"
	req := request(t, ws, run)
	change(t, ws)

	done(t, req)

	msg := lastMessage(t, ws)
	subject, body, _ := strings.Cut(msg, "\n")
	if n := len([]rune(subject)); n > 72 || !strings.HasPrefix(first, subject) {
		t.Errorf("subject = %q (%d characters), want the start of the first line, at most 72 characters", subject, n)
	}
	if !strings.HasPrefix(body, "\n"+strings.TrimSpace(first)+"\n\n") {
		t.Errorf("body =\n%s\nwant the whole first line as its first paragraph", body)
	}
	if !strings.Contains(body, "# Why\nShoppers cannot find what they look for.") {
		t.Errorf("body =\n%s\nwant the other lines of the request, # included", body)
	}
}

func TestTheSubjectOfAnIntentIsItsTitle(t *testing.T) {
	ws := repo(t, true)
	run := fullRun(t, ws)
	run["request"] = "# Intent: search box\n\n## Goal\nShoppers find products by name.\n"
	req := request(t, ws, run)
	change(t, ws)

	done(t, req)

	msg := lastMessage(t, ws)
	if subject, _, _ := strings.Cut(msg, "\n"); subject != "search box" {
		t.Errorf("subject = %q, want the title of the intent", subject)
	}
	if !strings.Contains(msg, "## Goal\nShoppers find products by name.") {
		t.Errorf("message =\n%s\nwant the rest of the intent in the body", msg)
	}
}

func TestAnUnknownEngineIsNotATrailer(t *testing.T) {
	ws := repo(t, true)
	run := fullRun(t, ws)
	run["origin"].(map[string]any)["engine"] = "unknown"
	req := request(t, ws, run)
	change(t, ws)

	done(t, req)

	if got := trailers(t, ws); strings.Contains(got, "Factory-Engine") {
		t.Errorf("trailers = %q, want no Factory-Engine", got)
	}
}

func TestATrailerWithoutAValueIsLeftOut(t *testing.T) {
	ws := repo(t, true)
	req := request(t, ws, map[string]any{"id": runID, "request": "Add a search box", "status": "running"})
	change(t, ws)

	done(t, req)

	if got := trailers(t, ws); got != "Factory-Run: "+runID {
		t.Errorf("trailers = %q, want Factory-Run only", got)
	}
}

func TestTheSummaryOfTheRunIsInTheBodyOfTheCommit(t *testing.T) {
	ws := repo(t, true)
	req := request(t, ws, fullRun(t, ws))
	write(t, filepath.Join(req.Run.Dir, "summary.md"), strings.Join([]string{
		"## Request", "", "Add a search box to the shop (`intents/search.md`)", "",
		"## What changed", "", "    app.txt | 2 +-", "",
		"## Checks", "", "| Step | Check | Kind | Result |", "|---|---|---|---|", "| outer/build | go-tdd/go-test | validator | pass |", "",
		"## How the run went", "", "| Step | Agent sessions | Gate |", "|---|---|---|", "| outer/build | 0 | passed at once |", "",
		"Cost: $0.12 in 2 agent sessions. Run `" + runID + "`.", "",
	}, "\n"))
	change(t, ws)

	done(t, req)

	msg := lastMessage(t, ws)
	for _, want := range []string{"## Checks\n\n| Step | Check | Kind | Result |", "| outer/build | go-tdd/go-test | validator | pass |", "## How the run went", "Cost: $0.12 in 2 agent sessions."} {
		if !strings.Contains(msg, want) {
			t.Errorf("message =\n%s\nwant it to have %q", msg, want)
		}
	}
	for _, unwanted := range []string{"## Request", "## What changed", "app.txt | 2 +-"} {
		if strings.Contains(msg, unwanted) {
			t.Errorf("message =\n%s\nwant it without %q", msg, unwanted)
		}
	}
	if got := trailers(t, ws); !strings.HasPrefix(got, "Factory-Run: "+runID) {
		t.Errorf("trailers = %q, want the trailers to be the last paragraph", got)
	}
}

func TestASummaryWithoutChecksKeepsTheSectionsAfterWhatChanged(t *testing.T) {
	ws := repo(t, true)
	req := request(t, ws, fullRun(t, ws))
	write(t, filepath.Join(req.Run.Dir, "summary.md"), strings.Join([]string{
		"## Request", "", "Add a search box to the shop", "",
		"## What changed", "", "    app.txt | 2 +-", "",
		"## How the run went", "", "| Step | Agent sessions | Gate |", "|---|---|---|", "| outer/specify | 1 | passed at once |", "",
		"Cost: $0.05 in 1 agent session. Run `" + runID + "`.", "",
	}, "\n"))
	change(t, ws)

	done(t, req)

	msg := lastMessage(t, ws)
	if !strings.Contains(msg, "## How the run went\n\n| Step | Agent sessions | Gate |") || !strings.Contains(msg, "Cost: $0.05 in 1 agent session.") {
		t.Errorf("message =\n%s\nwant the sections after What changed", msg)
	}
	if strings.Contains(msg, "## Request") || strings.Contains(msg, "## What changed") {
		t.Errorf("message =\n%s\nwant it without the request and what changed", msg)
	}
}

func TestAHeadingInTheRequestDoesNotMoveTheCutOfTheSummary(t *testing.T) {
	ws := repo(t, true)
	run := fullRun(t, ws)
	run["request"] = "Add a search box\n\n## Checks\nThe secret word is pelican."
	delete(run, "request_file")
	req := request(t, ws, run)
	write(t, filepath.Join(req.Run.Dir, "summary.md"), strings.Join([]string{
		"## Request", "", "Add a search box", "", "## Checks", "The secret word is pelican.", "",
		"## What changed", "", "    app.txt | 2 +-", "",
		"## Checks", "", "| Step | Check | Kind | Result |", "|---|---|---|---|", "| outer/build | go-tdd/go-test | validator | pass |", "",
		"Cost: $0.12 in 2 agent sessions. Run `" + runID + "`.", "",
	}, "\n"))
	change(t, ws)

	done(t, req)

	msg := lastMessage(t, ws)
	if strings.Count(msg, "The secret word is pelican.") != 1 || strings.Contains(msg, "## What changed") || !strings.Contains(msg, "| outer/build | go-tdd/go-test | validator | pass |") {
		t.Errorf("message =\n%s\nwant the request once and the summary from the Checks after What changed", msg)
	}
}

func TestTheRequestFileIsATrailer(t *testing.T) {
	ws := repo(t, true)
	run := map[string]any{"id": runID, "request": "Add a search box", "request_file": "intents/search box.md", "status": "running"}
	req := request(t, ws, run)
	change(t, ws)

	done(t, req)

	if got := trailers(t, ws); !strings.Contains(got, "Factory-Request-File: intents/search box.md") {
		t.Errorf("trailers = %q, want Factory-Request-File with the intent", got)
	}
}

func TestTheRecordsOfTheFactoryAreNotCommitted(t *testing.T) {
	ws := repo(t, false)
	req := request(t, ws, fullRun(t, ws))
	write(t, filepath.Join(req.Run.Dir, "summary.md"), "## Checks\n\nnone\n")
	change(t, ws)

	done(t, req)

	files := git(t, ws, "show", "--name-only", "--format=", "HEAD")
	if strings.Contains(files, ".factory") || files != "app.txt\nsearch.txt" {
		t.Errorf("files of the commit = %q, want app.txt and search.txt only", files)
	}
}

func TestNothingToCommitIsDone(t *testing.T) {
	ws := repo(t, true)
	before := git(t, ws, "rev-parse", "HEAD")
	req := request(t, ws, fullRun(t, ws))

	done(t, req)

	if got := git(t, ws, "branch", "--show-current"); got != "main" {
		t.Errorf("branch = %q, want main", got)
	}
	if got := git(t, ws, "rev-parse", "HEAD"); got != before {
		t.Errorf("HEAD = %s, want %s: no new commit", got, before)
	}
	if got := git(t, ws, "branch", "--list", "factory/*"); got != "" {
		t.Errorf("branches = %q, want no branch of the run", got)
	}
}

func TestASecondCallAfterTheCommitIsDone(t *testing.T) {
	ws := repo(t, true)
	req := request(t, ws, fullRun(t, ws))
	change(t, ws)

	done(t, req)
	done(t, req)

	if got := git(t, ws, "rev-list", "--count", "HEAD"); got != "2" {
		t.Errorf("commits = %s, want 2: the start and the change", got)
	}
}

func TestAMovedBranchIsRefused(t *testing.T) {
	ws := repo(t, true)
	req := request(t, ws, fullRun(t, ws))
	write(t, filepath.Join(ws, "other.txt"), "other\n")
	git(t, ws, "add", "--all")
	git(t, ws, "commit", "--quiet", "--message", "someone else")
	change(t, ws)

	refused(t, req, "The branch moved since the run started")

	if got := git(t, ws, "branch", "--show-current"); got != "main" {
		t.Errorf("branch = %q, want main", got)
	}
	if got := git(t, ws, "branch", "--list", "factory/*"); got != "" {
		t.Errorf("branches = %q, want no branch of the run", got)
	}
}

func TestOutsideARunTheActionRefuses(t *testing.T) {
	ws := repo(t, true)
	change(t, ws)

	refused(t, protocol.Request{Workspace: ws}, "commit-change works inside a run only.")
}

// A run workspace is a worktree with no branch. The release makes the
// branch of the run there, and the checkout that the worktree came from
// stays on its own branch (ADR-0064).
func TestTheChangeIsCommittedOnABranchOfTheRunInAWorktree(t *testing.T) {
	home := repo(t, true)
	tree := filepath.Join(t.TempDir(), runID)
	git(t, home, "worktree", "add", "--detach", "--quiet", tree, "HEAD")
	req := request(t, tree, fullRun(t, tree))
	change(t, tree)

	done(t, req)

	if got := git(t, tree, "branch", "--show-current"); got != "factory/"+runID {
		t.Errorf("the worktree is on %q, want factory/%s", got, runID)
	}
	if got := git(t, tree, "status", "--porcelain"); got != "" {
		t.Errorf("status of the worktree = %q, want a clean working copy", got)
	}
	if got := git(t, home, "branch", "--show-current"); got != "main" {
		t.Errorf("the checkout is on %q, want it to stay on main", got)
	}
	if got := git(t, home, "show", "--name-only", "--format=", "factory/"+runID); got != "app.txt\nsearch.txt" {
		t.Errorf("the commit of the branch, read from the checkout, holds %q; want app.txt and search.txt", got)
	}
	if got := git(t, home, "status", "--porcelain"); got != "" {
		t.Errorf("the checkout has changes: %q", got)
	}
}
