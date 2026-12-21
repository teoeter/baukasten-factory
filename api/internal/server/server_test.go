package server

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/api/internal/fixture"
	"github.com/teoeter/baukasten-factory/api/internal/intents"
	"github.com/teoeter/baukasten-factory/api/internal/notify"
	"github.com/teoeter/baukasten-factory/api/internal/packages"
	"github.com/teoeter/baukasten-factory/api/internal/person"
	"github.com/teoeter/baukasten-factory/api/internal/runs"
	"github.com/teoeter/baukasten-factory/api/internal/store"
	"github.com/teoeter/baukasten-factory/api/internal/view"
	"github.com/teoeter/baukasten-factory/core/factorytest"
	"github.com/teoeter/baukasten-factory/core/intent"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/ops"
)

// serve starts the server for the workspace of the fixture.
func serve(t *testing.T, ws string) *httptest.Server {
	t.Helper()
	ts, _, _ := serveRuns(t, ws)
	return ts
}

// serveRuns starts the server with stand-ins for the agent, the judge and
// the analyst, and gives what a test needs to follow a run.
func serveRuns(t *testing.T, ws string) (*httptest.Server, *runs.Manager, *factorytest.Agent) {
	t.Helper()
	worker := &factorytest.Agent{}
	analyst := &factorytest.Analyst{Questions: []string{"Who cancels an order?"}, Doc: intent.Parse(factorytest.Intent)}
	engine := ops.Engine{Judge: factorytest.Judge{Score: 0.9}, Agent: worker, Analyst: analyst}
	ts, manager := serveWith(t, ws, engine, fixture.NewApm())
	return ts, manager, worker
}

// serveWith starts the server with an engine and a stand-in for the package
// manager.
func serveWith(t *testing.T, ws string, engine ops.Engine, apm *fixture.Apm) (*httptest.Server, *runs.Manager) {
	t.Helper()
	manager := &runs.Manager{Workspace: ws, Engine: engine, StopEvery: 2 * time.Millisecond}
	s := &Server{
		Workspace: view.Workspace{Dir: ws},
		Person:    person.Resolver{Header: "X-Forwarded-User"},
		Runs:      manager,
		Intents:   intents.Desk{Workspace: ws, Engine: engine},
		Packages:  packages.Desk{Workspace: ws, Tool: apm.Run, Idle: manager.Idle},
		Notify: &notify.Desk{
			Workspace: view.Workspace{Dir: ws},
			Store:     &store.Store{Dir: t.TempDir()},
			Chat:      &chatChannel{},
			URL:       "https://factory.example",
			Now:       func() time.Time { return fixture.Now },
			Started:   fixture.Now.Add(-48 * time.Hour),
			Idle:      manager.Idle,
		},
		Every: time.Millisecond,
	}
	ts := httptest.NewServer(s.Handler())
	servers.Store(ts, s)
	t.Cleanup(func() {
		ts.Close()
		manager.Close()
		servers.Delete(ts)
	})
	return ts, manager
}

// servers keeps the server behind each test server, for a test that
// changes how it was started.
var servers sync.Map

func serverOf(ts *httptest.Server) *Server {
	s, _ := servers.Load(ts)
	return s.(*Server)
}

// opsEngine is an engine with stand-ins for the agent and the judge.
func opsEngine() ops.Engine {
	return ops.Engine{Judge: factorytest.Judge{Score: 0.9}, Agent: &factorytest.Agent{}}
}

// post sends a JSON body to a route as the person by, and decodes the JSON
// of the answer into out. An empty by sends no header of a person.
func post(t *testing.T, ts *httptest.Server, path, by, body string, out any) *http.Response {
	t.Helper()
	return send(t, ts, "POST", path, by, body, out)
}

// send sends a JSON body to a route with a method, as post does.
func send(t *testing.T, ts *httptest.Server, method, path, by, body string, out any) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, ts.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if by != "" {
		req.Header.Set("X-Forwarded-User", by)
	}
	res, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			t.Fatalf("%s %s: %v\n%s", method, path, err, raw)
		}
	}
	return res
}

// get reads a route as ana and decodes the JSON of the answer into out.
func get(t *testing.T, ts *httptest.Server, path string, out any) *http.Response {
	t.Helper()
	req, err := http.NewRequest("GET", ts.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Forwarded-User", "ana")
	res, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if out != nil {
		if ct := res.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
			t.Fatalf("GET %s: content type %q, body %s", path, ct, raw)
		}
		if err := json.Unmarshal(raw, out); err != nil {
			t.Fatalf("GET %s: %v\n%s", path, err, raw)
		}
	}
	return res
}

func TestMeGivesThePersonOfTheRequest(t *testing.T) {
	ts := serve(t, fixture.Workspace(t))

	var got person.Person
	res := get(t, ts, "/api/v1/me", &got)

	if res.StatusCode != 200 || got.Name != "ana" || got.Source != person.SourceHeader {
		t.Fatalf("status %d, person %+v", res.StatusCode, got)
	}
}

func TestFactoryGivesTheFactoryOfTheWorkspace(t *testing.T) {
	ts := serve(t, fixture.Workspace(t))

	var got view.Factory
	res := get(t, ts, "/api/v1/factory", &got)

	if res.StatusCode != 200 || !got.Valid || len(got.Steps) != 3 {
		t.Fatalf("status %d, factory %+v", res.StatusCode, got)
	}
}

func TestRunsGivesTheRunsTheNewestFirst(t *testing.T) {
	ts := serve(t, fixture.Workspace(t))

	var got struct{ Runs []view.RunSummary }
	res := get(t, ts, "/api/v1/runs", &got)

	if res.StatusCode != 200 || len(got.Runs) != 2 || got.Runs[0].ID != fixture.RunID {
		t.Fatalf("status %d, runs %+v", res.StatusCode, got.Runs)
	}
}

func TestRunGivesOneRunByItsIDAndTheNewestByLatest(t *testing.T) {
	ts := serve(t, fixture.Workspace(t))

	for _, id := range []string{fixture.RunID, "latest"} {
		var got view.Run
		res := get(t, ts, "/api/v1/runs/"+id, &got)
		if res.StatusCode != 200 || got.ID != fixture.RunID || len(got.Steps) != 5 {
			t.Fatalf("run %s: status %d, %+v", id, res.StatusCode, got)
		}
	}
}

func TestARunThatIsNotThereIsNotFound(t *testing.T) {
	ts := serve(t, fixture.Workspace(t))

	var got Error
	res := get(t, ts, "/api/v1/runs/20260101-000000-ffff", &got)

	if res.StatusCode != 404 || got.Kind != KindNotFound || !strings.Contains(got.Message, "20260101-000000-ffff") {
		t.Fatalf("status %d, error %+v", res.StatusCode, got)
	}
}

func TestLatestOfAWorkspaceWithoutARunSaysHowToStartOne(t *testing.T) {
	ts := serve(t, fixture.Empty(t))

	var got Error
	res := get(t, ts, "/api/v1/runs/latest", &got)

	if res.StatusCode != 404 || got.Kind != KindNotFound || !strings.Contains(got.Message, "factory produce") {
		t.Fatalf("status %d, error %+v", res.StatusCode, got)
	}
}

func TestAPathTheInterfaceDoesNotNameIsNotFoundAsJSON(t *testing.T) {
	ts := serve(t, fixture.Workspace(t))

	var got Error
	res := get(t, ts, "/api/v1/nothing", &got)

	if res.StatusCode != 404 || got.Kind != KindNotFound {
		t.Fatalf("status %d, error %+v", res.StatusCode, got)
	}
}

// message reads the next message of an event stream.
func message(t *testing.T, r *bufio.Reader) (event, data string) {
	t.Helper()
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			t.Fatalf("the stream ended: %v", err)
		}
		line = strings.TrimRight(line, "\n")
		switch {
		case strings.HasPrefix(line, "event: "):
			event = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: "):
			data = strings.TrimPrefix(line, "data: ")
		case line == "" && event != "":
			return event, data
		}
	}
}

func TestEventsSendTheStateOfTheRunAndThenEachChange(t *testing.T) {
	ws := fixture.Workspace(t)
	ts := serve(t, ws)

	res, err := ts.Client().Get(ts.URL + "/api/v1/runs/" + fixture.RunID + "/events")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if ct := res.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("content type %q", ct)
	}
	stream := bufio.NewReader(res.Body)

	event, data := message(t, stream)
	var first view.Run
	if err := json.Unmarshal([]byte(data), &first); err != nil {
		t.Fatalf("%v\n%s", err, data)
	}
	if event != "run" || first.ID != fixture.RunID || first.Status != journal.Running {
		t.Fatalf("first message: %s %+v", event, first.RunSummary)
	}

	// Another program records that the run failed.
	rec := fixture.Record()
	rec.Status, rec.Reason, rec.Message = journal.Failed, journal.ReasonGate, "step inner/verify did not pass its gate in 3 attempt(s)"
	fixture.Save(t, ws, rec)

	// The session of verify runs: the stream says which attempt, and how
	// many lines its console has.
	if event, data = message(t, stream); event != "console" || data != `{"seq":6,"lines":3}` {
		t.Fatalf("second message: %s %s", event, data)
	}

	// The session no longer runs, which the stream may say first.
	for event, data = message(t, stream); event == "console"; event, data = message(t, stream) {
	}
	var second view.Run
	if err := json.Unmarshal([]byte(data), &second); err != nil {
		t.Fatalf("%v\n%s", err, data)
	}
	if event != "run" || second.Status != journal.Failed || second.Reason != journal.ReasonGate {
		t.Fatalf("third message: %s %+v", event, second.RunSummary)
	}
}

func TestEventsOfARunThatIsNotThereAreNotFound(t *testing.T) {
	ts := serve(t, fixture.Workspace(t))

	var got Error
	res := get(t, ts, "/api/v1/runs/20260101-000000-ffff/events", &got)

	if res.StatusCode != 404 || got.Kind != KindNotFound {
		t.Fatalf("status %d, error %+v", res.StatusCode, got)
	}
}

func TestTheWebUIIsServedWithItsPageForEveryView(t *testing.T) {
	web := t.TempDir()
	for name, content := range map[string]string{"index.html": "<html>the page</html>", "assets/app.js": "console.log(1)"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(web, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(web, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s := &Server{Workspace: view.Workspace{Dir: fixture.Empty(t)}, Web: web}
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()

	body := func(path string) (int, string) {
		res, err := ts.Client().Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		raw, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(raw)
	}

	for path, want := range map[string]string{
		"/":              "<html>the page</html>",
		"/runs/latest":   "<html>the page</html>",
		"/inbox":         "<html>the page</html>",
		"/assets/app.js": "console.log(1)",
	} {
		if status, got := body(path); status != 200 || got != want {
			t.Errorf("GET %s: %d %q", path, status, got)
		}
	}
	if status, _ := body("/assets/missing.js"); status != 404 {
		t.Errorf("a file that is not there: status %d, want 404", status)
	}
	if status, got := body("/../../etc/passwd"); status == 200 && got != "<html>the page</html>" {
		t.Errorf("a path out of the folder was served: %q", got)
	}
}

func TestWithoutTheFolderOfTheWebUIThePageSaysHowToGetIt(t *testing.T) {
	ts := serve(t, fixture.Empty(t))

	res, err := ts.Client().Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)

	if res.StatusCode != 404 || !strings.Contains(string(raw), "--web") {
		t.Fatalf("status %d, body %q", res.StatusCode, raw)
	}
}

// chatChannel is a chat channel that takes every message.
type chatChannel struct{ posted []string }

func (c *chatChannel) Post(_ context.Context, text string) error {
	c.posted = append(c.posted, text)
	return nil
}
