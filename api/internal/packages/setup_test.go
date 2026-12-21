package packages_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/api/internal/fixture"
	"github.com/teoeter/baukasten-factory/api/internal/packages"
	"github.com/teoeter/baukasten-factory/core/ops"
)

// identity names the person of a commit for git, without the settings of
// the user of the machine: a repository that the set up makes has none.
func identity(t *testing.T) {
	t.Helper()
	for name, value := range map[string]string{
		"GIT_CONFIG_GLOBAL":   os.DevNull,
		"GIT_CONFIG_NOSYSTEM": "1",
		"GIT_AUTHOR_NAME":     "service",
		"GIT_AUTHOR_EMAIL":    "service@example.com",
		"GIT_COMMITTER_NAME":  "service",
		"GIT_COMMITTER_EMAIL": "service@example.com",
	} {
		t.Setenv(name, value)
	}
}

// fresh gives an empty folder beside the workspace base of the shelf, and
// the packages of base as that folder names them.
func fresh(t *testing.T) (ws string, refs []string, apm *fixture.Apm) {
	t.Helper()
	identity(t)
	root := fixture.Shelf(t)
	ws = filepath.Join(root, "new")
	if err := os.Mkdir(ws, 0o755); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(root, "base")
	return ws, packages.Like(base, ws, ops.SetupOf(base).Named), fixture.NewApm()
}

func TestSetUpMakesAFactoryInAnEmptyFolder(t *testing.T) {
	ws, refs, apm := fresh(t)
	if !slices.Equal(refs, []string{"../packages/line", "../packages/demo"}) {
		t.Fatalf("the packages of base are %v for the new folder", refs)
	}
	d := packages.Desk{Workspace: ws, Tool: apm.Run}
	done, err := d.SetUp(ctx, "ana", refs)
	if err != nil {
		t.Fatal(err)
	}
	if !done.Valid || len(done.Errors) != 0 {
		t.Fatalf("the factory is not valid after the set up: %v", done.Errors)
	}
	if !apm.Called("init") {
		t.Error("the package manager did not write apm.yml")
	}
	has := ops.SetupOf(ws)
	if !has.Repository || !has.Manifest || !has.Installed || !slices.Equal(has.Named, refs) {
		t.Errorf("the workspace has %+v after the set up", has)
	}
	if done.Commit == "" || git(t, ws, "rev-parse", "HEAD") != done.Commit {
		t.Fatalf("the set up made the commit %q", done.Commit)
	}
	for _, file := range []string{"apm.yml", "apm.lock.yaml", ".gitignore"} {
		if !slices.Contains(done.Files, file) {
			t.Errorf("the commit holds %v, want %s in it", done.Files, file)
		}
	}
	message := git(t, ws, "log", "-1", "--format=%s%n%an")
	if message != "Set up the factory\nana" {
		t.Errorf("the commit is %q, want the subject of the set up and the person as its author", message)
	}
	if status := git(t, ws, "status", "--porcelain"); status != "" {
		t.Errorf("after the set up version control still lists:\n%s", status)
	}
}

func TestSetUpInstallsWhatTheWorkspaceNames(t *testing.T) {
	ws, refs, apm := fresh(t)
	manifest := "name: new\nversion: 1.0.0\ndependencies:\n  apm:\n  - " + strings.Join(refs, "\n  - ") + "\n  mcp: []\n"
	if err := os.WriteFile(filepath.Join(ws, "apm.yml"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	// The test checks what the package manager is started with. The
	// stand-in copies nothing for a plain install of these paths.
	d := packages.Desk{Workspace: ws, Tool: apm.Run}
	done, err := d.SetUp(ctx, "ana", nil)
	if err != nil {
		t.Fatal(err)
	}
	if apm.Called("init") {
		t.Error("the package manager wrote a new apm.yml over the one of the workspace")
	}
	if last := apm.Calls[len(apm.Calls)-1]; !slices.Equal(last, []string{"install"}) {
		t.Errorf("the package manager was started with %v, want install alone", last)
	}
	if raw, _ := os.ReadFile(filepath.Join(ws, "apm.yml")); string(raw) != manifest {
		t.Errorf("apm.yml changed:\n%s", raw)
	}
	if done.Commit == "" {
		t.Error("the set up made no commit")
	}
}

func TestSetUpReportsAFactoryThatIsNotValid(t *testing.T) {
	ws, refs, apm := fresh(t)
	// Without the package line no package ships a factory definition.
	d := packages.Desk{Workspace: ws, Tool: apm.Run}
	done, err := d.SetUp(ctx, "ana", refs[1:])
	if err != nil {
		t.Fatal(err)
	}
	if done.Valid || len(done.Errors) == 0 {
		t.Fatalf("the answer is %+v, want a factory that is not valid with its errors", done)
	}
	if done.Commit == "" {
		t.Error("the set up of a factory that is not valid made no commit")
	}
}

func TestASetUpThatThePackageManagerFailsAtSaysWhatItSaid(t *testing.T) {
	ws, _, apm := fresh(t)
	d := packages.Desk{Workspace: ws, Tool: apm.Run}
	_, err := d.SetUp(ctx, "ana", []string{"../packages/nothing"})
	var tool *packages.ToolError
	if !errors.As(err, &tool) || !strings.Contains(tool.Message, "apm install ../packages/nothing") || !strings.Contains(tool.Message, "path does not exist") {
		t.Fatalf("the error is %v, want the command and what the package manager said", err)
	}
	if out, _ := gitOut(ws, "log", "--oneline"); strings.TrimSpace(out) != "" {
		t.Errorf("a commit was made although the package manager failed:\n%s", out)
	}

	var notValid *packages.NotValidError
	if _, err := d.SetUp(ctx, "ana", []string{"--force"}); !errors.As(err, &notValid) {
		t.Errorf("a package that is an option gives %v, want it refused", err)
	}
}

func TestLikeGivesThePackagesOfAWorkspaceAsPathsFromAnother(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	from, to := filepath.Join(root, "work", "orders"), filepath.Join(root, "new", "deep", "todo")
	for _, dir := range []string{from, to} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	named := []string{
		"../../packages/go-factory",
		"./team-skills",
		"owner/repo#v1",
		"--force",
		filepath.ToSlash(filepath.Join(root, "packages", "tasks")),
		"../sibling",
	}
	got := packages.Like(from, to, named)
	want := []string{
		"../../../packages/go-factory",
		"owner/repo#v1",
		"../../../packages/tasks",
		"../../../work/sibling",
	}
	if !slices.Equal(got, want) {
		t.Errorf("the packages are\n%v, want\n%v", got, want)
	}
	if got := packages.Like(from, filepath.Join(root, "work"), []string{"../inner/pack"}); !slices.Equal(got, []string{"./inner/pack"}) {
		t.Errorf("a package below the other workspace is named %v, want ./inner/pack", got)
	}
	if packages.Title("../../packages/go-factory") != "go-factory" || packages.Title("owner/repo#v1") != "owner/repo#v1" {
		t.Error("the short name of a package is wrong")
	}
}
