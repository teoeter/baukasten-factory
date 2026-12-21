package notify

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/teoeter/baukasten-factory/api/internal/store"
	"github.com/teoeter/baukasten-factory/api/internal/view"
	"github.com/teoeter/baukasten-factory/core/ops"
)

// ErrNotFound says no notification of the person has that id.
var ErrNotFound = errors.New("no such notification")

// ConflictError says the rules cannot be saved now.
type ConflictError struct{ Message string }

func (e *ConflictError) Error() string { return e.Message }

// ToolError says version control did not take the commit of the rules.
type ToolError struct{ Message string }

func (e *ToolError) Error() string { return e.Message }

// Desk is the notifications of one workspace.
type Desk struct {
	Workspace view.Workspace
	Store     *store.Store
	// Chat is the chat channel. Nil means the operator gave no address.
	Chat Chat
	// URL is what a link of a message starts with: where the web UI is.
	URL string
	// Now gives the time. Nil means the clock of the machine.
	Now func() time.Time
	// Started is when the web API started. What happened before it and
	// needs nobody is not posted to the chat channel.
	Started time.Time
	// Idle runs a change of the rules file while no run of this program is
	// at work. Nil runs it at once.
	Idle func(do func() error) error
}

func (d *Desk) now() time.Time {
	if d.Now != nil {
		return d.Now()
	}
	return time.Now()
}

// rules gives the rules of the workspace. Rules that are not valid count as
// the rules of Default: a person must still be told.
func (d *Desk) rules() Rules {
	rules, _, err := Load(d.Workspace.Dir)
	if err != nil {
		return Default()
	}
	return rules
}

// facts works out every notification now, with the ones of the chat
// channel that failed.
func (d *Desk) facts(rules Rules) ([]Notification, error) {
	facts, err := Facts(d.Workspace, rules, d.now())
	if err != nil {
		return nil, err
	}
	sent, _ := d.Store.Sent()
	for key, s := range sent {
		if s.Error == "" || d.now().Sub(s.At) > day {
			continue
		}
		facts = append(facts, Notification{
			ID: id(ChannelFailed, key), Event: ChannelFailed, At: s.At,
			Text: "The chat channel did not take a message", Detail: s.Error,
		})
	}
	return facts, nil
}

// List gives the notifications of one person.
func (d *Desk) List(person string) (Listing, error) {
	rules := d.rules()
	facts, err := d.facts(rules)
	if err != nil {
		return Listing{}, err
	}
	state, err := d.Store.Person(person)
	if err != nil {
		return Listing{}, err
	}
	return For(person, facts, rules, state, d.now()), nil
}

// change loads what a person did, lets do change it for the notifications
// the person has now, and saves it without what is no longer a
// notification.
func (d *Desk) change(person string, do func(state *store.Person, mine []Notification) error) error {
	rules := d.rules()
	facts, err := d.facts(rules)
	if err != nil {
		return err
	}
	state, err := d.Store.Person(person)
	if err != nil {
		return err
	}
	list := For(person, facts, rules, state, d.now())
	mine := append(append([]Notification{}, list.Needs...), list.Happened...)
	if err := do(&state, mine); err != nil {
		return err
	}
	// What is gone from the records needs no state.
	is := map[string]bool{}
	for _, n := range mine {
		is[n.ID] = true
	}
	for key := range state.Read {
		if !is[key] {
			delete(state.Read, key)
		}
	}
	for key, until := range state.Aside {
		if !is[key] || !d.now().Before(until) {
			delete(state.Aside, key)
		}
	}
	return d.Store.SavePerson(person, state)
}

// Read marks one notification of a person as read, or all with an empty
// id.
func (d *Desk) Read(person, which string) error {
	rules := d.rules()
	return d.change(person, func(state *store.Person, mine []Notification) error {
		found := which == ""
		for _, n := range mine {
			if which != "" && n.ID != which {
				continue
			}
			found = true
			told := toldAt(n, rules, person, stage(n, rules.Of(n.Event), d.now()))
			state.Read[n.ID] = told[len(told)-1]
		}
		if !found {
			return ErrNotFound
		}
		return nil
	})
}

// Aside puts a notification that needs the person aside for one hour, or
// takes that back. The run keeps waiting and stays in the inbox (BR-0705).
func (d *Desk) Aside(person, which string, aside bool) error {
	return d.change(person, func(state *store.Person, mine []Notification) error {
		for _, n := range mine {
			if n.ID != which || !n.Needs {
				continue
			}
			if aside {
				state.Aside[n.ID] = d.now().Add(asideFor)
			} else {
				delete(state.Aside, n.ID)
			}
			return nil
		}
		return ErrNotFound
	})
}

// RulesView is the rules as the web UI shows them.
type RulesView struct {
	// File is the rules file, relative to the workspace, and Exists says
	// the workspace has one. Without it the rules are the ones of Default.
	File   string `json:"file"`
	Exists bool   `json:"exists"`
	// Problems says what in the file is not valid. The rules of Default
	// hold then.
	Problems      []string `json:"problems"`
	Groups        Groups   `json:"groups"`
	Quiet         *Quiet   `json:"quiet"`
	WarnAtPercent int      `json:"warn_at_percent"`
	Rules         []Rule   `json:"rules"`
	// Chat says the operator gave the address of a chat channel when the
	// web API started.
	Chat bool `json:"chat"`
}

// Rules gives the rules of the workspace.
func (d *Desk) Rules() RulesView {
	rules, exists, err := Load(d.Workspace.Dir)
	out := RulesView{File: File, Exists: exists, Problems: []string{}, Chat: d.Chat != nil}
	var notValid *NotValidError
	switch {
	case errors.As(err, &notValid):
		out.Problems, rules = notValid.Errors, Default()
	case err != nil:
		out.Problems, rules = []string{err.Error()}, Default()
	}
	out.Groups, out.Quiet, out.WarnAtPercent, out.Rules = rules.Groups, rules.Quiet, rules.WarnAtPercent, rules.Rules
	return out
}

// Change is what a person changes in the rules through the web UI. A nil
// field stays as it is. The groups and the times of a rule are changed in
// the file.
type Change struct {
	// Quiet sets the quiet hours. NoQuiet takes them away.
	Quiet   *Quiet `json:"quiet"`
	NoQuiet bool   `json:"no_quiet"`
	// WarnAtPercent sets the share of the cost limit to warn at.
	WarnAtPercent *int `json:"warn_at_percent"`
	// Chat turns the chat channel of a rule on or off, by its event.
	Chat map[string]bool `json:"chat"`
}

// SetRules changes the rules for the person by and has the engine write
// the rules file and commit it alone (ADR-0053). It gives the commit, which
// is empty when none was made.
func (d *Desk) SetRules(by string, c Change) (string, error) {
	rules, _, err := Load(d.Workspace.Dir)
	if err != nil {
		return "", &NotValidError{Errors: []string{fmt.Sprintf("%s is not valid, so it is not changed here. Repair it by hand first: %v", File, err)}}
	}
	if c.Quiet != nil {
		rules.Quiet = c.Quiet
	}
	if c.NoQuiet {
		rules.Quiet = nil
	}
	if c.WarnAtPercent != nil {
		rules.WarnAtPercent = *c.WarnAtPercent
	}
	problems := []string{}
	for i := range rules.Rules {
		on, named := c.Chat[rules.Rules[i].Event]
		if named {
			rules.Rules[i].Chat = on
		}
	}
	for event := range c.Chat {
		if rules.Of(event).When == "" {
			problems = append(problems, fmt.Sprintf("The factory has no event %q.", event))
		}
	}
	// A rule must not name a channel that has no address.
	if d.Chat == nil {
		for _, rule := range rules.Rules {
			if on, named := c.Chat[rule.Event]; named && on {
				problems = append(problems, fmt.Sprintf("The chat channel has no address, so the rule %q cannot use it. Start the web API with --chat-webhook.", rule.When))
			}
		}
	}
	problems = append(problems, rules.check()...)
	if len(problems) > 0 {
		return "", &NotValidError{Errors: problems}
	}

	var saved ops.Saved
	save := func() error {
		saved, err = ops.SaveFile(d.Workspace.Dir, File, rules.Text(), by, "Set who is told by the factory, and how")
		return err
	}
	if d.Idle != nil {
		err = d.Idle(save)
	} else {
		err = save()
	}
	var (
		uncommitted *ops.UncommittedError
		working     *ops.AtWorkError
		refused     *ops.CommitError
	)
	switch {
	case err == nil:
		return saved.Commit, nil
	case errors.As(err, &uncommitted):
		return "", &ConflictError{Message: fmt.Sprintf("%s has changes that are not committed. Commit or discard them, then save the rules again. Nothing was written.", File)}
	case errors.As(err, &working):
		return "", &ConflictError{Message: fmt.Sprintf("Run %s is at work. The rules file is not written under a session, because a step may protect it. Save the rules when the run has stopped or ended.", working.Run)}
	case errors.As(err, &refused):
		return "", &ToolError{Message: fmt.Sprintf("Version control did not take the commit of %s, so the file is as it was before. It said: %s", File, refused.Output)}
	}
	return "", err
}

// Test posts a test message to the chat channel and says whether the
// channel took it.
func (d *Desk) Test(ctx context.Context, by string) (bool, string) {
	if d.Chat == nil {
		return false, "The chat channel has no address. Start the web API with --chat-webhook, or set FACTORY_CHAT_WEBHOOK."
	}
	text := fmt.Sprintf("A test message of Baukasten Factory, asked for by %s. The factory tells here what needs a person. A reply here records nothing.\n%s", by, d.URL)
	if err := d.Chat.Post(ctx, text); err != nil {
		return false, "The chat channel did not take the test message: " + err.Error()
	}
	return true, "The chat channel took the test message."
}

// Key names one message to the chat channel: a notification at one stage.
func Key(id string, at int) string { return id + "#" + strconv.Itoa(at) }

// Tick posts to the chat channel what the rules send there and was not
// posted yet. In the quiet hours it posts nothing: what needs a person and
// still waits is posted when they end, and what only happened is not
// posted later (BR-0706). A message that the channel does not take is kept
// as failed and not tried again.
func (d *Desk) Tick(ctx context.Context) error {
	if d.Chat == nil {
		return nil
	}
	rules := d.rules()
	facts, err := Facts(d.Workspace, rules, d.now())
	if err != nil {
		return err
	}
	sent, err := d.Store.Sent()
	if err != nil {
		return err
	}
	now := d.now()
	quiet := rules.QuietAt(now)
	changed := false
	alive := map[string]bool{}
	for _, n := range facts {
		rule := rules.Of(n.Event)
		at := stage(n, rule, now)
		// Only the stages that tell somebody: a rule without a second
		// telling goes from the first to the factory operators.
		for s := 1; s <= at; s++ {
			alive[Key(n.ID, s)] = true
		}
		if at == 2 && rule.AgainAfterMin == 0 {
			at = 1
		}
		key := Key(n.ID, at)
		if _, done := sent[key]; done {
			continue
		}
		switch {
		case (quiet || !rule.Chat) && n.Needs:
			// It waits: it is posted when the quiet hours end, or when
			// its rule gets the chat channel.
			continue
		case quiet, !rule.Chat, !n.Needs && n.At.Before(d.Started):
			// What only happened is not posted later.
			sent[key] = store.Sent{At: now, Held: true}
		default:
			record := store.Sent{At: now, OK: true}
			if err := d.Chat.Post(ctx, Message(n, rule, at, d.URL)); err != nil {
				record.OK, record.Error = false, err.Error()
			}
			sent[key] = record
		}
		changed = true
	}
	// What is no longer a notification needs no record, but a failure is
	// kept for a day so that the factory operators see it.
	for key, s := range sent {
		if !alive[key] && (s.Error == "" || now.Sub(s.At) > day) {
			delete(sent, key)
			changed = true
		}
	}
	if !changed {
		return nil
	}
	return d.Store.SaveSent(sent)
}

// Run posts to the chat channel at every interval until ctx ends.
func (d *Desk) Run(ctx context.Context, every time.Duration) {
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		_ = d.Tick(ctx)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
