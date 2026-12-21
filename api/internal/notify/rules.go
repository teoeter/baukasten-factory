// Package notify tells people what needs them and what happened in the
// runs. A notification only tells: nothing here records a decision
// (ADR-0044, BR-0704). A notification is worked out from the records of the
// runs each time, and only what a person read and put aside, and what was
// posted to the chat channel, is kept (ADR-0052).
package notify

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// File is the rules file at the root of a workspace. It is JSON: the web
// API uses the standard library only.
const File = "notifications.json"

// The events that a rule is for.
const (
	GateWaits       = "gate-waits"
	RunEscalated    = "run-escalated"
	RunAtLimit      = "run-at-limit"
	ProtectedFile   = "protected-file"
	CostWarning     = "cost-warning"
	GateFailed      = "gate-failed"
	ToolRefused     = "tool-refused"
	RunCompleted    = "run-completed"
	FactoryNotValid = "factory-not-valid"
	// ChannelFailed has no rule: the factory operators are always told in
	// the web UI that the chat channel did not take a message.
	ChannelFailed = "channel-failed"
)

// Who a rule tells.
const (
	TellApprovers = "approvers"
	TellRequester = "requester"
	TellOperators = "operators"
)

// Rule says for one event who is told, by which channel, and what happens
// when nobody answers.
type Rule struct {
	Event string `json:"event"`
	// When and Detail name the event for a person.
	When   string `json:"when"`
	Detail string `json:"detail"`
	// Needs says the event needs a decision of a person.
	Needs bool `json:"needs"`
	// Tell is the group that is told: approvers, requester or operators.
	Tell string `json:"tell"`
	// Chat says a message goes to the chat channel. The web UI is always a
	// channel.
	Chat bool `json:"chat"`
	// AgainAfterMin is after how many minutes the same people are told
	// again, and OperatorsAfterMin after how many the factory operators are
	// told. Zero means never. Both are for an event that needs a person.
	AgainAfterMin     int `json:"again_after_min"`
	OperatorsAfterMin int `json:"operators_after_min"`
}

// Quiet is the quiet hours, as times of the day of the machine of the web
// API: "19:00" to "07:00".
type Quiet struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Groups are the people of the two groups that the rules file names
// (ADR-0051). A group without names is everyone.
type Groups struct {
	Approvers []string `json:"approvers"`
	Operators []string `json:"operators"`
}

// Rules are the rules of the notifications of a workspace.
type Rules struct {
	Groups Groups
	// Quiet is nil when the rules name no quiet hours.
	Quiet *Quiet
	// WarnAtPercent is the share of its cost limit at which a run is told
	// to its requester. Zero means never.
	WarnAtPercent int
	// Rules has one rule for each event, in the order of Default.
	Rules []Rule
}

// Default gives the rules of a workspace without a rules file.
func Default() Rules {
	return Rules{
		Groups:        Groups{Approvers: []string{}, Operators: []string{}},
		WarnAtPercent: 80,
		Rules: []Rule{
			{Event: GateWaits, When: "A gate waits for a person", Detail: "Needs a decision", Needs: true, Tell: TellApprovers, Chat: true, AgainAfterMin: 30, OperatorsAfterMin: 120},
			{Event: RunEscalated, When: "A run is escalated", Detail: "A gate still fails after the last attempt", Needs: true, Tell: TellRequester},
			{Event: RunAtLimit, When: "A run stops at its cost limit", Detail: "Needs a decision", Needs: true, Tell: TellOperators, Chat: true},
			{Event: ProtectedFile, When: "A protected file was changed", Detail: "The run ends without a retry", Tell: TellOperators, Chat: true},
			{Event: CostWarning, When: "A run reaches a share of its cost limit", Detail: "Early warning", Tell: TellRequester},
			{Event: GateFailed, When: "A gate fails and sends findings back", Detail: "The agent works again", Tell: TellRequester},
			{Event: ToolRefused, When: "A tool call is refused", Detail: "An agent asked for a denied tool", Tell: TellOperators},
			{Event: RunCompleted, When: "A run completes", Detail: "With its summary", Tell: TellRequester, Chat: true},
			{Event: FactoryNotValid, When: "The factory or a contract is not valid", Detail: "After a package was added or removed", Tell: TellOperators, Chat: true},
		},
	}
}

// file is the rules file as it is written. A key that is left out keeps
// what Default says.
type file struct {
	Groups *struct {
		Approvers []string `json:"approvers"`
		Operators []string `json:"operators"`
	} `json:"groups,omitempty"`
	QuietHours    *Quiet              `json:"quiet_hours,omitempty"`
	WarnAtPercent *int                `json:"warn_at_percent,omitempty"`
	Rules         map[string]fileRule `json:"rules,omitempty"`
}

type fileRule struct {
	Chat              *bool `json:"chat,omitempty"`
	AgainAfterMin     *int  `json:"again_after_min,omitempty"`
	OperatorsAfterMin *int  `json:"operators_after_min,omitempty"`
}

// NotValidError says what in the rules is not valid, one sentence for each.
type NotValidError struct {
	Errors []string
}

func (e *NotValidError) Error() string { return strings.Join(e.Errors, " ") }

var clock = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

// Parse reads the text of a rules file. Every key is optional.
func Parse(src []byte) (Rules, error) {
	rules := Default()
	var f file
	dec := json.NewDecoder(strings.NewReader(string(src)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return rules, &NotValidError{Errors: []string{fmt.Sprintf("%s is not the JSON of the rules: %v.", File, err)}}
	}
	if f.Groups != nil {
		rules.Groups.Approvers = names(f.Groups.Approvers)
		rules.Groups.Operators = names(f.Groups.Operators)
	}
	rules.Quiet = f.QuietHours
	if f.WarnAtPercent != nil {
		rules.WarnAtPercent = *f.WarnAtPercent
	}
	var unknown []string
	for event, change := range f.Rules {
		at := slices.IndexFunc(rules.Rules, func(r Rule) bool { return r.Event == event })
		if at < 0 {
			unknown = append(unknown, event)
			continue
		}
		rule := &rules.Rules[at]
		if change.Chat != nil {
			rule.Chat = *change.Chat
		}
		if change.AgainAfterMin != nil {
			rule.AgainAfterMin = *change.AgainAfterMin
		}
		if change.OperatorsAfterMin != nil {
			rule.OperatorsAfterMin = *change.OperatorsAfterMin
		}
	}
	found := rules.check()
	slices.Sort(unknown)
	for _, event := range unknown {
		found = append(found, fmt.Sprintf("The rules name the event %q, which the factory does not have.", event))
	}
	if len(found) > 0 {
		return rules, &NotValidError{Errors: found}
	}
	return rules, nil
}

// names trims a list of names and leaves out the empty ones.
func names(list []string) []string {
	out := []string{}
	for _, name := range list {
		if name = strings.TrimSpace(name); name != "" {
			out = append(out, name)
		}
	}
	return out
}

// check names everything in the rules that is not valid.
func (r Rules) check() []string {
	var found []string
	if r.Quiet != nil && (!clock.MatchString(r.Quiet.From) || !clock.MatchString(r.Quiet.To)) {
		found = append(found, "The quiet hours need two times of the day, such as 19:00 and 07:00.")
	}
	if r.Quiet != nil && r.Quiet.From == r.Quiet.To && clock.MatchString(r.Quiet.From) {
		found = append(found, "The quiet hours start and end at the same time. Leave them out to have none.")
	}
	if r.WarnAtPercent < 0 || r.WarnAtPercent > 100 {
		found = append(found, "The share of the cost limit to warn at is a number from 0 to 100. 0 means no warning.")
	}
	for _, rule := range r.Rules {
		switch {
		case rule.AgainAfterMin < 0 || rule.OperatorsAfterMin < 0:
			found = append(found, fmt.Sprintf("The times of the rule %q must not be below zero. Zero means never.", rule.Event))
		case !rule.Needs && (rule.AgainAfterMin > 0 || rule.OperatorsAfterMin > 0):
			found = append(found, fmt.Sprintf("The rule %q waits for nobody, so nobody can be told again.", rule.Event))
		case rule.AgainAfterMin > 0 && rule.OperatorsAfterMin > 0 && rule.OperatorsAfterMin <= rule.AgainAfterMin:
			found = append(found, fmt.Sprintf("The rule %q tells the factory operators before it tells again. Give the factory operators the later time.", rule.Event))
		}
	}
	return found
}

// Text gives the rules as the text of a rules file: every key, so that a
// person who opens the file sees what holds.
func (r Rules) Text() []byte {
	f := file{Rules: map[string]fileRule{}}
	f.Groups = &struct {
		Approvers []string `json:"approvers"`
		Operators []string `json:"operators"`
	}{names(r.Groups.Approvers), names(r.Groups.Operators)}
	f.QuietHours = r.Quiet
	f.WarnAtPercent = &r.WarnAtPercent
	for _, rule := range r.Rules {
		out := fileRule{Chat: &rule.Chat}
		if rule.Needs {
			out.AgainAfterMin, out.OperatorsAfterMin = &rule.AgainAfterMin, &rule.OperatorsAfterMin
		}
		f.Rules[rule.Event] = out
	}
	raw, _ := json.MarshalIndent(f, "", "  ")
	return append(raw, '\n')
}

// Load reads the rules of a workspace, and whether it has a rules file. A
// workspace without one has the rules of Default.
func Load(workspace string) (Rules, bool, error) {
	src, err := os.ReadFile(filepath.Join(workspace, File))
	if errors.Is(err, fs.ErrNotExist) {
		return Default(), false, nil
	}
	if err != nil {
		return Default(), false, err
	}
	rules, err := Parse(src)
	return rules, true, err
}

// Of gives the rule of an event.
func (r Rules) Of(event string) Rule {
	for _, rule := range r.Rules {
		if rule.Event == event {
			return rule
		}
	}
	// The factory operators are told what has no rule.
	return Rule{Event: event, Tell: TellOperators}
}

// in reports whether a person is in a group. A group without names is
// everyone, and upper and lower case do not count.
func in(group []string, person string) bool {
	if len(group) == 0 {
		return true
	}
	return slices.ContainsFunc(group, func(name string) bool { return strings.EqualFold(strings.TrimSpace(name), strings.TrimSpace(person)) })
}

// Operator reports whether a person is a factory operator.
func (r Rules) Operator(person string) bool { return in(r.Groups.Operators, person) }

// Tells reports whether a rule tells a person. requester is the person who
// started the run of the event: nobody means everyone.
func (r Rules) Tells(rule Rule, person, requester string) bool {
	switch rule.Tell {
	case TellApprovers:
		return in(r.Groups.Approvers, person)
	case TellRequester:
		return requester == "" || strings.EqualFold(strings.TrimSpace(requester), strings.TrimSpace(person))
	default:
		return r.Operator(person)
	}
}

// QuietAt reports whether a moment is in the quiet hours. The hours can go
// over midnight.
func (r Rules) QuietAt(t time.Time) bool {
	if r.Quiet == nil || !clock.MatchString(r.Quiet.From) || !clock.MatchString(r.Quiet.To) {
		return false
	}
	now := t.Format("15:04")
	if r.Quiet.From < r.Quiet.To {
		return now >= r.Quiet.From && now < r.Quiet.To
	}
	return now >= r.Quiet.From || now < r.Quiet.To
}
