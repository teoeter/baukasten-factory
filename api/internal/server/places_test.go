package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/api/internal/fixture"
	"github.com/teoeter/baukasten-factory/api/internal/person"
	"github.com/teoeter/baukasten-factory/api/internal/places"
	"github.com/teoeter/baukasten-factory/api/internal/view"
	"github.com/teoeter/baukasten-factory/core/journal"
)

// below gives the folder of a workspace of a test with its links followed,
// and the folder above it: the root of the file view of the test.
func below(t *testing.T, ws string) (dir, root string) {
	t.Helper()
	dir, err := places.Resolve(ws)
	if err != nil {
		t.Fatal(err)
	}
	return dir, filepath.Dir(dir)
}

// lobby serves the workspaces that are named, and opens more below root. A
// folder that a person opens gets a server as serve builds it. stopped
// lists the folders whose work was ended.
func lobby(t *testing.T, root string, named ...string) (ts *httptest.Server, s *Site, stopped *[]string) {
	t.Helper()
	stopped = &[]string{}
	s = &Site{
		Places: places.New(root, "", filepath.Join(t.TempDir(), "workspaces.json")),
		Person: person.Resolver{Header: "X-Forwarded-User"},
	}
	s.Open = func(dir string) (*Server, error) {
		home := serverOf(serve(t, dir))
		home.Stop = func() { *stopped = append(*stopped, dir) }
		return home, nil
	}
	for _, ws := range named {
		home := serverOf(serve(t, ws))
		home.Named = true
		s.Homes = append(s.Homes, home)
	}
	ts = httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	return ts, s, stopped
}

func listed(t *testing.T, ts *httptest.Server) []view.Place {
	t.Helper()
	var got listedWorkspaces
	if res := get(t, ts, "/api/v1/workspaces", &got); res.StatusCode != http.StatusOK {
		t.Fatalf("GET /workspaces: status %d", res.StatusCode)
	}
	return got.Workspaces
}

func opening(dir string) string {
	raw, _ := json.Marshal(map[string]string{"path": dir})
	return string(raw)
}

func TestAPersonOpensAFolderAsAWorkspaceInTheFileView(t *testing.T) {
	ws, root := below(t, fixture.Workspace(t))
	if err := os.WriteFile(filepath.Join(root, "notes.txt"), []byte("a file\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ts, site, _ := lobby(t, root)

	// With no workspace the web API answers the list, the person and the
	// file view, and nothing of a workspace.
	if got := listed(t, ts); len(got) != 0 {
		t.Fatalf("before a folder is opened the list is %+v", got)
	}
	var who person.Person
	if res := get(t, ts, "/api/v1/me", &who); res.StatusCode != http.StatusOK || who.Name != "ana" {
		t.Errorf("GET /me without a workspace: status %d, %+v", res.StatusCode, who)
	}
	var none Error
	if res := get(t, ts, "/api/v1/runs", &none); res.StatusCode != http.StatusNotFound || none.Kind != KindNotFound || !strings.Contains(none.Message, "no workspace yet") {
		t.Errorf("GET /runs without a workspace: status %d, %+v", res.StatusCode, none)
	}

	// The file view names the folders of the root and no file.
	var folders places.Listing
	if res := get(t, ts, "/api/v1/folders?path="+root, &folders); res.StatusCode != http.StatusOK {
		t.Fatalf("GET /folders: status %d", res.StatusCode)
	}
	found := false
	for _, f := range folders.Folders {
		if f.Name == "notes.txt" {
			t.Errorf("the file view lists the file %s", f.Name)
		}
		if f.Path == ws {
			found = true
			if f.Workspace != "" {
				t.Errorf("%s is marked as the workspace %s before it is opened", f.Name, f.Workspace)
			}
		}
	}
	if !found || folders.Path != root || folders.Parent != "" {
		t.Fatalf("the file view of the root: %+v", folders)
	}

	// A person opens the folder.
	var opened view.Place
	res := post(t, ts, "/api/v1/workspaces", "ana", opening(ws), &opened)
	if res.StatusCode != http.StatusCreated || opened.ID == "" || opened.Path != ws || opened.Name != filepath.Base(ws) || opened.Named {
		t.Fatalf("status %d, %+v; want the folder as a workspace that no operator named", res.StatusCode, opened)
	}

	// The web API serves it: in the list, under its id, and as the
	// workspace that a path without an id means.
	got := listed(t, ts)
	if len(got) != 1 || got[0].ID != opened.ID || !got[0].Current {
		t.Fatalf("the list is %+v, want the opened workspace as the first", got)
	}
	var plain, named struct {
		Runs []view.RunSummary `json:"runs"`
	}
	get(t, ts, "/api/v1/runs", &plain)
	get(t, ts, "/api/v1/workspaces/"+opened.ID+"/runs", &named)
	if len(plain.Runs) == 0 || len(plain.Runs) != len(named.Runs) {
		t.Errorf("%d runs without an id and %d with it, want the runs of the opened workspace both times", len(plain.Runs), len(named.Runs))
	}
	// The file view marks the folder as served, and the list is kept.
	get(t, ts, "/api/v1/folders?path="+root, &folders)
	for _, f := range folders.Folders {
		if f.Path == ws && f.Workspace != opened.ID {
			t.Errorf("the file view marks %s as the workspace %q, want %q", f.Name, f.Workspace, opened.ID)
		}
	}
	if kept := site.Places.Kept(); len(kept) != 1 || kept[0] != ws {
		t.Errorf("kept %v, want the opened folder", kept)
	}
}

func TestTheWebAPIRefusesAFolderOutsideTheRoot(t *testing.T) {
	ws, root := below(t, fixture.Empty(t))
	ts, _, _ := lobby(t, ws)

	var got Error
	if res := get(t, ts, "/api/v1/folders?path="+root, &got); res.StatusCode != http.StatusForbidden || got.Kind != KindForbidden || !strings.Contains(got.Message, "--browse") {
		t.Errorf("GET /folders above the root: status %d, %+v", res.StatusCode, got)
	}
	if res := post(t, ts, "/api/v1/workspaces", "ana", opening(root), &got); res.StatusCode != http.StatusForbidden || got.Kind != KindForbidden {
		t.Errorf("POST /workspaces above the root: status %d, %+v", res.StatusCode, got)
	}
	if res := post(t, ts, "/api/v1/workspaces", "ana", opening(filepath.Join(ws, "nothing")), &got); res.StatusCode != http.StatusNotFound || got.Kind != KindNotFound {
		t.Errorf("POST /workspaces with a folder that is not there: status %d, %+v", res.StatusCode, got)
	}
	if n := len(listed(t, ts)); n != 0 {
		t.Errorf("%d workspaces are served, want none", n)
	}

	// Without a root the file view is off.
	off, _, _ := lobby(t, "")
	if res := get(t, off, "/api/v1/folders", &got); res.StatusCode != http.StatusConflict || got.Kind != KindConflict || !strings.Contains(got.Message, "--browse") {
		t.Errorf("GET /folders without a root: status %d, %+v", res.StatusCode, got)
	}
	if res := post(t, off, "/api/v1/workspaces", "ana", opening(ws), &got); res.StatusCode != http.StatusConflict {
		t.Errorf("POST /workspaces without a root: status %d, %+v", res.StatusCode, got)
	}
}

func TestOpeningAServedFolderGivesTheSameWorkspace(t *testing.T) {
	first := fixture.Empty(t)
	ws, root := below(t, fixture.Empty(t))
	// The operator named the first by a path whose links are not followed.
	ts, _, _ := lobby(t, root, first)

	var one, again, named view.Place
	if res := post(t, ts, "/api/v1/workspaces", "ana", opening(ws), &one); res.StatusCode != http.StatusCreated {
		t.Fatalf("the first time: status %d", res.StatusCode)
	}
	if res := post(t, ts, "/api/v1/workspaces", "ana", opening(ws), &again); res.StatusCode != http.StatusOK || again.ID != one.ID {
		t.Errorf("the second time: status %d, %+v; want the workspace %s", res.StatusCode, again, one.ID)
	}
	resolved, _ := below(t, first)
	if res := post(t, ts, "/api/v1/workspaces", "ana", opening(resolved), &named); res.StatusCode != http.StatusOK || !named.Named {
		t.Errorf("the folder that the operator named: status %d, %+v; want its workspace", res.StatusCode, named)
	}
	if n := len(listed(t, ts)); n != 2 {
		t.Errorf("%d workspaces are served, want two", n)
	}
}

func TestNobodyNamedOpensNoWorkspace(t *testing.T) {
	ws, root := below(t, fixture.Empty(t))
	ts, _, _ := lobby(t, root)

	var got Error
	res := post(t, ts, "/api/v1/workspaces", "", opening(ws), &got)

	if res.StatusCode != http.StatusUnauthorized || got.Kind != KindNoPerson {
		t.Errorf("status %d, %+v; want that nobody is named", res.StatusCode, got)
	}
	if n := len(listed(t, ts)); n != 0 {
		t.Errorf("%d workspaces are served, want none", n)
	}
}

func TestAFolderWithoutAFactoryIsServedAsNotValid(t *testing.T) {
	_, root := below(t, fixture.Empty(t))
	plain := filepath.Join(root, "plain")
	if err := os.Mkdir(plain, 0o755); err != nil {
		t.Fatal(err)
	}
	ts, _, _ := lobby(t, root)

	var opened view.Place
	if res := post(t, ts, "/api/v1/workspaces", "ana", opening(plain), &opened); res.StatusCode != http.StatusCreated {
		t.Fatalf("status %d", res.StatusCode)
	}
	var factory view.Factory
	get(t, ts, "/api/v1/workspaces/"+opened.ID+"/factory", &factory)

	if factory.Valid || len(factory.Errors) == 0 {
		t.Errorf("the factory of a folder without one is %+v, want it not valid, with its errors", factory)
	}
}

func TestClosingAWorkspaceStopsServingItAndRemovesNoFile(t *testing.T) {
	ws, root := below(t, fixture.Workspace(t))
	ts, site, stopped := lobby(t, root)
	var opened view.Place
	post(t, ts, "/api/v1/workspaces", "ana", opening(ws), &opened)

	// Nobody named closes nothing.
	if res := send(t, ts, "DELETE", "/api/v1/workspaces/"+opened.ID, "", "", nil); res.StatusCode != http.StatusUnauthorized {
		t.Errorf("without a person: status %d", res.StatusCode)
	}
	var closed struct {
		ID string `json:"id"`
	}
	res := send(t, ts, "DELETE", "/api/v1/workspaces/"+opened.ID, "ana", "", &closed)

	if res.StatusCode != http.StatusOK || closed.ID != opened.ID {
		t.Fatalf("status %d, %+v", res.StatusCode, closed)
	}
	if got := listed(t, ts); len(got) != 0 {
		t.Errorf("the list is %+v, want no workspace", got)
	}
	if res := get(t, ts, "/api/v1/workspaces/"+opened.ID+"/runs", nil); res.StatusCode != http.StatusNotFound {
		t.Errorf("the id of the closed workspace: status %d, want not found", res.StatusCode)
	}
	if res := send(t, ts, "DELETE", "/api/v1/workspaces/"+opened.ID, "ana", "", nil); res.StatusCode != http.StatusNotFound {
		t.Errorf("closing it again: status %d, want not found", res.StatusCode)
	}
	if _, err := journal.Load(ws, fixture.RunID); err != nil {
		t.Errorf("the record of a run of the closed workspace is gone: %v", err)
	}
	if _, err := os.Stat(filepath.Join(ws, "runner.yaml")); err != nil {
		t.Errorf("a file of the closed workspace is gone: %v", err)
	}
	if len(*stopped) != 1 || (*stopped)[0] != ws {
		t.Errorf("the work that was ended: %v, want that of the closed workspace", *stopped)
	}
	if kept := site.Places.Kept(); len(kept) != 0 {
		t.Errorf("kept %v, want nothing", kept)
	}
}

func TestAWorkspaceWithARunAtWorkIsNotClosed(t *testing.T) {
	ws, root := below(t, fixture.Workspace(t))
	ts, _, stopped := lobby(t, root)
	var opened view.Place
	post(t, ts, "/api/v1/workspaces", "ana", opening(ws), &opened)
	// A program holds the run, as the runner of a run does.
	lock, err := journal.Acquire(ws, fixture.RunID)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(lock.Release)

	var got Error
	res := send(t, ts, "DELETE", "/api/v1/workspaces/"+opened.ID, "ana", "", &got)

	if res.StatusCode != http.StatusConflict || got.Kind != KindConflict || !strings.Contains(got.Message, "at work") {
		t.Errorf("status %d, %+v; want a conflict that names the run at work", res.StatusCode, got)
	}
	if n := len(listed(t, ts)); n != 1 || len(*stopped) != 0 {
		t.Errorf("%d workspaces are served and %v was ended, want the workspace still served", n, *stopped)
	}
}

func TestAWorkspaceThatTheOperatorNamedIsNotClosed(t *testing.T) {
	ws, root := below(t, fixture.Empty(t))
	ts, site, _ := lobby(t, root, ws)

	var got Error
	res := send(t, ts, "DELETE", "/api/v1/workspaces/"+site.Homes[0].ID(), "ana", "", &got)

	if res.StatusCode != http.StatusConflict || got.Kind != KindConflict || !strings.Contains(got.Message, "operator") {
		t.Errorf("status %d, %+v; want a conflict that names the operator", res.StatusCode, got)
	}
	if got := listed(t, ts); len(got) != 1 || !got[0].Named {
		t.Errorf("the list is %+v, want the named workspace", got)
	}
}

// TestTheExamplesOfTheWorkspacesHaveTheFormOfTheAnswers keeps two examples
// true that no request of a test can give: their answers name folders of
// the machine. Each example must be exactly a value of the type that the
// server answers with.
func TestAPersonMakesAFolderInTheFileView(t *testing.T) {
	ws, root := below(t, fixture.Empty(t))
	ts, _, _ := lobby(t, root)
	naming := func(in, name string) string {
		raw, _ := json.Marshal(map[string]string{"path": in, "name": name})
		return string(raw)
	}

	var made places.Folder
	res := post(t, ts, "/api/v1/folders", "ana", naming(root, "todo"), &made)
	want := filepath.Join(root, "todo")
	if res.StatusCode != http.StatusCreated || made.Name != "todo" || made.Path != want {
		t.Fatalf("status %d, %+v; want the folder %s made", res.StatusCode, made, want)
	}
	if info, err := os.Stat(want); err != nil || !info.IsDir() {
		t.Fatalf("the folder is not there: %v", err)
	}
	var listing places.Listing
	get(t, ts, "/api/v1/folders?path="+root, &listing)
	found := false
	for _, f := range listing.Folders {
		found = found || f.Path == want
	}
	if !found {
		t.Errorf("the file view does not list the new folder: %+v", listing.Folders)
	}

	var got Error
	if res := post(t, ts, "/api/v1/folders", "", naming(root, "nobody"), &got); res.StatusCode != http.StatusUnauthorized || got.Kind != KindNoPerson {
		t.Errorf("without a person: status %d, %+v", res.StatusCode, got)
	}
	if res := post(t, ts, "/api/v1/folders", "ana", naming(filepath.Dir(root), "outside"), &got); res.StatusCode != http.StatusForbidden {
		t.Errorf("outside the root: status %d, %+v", res.StatusCode, got)
	}
	if res := post(t, ts, "/api/v1/folders", "ana", naming(root, "a/b"), &got); res.StatusCode != http.StatusUnprocessableEntity || got.Kind != KindNotValid {
		t.Errorf("a name with a path: status %d, %+v", res.StatusCode, got)
	}
	if res := post(t, ts, "/api/v1/folders", "ana", naming(root, filepath.Base(ws)), &got); res.StatusCode != http.StatusConflict {
		t.Errorf("a name that is taken: status %d, %+v", res.StatusCode, got)
	}
	for _, path := range []string{filepath.Join(root, "nobody"), filepath.Join(filepath.Dir(root), "outside"), filepath.Join(root, "a")} {
		if _, err := os.Stat(path); err == nil {
			t.Errorf("%s was made although the request was refused", path)
		}
	}
}

func TestTheExamplesOfTheWorkspacesHaveTheFormOfTheAnswers(t *testing.T) {
	for name, into := range map[string]any{
		"workspaces.json": &listedWorkspaces{},
		"folders.json":    &places.Listing{},
		"setup.json":      &view.Setup{},
	} {
		raw, err := os.ReadFile(filepath.Join("..", "..", "testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		strict := json.NewDecoder(bytes.NewReader(raw))
		strict.DisallowUnknownFields()
		if err := strict.Decode(into); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		again, err := json.Marshal(into)
		if err != nil {
			t.Fatal(err)
		}
		var want, got any
		_ = json.Unmarshal(raw, &want)
		_ = json.Unmarshal(again, &got)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s is not what the server answers with: a field is missing in it.\nthe server gives: %s", name, again)
		}
	}
}
