package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/api/internal/fixture"
	"github.com/teoeter/baukasten-factory/api/internal/runs"
	"github.com/teoeter/baukasten-factory/api/internal/view"
	"github.com/teoeter/baukasten-factory/core/factorytest"
	"github.com/teoeter/baukasten-factory/core/journal"
)

// site serves several workspaces at one address, the first as the one that
// a path without a workspace means.
func site(t *testing.T, workspaces ...string) (*httptest.Server, []*Server) {
	t.Helper()
	var homes []*Server
	for _, ws := range workspaces {
		homes = append(homes, serverOf(serve(t, ws)))
	}
	ts := httptest.NewServer((&Site{Homes: homes}).Handler())
	t.Cleanup(ts.Close)
	return ts, homes
}

type listedWorkspaces struct {
	Workspaces []view.Place `json:"workspaces"`
}

func TestTheWorkspacesThatTheOperatorNamedAreListed(t *testing.T) {
	first, second := fixture.Workspace(t), fixture.Empty(t)
	ts, homes := site(t, first, second)

	var got listedWorkspaces
	if res := get(t, ts, "/api/v1/workspaces", &got); res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}

	if len(got.Workspaces) != 2 {
		t.Fatalf("%d workspaces listed, want the two that the operator named: %+v", len(got.Workspaces), got.Workspaces)
	}
	one, two := got.Workspaces[0], got.Workspaces[1]
	if one.ID != homes[0].ID() || one.Name != filepath.Base(first) || !one.Current || one.MaxRuns != 1 {
		t.Errorf("the first is %+v, want the first workspace, as the one of this path, with the limit one", one)
	}
	if two.ID != homes[1].ID() || two.Current || one.ID == two.ID {
		t.Errorf("the second is %+v, want the second workspace under an id of its own", two)
	}

	// The same list below the second workspace says which one it is.
	var below listedWorkspaces
	get(t, ts, "/api/v1/workspaces/"+two.ID+"/workspaces", &below)
	if len(below.Workspaces) != 2 || below.Workspaces[0].Current || !below.Workspaces[1].Current {
		t.Errorf("below the second workspace: %+v", below.Workspaces)
	}

	// Each workspace has its own runs.
	var inFirst, inSecond struct {
		Runs []view.RunSummary `json:"runs"`
	}
	get(t, ts, "/api/v1/workspaces/"+one.ID+"/runs", &inFirst)
	get(t, ts, "/api/v1/workspaces/"+two.ID+"/runs", &inSecond)
	if len(inFirst.Runs) == 0 || len(inSecond.Runs) != 0 {
		t.Errorf("%d runs in the first and %d in the second, want the runs of each workspace only", len(inFirst.Runs), len(inSecond.Runs))
	}
}

func TestARequestWithoutAWorkspaceMeansTheFirst(t *testing.T) {
	first := fixture.Workspace(t)
	ts, homes := site(t, first, fixture.Empty(t))

	var plain, named struct {
		Runs []view.RunSummary `json:"runs"`
	}
	get(t, ts, "/api/v1/runs", &plain)
	get(t, ts, "/api/v1/workspaces/"+homes[0].ID()+"/runs", &named)

	if len(plain.Runs) == 0 || len(plain.Runs) != len(named.Runs) || plain.Runs[0].ID != named.Runs[0].ID {
		t.Errorf("without a workspace: %d runs, with the first: %d; want the same runs", len(plain.Runs), len(named.Runs))
	}
}

func TestAWorkspaceThatIsNotServedIsNotFound(t *testing.T) {
	ts, _ := site(t, fixture.Workspace(t))

	var got Error
	res := get(t, ts, "/api/v1/workspaces/other-12345678/runs", &got)

	if res.StatusCode != http.StatusNotFound || got.Kind != KindNotFound || !strings.Contains(got.Message, "other-12345678") {
		t.Errorf("status %d, %+v; want not found, with the id of the workspace", res.StatusCode, got)
	}
	// A path of the folder is no id.
	if res := get(t, ts, "/api/v1/workspaces/..%2F..%2Fetc/runs", nil); res.StatusCode != http.StatusNotFound {
		t.Errorf("a path as the id of a workspace: status %d, want not found", res.StatusCode)
	}
}

// homeRepository is a workspace under version control, as a project has
// it: git ignores the installed packages and the run store.
func homeRepository(t *testing.T, runner string) string {
	t.Helper()
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Write(t, ws, ".gitignore", "apm_modules/\n.factory/\n")
	if runner != "" {
		factorytest.Write(t, ws, "runner.yaml", runner)
	}
	factorytest.Commit(t, ws)
	for _, args := range [][]string{{"config", "user.name", "test"}, {"config", "user.email", "test@example.com"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = ws
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return ws
}

// holding waits until n sessions of the agent wait.
func atWorkIn(t *testing.T, ts *httptest.Server, want int) []view.RunSummary {
	t.Helper()
	var got struct {
		Runs []view.RunSummary `json:"runs"`
	}
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		get(t, ts, "/api/v1/runs", &got)
		n := 0
		for _, run := range got.Runs {
			if run.AtWork {
				n++
			}
		}
		if n == want {
			return got.Runs
		}
	}
	t.Fatalf("%d runs at work were expected: %+v", want, got.Runs)
	return nil
}

const twoRuns = "apiVersion: factory-runner/v1alpha1\nkind: Runner\nmax_runs: 2\n"

func TestTwoRunsOfTheWebAPIWorkAtOnceInRunWorkspaces(t *testing.T) {
	ws := homeRepository(t, twoRuns)
	ts, manager, worker := serveRuns(t, ws)
	manager.RunsFolder = t.TempDir()
	worker.Hold = make(chan struct{})

	var first, second Started
	if res := post(t, ts, "/api/v1/runs", "ana", `{"request":"Customers can cancel an order.","run_workspace":true}`, &first); res.StatusCode != http.StatusCreated {
		t.Fatalf("the first run: status %d", res.StatusCode)
	}
	if res := post(t, ts, "/api/v1/runs", "ben", `{"request":"Customers can change an order.","run_workspace":true}`, &second); res.StatusCode != http.StatusCreated {
		t.Fatalf("the second run: status %d", res.StatusCode)
	}

	listed := atWorkIn(t, ts, 2)
	for _, run := range listed {
		if !run.RunWorkspace || run.Interrupted {
			t.Errorf("run %s: run workspace %v, interrupted %v; want a run at work in a run workspace", run.ID, run.RunWorkspace, run.Interrupted)
		}
	}
	var refusedThird Error
	if res := post(t, ts, "/api/v1/runs", "ana", `{"request":"A third request.","run_workspace":true}`, &refusedThird); res.StatusCode != http.StatusConflict || !strings.Contains(refusedThird.Message, "2 runs are at work") {
		t.Errorf("a third run: status %d, %q; want a conflict that names the two runs at work", res.StatusCode, refusedThird.Message)
	}
	// A run in a run workspace does not hold back a change of the home
	// workspace, such as a change of its packages.
	if err := manager.Idle(func() error { return nil }); err != nil {
		t.Errorf("the home workspace is not idle beside runs in run workspaces: %v", err)
	}

	close(worker.Hold)
	manager.Wait()
	for _, id := range []string{first.ID, second.ID} {
		var run view.Run
		get(t, ts, "/api/v1/runs/"+id, &run)
		if run.Status != journal.Completed {
			t.Errorf("run %s is %s (%s), want completed", id, run.Status, run.Message)
		}
	}
	if records, _ := journal.All(ws); len(records) != 0 {
		t.Errorf("the home workspace holds %d record(s), want the records in the run workspaces", len(records))
	}
}

func TestTheLimitOfTheRunsAtOnceIsAConflict(t *testing.T) {
	ws := homeRepository(t, "")
	ts, manager, worker := serveRuns(t, ws)
	manager.RunsFolder = t.TempDir()
	worker.Hold = make(chan struct{})
	defer func() {
		close(worker.Hold)
		manager.Wait()
	}()
	if res := post(t, ts, "/api/v1/runs", "ana", `{"request":"Customers can cancel an order.","run_workspace":true}`, nil); res.StatusCode != http.StatusCreated {
		t.Fatalf("the first run: status %d", res.StatusCode)
	}
	atWorkIn(t, ts, 1)

	var got Error
	res := post(t, ts, "/api/v1/runs", "ana", `{"request":"Customers can change an order.","run_workspace":true}`, &got)

	if res.StatusCode != http.StatusConflict || got.Kind != KindConflict || !strings.Contains(got.Message, "1 run is at work") || !strings.Contains(got.Message, "limit of the runs at once is 1") {
		t.Errorf("status %d, %+v; want a conflict that names the run at work and the limit", res.StatusCode, got)
	}
	if entries, _ := os.ReadDir(manager.RunsFolder); len(entries) != 1 {
		t.Errorf("%d run workspaces, want only the one of the run at work", len(entries))
	}
	// A run in the home workspace itself is over the limit too.
	if res := post(t, ts, "/api/v1/runs", "ana", `{"request":"Customers can change an order."}`, &got); res.StatusCode != http.StatusConflict {
		t.Errorf("a run in the home workspace: status %d, want a conflict", res.StatusCode)
	}
}

func TestRemovingARunWorkspaceKeepsTheRunInTheList(t *testing.T) {
	ws := homeRepository(t, "")
	ts, manager, _ := serveRuns(t, ws)
	manager.RunsFolder = t.TempDir()
	var started Started
	if res := post(t, ts, "/api/v1/runs", "ana", `{"request":"Customers can cancel an order.","run_workspace":true}`, &started); res.StatusCode != http.StatusCreated {
		t.Fatalf("status %d", res.StatusCode)
	}
	manager.Wait()
	dir := filepath.Join(manager.RunsFolder, started.ID)

	// The run did not release: its change is not committed.
	var kept Error
	if res := send(t, ts, "DELETE", "/api/v1/runs/"+started.ID+"/workspace", "ana", "", &kept); res.StatusCode != http.StatusConflict || !strings.Contains(kept.Message, "specs/b.md") {
		t.Fatalf("status %d, %+v; want a conflict that names the file that is not committed", res.StatusCode, kept)
	}
	if res := send(t, ts, "DELETE", "/api/v1/runs/"+started.ID+"/workspace?discard=true", "", "", nil); res.StatusCode != http.StatusUnauthorized {
		t.Errorf("without a person: status %d, want 401", res.StatusCode)
	}

	var removed runs.Removed
	if res := send(t, ts, "DELETE", "/api/v1/runs/"+started.ID+"/workspace?discard=true", "ana", "", &removed); res.StatusCode != http.StatusOK || removed.ID != started.ID {
		t.Fatalf("status %d, %+v", res.StatusCode, removed)
	}

	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("the folder of the run workspace is still there: %v", err)
	}
	var listed struct {
		Runs []view.RunSummary `json:"runs"`
	}
	get(t, ts, "/api/v1/runs", &listed)
	if len(listed.Runs) != 1 || listed.Runs[0].ID != started.ID || listed.Runs[0].RunWorkspace {
		t.Errorf("runs = %+v, want the run still listed, without a run workspace", listed.Runs)
	}
	var again Error
	if res := post(t, ts, "/api/v1/runs/"+started.ID+"/continue", "ana", `{}`, &again); res.StatusCode != http.StatusConflict {
		t.Errorf("continuing the run: status %d, want a conflict", res.StatusCode)
	}
}
