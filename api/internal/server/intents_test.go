package server

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/api/internal/fixture"
	"github.com/teoeter/baukasten-factory/api/internal/intents"
	"github.com/teoeter/baukasten-factory/core/factorytest"
)

// goodIntent is an intent that meets the rules, as the web UI sends it.
const goodIntent = `{"title":"Cancel an order","author":"ana","sections":[
 {"name":"Problem","text":"Customers cannot cancel an order."},
 {"name":"Proposed outcome","text":"A customer cancels an order in the shop."},
 {"name":"Affected users and systems","text":"Customers and the shop."},
 {"name":"Constraints","text":"An order can be cancelled until it is dispatched."},
 {"name":"Open questions","text":"None."}]}`

// thinIntent has no title and two sections that say nothing.
const thinIntent = `{"title":"","author":"ana","sections":[
 {"name":"Problem","text":"Customers cannot cancel an order."},
 {"name":"Proposed outcome","text":"tbd"},
 {"name":"Affected users and systems","text":"Customers and the shop."},
 {"name":"Constraints","text":""},
 {"name":"Open questions","text":"None."}]}`

func TestCheckSaysForEachPartOfAnIntentWhatItLacks(t *testing.T) {
	ts := serve(t, fixture.Empty(t))

	var good intents.Check
	post(t, ts, "/api/v1/intents/check", "ana", goodIntent, &good)
	if !good.Pass || len(good.Findings) != 0 {
		t.Fatalf("an intent that meets the rules: %+v", good)
	}

	var thin intents.Check
	post(t, ts, "/api/v1/intents/check", "ana", thinIntent, &thin)
	if thin.Pass || len(thin.Findings) != 3 {
		t.Fatalf("an intent that lacks three things: %+v", thin)
	}
	if f := thin.Findings[0]; f.Section != "" || f.Rule != "title" {
		t.Errorf("first finding = %+v, want the title", f)
	}
	if f := thin.Findings[1]; f.Section != "Proposed outcome" || f.Rule != "placeholder" {
		t.Errorf("second finding = %+v, want the outcome that says nothing", f)
	}
	if f := thin.Findings[2]; f.Section != "Constraints" || f.Rule != "section-empty" {
		t.Errorf("third finding = %+v, want the empty section", f)
	}
}

func TestReviewScoresAnIntentThatMeetsTheRulesAndNoOther(t *testing.T) {
	ts := serve(t, fixture.Empty(t))

	var review intents.Review
	res := post(t, ts, "/api/v1/intents/review", "ana", goodIntent, &review)
	if res.StatusCode != http.StatusOK || !review.Pass || review.Score != 0.9 || review.PassScore != 0.8 {
		t.Fatalf("status %d, %+v", res.StatusCode, review)
	}

	var got Error
	res = post(t, ts, "/api/v1/intents/review", "ana", thinIntent, &got)
	if res.StatusCode != http.StatusUnprocessableEntity || got.Kind != KindNotValid || len(got.Errors) != 3 {
		t.Errorf("an intent that does not meet the rules: status %d, %+v", res.StatusCode, got)
	}
}

func TestDraftWritesAnIntentFromTheTextOfATicket(t *testing.T) {
	ts := serve(t, fixture.Empty(t))

	var draft intents.Draft
	res := post(t, ts, "/api/v1/intents/draft", "ben", `{"source":"SHOP-42: let customers cancel orders"}`, &draft)

	if res.StatusCode != http.StatusOK || draft.Intent.Title != "Cancel an order" || len(draft.Intent.Sections) != 5 || draft.CostUSD == 0 {
		t.Fatalf("status %d, %+v", res.StatusCode, draft)
	}
	if s := draft.Intent.Sections[0]; s.Name != "Problem" || !strings.HasPrefix(s.Text, "Customers cannot cancel") {
		t.Errorf("first section = %+v", s)
	}

	var got Error
	if res := post(t, ts, "/api/v1/intents/draft", "ben", `{"source":"  "}`, &got); res.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("no text: status %d, %+v", res.StatusCode, got)
	}
}

func TestInterviewAsksOneQuestionAtATimeAndThenGivesTheIntent(t *testing.T) {
	ts := serve(t, fixture.Empty(t))

	var first intents.Reply
	post(t, ts, "/api/v1/intents/interview", "ana", `{"turns":[{"question":"What should change, and why?","answer":"Customers cannot cancel."}],"finish":false}`, &first)
	if first.Question != "Who cancels an order?" || first.Intent != nil {
		t.Fatalf("first reply = %+v, want the next question", first)
	}

	var last intents.Reply
	post(t, ts, "/api/v1/intents/interview", "ana", `{"turns":[{"question":"What should change, and why?","answer":"Customers cannot cancel."},{"question":"Who cancels an order?","answer":"The customer."}],"finish":true}`, &last)
	if last.Question != "" || last.Intent == nil || last.Intent.Title != "Cancel an order" {
		t.Fatalf("last reply = %+v, want the intent", last)
	}
}

func TestSaveWritesAnIntentThatMeetsTheRulesIntoTheFolderOfTheIntents(t *testing.T) {
	ws := fixture.Empty(t)
	ts := serve(t, ws)

	var saved struct{ File string }
	res := post(t, ts, "/api/v1/intents", "ana", goodIntent, &saved)

	if res.StatusCode != http.StatusCreated || !strings.HasPrefix(saved.File, "intents/") || !strings.HasSuffix(saved.File, "-cancel-an-order/intent.md") {
		t.Fatalf("status %d, %+v", res.StatusCode, saved)
	}
	text, err := os.ReadFile(filepath.Join(ws, filepath.FromSlash(saved.File)))
	if err != nil || !strings.HasPrefix(string(text), "# Intent: Cancel an order\nAuthor: ana. Status: draft.\n") {
		t.Fatalf("the file: %q, %v", text, err)
	}

	var got Error
	if res := post(t, ts, "/api/v1/intents", "ana", thinIntent, &got); res.StatusCode != http.StatusUnprocessableEntity || len(got.Errors) != 3 {
		t.Errorf("an intent that does not meet the rules: status %d, %+v", res.StatusCode, got)
	}
	if res := post(t, ts, "/api/v1/intents", "", goodIntent, &got); res.StatusCode != http.StatusUnauthorized {
		t.Errorf("without a person: status %d", res.StatusCode)
	}
}

func TestARunStartsFromASavedIntent(t *testing.T) {
	ws := fixture.Empty(t)
	ts, manager, _ := serveRuns(t, ws)
	var saved struct{ File string }
	post(t, ts, "/api/v1/intents", "ana", goodIntent, &saved)

	var started Started
	res := post(t, ts, "/api/v1/runs", "ana", `{"intent":"`+saved.File+`","until":"outer/specify"}`, &started)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("status %d", res.StatusCode)
	}
	manager.Wait()

	var run struct {
		Status      string `json:"status"`
		RequestFile string `json:"request_file"`
		Title       string `json:"title"`
	}
	get(t, ts, "/api/v1/runs/"+started.ID, &run)
	if run.Status != "stopped" || run.RequestFile != saved.File || run.Title != "Cancel an order" {
		t.Errorf("run = %+v, want the run of the intent, stopped after specify as asked", run)
	}
}

// intentFiles lists the files below the folder of the intents.
func intentFiles(t *testing.T, ws string) []string {
	t.Helper()
	found, err := filepath.Glob(filepath.Join(ws, "intents", "*", "intent.md"))
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestOneRequestSavesAnIntentAndStartsARunFromIt(t *testing.T) {
	ws := fixture.Empty(t)
	ts, manager, _ := serveRuns(t, ws)

	var started Started
	res := post(t, ts, "/api/v1/runs", "ana", `{"new_intent":`+goodIntent+`,"until":"outer/specify"}`, &started)
	if res.StatusCode != http.StatusCreated || started.ID == "" {
		t.Fatalf("status %d, %+v", res.StatusCode, started)
	}
	manager.Wait()

	var run struct {
		Status      string `json:"status"`
		RequestFile string `json:"request_file"`
		Title       string `json:"title"`
	}
	get(t, ts, "/api/v1/runs/"+started.ID, &run)
	if run.Status != "stopped" || run.Title != "Cancel an order" {
		t.Errorf("run = %+v, want the run of the intent, stopped after specify as asked", run)
	}
	if !strings.HasPrefix(run.RequestFile, "intents/") || !strings.HasSuffix(run.RequestFile, "-cancel-an-order/intent.md") {
		t.Fatalf("the run names the file %q, want the file of the intent", run.RequestFile)
	}
	text, err := os.ReadFile(filepath.Join(ws, filepath.FromSlash(run.RequestFile)))
	if err != nil || !strings.HasPrefix(string(text), "# Intent: Cancel an order\nAuthor: ana. Status: draft.\n") {
		t.Errorf("the file: %q, %v", text, err)
	}
}

func TestAnIntentIsNotSavedWhenItsRunDoesNotStart(t *testing.T) {
	ws := fixture.Empty(t)
	factorytest.Commit(t, ws)
	ts, manager, worker := serveRuns(t, ws)

	refused := func(why, by, body string, status int, kind string) Error {
		t.Helper()
		var got Error
		res := post(t, ts, "/api/v1/runs", by, body, &got)
		if res.StatusCode != status || got.Kind != kind {
			t.Errorf("%s: status %d, %+v, want %d %s", why, res.StatusCode, got, status, kind)
		}
		if files := intentFiles(t, ws); len(files) != 0 {
			t.Fatalf("%s: an intent was saved: %v", why, files)
		}
		return got
	}

	if got := refused("an intent that does not meet the rules", "ana", `{"new_intent":`+thinIntent+`}`, http.StatusUnprocessableEntity, KindNotValid); len(got.Errors) != 3 {
		t.Errorf("the answer names %d findings, want 3: %+v", len(got.Errors), got)
	}
	refused("a step that the factory does not have", "ana", `{"new_intent":`+goodIntent+`,"until":"outer/nowhere"}`, http.StatusUnprocessableEntity, KindNotValid)
	refused("an intent beside a request", "ana", `{"new_intent":`+goodIntent+`,"request":"Customers can cancel an order."}`, http.StatusUnprocessableEntity, KindNotValid)
	refused("an intent beside the path of an intent", "ana", `{"new_intent":`+goodIntent+`,"intent":"intents/x/intent.md"}`, http.StatusUnprocessableEntity, KindNotValid)
	refused("nobody is named", "", `{"new_intent":`+goodIntent+`}`, http.StatusUnauthorized, KindNoPerson)

	factorytest.Write(t, ws, "notes.txt", "not committed\n")
	if got := refused("changes that are not committed", "ana", `{"new_intent":`+goodIntent+`}`, http.StatusConflict, KindConflict); !strings.Contains(got.Message, "notes.txt") {
		t.Errorf("the answer does not name the changed file: %+v", got)
	}
	factorytest.Commit(t, ws)

	// A run is at work: the intent of a second run is not saved.
	worker.Hold = make(chan struct{})
	var first Started
	if res := post(t, ts, "/api/v1/runs", "ana", `{"request":"Customers can cancel an order."}`, &first); res.StatusCode != http.StatusCreated {
		t.Fatalf("the first run: status %d", res.StatusCode)
	}
	wait(t, "the session of the first run", worker.Holding)
	refused("another run is at work", "ana", `{"new_intent":`+goodIntent+`}`, http.StatusConflict, KindConflict)
	close(worker.Hold)
	manager.Wait()
}
