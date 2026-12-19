package gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/internal/factorytest"
)

// gitIn runs git in dir and returns what it printed.
func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestASnapshotKeepsTheWorkingTreeAndLeavesIndexHeadAndBranchesAlone(t *testing.T) {
	ws, base := committed(t)
	factorytest.Write(t, ws, "specs/a.md", "# A2\n")
	gitIn(t, ws, "add", "specs/a.md")
	factorytest.Write(t, ws, "specs/c.md", "# C\n")
	factorytest.Write(t, ws, ".factory/runs/r1/run.json", "{}\n")
	staged := gitIn(t, ws, "diff", "--cached", "--name-only")
	branches := gitIn(t, ws, "for-each-ref", "refs/heads")

	commit, err := Snapshot(ws, base, "refs/factory/r1/T1/base")
	if err != nil {
		t.Fatal(err)
	}

	if got := gitIn(t, ws, "rev-parse", "refs/factory/r1/T1/base"); got != commit {
		t.Errorf("the ref points at %s, want the snapshot %s", got, commit)
	}
	if got := gitIn(t, ws, "rev-parse", commit+"^"); got != base {
		t.Errorf("the parent of the snapshot is %s, want %s", got, base)
	}
	if got := gitIn(t, ws, "ls-tree", "-r", "--name-only", commit); got != "specs/a.md\nspecs/b.md\nspecs/c.md" {
		t.Errorf("the snapshot holds:\n%s\nwant the three specs and nothing of .factory/", got)
	}
	if got := gitIn(t, ws, "show", commit+":specs/a.md"); got != "# A2" {
		t.Errorf("specs/a.md in the snapshot = %q, want the file as it is in the working tree", got)
	}
	if head(t, ws) != base || gitIn(t, ws, "diff", "--cached", "--name-only") != staged || gitIn(t, ws, "for-each-ref", "refs/heads") != branches {
		t.Error("the snapshot changed HEAD, the index or a branch")
	}
	if got := gitIn(t, ws, "status", "--porcelain", "--", "specs/c.md"); got != "?? specs/c.md" {
		t.Errorf("status of specs/c.md = %q, want it still untracked", got)
	}
}

func TestASnapshotWorksWhenGitIgnoresTheRunRecords(t *testing.T) {
	ws, base := committed(t)
	factorytest.Write(t, ws, ".gitignore", ".factory/\n")
	factorytest.Write(t, ws, ".factory/runs/r1/run.json", "{}\n")

	commit, err := Snapshot(ws, base, "refs/factory/r1/T1/base")
	if err != nil {
		t.Fatal(err)
	}

	if got := gitIn(t, ws, "ls-tree", "-r", "--name-only", commit); got != ".gitignore\nspecs/a.md\nspecs/b.md" {
		t.Errorf("the snapshot holds:\n%s\nwant .gitignore, the two specs and nothing of .factory/", got)
	}
}

func TestAFileAnEarlierTaskCreatedIsNoChangeOfTheNextTask(t *testing.T) {
	ws, base := committed(t)
	factorytest.Write(t, ws, "specs/c.md", "# C\n") // the first task creates it
	second, err := Snapshot(ws, base, "refs/factory/r1/T2/base")
	if err != nil {
		t.Fatal(err)
	}
	factorytest.Write(t, ws, "specs/d.md", "# D\n") // the second task creates one
	factorytest.Write(t, ws, "specs/a.md", "# A2\n")

	scope, err := LoadScope(ws, second)
	if err != nil {
		t.Fatal(err)
	}
	all := []string{"specs/a.md", "specs/b.md", "specs/c.md", "specs/d.md"}

	if got, want := scope.Touched(all), []string{"specs/a.md", "specs/d.md"}; !reflect.DeepEqual(got, want) {
		t.Errorf("the task touched %v, want %v", got, want)
	}
	if got := scope.Files(); !reflect.DeepEqual(got, []string{"specs/a.md", "specs/d.md"}) {
		t.Errorf("Files = %v", got)
	}
	change, err := LoadChange(ws, "", base)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := change.Touched(all), []string{"specs/a.md", "specs/c.md", "specs/d.md"}; !reflect.DeepEqual(got, want) {
		t.Errorf("the whole change touched %v, want %v as before", got, want)
	}
}

func TestChangedBetweenListsTheFilesThatDifferBetweenTwoSnapshots(t *testing.T) {
	ws, base := committed(t)
	first, err := Snapshot(ws, base, "refs/factory/r1/T1/base")
	if err != nil {
		t.Fatal(err)
	}
	factorytest.Write(t, ws, "specs/c.md", "# C\n")
	second, err := Snapshot(ws, first, "refs/factory/r1/T1/head")
	if err != nil {
		t.Fatal(err)
	}

	got, err := ChangedBetween(ws, first, second)
	if err != nil || !reflect.DeepEqual(got, []string{"specs/c.md"}) {
		t.Errorf("ChangedBetween = %v, %v; want specs/c.md", got, err)
	}
	same, err := ChangedBetween(ws, second, second)
	if err != nil || same == nil || len(same) != 0 {
		t.Errorf("ChangedBetween of a snapshot with itself = %#v, %v; want an empty list", same, err)
	}
}

func TestAScopeWithoutABaseTouchesNothing(t *testing.T) {
	scope, err := LoadScope(t.TempDir(), "")
	if err != nil || scope != nil {
		t.Fatalf("LoadScope = %v, %v; want no scope", scope, err)
	}

	got := scope.Touched([]string{"specs/a.md"})
	if got == nil || len(got) != 0 {
		t.Errorf("Touched = %#v, want an empty list", got)
	}
}

func TestAForceAddedIgnoredFileStaysInTheSnapshotAndItsChangeIsSeen(t *testing.T) {
	ws, _ := committed(t)
	factorytest.Write(t, ws, ".gitignore", "*.log\n")
	factorytest.Write(t, ws, "forced.log", "one\n")
	gitIn(t, ws, "add", ".gitignore")
	gitIn(t, ws, "add", "--force", "forced.log")
	gitIn(t, ws, "commit", "-m", "track an ignored file")
	tracked := head(t, ws)
	first, err := Snapshot(ws, tracked, "refs/factory/r1/T1/base")
	if err != nil {
		t.Fatal(err)
	}
	if got := gitIn(t, ws, "ls-tree", "-r", "--name-only", first); !strings.Contains(got, "forced.log") {
		t.Fatalf("the snapshot holds:\n%s\nwant forced.log in it", got)
	}
	if got, err := ChangedBetween(ws, tracked, first); err != nil || len(got) != 0 {
		t.Errorf("ChangedBetween the commit and its snapshot = %v, %v; want nothing", got, err)
	}

	factorytest.Write(t, ws, "forced.log", "two\n")

	scope, err := LoadScope(ws, first)
	if err != nil {
		t.Fatal(err)
	}
	if got := scope.Touched([]string{"forced.log", "specs/a.md"}); !reflect.DeepEqual(got, []string{"forced.log"}) {
		t.Errorf("the task touched %v, want forced.log", got)
	}
	second, err := Snapshot(ws, first, "refs/factory/r1/T1/head")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := ChangedBetween(ws, first, second); err != nil || !reflect.DeepEqual(got, []string{"forced.log"}) {
		t.Errorf("ChangedBetween = %v, %v; want forced.log", got, err)
	}
}

func TestASnapshotFromASubdirectoryHoldsTheWholeRepository(t *testing.T) {
	root := t.TempDir()
	gitIn(t, root, "init", "-q")
	factorytest.Write(t, root, "top.md", "# Top\n")
	factorytest.Write(t, root, "ws/specs/a.md", "# A\n")
	gitIn(t, root, "add", "top.md", "ws/specs/a.md")
	gitIn(t, root, "commit", "-q", "-m", "start")
	base := head(t, root)
	ws := filepath.Join(root, "ws")
	factorytest.Write(t, ws, "specs/a.md", "# A2\n")
	factorytest.Write(t, ws, ".factory/runs/r1/run.json", "{}\n")

	snap, err := Snapshot(ws, base, "refs/factory/r1/T1/base")
	if err != nil {
		t.Fatal(err)
	}

	if got := gitIn(t, root, "ls-tree", "-r", "--name-only", snap); got != "top.md\nws/specs/a.md" {
		t.Errorf("the snapshot holds:\n%s\nwant top.md and ws/specs/a.md, nothing of .factory/", got)
	}
	if got := gitIn(t, root, "show", snap+":ws/specs/a.md"); got != "# A2" {
		t.Errorf("ws/specs/a.md in the snapshot = %q, want the working tree file", got)
	}
	got, err := ChangedBetween(ws, base, snap)
	if err != nil || !reflect.DeepEqual(got, []string{"specs/a.md"}) {
		t.Errorf("ChangedBetween = %v, %v; want specs/a.md relative to the workspace", got, err)
	}
}

func TestASnapshotRefusesARefOutsideRefsFactory(t *testing.T) {
	ws, base := committed(t)
	branches := gitIn(t, ws, "for-each-ref", "refs/heads")

	for _, ref := range []string{"HEAD", "refs/heads/main", "refs/factoryx/a", ""} {
		if _, err := Snapshot(ws, base, ref); err == nil {
			t.Errorf("Snapshot accepted the ref %q, want an error", ref)
		}
	}

	if head(t, ws) != base || gitIn(t, ws, "for-each-ref", "refs/heads") != branches {
		t.Error("a refused snapshot moved HEAD or a branch")
	}
}

func TestASnapshotWorksWhenGitHasNoIdentity(t *testing.T) {
	ws, base := committed(t)
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("HOME", t.TempDir())
	// Without this, git makes up an identity from the user and the host
	// name, and the test passes whatever Snapshot does.
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "user.useConfigOnly")
	t.Setenv("GIT_CONFIG_VALUE_0", "true")
	t.Setenv("EMAIL", "")

	if _, err := Snapshot(ws, base, "refs/factory/r1/T1/base"); err != nil {
		t.Fatal(err)
	}
}

func TestASnapshotWorksInARepositoryWithoutACommit(t *testing.T) {
	ws := t.TempDir()
	gitIn(t, ws, "init", "-q")
	factorytest.Write(t, ws, "a.md", "# A\n")

	snap, err := Snapshot(ws, "", "refs/factory/r1/T1/base")
	if err != nil {
		t.Fatal(err)
	}
	if got := gitIn(t, ws, "ls-tree", "-r", "--name-only", snap); got != "a.md" {
		t.Errorf("the snapshot holds %q, want a.md", got)
	}
}
