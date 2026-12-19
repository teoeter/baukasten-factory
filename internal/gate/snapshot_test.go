package gate

import (
	"os/exec"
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
