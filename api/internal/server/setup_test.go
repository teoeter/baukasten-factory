package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/api/internal/fixture"
	"github.com/teoeter/baukasten-factory/api/internal/packages"
	"github.com/teoeter/baukasten-factory/api/internal/view"
)

// shelf serves the workspace base of the shelf, which the operator named,
// and the empty folder todo beside it, which a person opened. It gives the
// paths of both below /api/v1, and the folder todo. The person of a commit
// is named for git, because a repository that the set up makes has no
// settings.
func shelf(t *testing.T) (ts *httptest.Server, site *Site, base, todo, folder string) {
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
	root := fixture.Shelf(t)
	folder = filepath.Join(root, "todo")
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	ts, site, _ = lobby(t, root, filepath.Join(root, "base"))
	var opened view.Place
	if res := post(t, ts, "/api/v1/workspaces", "ana", opening(folder), &opened); res.StatusCode != http.StatusCreated {
		t.Fatalf("opening the empty folder: status %d", res.StatusCode)
	}
	homes := site.List()
	return ts, site, "/api/v1/workspaces/" + homes[0].ID(), "/api/v1/workspaces/" + opened.ID, folder
}

// like is the body of a set up that takes the packages of a workspace.
func like(id string) string {
	raw, _ := json.Marshal(map[string]string{"like": id})
	return string(raw)
}

// entries lists what a folder holds, by name.
func entries(t *testing.T, dir string) []string {
	t.Helper()
	list, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range list {
		names = append(names, entry.Name())
	}
	return names
}

func TestTheSetUpSaysWhatAWorkspaceLacksAndWhatItCanTake(t *testing.T) {
	ts, site, base, todo, _ := shelf(t)

	var got view.Setup
	if res := get(t, ts, todo+"/setup", &got); res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	if got.State != view.SetupEmpty || got.Repository || got.Manifest || len(got.Packages) != 0 || len(got.Errors) == 0 {
		t.Errorf("the empty folder has %+v, want the state empty with the errors of its factory", got)
	}
	home := site.List()[0]
	if len(got.Like) != 1 || got.Like[0].Workspace != home.ID() || got.Like[0].Name != "base" || got.Like[0].Path != home.Workspace.Dir || !slices.Equal(got.Like[0].Packages, []string{"line", "demo"}) {
		t.Errorf("the folder can take the packages of %+v, want those of base", got.Like)
	}

	var ready view.Setup
	get(t, ts, base+"/setup", &ready)
	if ready.State != view.SetupReady || !ready.Manifest || len(ready.Errors) != 0 || len(ready.Like) != 0 || !slices.Equal(ready.Packages, []string{"../packages/line", "../packages/demo"}) {
		t.Errorf("the workspace base has %+v, want it ready with its two packages", ready)
	}

	// Packages that are named and not installed.
	named := filepath.Join(filepath.Dir(home.Workspace.Dir), "named")
	if err := os.Mkdir(named, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(named, "apm.yml"), []byte("name: named\ndependencies:\n  apm:\n  - ../packages/line\n  mcp: []\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var opened view.Place
	post(t, ts, "/api/v1/workspaces", "ana", opening(named), &opened)
	var waits view.Setup
	get(t, ts, "/api/v1/workspaces/"+opened.ID+"/setup", &waits)
	if waits.State != view.SetupNotInstalled || len(waits.Like) != 0 || !slices.Equal(waits.Packages, []string{"../packages/line"}) {
		t.Errorf("a folder with apm.yml and no installed package has %+v", waits)
	}
}

func TestAPersonSetsUpAnEmptyWorkspaceLikeAnother(t *testing.T) {
	ts, site, _, todo, folder := shelf(t)

	var done packages.Changed
	res := post(t, ts, todo+"/setup", "ana", like(site.List()[0].ID()), &done)

	if res.StatusCode != http.StatusOK || !done.Valid || done.Commit == "" {
		t.Fatalf("status %d, %+v; want a valid factory and a commit", res.StatusCode, done)
	}
	var factory view.Factory
	get(t, ts, todo+"/factory", &factory)
	if !factory.Valid || len(factory.Steps) == 0 {
		t.Errorf("the factory of the folder is %+v, want it valid with its steps", factory)
	}
	var after view.Setup
	get(t, ts, todo+"/setup", &after)
	if after.State != view.SetupReady || !after.Repository || !slices.Equal(after.Packages, []string{"../packages/line", "../packages/demo"}) {
		t.Errorf("after the set up the folder has %+v", after)
	}
	cmd := exec.Command("git", "log", "--format=%s|%an")
	cmd.Dir = folder
	if out, err := cmd.Output(); err != nil || strings.TrimSpace(string(out)) != "Set up the factory|ana" {
		t.Errorf("the commits of the folder are %q, %v; want the one of the set up by the person", out, err)
	}
}

func TestNobodyNamedSetsUpNothing(t *testing.T) {
	ts, site, _, todo, folder := shelf(t)

	var got Error
	res := post(t, ts, todo+"/setup", "", like(site.List()[0].ID()), &got)

	if res.StatusCode != http.StatusUnauthorized || got.Kind != KindNoPerson {
		t.Errorf("status %d, %+v; want that nobody is named", res.StatusCode, got)
	}
	if names := entries(t, folder); len(names) != 0 {
		t.Errorf("the folder holds %v, want nothing", names)
	}
}

func TestTheSetUpTakesPackagesOnlyOfAServedWorkspace(t *testing.T) {
	ts, site, _, todo, folder := shelf(t)
	base := site.List()[0]

	for name, id := range map[string]string{
		"a workspace that is not served": "orders-00000000",
		"a path":                         base.Workspace.Dir,
		"the path of a package":          "../packages/line",
		"the workspace itself":           site.List()[1].ID(),
	} {
		var got Error
		res := post(t, ts, todo+"/setup", "ana", like(id), &got)
		if res.StatusCode != http.StatusNotFound || got.Kind != KindNotFound || !strings.Contains(got.Message, "serves no other workspace") {
			t.Errorf("%s: status %d, %+v; want that no such workspace is served", name, res.StatusCode, got)
		}
	}
	var got Error
	if res := post(t, ts, todo+"/setup", "ana", "{}", &got); res.StatusCode != http.StatusUnprocessableEntity || got.Kind != KindNotValid {
		t.Errorf("without a workspace to take packages of: status %d, %+v", res.StatusCode, got)
	}
	if names := entries(t, folder); len(names) != 0 {
		t.Errorf("the folder holds %v, want nothing", names)
	}
}

func TestAWorkspaceThatIsSetUpIsNotSetUpAgain(t *testing.T) {
	ts, site, base, _, _ := shelf(t)
	home := site.List()[0]
	started := 0
	home.Packages.Tool = func(context.Context, string, ...string) (string, error) {
		started++
		return "", nil
	}
	before := entries(t, home.Workspace.Dir)

	for _, body := range []string{"{}", like(site.List()[1].ID())} {
		var got Error
		res := post(t, ts, base+"/setup", "ana", body, &got)
		if res.StatusCode != http.StatusConflict || got.Kind != KindConflict || !strings.Contains(got.Message, "is set up") {
			t.Errorf("%s: status %d, %+v; want that the workspace is set up", body, res.StatusCode, got)
		}
	}
	if started != 0 {
		t.Errorf("the package manager was started %d times", started)
	}
	if after := entries(t, home.Workspace.Dir); !slices.Equal(after, before) {
		t.Errorf("the workspace holds %v, want %v as before", after, before)
	}
}
