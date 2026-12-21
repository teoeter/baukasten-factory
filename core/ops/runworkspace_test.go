package ops

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/core/factorytest"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/runner"
)

func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

// homeRepo is a home workspace under version control, as a project has
// it: git ignores the installed packages and the run store.
func homeRepo(t *testing.T) string {
	t.Helper()
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Write(t, ws, ".gitignore", "apm_modules/\n.factory/\n")
	repository(t, ws)
	return ws
}

func worktrees(t *testing.T, ws string) int {
	t.Helper()
	return strings.Count(gitOut(t, ws, "worktree", "list", "--porcelain"), "worktree ")
}

func content(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestARunWorkspaceIsAWorktreeAtTheCommitOfItsHomeWorkspace(t *testing.T) {
	ws := homeRepo(t)
	home := open(t, ws)
	folder := t.TempDir()

	own, err := home.RunWorkspace(folder, now)
	if err != nil {
		t.Fatal(err)
	}

	if !sameFolder(filepath.Dir(own.Workspace), folder) {
		t.Errorf("the run workspace is %s, want a folder of %s", own.Workspace, folder)
	}
	if got, want := gitOut(t, own.Workspace, "rev-parse", "HEAD"), gitOut(t, ws, "rev-parse", "HEAD"); got != want {
		t.Errorf("the run workspace is at %s, want the commit %s of the home workspace", got, want)
	}
	if branch := gitOut(t, own.Workspace, "branch", "--show-current"); branch != "" {
		t.Errorf("the run workspace is on the branch %q, want none: the release makes the branch of the run", branch)
	}
	if of, isOwn := Home(own.Workspace); !isOwn || !sameFolder(of, ws) {
		t.Errorf("the home of the run workspace is %q (%v), want %s", of, isOwn, ws)
	}
	if of, isOwn := Home(ws); isOwn || !sameFolder(of, ws) {
		t.Errorf("the home workspace has the home %q (%v), want itself", of, isOwn)
	}

	run, err := own.Start("Customers can cancel an order.", false, now)
	if err != nil {
		t.Fatal(err)
	}
	if run.ID != filepath.Base(own.Workspace) {
		t.Errorf("the run is %s in the folder %s, want the folder named after the run", run.ID, filepath.Base(own.Workspace))
	}
	if runs, _ := journal.All(ws); len(runs) != 0 {
		t.Errorf("the home workspace holds %d record(s), want the record in the run workspace", len(runs))
	}
	if runs, _ := journal.All(own.Workspace); len(runs) != 1 {
		t.Errorf("the run workspace holds %d record(s), want 1", len(runs))
	}
}

func TestARunWorkspaceGetsTheInstalledPackagesOfItsHomeWorkspace(t *testing.T) {
	ws := homeRepo(t)
	if tracked := gitOut(t, ws, "ls-files", "apm_modules"); tracked != "" {
		t.Fatalf("the commit holds the installed packages: %s", tracked)
	}
	factorytest.Write(t, ws, ".claude/skills/writer/SKILL.md", "Write one use case per file.\n")
	factorytest.Write(t, ws, ".git/info/exclude", ".claude/\n")

	own, err := open(t, ws).RunWorkspace(t.TempDir(), now)
	if err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{
		"apm_modules/_local/demo/contract.yaml",
		"apm_modules/_local/demo/.apm/skills/writer/SKILL.md",
		".claude/skills/writer/SKILL.md",
	} {
		if got, want := content(t, filepath.Join(own.Workspace, name)), content(t, filepath.Join(ws, name)); got != want {
			t.Errorf("%s differs in the run workspace", name)
		}
	}
	if len(own.Packages) != 1 {
		t.Errorf("the factory of the run workspace has %d package(s), want the one of the home workspace", len(own.Packages))
	}
	if _, changed := Origin(own.Workspace); len(changed) != 0 {
		t.Errorf("the new run workspace has changes: %v", changed)
	}
}

func TestARunWorkspaceBelowTheRootOfTheRepositoryIsTheSameFolderOfTheWorktree(t *testing.T) {
	root := t.TempDir()
	ws := filepath.Join(root, "services", "orders")
	if err := os.MkdirAll(filepath.Dir(ws), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(factorytest.Workspace(t, factorytest.Passing), ws); err != nil {
		t.Fatal(err)
	}
	factorytest.Write(t, root, ".gitignore", "apm_modules/\n.factory/\n")
	factorytest.Write(t, root, "README.md", "# A repository with a workspace below its root\n")
	factorytest.Commit(t, root)

	own, err := open(t, ws).RunWorkspace(t.TempDir(), now)
	if err != nil {
		t.Fatal(err)
	}

	if rel := filepath.ToSlash(own.Workspace); !strings.HasSuffix(rel, "/services/orders") {
		t.Errorf("the run workspace is %s, want the folder services/orders of the worktree", own.Workspace)
	}
	if _, err := os.Stat(filepath.Join(own.Workspace, "..", "..", "README.md")); err != nil {
		t.Errorf("the worktree has no file of the root: %v", err)
	}
	if of, isOwn := Home(own.Workspace); !isOwn || !sameFolder(of, ws) {
		t.Errorf("the home of the run workspace is %q (%v), want %s", of, isOwn, ws)
	}
}

func TestNoRunWorkspaceWhenTheLockOfThePackagesDiffersFromTheCommit(t *testing.T) {
	ws := homeRepo(t)
	factorytest.Write(t, ws, "apm.lock.yaml", content(t, filepath.Join(ws, "apm.lock.yaml"))+"# changed\n")
	folder := t.TempDir()

	_, err := open(t, ws).RunWorkspace(folder, now)

	var none *NoRunWorkspaceError
	if !errors.As(err, &none) || !strings.Contains(err.Error(), "apm.lock.yaml") || !strings.Contains(err.Error(), "commit") {
		t.Fatalf("err %v, want a NoRunWorkspaceError that says to commit apm.lock.yaml", err)
	}
	if n := worktrees(t, ws); n != 1 {
		t.Errorf("the repository has %d worktrees, want only the checkout", n)
	}
	if entries, _ := os.ReadDir(folder); len(entries) != 0 {
		t.Errorf("the folder of the run workspaces holds %d entries, want none", len(entries))
	}
}

func TestNoRunWorkspaceOutsideVersionControl(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)

	_, err := open(t, ws).RunWorkspace(t.TempDir(), now)

	var none *NoRunWorkspaceError
	if !errors.As(err, &none) || !strings.Contains(err.Error(), "version control") {
		t.Fatalf("err %v, want a NoRunWorkspaceError that names version control", err)
	}
}

func TestTheHomeWorkspaceKeepsItsBranchAndItsChanges(t *testing.T) {
	ws := homeRepo(t)
	branch := gitOut(t, ws, "branch", "--show-current")
	factorytest.Write(t, ws, "specs/a.md", "# A, changed by the person\n")

	own, err := open(t, ws).RunWorkspace(t.TempDir(), now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := own.Start("Customers can cancel an order.", false, now); err != nil {
		t.Fatalf("the run workspace is not clean for its run: %v", err)
	}

	if got := content(t, filepath.Join(own.Workspace, "specs", "a.md")); got != "# A\n" {
		t.Errorf("the run workspace has %q, want the file of the commit", got)
	}
	if got := content(t, filepath.Join(ws, "specs", "a.md")); got != "# A, changed by the person\n" {
		t.Errorf("the home workspace lost the change of the person: %q", got)
	}
	if got := gitOut(t, ws, "branch", "--show-current"); got != branch {
		t.Errorf("the home workspace is on %q, want %q", got, branch)
	}
}

func TestARunWorkspaceWhoseRunCannotStartIsRemoved(t *testing.T) {
	ws := homeRepo(t)
	own, err := open(t, ws).RunWorkspace(t.TempDir(), now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := own.StartIntent("intents/none.md", false, now); err == nil {
		t.Fatal("a path that names no file started a run")
	}

	if err := DropRunWorkspace(own); err != nil {
		t.Fatal(err)
	}

	if n := worktrees(t, ws); n != 1 {
		t.Errorf("the repository has %d worktrees, want only the checkout", n)
	}
	if _, err := os.Stat(own.Workspace); !os.IsNotExist(err) {
		t.Errorf("the folder of the run workspace is still there: %v", err)
	}
}

func TestARunWorkspaceWithARecordIsNotDropped(t *testing.T) {
	ws := homeRepo(t)
	own, err := open(t, ws).RunWorkspace(t.TempDir(), now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := own.Start("Customers can cancel an order.", false, now); err != nil {
		t.Fatal(err)
	}

	if err := DropRunWorkspace(own); err == nil {
		t.Fatal("a run workspace with the record of a run was dropped")
	}
	if err := DropRunWorkspace(open(t, ws)); err == nil {
		t.Fatal("the home workspace was dropped")
	}
	if n := worktrees(t, ws); n != 2 {
		t.Errorf("the repository has %d worktrees, want the checkout and the run workspace", n)
	}
}

func TestTheRequestOfTheRunIsWrittenInTheRunWorkspace(t *testing.T) {
	ws := homeRepo(t)
	factorytest.Write(t, ws, "intents/cancel.md", factorytest.Intent)
	home := open(t, ws)
	own, err := home.RunWorkspace(t.TempDir(), now)
	if err != nil {
		t.Fatal(err)
	}

	value, err := own.CarryIntent(home, "intents/cancel.md")
	if err != nil {
		t.Fatal(err)
	}
	run, err := own.StartIntent(value, false, now)
	if err != nil {
		t.Fatalf("the intent is a file of the run, and it kept the run from starting: %v", err)
	}

	if run.RequestFile != "intents/cancel.md" {
		t.Errorf("the request file is %q, want intents/cancel.md", run.RequestFile)
	}
	if got := content(t, filepath.Join(own.Workspace, "intents", "cancel.md")); got != factorytest.Intent {
		t.Error("the run workspace does not hold the intent")
	}
	if got := content(t, filepath.Join(ws, "intents", "cancel.md")); got != factorytest.Intent {
		t.Error("the home workspace lost its intent")
	}

	// A request that is a sentence is carried as it is.
	if value, err := own.CarryIntent(home, "Customers can cancel an order."); err != nil || value != "Customers can cancel an order." {
		t.Errorf("a sentence was carried as %q, %v", value, err)
	}
}

// released commits the change of a run workspace on the branch of its run,
// as the release action does.
func released(t *testing.T, own *Session, id string) {
	t.Helper()
	gitOut(t, own.Workspace, "switch", "--quiet", "-c", "factory/"+id)
	gitOut(t, own.Workspace, "add", "--all")
	gitOut(t, own.Workspace, "commit", "--quiet", "--message", "the change of run "+id)
}

func TestRemovingARunWorkspaceKeepsTheRecordAndTheBranch(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Install(t, ws, factorytest.WithSignOff)
	factorytest.Write(t, ws, ".gitignore", "apm_modules/\n.factory/\n")
	repository(t, ws)
	home := open(t, ws)
	own := ownOf(t, home, now)
	run := through(t, own, now)
	if _, err := own.Approve(Decision{Addr: review, By: "ana", At: now}); err != nil {
		t.Fatal(err)
	}
	released(t, own, run.ID)

	branch, err := RemoveRunWorkspace(ws, run.ID, false, now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}

	if branch != "factory/"+run.ID {
		t.Errorf("the branch that stays is %q, want factory/%s", branch, run.ID)
	}
	if _, err := os.Stat(own.Workspace); !os.IsNotExist(err) {
		t.Errorf("the folder of the run workspace is still there: %v", err)
	}
	if n := worktrees(t, ws); n != 1 {
		t.Errorf("the repository has %d worktrees, want only the checkout", n)
	}
	moved, err := journal.Load(ws, run.ID)
	if err != nil {
		t.Fatalf("the home workspace does not hold the record: %v", err)
	}
	if moved.WorkspaceRemoved == nil || !moved.WorkspaceRemoved.Equal(now.Add(time.Hour)) {
		t.Errorf("the record says the run workspace was removed at %v, want the time of the removal", moved.WorkspaceRemoved)
	}
	if !moved.UpdatedAt.Equal(run.UpdatedAt) {
		t.Errorf("the move changed when the record was last written: %v, was %v", moved.UpdatedAt, run.UpdatedAt)
	}
	if _, err := moved.ReadFile("summary.md"); err != nil {
		t.Errorf("the files of the record did not move with it: %v", err)
	}
	decided, err := Decisions(ws)
	if err != nil || len(decided) != 1 || decided[0].By != "ana" {
		t.Errorf("the decisions of the home workspace are %+v, %v; want the approval by ana", decided, err)
	}
	if commit := gitOut(t, ws, "rev-parse", "--verify", "factory/"+run.ID); commit == "" {
		t.Error("the branch of the run is gone")
	}
}

func TestARunWithoutARunWorkspaceHasNoneToRemove(t *testing.T) {
	ws := homeRepo(t)
	run := through(t, open(t, ws), now)

	_, err := RemoveRunWorkspace(ws, run.ID, false, now)

	var none *NoRunWorkspaceError
	if !errors.As(err, &none) {
		t.Fatalf("err %v, want a NoRunWorkspaceError", err)
	}
	if _, err := journal.Load(ws, run.ID); err != nil {
		t.Errorf("the record of the run: %v", err)
	}
}

func TestARunWorkspaceWithARunAtWorkIsNotRemoved(t *testing.T) {
	needsLocks(t)
	ws := homeRepo(t)
	own := ownOf(t, open(t, ws), now)
	run, _ := atWork(t, own)

	_, err := RemoveRunWorkspace(ws, run.ID, true, now)

	var busy *AtWorkError
	if !errors.As(err, &busy) || busy.Run != run.ID || !busy.Remove {
		t.Fatalf("err %v, want an AtWorkError for the removal that names %s", err, run.ID)
	}
	if _, err := os.Stat(own.Workspace); err != nil {
		t.Errorf("the run workspace of the run at work: %v", err)
	}
}

func TestARunWorkspaceWithAChangeThatIsNotCommittedIsKept(t *testing.T) {
	ws := homeRepo(t)
	own := ownOf(t, open(t, ws), now)
	run := through(t, own, now) // no release action: the change is not committed

	_, err := RemoveRunWorkspace(ws, run.ID, false, now)

	var kept *UnreleasedError
	if !errors.As(err, &kept) || len(kept.Changed) != 1 || kept.Changed[0] != "specs/b.md" {
		t.Fatalf("err %v, want an UnreleasedError that names specs/b.md", err)
	}
	if _, err := os.Stat(filepath.Join(own.Workspace, "specs", "b.md")); err != nil {
		t.Errorf("the change of the run: %v", err)
	}
	if _, err := journal.Load(own.Workspace, run.ID); err != nil {
		t.Errorf("the record is no longer in the run workspace: %v", err)
	}
}

func TestARunWorkspaceIsRemovedWithItsChangeWhenAsked(t *testing.T) {
	ws := homeRepo(t)
	own := ownOf(t, open(t, ws), now)
	run := through(t, own, now)

	branch, err := RemoveRunWorkspace(ws, run.ID, true, now)
	if err != nil {
		t.Fatal(err)
	}

	if branch != "" {
		t.Errorf("a branch %q is named, and the run made none", branch)
	}
	if _, err := os.Stat(own.Workspace); !os.IsNotExist(err) {
		t.Errorf("the folder of the run workspace is still there: %v", err)
	}
	if _, err := journal.Load(ws, run.ID); err != nil {
		t.Errorf("the home workspace does not hold the record: %v", err)
	}
	if _, err := RemoveRunWorkspace(ws, run.ID, true, now); err == nil {
		t.Error("a run workspace was removed twice")
	}
}

func TestARunWhoseRunWorkspaceWasRemovedCannotBeContinued(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Install(t, ws, factorytest.WithSignOff)
	factorytest.Write(t, ws, ".gitignore", "apm_modules/\n.factory/\n")
	repository(t, ws)
	home := open(t, ws)
	waiting := through(t, ownOf(t, home, now), now)
	if _, err := RemoveRunWorkspace(ws, waiting.ID, true, now); err != nil {
		t.Fatal(err)
	}
	moved, err := LoadRun(ws, waiting.ID)
	if err != nil {
		t.Fatal(err)
	}

	if err := Continuable(moved); err == nil || !strings.Contains(err.Error(), "files") {
		t.Errorf("Continuable = %v, want an error that says the files of the run are gone", err)
	}
	worker := &factorytest.Agent{}
	r, err := home.Runner(engine(worker), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Run(context.Background(), moved, runner.Options{}); err == nil {
		t.Error("the runner continued a run whose files are gone")
	}
	if worker.Sessions() != 0 {
		t.Errorf("%d session(s) started", worker.Sessions())
	}
}
