package notify

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestTheRulesOfAWorkspaceWithoutAFileTellEveryone(t *testing.T) {
	rules, exists, err := Load(t.TempDir())
	if err != nil || exists || len(rules.Rules) != 9 || rules.WarnAtPercent != 80 || rules.Quiet != nil {
		t.Fatalf("the rules are %+v, exists=%v, %v", rules, exists, err)
	}
	waits := rules.Of(GateWaits)
	if !waits.Needs || waits.Tell != TellApprovers || !waits.Chat || waits.AgainAfterMin != 30 || waits.OperatorsAfterMin != 120 {
		t.Errorf("the rule of a gate that waits is %+v", waits)
	}
	// A group without names is everyone, and a run that names nobody has
	// everyone as its requester.
	for _, rule := range rules.Rules {
		if !rules.Tells(rule, "ana", "") {
			t.Errorf("the rule %s does not tell ana", rule.Event)
		}
	}
	if rules.Tells(rules.Of(RunEscalated), "ana", "ben") {
		t.Error("ana is told about a run that ben started")
	}
}

func TestParseReadsWhatTheFileChangesAndKeepsTheRest(t *testing.T) {
	rules, err := Parse([]byte(`{
		"groups": {"approvers": ["Ana", " ben "], "operators": ["teo", ""]},
		"quiet_hours": {"from": "19:00", "to": "07:00"},
		"warn_at_percent": 50,
		"rules": {"gate-waits": {"again_after_min": 10, "operators_after_min": 60}, "run-escalated": {"chat": true}}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(rules.Groups.Approvers) != 2 || len(rules.Groups.Operators) != 1 || rules.WarnAtPercent != 50 {
		t.Errorf("the rules are %+v", rules)
	}
	if w := rules.Of(GateWaits); !w.Chat || w.AgainAfterMin != 10 || w.OperatorsAfterMin != 60 {
		t.Errorf("the rule of a gate that waits is %+v", w)
	}
	if !rules.Of(RunEscalated).Chat || rules.Of(RunCompleted).Tell != TellRequester {
		t.Error("a changed rule or a rule that the file does not name is wrong")
	}
	// Upper and lower case do not count in a name.
	if !rules.Tells(rules.Of(GateWaits), "ana", "") || !rules.Tells(rules.Of(GateWaits), "BEN", "") || rules.Tells(rules.Of(GateWaits), "teo", "") {
		t.Error("the approvers are not ana and ben alone")
	}
	if !rules.Operator("teo") || rules.Operator("ana") {
		t.Error("the factory operators are not teo alone")
	}

	// The text of the rules is a file that gives the same rules again.
	again, err := Parse(rules.Text())
	if err != nil || string(again.Text()) != string(rules.Text()) {
		t.Errorf("the text of the rules does not give the same rules: %v\n%s", err, rules.Text())
	}
	if !strings.Contains(string(rules.Text()), `"approvers": [`) || !strings.HasSuffix(string(rules.Text()), "}\n") {
		t.Errorf("the text is\n%s", rules.Text())
	}
}

func TestParseNamesEverythingThatIsNotValid(t *testing.T) {
	for name, c := range map[string]struct{ src, want string }{
		"no JSON":                   {`rules: yaml`, "is not the JSON of the rules"},
		"a key it does not have":    {`{"people": []}`, "is not the JSON of the rules"},
		"an event it does not have": {`{"rules": {"run-exploded": {"chat": true}}}`, `the event "run-exploded"`},
		"a time that is none":       {`{"quiet_hours": {"from": "7pm", "to": "07:00"}}`, "two times of the day"},
		"the same time twice":       {`{"quiet_hours": {"from": "07:00", "to": "07:00"}}`, "start and end at the same time"},
		"a share above 100":         {`{"warn_at_percent": 120}`, "a number from 0 to 100"},
		"a time below zero":         {`{"rules": {"gate-waits": {"again_after_min": -5}}}`, "must not be below zero"},
		"again without a wait":      {`{"rules": {"run-completed": {"again_after_min": 5}}}`, "waits for nobody"},
		"operators first":           {`{"rules": {"gate-waits": {"again_after_min": 60, "operators_after_min": 30}}}`, "the later time"},
	} {
		_, err := Parse([]byte(c.src))
		var notValid *NotValidError
		if !errors.As(err, &notValid) || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: the error is %v, want one with %q", name, err, c.want)
		}
	}
}

func TestQuietHoursCanGoOverMidnight(t *testing.T) {
	at := func(clock string) time.Time {
		t, _ := time.Parse("2006-01-02 15:04", "2026-12-21 "+clock)
		return t
	}
	night := Rules{Quiet: &Quiet{From: "19:00", To: "07:00"}}
	for clock, want := range map[string]bool{"18:59": false, "19:00": true, "23:30": true, "06:59": true, "07:00": false, "12:00": false} {
		if got := night.QuietAt(at(clock)); got != want {
			t.Errorf("at %s the night is quiet=%v, want %v", clock, got, want)
		}
	}
	noon := Rules{Quiet: &Quiet{From: "12:00", To: "13:00"}}
	if !noon.QuietAt(at("12:30")) || noon.QuietAt(at("13:00")) || (Rules{}).QuietAt(at("12:30")) {
		t.Error("quiet hours within a day, or none, are wrong")
	}
}
