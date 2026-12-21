package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/api/internal/fixture"
	"github.com/teoeter/baukasten-factory/api/internal/notify"
	"github.com/teoeter/baukasten-factory/api/internal/view"
	"github.com/teoeter/baukasten-factory/core/factorytest"
)

// as asks for the notifications of one person. An empty name sends no
// header of a person.
func as(t *testing.T, ts *httptest.Server, person string) Notifications {
	t.Helper()
	req, err := http.NewRequest("GET", ts.URL+"/api/v1/notifications", nil)
	if err != nil {
		t.Fatal(err)
	}
	if person != "" {
		req.Header.Set("X-Forwarded-User", person)
	}
	res, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var out Notifications
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return out
}

func kinds(list []notify.Notification) []string {
	out := []string{}
	for _, n := range list {
		out = append(out, n.Event)
	}
	return out
}

func TestARunThatWaitsIsShownToThePersonTheRulesName(t *testing.T) {
	ws := inRepository(t)
	factorytest.Write(t, ws, notify.File, `{"groups": {"approvers": ["ben"], "operators": ["teo"]}}`)
	ts := serve(t, ws)

	ben := as(t, ts, "ben")
	if got := kinds(ben.Needs); !slices.Equal(got, []string{notify.GateWaits}) || ben.New == 0 {
		t.Fatalf("ben, an approver, is told %v, %d new", got, ben.New)
	}
	gate := ben.Needs[0]
	if gate.Run != fixture.ApprovalRunID || gate.Text != "May this change pass review?" || gate.Wait == nil || gate.Wait.Step != "review" || !gate.New {
		t.Errorf("the notification is %+v", gate)
	}
	// It leads to the decision that the inbox has: the same run waits there.
	var waiting struct {
		Waiting []view.Wait `json:"waiting"`
	}
	get(t, ts, "/api/v1/waiting", &waiting)
	if waiting.Waiting[0].ID != gate.Run {
		t.Errorf("the inbox starts with %s, the notification names %s", waiting.Waiting[0].ID, gate.Run)
	}
	// ana is no approver: she is told only about the run that she started.
	if got := kinds(as(t, ts, "ana").Needs); !slices.Equal(got, []string{notify.RunEscalated}) {
		t.Errorf("ana is told %v", got)
	}
	// Nobody named is told nothing that a group gets.
	if got := as(t, ts, ""); len(got.Needs) != 0 {
		t.Errorf("nobody is told %v", kinds(got.Needs))
	}
}

func TestNotificationsAreReadAndPutAsideOnlyForAPerson(t *testing.T) {
	ts := serve(t, fixture.Inbox(t))
	before := as(t, ts, "ana")
	id := before.Needs[0].ID

	for _, req := range [][2]string{{"POST", "/api/v1/notifications/read"}, {"POST", "/api/v1/notifications/" + id + "/aside"}, {"DELETE", "/api/v1/notifications/" + id + "/aside"}, {"PUT", "/api/v1/notification-rules"}, {"POST", "/api/v1/notification-rules/test"}} {
		var failed Error
		if res := send(t, ts, req[0], req[1], "", `{}`, &failed); res.StatusCode != http.StatusUnauthorized || failed.Kind != KindNoPerson {
			t.Errorf("%s %s without a person: status %d, %+v", req[0], req[1], res.StatusCode, failed)
		}
	}

	// Put aside: the reminder stays away, and the run keeps waiting.
	var after Notifications
	if res := send(t, ts, "POST", "/api/v1/notifications/"+id+"/aside", "ana", "", &after); res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	if !after.Needs[0].AsideUntil.Equal(fixture.Now.Add(60 * 60 * 1e9)) {
		t.Errorf("put aside until %v, want one hour from %v", after.Needs[0].AsideUntil, fixture.Now)
	}
	var waiting struct {
		Waiting []view.Wait `json:"waiting"`
	}
	get(t, ts, "/api/v1/waiting", &waiting)
	if len(waiting.Waiting) != 3 || waiting.Waiting[0].ID != fixture.ApprovalRunID {
		t.Errorf("the inbox shows %d runs after one was put aside", len(waiting.Waiting))
	}
	send(t, ts, "DELETE", "/api/v1/notifications/"+id+"/aside", "ana", "", &after)
	if !after.Needs[0].AsideUntil.IsZero() {
		t.Error("it is still put aside after ana took that back")
	}

	// Read one, then all.
	send(t, ts, "POST", "/api/v1/notifications/read", "ana", `{"id":"`+id+`"}`, &after)
	if after.New != before.New-1 || after.Needs[0].New {
		t.Errorf("after one was read %d are new, want %d", after.New, before.New-1)
	}
	send(t, ts, "POST", "/api/v1/notifications/read", "ana", "", &after)
	if after.New != 0 || len(after.Needs) != 3 {
		t.Errorf("after all were read %d are new", after.New)
	}
	if ben := as(t, ts, "ben"); ben.New == 0 {
		t.Error("ben has nothing new after ana read hers")
	}

	var failed Error
	if res := send(t, ts, "POST", "/api/v1/notifications/nothing/aside", "ana", "", &failed); res.StatusCode != http.StatusNotFound || failed.Kind != KindNotFound {
		t.Errorf("status %d for an id that is none", res.StatusCode)
	}
	if res := send(t, ts, "POST", "/api/v1/notifications/read", "ana", `{"id":"nothing"}`, &failed); res.StatusCode != http.StatusNotFound {
		t.Errorf("status %d for an id that is none", res.StatusCode)
	}
}

func TestTheRulesAreSavedToTheRulesFileAndCommittedAlone(t *testing.T) {
	ws := inRepository(t)
	ts := serve(t, ws)
	var rules notify.RulesView
	get(t, ts, "/api/v1/notification-rules", &rules)
	if rules.Exists || rules.File != "notifications.json" || len(rules.Rules) != 9 || !rules.Chat || rules.Quiet != nil || rules.WarnAtPercent != 80 {
		t.Fatalf("the rules of a workspace without a file: %+v", rules)
	}
	changed := git(t, ws, "status", "--porcelain")

	var saved SavedRules
	res := send(t, ts, "PUT", "/api/v1/notification-rules", "ana", `{"quiet":{"from":"19:00","to":"07:00"},"warn_at_percent":60,"chat":{"run-escalated":true}}`, &saved)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	if !saved.Exists || saved.Quiet == nil || saved.Quiet.To != "07:00" || saved.WarnAtPercent != 60 || saved.Commit == "" || saved.Commit != git(t, ws, "rev-parse", "HEAD") {
		t.Errorf("saved %+v", saved)
	}
	if who := git(t, ws, "log", "-1", "--format=%an|%cn|%s"); who != "ana|service|Set who is told by the factory, and how" {
		t.Errorf("the commit is %q", who)
	}
	if files := git(t, ws, "show", "--name-only", "--format=", "HEAD"); files != "notifications.json" {
		t.Errorf("the commit holds %q, want the rules file alone", files)
	}
	if after := git(t, ws, "status", "--porcelain"); after != changed {
		t.Errorf("the status changed from\n%s\nto\n%s", changed, after)
	}
	src, _ := os.ReadFile(filepath.Join(ws, "notifications.json"))
	if !strings.Contains(string(src), `"from": "19:00"`) || !strings.Contains(string(src), `"run-escalated"`) {
		t.Errorf("the rules file holds\n%s", src)
	}
	// The quiet hours show with the notifications.
	if list := as(t, ts, "ana"); list.Quiet == nil || list.Quiet.From != "19:00" {
		t.Errorf("the notifications name the quiet hours %+v", list.Quiet)
	}

	// Rules that are not valid are not written, and each error is named.
	var failed Error
	res = send(t, ts, "PUT", "/api/v1/notification-rules", "ana", `{"quiet":{"from":"late","to":"07:00"},"warn_at_percent":150}`, &failed)
	if res.StatusCode != http.StatusUnprocessableEntity || len(failed.Errors) != 2 {
		t.Errorf("status %d, %+v: want not-valid with two errors", res.StatusCode, failed)
	}
	// A file with changes that are not committed is not written over.
	factorytest.Write(t, ws, "notifications.json", `{"warn_at_percent": 10}`)
	if res := send(t, ts, "PUT", "/api/v1/notification-rules", "ana", `{"no_quiet":true}`, &failed); res.StatusCode != http.StatusConflict {
		t.Errorf("status %d: want a conflict for a file that a person edited", res.StatusCode)
	}
}

func TestARuleCannotUseAChatChannelThatHasNoAddress(t *testing.T) {
	ws := inRepository(t)
	ts, _ := serveWith(t, ws, opsEngine(), fixture.NewApm())
	// This web API was started without the address of a chat channel.
	serverOf(ts).Notify.Chat = nil

	var rules notify.RulesView
	get(t, ts, "/api/v1/notification-rules", &rules)
	if rules.Chat {
		t.Fatal("the rules say that a chat channel has an address")
	}
	var failed Error
	res := send(t, ts, "PUT", "/api/v1/notification-rules", "ana", `{"chat":{"run-escalated":true}}`, &failed)
	if res.StatusCode != http.StatusUnprocessableEntity || len(failed.Errors) != 1 || !strings.Contains(failed.Errors[0], "The chat channel has no address") {
		t.Errorf("status %d, %+v: want not-valid that names the chat channel", res.StatusCode, failed)
	}
	if _, err := os.Stat(filepath.Join(ws, "notifications.json")); err == nil {
		t.Error("the rules file was written")
	}
	var tested Tested
	send(t, ts, "POST", "/api/v1/notification-rules/test", "ana", "", &tested)
	if tested.OK || !strings.Contains(tested.Message, "has no address") {
		t.Errorf("the test says %+v", tested)
	}
}

func TestATestMessageGoesToTheChatChannel(t *testing.T) {
	ts, _ := serveWith(t, fixture.Inbox(t), opsEngine(), fixture.NewApm())
	chat := serverOf(ts).Notify.Chat.(*chatChannel)
	var tested Tested
	if res := send(t, ts, "POST", "/api/v1/notification-rules/test", "ana", "", &tested); res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	if !tested.OK || tested.Message != "The chat channel took the test message." || len(chat.posted) != 1 || !strings.Contains(chat.posted[0], "asked for by ana") {
		t.Errorf("tested %+v, posted %q", tested, chat.posted)
	}
}
