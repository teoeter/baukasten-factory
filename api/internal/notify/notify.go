package notify

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/teoeter/baukasten-factory/api/internal/store"
	"github.com/teoeter/baukasten-factory/api/internal/view"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/ops"
)

// day is how far back the list of what happened goes.
const day = 24 * time.Hour

// asideFor is how long a notification that a person puts aside stays away
// (BR-0705).
const asideFor = time.Hour

// Notification is one thing that a person is told. What needs a person
// carries the run that waits, as the inbox gives it.
type Notification struct {
	// ID is made from what the notification is about, so that the same
	// thing has the same id each time it is worked out.
	ID    string `json:"id"`
	Event string `json:"event"`
	// Needs says a person must decide. The run is in the inbox then.
	Needs bool `json:"needs"`
	// At is since when the run waits, or when the thing happened. It is
	// the zero time when the records do not say.
	At    time.Time `json:"at"`
	Run   string    `json:"run"`
	Title string    `json:"title"`
	Loop  string    `json:"loop"`
	Step  string    `json:"step"`
	// Text says what happened, and Detail what it was about.
	Text   string `json:"text"`
	Detail string `json:"detail"`
	// Wait is the run that waits, for a notification that needs a person.
	Wait *view.Wait `json:"wait"`

	// New says the person did not read the notification since they were
	// last told. Told counts how often the person was told. AsideUntil is
	// until when the person put it aside: the zero time when they did not.
	New        bool      `json:"new"`
	Told       int       `json:"told"`
	AsideUntil time.Time `json:"aside_until"`

	// requester is the person who started the run.
	requester string
}

// id makes the id of a notification from what it is about.
func id(parts ...string) string {
	sum := sha1.Sum([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(sum[:8])
}

// WaitID is the id of the notification of a run that waits: the run, why
// it waits, and since when. A run that waits a second time is a new
// notification.
func WaitID(run, kind string, since time.Time) string {
	return id(run, kind, since.UTC().Format(time.RFC3339))
}

// eventOf is the event of each kind of wait.
var eventOf = map[string]string{view.WaitApproval: GateWaits, view.WaitGate: RunEscalated, view.WaitBudget: RunAtLimit}

// Facts works out every notification of a workspace at one moment, for
// nobody in particular: first what needs a person, in the order of the
// inbox, then what happened in the last day, the newest first.
func Facts(ws view.Workspace, rules Rules, now time.Time) ([]Notification, error) {
	records, err := ops.AllRuns(ws.Dir)
	if err != nil {
		return nil, err
	}
	byID := map[string]*journal.Run{}
	for _, rec := range records {
		byID[rec.ID] = rec
	}
	waits, err := ws.Waiting()
	if err != nil {
		return nil, err
	}

	out := []Notification{}
	for _, w := range waits {
		wait := w
		out = append(out, Notification{
			ID: WaitID(w.ID, w.Kind, w.Since), Event: eventOf[w.Kind], Needs: true,
			At: w.Since, Run: w.ID, Title: w.Title, Loop: w.Loop, Step: w.Step,
			Text: Question(w), Wait: &wait, requester: requester(byID[w.ID]),
		})
	}

	happened := []Notification{}
	for _, rec := range records {
		for _, n := range happenedIn(rec) {
			if !n.At.IsZero() && now.Sub(n.At) > day {
				continue
			}
			n.Run, n.Title, n.requester = rec.ID, title(rec), requester(rec)
			happened = append(happened, n)
		}
	}
	if f := ws.Factory(); !f.Valid && len(f.Errors) > 0 {
		happened = append(happened, Notification{
			ID: id(FactoryNotValid, strings.Join(f.Errors, "\n")), Event: FactoryNotValid,
			Text: "The factory is not valid, so no run starts", Detail: f.Errors[0],
		})
	}
	happened = append(happened, warnings(ws, rules, byID)...)
	slices.SortStableFunc(happened, func(a, b Notification) int { return b.At.Compare(a.At) })
	return append(out, happened...), nil
}

// title is the first line of the request of a run.
func title(rec *journal.Run) string {
	first, _, _ := strings.Cut(strings.TrimSpace(rec.Request), "\n")
	return strings.TrimSpace(strings.TrimLeft(first, "# "))
}

// requester is the person who started a run. Empty when its record names
// nobody.
func requester(rec *journal.Run) string {
	if rec == nil {
		return ""
	}
	for _, act := range rec.Acts {
		if act.What == journal.ActStarted {
			return act.By
		}
	}
	return ""
}

// happenedIn reads from the record of one run what happened in it and
// needs nobody.
func happenedIn(rec *journal.Run) []Notification {
	var out []Notification
	// The last gate of a run that failed its gate sent nothing back: the
	// run waits for a person, or a person left it.
	last := -1
	if rec.Status == journal.Failed && rec.Reason == journal.ReasonGate {
		for _, a := range rec.Attempts {
			if a.Gate != nil && a.Gate.Status == "fail" {
				last = a.Seq
			}
		}
	}
	for _, a := range rec.Attempts {
		// An attempt ended when its folder was last written.
		at := rec.UpdatedAt
		if info, err := os.Stat(filepath.Join(rec.Dir(), a.Dir)); err == nil && a.Dir != "" {
			at = info.ModTime().UTC()
		}
		seq := strconv.Itoa(a.Seq)
		if a.Gate != nil && a.Gate.Status == "fail" && a.Seq != last {
			findings := 0
			for _, c := range a.Gate.Checks {
				findings += len(c.Findings)
			}
			out = append(out, Notification{
				ID: id(rec.ID, GateFailed, seq), Event: GateFailed, At: at, Loop: a.Loop, Step: a.Step,
				Text:   fmt.Sprintf("The gate of %s failed at attempt %d", a.Step, a.Attempt),
				Detail: plural(findings, "finding") + " went back to the work",
			})
		}
		if a.Agent != nil {
			for i, call := range a.Agent.Denied {
				out = append(out, Notification{
					ID: id(rec.ID, ToolRefused, seq, strconv.Itoa(i)), Event: ToolRefused, At: at, Loop: a.Loop, Step: a.Step,
					Text: "A tool call was refused: " + call, Detail: "at " + a.Step,
				})
			}
		}
	}
	switch {
	case rec.Status == journal.Completed:
		out = append(out, Notification{
			ID: id(rec.ID, RunCompleted), Event: RunCompleted, At: rec.UpdatedAt,
			Text: "The run completed", Detail: fmt.Sprintf("It cost $%.2f", rec.CostUSD),
		})
	case rec.Status == journal.Failed && rec.Reason == journal.ReasonIntegrity:
		out = append(out, Notification{
			ID: id(rec.ID, ProtectedFile, rec.UpdatedAt.UTC().Format(time.RFC3339)), Event: ProtectedFile, At: rec.UpdatedAt,
			Text: "A protected file was changed, and the run ended", Detail: rec.Message,
		})
	}
	return out
}

func plural(n int, one string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %ss", n, one)
}

// warnings gives the runs that reached the share of their cost limit that
// the rules name. The list of the costs has the cost limit of each run.
func warnings(ws view.Workspace, rules Rules, byID map[string]*journal.Run) []Notification {
	if rules.WarnAtPercent <= 0 {
		return nil
	}
	costs, err := ws.Costs()
	if err != nil {
		return nil
	}
	var out []Notification
	for _, run := range costs.Runs {
		reached := run.LimitUSD > 0 && run.CostUSD >= run.LimitUSD*float64(rules.WarnAtPercent)/100
		// A run that completed, and a run at its limit, say so themselves.
		if !reached || run.Status == journal.Completed || run.Wait == view.WaitBudget {
			continue
		}
		at := time.Time{}
		if rec := byID[run.ID]; rec != nil {
			at = rec.UpdatedAt
		}
		out = append(out, Notification{
			ID: id(run.ID, CostWarning, strconv.Itoa(rules.WarnAtPercent)), Event: CostWarning, At: at,
			Run: run.ID, Title: run.Title, Loop: run.Loop, Step: run.Step, requester: requester(byID[run.ID]),
			Text:   fmt.Sprintf("The run reached %d%% of its cost limit", rules.WarnAtPercent),
			Detail: fmt.Sprintf("$%.2f of $%.2f", run.CostUSD, run.LimitUSD),
		})
	}
	return out
}

// stage is how far the telling of a notification is at a moment: 1 when it
// began, 2 when its rule told the same people again, 3 when it told the
// factory operators. What needs nobody stays at 1.
func stage(n Notification, rule Rule, now time.Time) int {
	if !n.Needs || n.At.IsZero() {
		return 1
	}
	waited := now.Sub(n.At)
	switch {
	case rule.OperatorsAfterMin > 0 && waited >= time.Duration(rule.OperatorsAfterMin)*time.Minute:
		return 3
	case rule.AgainAfterMin > 0 && waited >= time.Duration(rule.AgainAfterMin)*time.Minute:
		return 2
	}
	return 1
}

// toldAt lists the stages at which a person was told a notification, up to
// the stage it is at.
func toldAt(n Notification, rules Rules, person string, at int) []int {
	rule := rules.Of(n.Event)
	var stages []int
	if rules.Tells(rule, person, n.requester) {
		stages = append(stages, 1)
		if at >= 2 && rule.AgainAfterMin > 0 {
			stages = append(stages, 2)
		}
	}
	if at >= 3 && rules.Operator(person) {
		stages = append(stages, 3)
	}
	return stages
}

// Listing is the notifications of one person.
type Listing struct {
	// New counts the notifications that the person did not read.
	New int `json:"new"`
	// Needs is what needs the person, and Happened what happened in the
	// last day.
	Needs    []Notification `json:"needs"`
	Happened []Notification `json:"happened"`
}

// For gives the notifications of one person: the facts that the rules tell
// them, each with whether it is new and whether they put it aside.
func For(person string, facts []Notification, rules Rules, state store.Person, now time.Time) Listing {
	out := Listing{Needs: []Notification{}, Happened: []Notification{}}
	for _, n := range facts {
		told := toldAt(n, rules, person, stage(n, rules.Of(n.Event), now))
		if len(told) == 0 {
			continue
		}
		n.Told = len(told)
		n.New = state.Read[n.ID] < told[len(told)-1]
		if until, ok := state.Aside[n.ID]; ok && now.Before(until) {
			n.AsideUntil = until
		}
		if n.New {
			out.New++
		}
		if n.Needs {
			out.Needs = append(out.Needs, n)
		} else {
			out.Happened = append(out.Happened, n)
		}
	}
	return out
}

// Question is the question that a run that waits asks a person, as the
// inbox asks it.
func Question(w view.Wait) string {
	switch w.Kind {
	case view.WaitApproval:
		if w.AsksAgain {
			return "Files changed after an approval. Approve again?"
		}
		return fmt.Sprintf("May this change pass %s?", w.Step)
	case view.WaitGate:
		return fmt.Sprintf("%s failed %s. What now?", strings.ToUpper(w.Step[:min(1, len(w.Step))])+w.Step[min(1, len(w.Step)):], times(max(w.Attempts, 1)))
	default:
		if w.LimitUSD > 0 {
			return fmt.Sprintf("This run spent its $%.2f. Raise the limit?", w.LimitUSD)
		}
		return "This run stopped at its cost limit. Raise the limit?"
	}
}

func times(n int) string {
	words := []string{"", "once", "twice", "three times", "four times", "five times"}
	if n < len(words) {
		return words[n]
	}
	return fmt.Sprintf("%d times", n)
}
