package notify_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/teoeter/baukasten-factory/api/internal/fixture"
	"github.com/teoeter/baukasten-factory/api/internal/notify"
	"github.com/teoeter/baukasten-factory/api/internal/store"
	"github.com/teoeter/baukasten-factory/api/internal/view"
	"github.com/teoeter/baukasten-factory/core/factorytest"
	"github.com/teoeter/baukasten-factory/core/journal"
)

var ctx = context.Background()

// channel is a chat channel that keeps what it was given. It fails when
// fail is set.
type channel struct {
	posted []string
	fail   error
}

func (c *channel) Post(_ context.Context, text string) error {
	if c.fail != nil {
		return c.fail
	}
	c.posted = append(c.posted, text)
	return nil
}

// desk is the notifications of the workspace of the inbox at the moment of
// the fixture: the approval waits for 17 minutes. The web API started two
// days before, so that nothing counts as old.
func desk(t *testing.T) (*notify.Desk, *channel, *time.Time) {
	t.Helper()
	ws := fixture.Inbox(t)
	for _, args := range [][]string{{"config", "user.name", "service"}, {"config", "user.email", "service@example.com"}, {"config", "commit.gpgsign", "false"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = ws
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	now := fixture.Now
	chat := &channel{}
	return &notify.Desk{
		Workspace: view.Workspace{Dir: ws},
		Store:     &store.Store{Dir: t.TempDir()},
		Chat:      chat,
		URL:       "https://factory.example/",
		Now:       func() time.Time { return now },
		Started:   fixture.Now.Add(-48 * time.Hour),
	}, chat, &now
}

func rules(t *testing.T, d *notify.Desk, text string) {
	t.Helper()
	factorytest.Write(t, d.Workspace.Dir, notify.File, text)
}

func events(list []notify.Notification) []string {
	out := []string{}
	for _, n := range list {
		out = append(out, n.Event)
	}
	return out
}

func TestTheListShowsWhatNeedsThePersonBeforeWhatHappened(t *testing.T) {
	d, _, _ := desk(t)
	list, err := d.List("ana")
	if err != nil {
		t.Fatal(err)
	}
	// Without a rules file everyone is told what needs a person, in the
	// order of the inbox. The run that failed its gate is told to ana, who
	// started it.
	if got := events(list.Needs); !slices.Equal(got, []string{notify.GateWaits, notify.RunEscalated, notify.RunAtLimit}) {
		t.Fatalf("what needs ana is %v", got)
	}
	approval := list.Needs[0]
	if approval.Run != fixture.ApprovalRunID || approval.Text != "May this change pass review?" || approval.Wait == nil || approval.Wait.Files != 4 || !approval.At.Equal(fixture.Now.Add(-17*time.Minute)) {
		t.Errorf("the approval is %+v", approval)
	}
	if escalated := list.Needs[1]; escalated.Text != "Review failed three times. What now?" || escalated.Wait.Findings != 8 {
		t.Errorf("the failed gate is %+v", escalated)
	}
	if !strings.HasPrefix(list.Needs[2].Text, "This run spent its $") {
		t.Errorf("the cost limit asks %q", list.Needs[2].Text)
	}
	for _, n := range list.Needs {
		if !n.Needs || !n.New || n.Told != 1 || !n.AsideUntil.IsZero() {
			t.Errorf("%s: needs=%v new=%v told=%d aside=%v", n.Event, n.Needs, n.New, n.Told, n.AsideUntil)
		}
	}

	// What happened holds only the last day, the newest first, and nothing
	// that needs a person.
	if len(list.Happened) == 0 {
		t.Fatal("nothing happened")
	}
	for i, n := range list.Happened {
		if n.Needs || fixture.Now.Sub(n.At) > 24*time.Hour {
			t.Errorf("%s of %s at %v does not belong to what happened in the last day", n.Event, n.Run, n.At)
		}
		if i > 0 && n.At.After(list.Happened[i-1].At) {
			t.Errorf("what happened is not sorted: %v after %v", n.At, list.Happened[i-1].At)
		}
	}
	if list.New != len(list.Needs)+len(list.Happened) {
		t.Errorf("%d are new, want all %d", list.New, len(list.Needs)+len(list.Happened))
	}

	// The same thing has the same id each time.
	again, _ := d.List("ana")
	if again.Needs[0].ID != approval.ID || again.Needs[0].ID == again.Needs[1].ID || len(approval.ID) != 16 {
		t.Errorf("the ids are %q and %q", approval.ID, again.Needs[0].ID)
	}
}

func TestARunThatCompletedIsToldToThePersonWhoStartedIt(t *testing.T) {
	d, _, _ := desk(t)
	// ben started the run that completed, ana did not.
	ben, _ := d.List("ben")
	completed := slices.IndexFunc(ben.Happened, func(n notify.Notification) bool { return n.Event == notify.RunCompleted && n.Run == fixture.DoneRunID })
	if completed < 0 {
		t.Fatalf("ben is not told that the run completed: %v", events(ben.Happened))
	}
	if n := ben.Happened[completed]; n.Text != "The run completed" || n.Title == "" || !strings.HasPrefix(n.Detail, "It cost $") {
		t.Errorf("the notification is %+v", n)
	}
	ana, _ := d.List("ana")
	if slices.ContainsFunc(ana.Happened, func(n notify.Notification) bool { return n.Run == fixture.DoneRunID }) {
		t.Error("ana is told about a run that ben started")
	}
	// The failed gate is told to ana, who started that run, and not to ben.
	if slices.Contains(events(ben.Needs), notify.RunEscalated) {
		t.Error("ben is told about the failed gate of a run that ana started")
	}
}

const groups = `{"groups": {"approvers": ["ben"], "operators": ["teo"]}}`

func TestTheRulesFileNamesWhoIsTold(t *testing.T) {
	d, _, _ := desk(t)
	rules(t, d, groups)

	ben, _ := d.List("ben")
	if got := events(ben.Needs); !slices.Equal(got, []string{notify.GateWaits}) {
		t.Errorf("ben, an approver, is told %v", got)
	}
	teo, _ := d.List("teo")
	if got := events(teo.Needs); !slices.Equal(got, []string{notify.RunAtLimit}) {
		t.Errorf("teo, a factory operator, is told %v", got)
	}
	ana, _ := d.List("ana")
	if got := events(ana.Needs); !slices.Equal(got, []string{notify.RunEscalated}) {
		t.Errorf("ana, who started the run that failed, is told %v", got)
	}
}

func TestAWaitThatNobodyAnswersIsToldAgainAndThenToTheOperators(t *testing.T) {
	d, _, now := desk(t)
	rules(t, d, groups)
	waits := func(person string) (notify.Notification, bool) {
		list, err := d.List(person)
		if err != nil {
			t.Fatal(err)
		}
		at := slices.IndexFunc(list.Needs, func(n notify.Notification) bool { return n.Event == notify.GateWaits })
		if at < 0 {
			return notify.Notification{}, false
		}
		return list.Needs[at], true
	}

	// After 17 minutes ben was told once, and reads it.
	first, _ := waits("ben")
	if first.Told != 1 || !first.New {
		t.Fatalf("ben: told %d, new %v", first.Told, first.New)
	}
	if err := d.Read("ben", first.ID); err != nil {
		t.Fatal(err)
	}
	if read, _ := waits("ben"); read.New {
		t.Error("the notification is still new after ben read it")
	}
	if _, told := waits("teo"); told {
		t.Error("the factory operators are told at once")
	}

	// After 30 minutes the approvers are told again: it is new again.
	*now = fixture.Now.Add(20 * time.Minute)
	if again, _ := waits("ben"); again.Told != 2 || !again.New {
		t.Errorf("after 37 minutes ben: told %d, new %v, want 2 and new", again.Told, again.New)
	}
	if _, told := waits("teo"); told {
		t.Error("the factory operators are told before their time")
	}

	// After two hours the factory operators are told, once.
	*now = fixture.Now.Add(2 * time.Hour)
	if ben, _ := waits("ben"); ben.Told != 2 {
		t.Errorf("after two hours the approvers were told %d times, want twice", ben.Told)
	}
	teo, told := waits("teo")
	if !told || teo.Told != 1 || !teo.New {
		t.Errorf("after two hours the factory operators: told=%v %d times, want once", told, teo.Told)
	}
}

func TestADecisionThatIsPutAsideKeepsWaiting(t *testing.T) {
	d, _, now := desk(t)
	list, _ := d.List("ana")
	approval := list.Needs[0]

	if err := d.Aside("ana", approval.ID, true); err != nil {
		t.Fatal(err)
	}
	list, _ = d.List("ana")
	if got := list.Needs[0]; got.ID != approval.ID || !got.AsideUntil.Equal(fixture.Now.Add(time.Hour)) {
		t.Errorf("the notification is %+v, want it still listed and put aside for one hour", got)
	}
	// The run still waits, and the inbox still shows it.
	waiting, _ := d.Workspace.Waiting()
	if len(waiting) != 3 || waiting[0].ID != fixture.ApprovalRunID {
		t.Errorf("the inbox shows %d runs", len(waiting))
	}
	// Another person did not put it aside.
	if ben, _ := d.List("ben"); !ben.Needs[0].AsideUntil.IsZero() {
		t.Error("ben has it put aside too")
	}

	// It comes back after one hour, or when the person takes it back.
	*now = fixture.Now.Add(61 * time.Minute)
	if list, _ = d.List("ana"); !list.Needs[0].AsideUntil.IsZero() {
		t.Error("after one hour it is still put aside")
	}
	*now = fixture.Now
	if err := d.Aside("ana", approval.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := d.Aside("ana", approval.ID, false); err != nil {
		t.Fatal(err)
	}
	if list, _ = d.List("ana"); !list.Needs[0].AsideUntil.IsZero() {
		t.Error("it is still put aside after ana took that back")
	}

	// Only what needs the person can be put aside.
	if err := d.Aside("ana", "no-such-id", true); !errors.Is(err, notify.ErrNotFound) {
		t.Errorf("an id that is none gives %v", err)
	}
	if len(list.Happened) > 0 {
		if err := d.Aside("ana", list.Happened[0].ID, true); !errors.Is(err, notify.ErrNotFound) {
			t.Errorf("what only happened gives %v", err)
		}
	}
}

func TestMarkAllAsReadLeavesNothingNew(t *testing.T) {
	d, _, _ := desk(t)
	before, _ := d.List("ana")
	if before.New == 0 {
		t.Fatal("nothing is new")
	}
	if err := d.Read("ana", before.Needs[1].ID); err != nil {
		t.Fatal(err)
	}
	if one, _ := d.List("ana"); one.New != before.New-1 || one.Needs[1].New || !one.Needs[0].New {
		t.Errorf("after one was read, %d are new, want %d", one.New, before.New-1)
	}
	if err := d.Read("ana", ""); err != nil {
		t.Fatal(err)
	}
	after, _ := d.List("ana")
	if after.New != 0 || len(after.Needs) != 3 {
		t.Errorf("after all were read, %d are new and %d need ana", after.New, len(after.Needs))
	}
	if ben, _ := d.List("ben"); ben.New == 0 {
		t.Error("ben has nothing new after ana read hers")
	}
	if err := d.Read("ana", "no-such-id"); !errors.Is(err, notify.ErrNotFound) {
		t.Errorf("an id that is none gives %v", err)
	}
}

func TestAMessageInTheChatChannelLeadsToTheWebUIAndDecidesNothing(t *testing.T) {
	d, chat, now := desk(t)
	if err := d.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	var approval string
	for _, text := range chat.posted {
		if strings.Contains(text, "May this change pass review?") {
			approval = text
		}
	}
	if approval == "" {
		t.Fatalf("no message asks for the approval: %q", chat.posted)
	}
	for _, want := range []string{"A gate waits for a person.", "review · 4 files", "Open the decision: https://factory.example/inbox/" + fixture.ApprovalRunID, "A reply here records nothing"} {
		if !strings.Contains(approval, want) {
			t.Errorf("the message lacks %q:\n%s", want, approval)
		}
	}
	// One message for the approval, one for the cost limit and one for the
	// run that completed. The failed gate has no chat channel in its rule.
	if len(chat.posted) != 3 || slices.ContainsFunc(chat.posted, func(text string) bool { return strings.Contains(text, "What now?") }) {
		t.Errorf("%d messages: %q", len(chat.posted), chat.posted)
	}

	// Nothing is posted twice.
	if err := d.Tick(ctx); err != nil || len(chat.posted) != 3 {
		t.Errorf("a second round posted again: %d messages, %v", len(chat.posted), err)
	}
	// After the time of the rule the channel is told again, and then that
	// the factory operators are told.
	*now = fixture.Now.Add(20 * time.Minute)
	_ = d.Tick(ctx)
	if len(chat.posted) != 4 || !strings.HasPrefix(chat.posted[3], "Still waiting. A gate waits for a person.") {
		t.Errorf("after 37 minutes: %q", chat.posted[3:])
	}
	*now = fixture.Now.Add(2 * time.Hour)
	_ = d.Tick(ctx)
	if len(chat.posted) != 5 || !strings.HasPrefix(chat.posted[4], "Nobody answered, so the factory operators are told.") {
		t.Errorf("after two hours: %q", chat.posted[4:])
	}
	// The run still waits: no message recorded a decision.
	if waiting, _ := d.Workspace.Waiting(); len(waiting) != 3 {
		t.Errorf("%d runs wait, want 3", len(waiting))
	}
}

func TestInQuietHoursNothingIsPostedAndNothingIsLost(t *testing.T) {
	d, chat, now := desk(t)
	// The moment of the fixture is 12:34.
	rules(t, d, `{"quiet_hours": {"from": "12:00", "to": "13:00"}}`)

	if err := d.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if len(chat.posted) != 0 {
		t.Fatalf("in the quiet hours %d messages were posted: %q", len(chat.posted), chat.posted)
	}
	// The web UI shows everything all the same.
	if list, _ := d.List("ana"); len(list.Needs) != 3 {
		t.Errorf("the web UI shows %d that need ana, want 3", len(list.Needs))
	}

	// When the quiet hours end, what still waits is posted. What only
	// happened in them is not.
	*now = fixture.Now.Add(30 * time.Minute)
	_ = d.Tick(ctx)
	if len(chat.posted) != 2 {
		t.Fatalf("after the quiet hours %d messages: %q", len(chat.posted), chat.posted)
	}
	for _, text := range chat.posted {
		if !strings.Contains(text, "Open the decision") {
			t.Errorf("a message of what only happened was posted late:\n%s", text)
		}
	}
}

func TestAChannelThatFailsDoesNotLoseTheNotification(t *testing.T) {
	d, chat, _ := desk(t)
	rules(t, d, `{"groups": {"operators": ["teo"]}}`)
	chat.fail = errors.New("the chat channel answered 500: gone")

	if err := d.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	// The notification is in the web UI.
	if ana, _ := d.List("ana"); len(ana.Needs) == 0 || slices.Contains(events(ana.Happened), notify.ChannelFailed) {
		t.Errorf("ana, no factory operator: needs %v, happened %v", events(ana.Needs), events(ana.Happened))
	}
	// The factory operators see that the channel failed.
	teo, _ := d.List("teo")
	failed := slices.IndexFunc(teo.Happened, func(n notify.Notification) bool { return n.Event == notify.ChannelFailed })
	if failed < 0 || teo.Happened[failed].Detail != "the chat channel answered 500: gone" {
		t.Fatalf("teo is not shown the failure: %+v", teo.Happened)
	}

	// The message is not tried again and again.
	chat.fail = nil
	_ = d.Tick(ctx)
	if len(chat.posted) != 0 {
		t.Errorf("a failed message was posted again: %q", chat.posted)
	}
}

func TestWhatHappenedBeforeTheWebAPIStartedIsNotPosted(t *testing.T) {
	d, chat, _ := desk(t)
	d.Started = fixture.Now
	_ = d.Tick(ctx)
	// The runs that wait are posted. The run that completed the day before
	// is not.
	if len(chat.posted) != 2 || slices.ContainsFunc(chat.posted, func(text string) bool { return strings.Contains(text, "The run completed") }) {
		t.Errorf("%d messages: %q", len(chat.posted), chat.posted)
	}

	// Without a chat channel nothing is posted and nothing fails.
	d.Chat = nil
	if err := d.Tick(ctx); err != nil {
		t.Errorf("a round without a chat channel: %v", err)
	}
}

func git(t *testing.T, ws string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = ws
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestAChangedRuleIsWrittenToTheWorkspaceAndHoldsForTheNextEvent(t *testing.T) {
	d, chat, now := desk(t)
	ws := d.Workspace.Dir
	rules(t, d, `{"rules": {"run-completed": {"chat": false}, "gate-waits": {"chat": false}, "run-at-limit": {"chat": false}}}`)
	git(t, ws, "add", notify.File)
	git(t, ws, "commit", "--quiet", "--message", "rules")
	_ = d.Tick(ctx)
	if len(chat.posted) != 0 {
		t.Fatalf("with the chat channel off, %d messages: %q", len(chat.posted), chat.posted)
	}

	commit, err := d.SetRules("ana", notify.Change{Chat: map[string]bool{notify.RunCompleted: true}, Quiet: &notify.Quiet{From: "19:00", To: "07:00"}})
	if err != nil {
		t.Fatal(err)
	}
	if commit == "" || commit != git(t, ws, "rev-parse", "HEAD") {
		t.Errorf("the commit is %q, want the head", commit)
	}
	if who := git(t, ws, "log", "-1", "--format=%an|%s"); who != "ana|Set who is told by the factory, and how" {
		t.Errorf("the commit is %q", who)
	}
	if files := git(t, ws, "show", "--name-only", "--format=", "HEAD"); files != notify.File {
		t.Errorf("the commit holds %q, want the rules file alone", files)
	}
	view := d.Rules()
	if !view.Exists || view.Quiet == nil || view.Quiet.From != "19:00" || len(view.Problems) != 0 {
		t.Errorf("the rules are %+v", view)
	}
	for _, rule := range view.Rules {
		switch rule.Event {
		case notify.RunCompleted:
			if !rule.Chat {
				t.Error("the rule of a run that completes has no chat channel")
			}
		case notify.GateWaits, notify.RunAtLimit:
			if rule.Chat {
				t.Errorf("the rule %s got the chat channel back", rule.Event)
			}
		}
	}

	// A run completes: the chat channel gets a message.
	done := fixture.Older()
	done.ID, done.UpdatedAt = "20261219-123000-ffff", fixture.Now.Add(time.Minute)
	done.Acts = []journal.Act{{What: journal.ActStarted, By: "ana", At: done.StartedAt}}
	fixture.Save(t, ws, done)
	*now = fixture.Now.Add(2 * time.Minute)
	_ = d.Tick(ctx)
	if len(chat.posted) != 1 || !strings.Contains(chat.posted[0], "A run completes.") || !strings.Contains(chat.posted[0], "Open the run: https://factory.example/runs/20261219-123000-ffff") {
		t.Errorf("after the run completed: %q", chat.posted)
	}
}

func TestARuleThatIsNotValidIsNotWritten(t *testing.T) {
	d, _, _ := desk(t)
	ws := d.Workspace.Dir
	head := git(t, ws, "rev-parse", "HEAD")
	d.Chat = nil

	var notValid *notify.NotValidError
	_, err := d.SetRules("ana", notify.Change{Chat: map[string]bool{notify.RunEscalated: true}})
	if !errors.As(err, &notValid) || !strings.Contains(err.Error(), "The chat channel has no address") {
		t.Fatalf("the error is %v, want that the chat channel has no address", err)
	}
	for _, change := range []notify.Change{
		{Quiet: &notify.Quiet{From: "late", To: "07:00"}},
		{WarnAtPercent: new(int)},
		{Chat: map[string]bool{"run-exploded": false}},
	} {
		if change.WarnAtPercent != nil {
			*change.WarnAtPercent = 150
		}
		if _, err := d.SetRules("ana", change); !errors.As(err, &notValid) {
			t.Errorf("%+v: the error is %v, want a NotValidError", change, err)
		}
	}
	if _, err := os.Stat(filepath.Join(ws, notify.File)); err == nil || git(t, ws, "rev-parse", "HEAD") != head {
		t.Error("the rules file was written")
	}

	// Turning a channel off needs no address, and the share to warn at is saved.
	share := 60
	if _, err := d.SetRules("ana", notify.Change{Chat: map[string]bool{notify.GateWaits: false}, WarnAtPercent: &share}); err != nil {
		t.Fatal(err)
	}
	if view := d.Rules(); view.WarnAtPercent != 60 || view.Chat {
		t.Errorf("the rules are %+v", view)
	}

	// A file that a person edited is not written over.
	factorytest.Write(t, ws, notify.File, `{"warn_at_percent": 10}`)
	var conflict *notify.ConflictError
	if _, err := d.SetRules("ana", notify.Change{NoQuiet: true}); !errors.As(err, &conflict) || !strings.Contains(err.Error(), "has changes that are not committed") {
		t.Errorf("the error is %v, want a ConflictError", err)
	}
	// A file that is not valid is shown with what is wrong, and the rules of
	// a workspace without a file hold.
	factorytest.Write(t, ws, notify.File, `{"warn_at_percent": 500}`)
	if view := d.Rules(); len(view.Problems) != 1 || view.WarnAtPercent != 80 {
		t.Errorf("the rules are %+v, want one problem and the rules without a file", view)
	}
}

func TestATestMessageShowsWhetherTheChannelWorks(t *testing.T) {
	d, chat, _ := desk(t)
	ok, said := d.Test(ctx, "ana")
	if !ok || said != "The chat channel took the test message." || len(chat.posted) != 1 || !strings.Contains(chat.posted[0], "A test message of Baukasten Factory, asked for by ana") {
		t.Errorf("ok=%v said=%q posted=%q", ok, said, chat.posted)
	}
	chat.fail = errors.New("the chat channel did not answer: timeout")
	if ok, said := d.Test(ctx, "ana"); ok || !strings.Contains(said, "did not take the test message: the chat channel did not answer: timeout") {
		t.Errorf("ok=%v said=%q", ok, said)
	}
	d.Chat = nil
	if ok, said := d.Test(ctx, "ana"); ok || !strings.Contains(said, "has no address") {
		t.Errorf("ok=%v said=%q", ok, said)
	}
}
