package server

import (
	"bufio"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/api/internal/fixture"
	"github.com/teoeter/baukasten-factory/api/internal/person"
	"github.com/teoeter/baukasten-factory/api/internal/runs"
	"github.com/teoeter/baukasten-factory/api/internal/view"
	"github.com/teoeter/baukasten-factory/core/factorytest"
	"github.com/teoeter/baukasten-factory/core/journal"
)

// wait returns when cond holds.
func wait(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); !cond(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("waited too long for %s", what)
		}
	}
}

// acts lists what was done to a run, as "kind by", the oldest first.
func acts(run view.Run) string {
	var out []string
	for i := len(run.Events) - 1; i >= 0; i-- {
		if e := run.Events[i]; e.Kind == view.EventStarted || e.Kind == view.EventStopped || e.Kind == view.EventContinued {
			out = append(out, e.Kind+" "+e.Detail)
		}
	}
	return strings.Join(out, ", ")
}

func TestARunIsStartedStoppedAfterItsStepAndContinuedEachUnderAName(t *testing.T) {
	ts, manager, worker := serveRuns(t, fixture.Empty(t))
	worker.Hold = make(chan struct{})

	var started Started
	res := post(t, ts, "/api/v1/runs", "ana", `{"request":"Customers can cancel an order."}`, &started)
	if res.StatusCode != http.StatusCreated || started.ID == "" {
		t.Fatalf("status %d, %+v", res.StatusCode, started)
	}
	wait(t, "the session at specify", worker.Holding)

	var run view.Run
	get(t, ts, "/api/v1/runs/"+started.ID, &run)
	if run.Status != journal.Running || run.Steps[0].State != view.StateWorks || run.Steps[0].LastAttempt != 1 {
		t.Fatalf("run %s, first step %+v: want specify at work in attempt 1", run.Status, run.Steps[0])
	}
	var console view.Console
	get(t, ts, "/api/v1/runs/"+started.ID+"/attempts/1/console", &console)
	if !console.Kept || !console.Live || len(console.Lines) != 1 || console.Lines[0].Tool != "Read" {
		t.Fatalf("console of the session at work: %+v", console)
	}

	// Another person asks to stop after the step.
	if res := post(t, ts, "/api/v1/runs/"+started.ID+"/stop", "ben", `{"now":false}`, nil); res.StatusCode != http.StatusAccepted {
		t.Fatalf("stop: status %d", res.StatusCode)
	}
	get(t, ts, "/api/v1/runs/"+started.ID, &run)
	if run.Stop == nil || run.Stop.By != "ben" || run.Stop.Now {
		t.Fatalf("the run does not show the request of ben: %+v", run.Stop)
	}
	close(worker.Hold)
	manager.Wait()

	get(t, ts, "/api/v1/runs/"+started.ID, &run)
	if run.Status != journal.Stopped || run.Message != "stopped after step outer/specify, as ben asked" || run.Stop != nil {
		t.Fatalf("run %s: %q, stop %+v", run.Status, run.Message, run.Stop)
	}
	if run.Steps[0].State != view.StatePassed || worker.Sessions() != 1 {
		t.Fatalf("specify %s after %d session(s): want it passed after one", run.Steps[0].State, worker.Sessions())
	}

	worker.Hold = nil
	if res := post(t, ts, "/api/v1/runs/"+started.ID+"/continue", "ana", `{}`, nil); res.StatusCode != http.StatusAccepted {
		t.Fatalf("continue: status %d", res.StatusCode)
	}
	manager.Wait()

	get(t, ts, "/api/v1/runs/"+started.ID, &run)
	if run.Status != journal.Completed {
		t.Fatalf("run %s: %q", run.Status, run.Message)
	}
	// No second session at specify: the others are implement and verify.
	if worker.Sessions() != 3 || run.Steps[0].Sessions != 1 {
		t.Errorf("%d sessions, %d of them at specify: want 3 and 1", worker.Sessions(), run.Steps[0].Sessions)
	}
	if got := acts(run); got != "started ana, stopped ben, continued ana" {
		t.Errorf("acts = %q", got)
	}
}

func TestAStopNowEndsTheSessionAtOnce(t *testing.T) {
	ts, manager, worker := serveRuns(t, fixture.Empty(t))
	worker.Hold = make(chan struct{})
	var started Started
	post(t, ts, "/api/v1/runs", "ana", `{"request":"Customers can cancel an order."}`, &started)
	wait(t, "the session at specify", worker.Holding)

	if res := post(t, ts, "/api/v1/runs/"+started.ID+"/stop", "ana", `{"now":true}`, nil); res.StatusCode != http.StatusAccepted {
		t.Fatalf("stop: status %d", res.StatusCode)
	}
	manager.Wait()

	var run view.Run
	get(t, ts, "/api/v1/runs/"+started.ID, &run)
	if run.Status != journal.Stopped || run.Message != "stopped at step outer/specify, as ana asked" || worker.Sessions() != 1 {
		t.Fatalf("run %s: %q after %d session(s)", run.Status, run.Message, worker.Sessions())
	}
	if run.Steps[0].State == view.StatePassed {
		t.Error("specify passed though its session was cut off")
	}
}

func TestAPromptIsGivenToTheSessionThatRuns(t *testing.T) {
	ts, manager, worker := serveRuns(t, fixture.Empty(t))
	worker.Hold = make(chan struct{})
	var started Started
	post(t, ts, "/api/v1/runs", "ben", `{"request":"Customers can cancel an order."}`, &started)
	wait(t, "the session at specify", worker.Holding)
	at := "/api/v1/runs/" + started.ID + "/attempts/1"

	var before view.Console
	get(t, ts, at+"/console", &before)
	if !before.Live || !before.Prompts {
		t.Fatalf("console = %+v, want a session that takes a prompt", before)
	}

	var prompted runs.Prompted
	res := post(t, ts, at+"/prompts", "ana", `{"text":" Explain what you did so far "}`, &prompted)
	if res.StatusCode != http.StatusAccepted || prompted.Run != started.ID || prompted.Seq != 1 || prompted.By != "ana" || prompted.Text != "Explain what you did so far" {
		t.Fatalf("status %d, %+v: want the prompt of ana recorded for attempt 1", res.StatusCode, prompted)
	}

	// The console shows the prompt and the answer while the session runs.
	var console view.Console
	wait(t, "the answer of the agent", func() bool {
		get(t, ts, at+"/console", &console)
		return console.Total == 3
	})
	prompt, answer := console.Lines[1], console.Lines[2]
	if console.Lines[0].Kind != view.LineCall || prompt.Kind != view.LinePrompt || prompt.By != "ana" || prompt.Detail != "Explain what you did so far" || prompt.Failed {
		t.Errorf("lines = %+v, want the tool call and then the prompt of ana", console.Lines[:2])
	}
	if answer.Kind != view.LineAnswer || answer.By != "" || answer.Detail != "You asked: Explain what you did so far" {
		t.Errorf("answer = %+v, want what the agent said", answer)
	}

	// A prompt without a text is refused, and so is one for another attempt.
	var bad Error
	if res := post(t, ts, at+"/prompts", "ana", `{"text":"  "}`, &bad); res.StatusCode != http.StatusUnprocessableEntity || bad.Message != "The prompt has no text." {
		t.Errorf("status %d, %+v: want a prompt without a text refused", res.StatusCode, bad)
	}
	if res := post(t, ts, "/api/v1/runs/"+started.ID+"/attempts/9/prompts", "ana", `{"text":"Hello"}`, &bad); res.StatusCode != http.StatusConflict || !strings.Contains(bad.Message, "Only a session that runs takes a prompt.") {
		t.Errorf("status %d, %+v: want a prompt for another attempt refused", res.StatusCode, bad)
	}
	if res := post(t, ts, at+"/prompts", "", `{"text":"Hello"}`, &bad); res.StatusCode != http.StatusUnauthorized {
		t.Errorf("status %d: want a prompt without a person refused", res.StatusCode)
	}

	close(worker.Hold)
	manager.Wait()

	// The gate decided as after every session, and the record keeps both lines.
	var run view.Run
	get(t, ts, "/api/v1/runs/"+started.ID, &run)
	if run.Status != journal.Completed {
		t.Fatalf("run %s: %q, want it completed", run.Status, run.Message)
	}
	get(t, ts, at+"/console", &console)
	if console.Total != 4 || console.Prompts || console.Lines[1].Kind != view.LinePrompt || console.Lines[2].Kind != view.LineAnswer {
		t.Errorf("console = %+v, want the prompt and the answer kept, and no prompt offered", console)
	}
	var attempt view.Attempt
	get(t, ts, at, &attempt)
	if attempt.Calls != 2 {
		t.Errorf("calls = %d, want the two tool calls: a prompt is no call", attempt.Calls)
	}
	// The session has ended.
	if res := post(t, ts, at+"/prompts", "ana", `{"text":"One more thing"}`, &bad); res.StatusCode != http.StatusConflict || !strings.Contains(bad.Message, "is not at work") {
		t.Errorf("status %d, %+v: want a prompt for a session that ended refused", res.StatusCode, bad)
	}
}

func TestARequestThatChangesSomethingWithoutAPersonIsRefused(t *testing.T) {
	ws := fixture.Empty(t)
	ts, _, worker := serveRuns(t, ws)

	var got Error
	res := post(t, ts, "/api/v1/runs", "", `{"request":"Customers can cancel an order."}`, &got)

	if res.StatusCode != http.StatusUnauthorized || got.Kind != KindNoPerson || !strings.Contains(got.Message, "X-Forwarded-User") {
		t.Fatalf("status %d, %+v", res.StatusCode, got)
	}
	if all, _ := journal.All(ws); len(all) != 0 || worker.Sessions() != 0 {
		t.Errorf("%d run(s) recorded, %d session(s): want nothing", len(all), worker.Sessions())
	}
}

func TestARequestThatAnotherSiteSentIsRefused(t *testing.T) {
	ws := fixture.Workspace(t)
	ts := serve(t, ws)
	req, err := http.NewRequest("POST", ts.URL+"/api/v1/runs/"+fixture.RunID+"/stop", strings.NewReader(`{"now":true}`))
	if err != nil {
		t.Fatal(err)
	}
	// What a browser adds to the request of a page of another site.
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	req.Header.Set("Origin", "https://elsewhere.example")
	req.Header.Set("X-Forwarded-User", "ana")
	req.Header.Set("Content-Type", "text/plain")

	res, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()

	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("status %d, want 403", res.StatusCode)
	}
	rec, err := journal.Load(ws, fixture.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if req, _ := rec.StopRequested(); req != nil {
		t.Errorf("the record holds a request to stop: %+v", req)
	}
	// The same request of the own page is taken.
	if res := post(t, ts, "/api/v1/runs/"+fixture.RunID+"/stop", "ana", `{"now":true}`, nil); res.StatusCode != http.StatusAccepted {
		t.Errorf("the request of the own page: status %d", res.StatusCode)
	}
}

// The browser extension sends its requests from a service worker that the
// person gave access to the address of the web API. Chromium 160 marks such
// a request as sent by no site, and names the extension as its origin
// (ADR-0058). It is a program of the person, not a page of another site.
func TestARequestOfAnExtensionThatThePersonAllowedIsLetThrough(t *testing.T) {
	ws := fixture.Workspace(t)
	ts := serve(t, ws)
	req, err := http.NewRequest("POST", ts.URL+"/api/v1/runs/"+fixture.RunID+"/stop", strings.NewReader(`{"now":true}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Sec-Fetch-Site", "none")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	req.Header.Set("Origin", "chrome-extension://aaiinbgijjmhkofehmihlmcofnhlpgmk")
	req.Header.Set("X-Forwarded-User", "ana")
	req.Header.Set("Content-Type", "application/json")

	res, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()

	if res.StatusCode != http.StatusAccepted {
		t.Fatalf("status %d, want 202: the guard refused a request of an extension", res.StatusCode)
	}
}

func TestOnTheLocalMachineARequestMustNameTheLocalMachine(t *testing.T) {
	s := &Server{Workspace: view.Workspace{Dir: fixture.Workspace(t)}, Person: person.Resolver{Local: "teo"}}
	handler := s.Handler()

	for host, want := range map[string]int{
		"127.0.0.1:8321":      http.StatusOK,
		"localhost:5173":      http.StatusOK,
		"[::1]:8321":          http.StatusOK,
		"elsewhere.example":   http.StatusForbidden,
		"127.0.0.1.evil.test": http.StatusForbidden,
	} {
		req := httptest.NewRequest("GET", "/api/v1/factory", nil)
		req.Host = host
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("host %s: status %d, want %d", host, rec.Code, want)
		}
	}
}

func TestARunDoesNotStartInAWorkspaceWithChangesThatAreNotCommitted(t *testing.T) {
	ws := fixture.Empty(t)
	factorytest.Commit(t, ws)
	factorytest.Write(t, ws, "notes.txt", "not committed\n")
	ts, _, worker := serveRuns(t, ws)

	var got Error
	res := post(t, ts, "/api/v1/runs", "ana", `{"request":"Customers can cancel an order."}`, &got)

	if res.StatusCode != http.StatusConflict || got.Kind != KindConflict || !strings.Contains(got.Message, "notes.txt") {
		t.Fatalf("status %d, %+v", res.StatusCode, got)
	}
	if worker.Sessions() != 0 {
		t.Error("a session started")
	}
	var start view.Start
	get(t, ts, "/api/v1/workspace", &start)
	if len(start.Changed) != 1 || start.Changed[0] != "notes.txt" || start.LimitUSD != 0 || len(start.Sections) != 5 {
		t.Errorf("workspace = %+v, want the one changed file and the five sections of an intent", start)
	}
}

func TestARunThatIsNotAtWorkCannotBeStoppedAndACompletedRunNotContinued(t *testing.T) {
	ts := serve(t, fixture.Workspace(t))

	var got Error
	res := post(t, ts, "/api/v1/runs/"+fixture.OlderRunID+"/stop", "ana", `{"now":false}`, &got)
	if res.StatusCode != http.StatusConflict || got.Kind != KindConflict || !strings.Contains(got.Message, "is not at work") {
		t.Errorf("stop: status %d, %+v", res.StatusCode, got)
	}
	res = post(t, ts, "/api/v1/runs/"+fixture.OlderRunID+"/continue", "ana", `{}`, &got)
	if res.StatusCode != http.StatusConflict || !strings.Contains(got.Message, "is completed") {
		t.Errorf("continue: status %d, %+v", res.StatusCode, got)
	}
	res = post(t, ts, "/api/v1/runs/20260101-000000-ffff/stop", "ana", `{}`, &got)
	if res.StatusCode != http.StatusNotFound || got.Kind != KindNotFound {
		t.Errorf("a run that is not there: status %d, %+v", res.StatusCode, got)
	}
	res = post(t, ts, "/api/v1/runs", "ana", `{"request":"x","until":"outer/nowhere"}`, &got)
	if res.StatusCode != http.StatusUnprocessableEntity || got.Kind != KindNotValid {
		t.Errorf("a step that is not there: status %d, %+v", res.StatusCode, got)
	}
	res = post(t, ts, "/api/v1/runs", "ana", `{"what":"x"}`, &got)
	if res.StatusCode != http.StatusBadRequest || got.Kind != KindBadRequest {
		t.Errorf("a body the interface does not name: status %d, %+v", res.StatusCode, got)
	}
}

func TestAttemptGivesTheSessionWhatItWasGivenAndItsGate(t *testing.T) {
	ts := serve(t, fixture.Workspace(t))

	var ended view.Attempt
	get(t, ts, "/api/v1/runs/"+fixture.RunID+"/attempts/5", &ended)

	if ended.Step != "implement" || ended.Live || ended.Task == nil || ended.Task.ID != "T2" || ended.MaxAttempts != 3 {
		t.Fatalf("attempt = %+v", ended)
	}
	if ended.Session == nil || ended.Session.Turns != 23 || ended.Session.CostUSD != 0.22 || len(ended.Session.Denied) != 1 {
		t.Errorf("session = %+v", ended.Session)
	}
	if !ended.ConsoleKept || ended.Calls != 4 || ended.Refused != 1 {
		t.Errorf("console kept %v, %d calls, %d refused: want 4 and 1", ended.ConsoleKept, ended.Calls, ended.Refused)
	}
	if !strings.Contains(ended.Brief, "step inner/implement") || !strings.Contains(ended.Prompt, "## Your task") || ended.Report == "" {
		t.Errorf("brief %q, prompt %q, report %q", ended.Brief, ended.Prompt, ended.Report)
	}
	if ended.Gate == nil || ended.Gate.Status != "pass" || ended.Limits.TimeoutMS == 0 {
		t.Errorf("gate = %+v, limits = %+v", ended.Gate, ended.Limits)
	}

	var live view.Attempt
	get(t, ts, "/api/v1/runs/"+fixture.RunID+"/attempts/6", &live)
	if !live.Live || live.Step != "verify" || live.Session != nil || live.Report != "" || live.Gate != nil || live.StartedAt == nil || live.Calls != 3 {
		t.Errorf("the attempt at work = %+v", live)
	}

	var got Error
	if res := get(t, ts, "/api/v1/runs/"+fixture.RunID+"/attempts/99", &got); res.StatusCode != http.StatusNotFound || got.Kind != KindNotFound {
		t.Errorf("an attempt that is not there: status %d, %+v", res.StatusCode, got)
	}
	if res := get(t, ts, "/api/v1/runs/"+fixture.RunID+"/attempts/last", &got); res.StatusCode != http.StatusBadRequest {
		t.Errorf("an attempt that is no number: status %d", res.StatusCode)
	}
}

func TestConsoleGivesEachToolCallWithItsOutput(t *testing.T) {
	ts := serve(t, fixture.Workspace(t))

	var console view.Console
	get(t, ts, "/api/v1/runs/"+fixture.RunID+"/attempts/5/console", &console)

	if !console.Kept || console.Live || console.Total != 4 || len(console.Lines) != 4 {
		t.Fatalf("console = %+v", console)
	}
	first, second := console.Lines[0], console.Lines[1]
	if first.N != 1 || first.Tool != "Read" || first.Detail == "" || !strings.Contains(first.Output, "T2") || first.At.IsZero() {
		t.Errorf("first line = %+v", first)
	}
	if !second.Refused || !second.Failed || second.Tool != "Bash" {
		t.Errorf("second line = %+v, want the refused call", second)
	}

	// A browser that has two lines asks for the rest.
	get(t, ts, "/api/v1/runs/"+fixture.RunID+"/attempts/5/console?after=2", &console)
	if console.Total != 4 || len(console.Lines) != 2 || console.Lines[0].N != 3 {
		t.Errorf("after line 2: %+v", console)
	}
}

func TestAnOlderSessionSaysThatItsConsoleWasNotKept(t *testing.T) {
	ts := serve(t, fixture.Workspace(t))

	var console view.Console
	get(t, ts, "/api/v1/runs/"+fixture.RunID+"/attempts/1/console", &console)
	var attempt view.Attempt
	get(t, ts, "/api/v1/runs/"+fixture.RunID+"/attempts/1", &attempt)

	if console.Kept || len(console.Lines) != 0 {
		t.Errorf("console = %+v, want none kept", console)
	}
	if attempt.ConsoleKept || attempt.Report == "" {
		t.Errorf("attempt: console kept %v, report %q: want no console and the report", attempt.ConsoleKept, attempt.Report)
	}
}

func TestEventsSayWhenTheConsoleOfTheSessionAtWorkGrew(t *testing.T) {
	ws := fixture.Workspace(t)
	ts := serve(t, ws)
	res, err := ts.Client().Get(ts.URL + "/api/v1/runs/" + fixture.RunID + "/events")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	stream := bufio.NewReader(res.Body)
	message(t, stream) // run
	if event, data := message(t, stream); event != "console" || data != `{"seq":6,"lines":3}` {
		t.Fatalf("%s %s", event, data)
	}

	rec, err := journal.Load(ws, fixture.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if err := rec.AppendConsole(rec.Working.Dir, journal.ConsoleLine{N: 4, Tool: "Bash", Detail: "go -C app test ./..."}); err != nil {
		t.Fatal(err)
	}

	if event, data := message(t, stream); event != "console" || data != `{"seq":6,"lines":4}` {
		t.Fatalf("after one more tool call: %s %s", event, data)
	}
}

func TestACommandOfTheFactoryAnswersAsAtATerminal(t *testing.T) {
	ts := serve(t, fixture.Workspace(t))
	type answer struct{ Command, Output string }

	var status answer
	res := post(t, ts, "/api/v1/runs/"+fixture.RunID+"/commands", "ana", `{"command":"status"}`, &status)
	if res.StatusCode != http.StatusOK || !strings.Contains(status.Output, fixture.RunID) || !strings.Contains(status.Output, "running") {
		t.Fatalf("status %d, %+v", res.StatusCode, status)
	}
	var findings answer
	post(t, ts, "/api/v1/runs/"+fixture.RunID+"/commands", "ana", `{"command":"findings"}`, &findings)
	if findings.Output != "run "+fixture.RunID+" has no findings" {
		t.Errorf("findings: %q", findings.Output)
	}
	var gate answer
	post(t, ts, "/api/v1/runs/"+fixture.RunID+"/commands", "ana", `{"command":"gate","step":"inner/verify"}`, &gate)
	if !strings.Contains(gate.Output, "inner/verify") || !strings.Contains(gate.Output, "format") {
		t.Errorf("gate: %q", gate.Output)
	}
	var stop answer
	post(t, ts, "/api/v1/runs/"+fixture.RunID+"/commands", "ana", `{"command":"stop"}`, &stop)
	if !strings.Contains(stop.Output, "was asked by ana to stop after its current step") {
		t.Errorf("stop: %q", stop.Output)
	}
	var got Error
	res = post(t, ts, "/api/v1/runs/"+fixture.RunID+"/commands", "ana", `{"command":"destroy"}`, &got)
	if res.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(got.Message, "status, findings, gate, stop, resume") {
		t.Errorf("a command that is not there: status %d, %+v", res.StatusCode, got)
	}
}
