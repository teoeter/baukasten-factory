// Package intents helps a person write the intent that a run starts from:
// it checks an intent against the rules, has the analyst model review it,
// draft it from a ticket or ask for it in an interview, and saves it in the
// workspace. Each is one operation of the engine that a command or the
// workbench runs too (ADR-0034).
package intents

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/teoeter/baukasten-factory/core/intent"
	"github.com/teoeter/baukasten-factory/core/ops"
)

// Intent is an intent, taken apart: the form that the web UI shows.
type Intent struct {
	Title  string `json:"title"`
	Author string `json:"author"`
	// Sections holds the text of each section, in the order of an intent.
	Sections []Section `json:"sections"`
}

// Section is the text of one section of an intent.
type Section struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

// Check is what the rules say about an intent.
type Check struct {
	Pass     bool      `json:"pass"`
	Findings []Finding `json:"findings"`
}

// Finding is one thing an intent lacks.
type Finding struct {
	// Section names the section. It is empty for the title and the author.
	Section string `json:"section"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

// Review is what the analyst model says about an intent that meets the
// rules.
type Review struct {
	Pass  bool    `json:"pass"`
	Score float64 `json:"score"`
	// PassScore is the score an intent passes at (BR-0604).
	PassScore float64  `json:"pass_score"`
	Model     string   `json:"model"`
	Findings  []Remark `json:"findings"`
}

// Remark is one thing the review found.
type Remark struct {
	Criterion string `json:"criterion"`
	Message   string `json:"message"`
}

// Draft is an intent that the analyst model wrote, and what the call cost.
type Draft struct {
	Intent  Intent  `json:"intent"`
	CostUSD float64 `json:"cost_usd"`
}

// Turn is one question of an interview and what the person answered.
type Turn struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// Reply is what the analyst says next in an interview: one more question,
// or the intent.
type Reply struct {
	// Question is empty when the interview is over.
	Question   string `json:"question"`
	Suggestion string `json:"suggestion"`
	// Intent is the intent, when the interview is over. Nil before.
	Intent  *Intent `json:"intent"`
	CostUSD float64 `json:"cost_usd"`
}

// NotValidError says an intent does not meet the rules.
type NotValidError struct{ Findings []Finding }

func (e *NotValidError) Error() string {
	messages := []string{}
	for _, f := range e.Findings {
		messages = append(messages, f.Message)
	}
	return "The intent does not meet the rules: " + strings.Join(messages, " ")
}

// Desk does the work of the package for one workspace.
type Desk struct {
	Workspace string
	// Engine is the backends. The zero value means the Claude Code CLI.
	Engine ops.Engine
}

func doc(in Intent) intent.Doc {
	d := intent.Doc{Title: in.Title, Author: in.Author, Body: map[string]string{}}
	for _, s := range in.Sections {
		d.Body[s.Name] = s.Text
	}
	return d
}

func form(d intent.Doc) Intent {
	out := Intent{Title: d.Title, Author: d.Author, Sections: []Section{}}
	if out.Title == intent.TitlePlaceholder {
		out.Title = ""
	}
	for _, s := range intent.Sections {
		out.Sections = append(out.Sections, Section{Name: s.Name, Text: strings.TrimSpace(d.Body[s.Name])})
	}
	return out
}

// Lint says what an intent lacks, by the rules. It costs nothing.
func Lint(in Intent) Check {
	out := Check{Findings: []Finding{}}
	for _, f := range intent.Lint(doc(in).Markdown()) {
		out.Findings = append(out.Findings, Finding{Section: f.Section, Rule: f.Rule, Message: f.Message})
	}
	out.Pass = len(out.Findings) == 0
	return out
}

// Review has the analyst model score an intent that meets the rules. It
// costs one call of a model. An intent that does not meet the rules gives a
// NotValidError and costs nothing.
func (d Desk) Review(ctx context.Context, in Intent) (Review, error) {
	if check := Lint(in); !check.Pass {
		return Review{}, &NotValidError{Findings: check.Findings}
	}
	verdict, err := d.Engine.Review(ctx, doc(in).Markdown())
	if err != nil {
		return Review{}, err
	}
	out := Review{Pass: verdict.Score >= intent.PassScore, Score: verdict.Score, PassScore: intent.PassScore, Model: verdict.Model, Findings: []Remark{}}
	for _, f := range verdict.Findings {
		out.Findings = append(out.Findings, Remark{Criterion: f.Criterion, Message: f.Message})
	}
	return out, nil
}

// Draft has the analyst model sort the text of a ticket into an intent.
func (d Desk) Draft(ctx context.Context, source, author string) (Draft, error) {
	draft, err := d.Engine.Draft(ctx, source)
	if err != nil {
		return Draft{}, err
	}
	if draft.Doc.Author == "" {
		draft.Doc.Author = author
	}
	return Draft{Intent: form(draft.Doc), CostUSD: draft.CostUSD}, nil
}

// Interview gives the next question of an interview, or the intent when
// finish is set or nothing is left to ask.
func (d Desk) Interview(ctx context.Context, turns []Turn, finish bool, author string) (Reply, error) {
	asked := []intent.Turn{}
	for _, t := range turns {
		asked = append(asked, intent.Turn{Question: t.Question, Answer: t.Answer})
	}
	reply, err := d.Engine.Interview(ctx, asked, finish)
	if err != nil {
		return Reply{}, err
	}
	out := Reply{Question: reply.Question, Suggestion: reply.Suggestion, CostUSD: reply.CostUSD}
	if reply.Doc != nil {
		if reply.Doc.Author == "" {
			reply.Doc.Author = author
		}
		got := form(*reply.Doc)
		out.Intent = &got
	}
	return out, nil
}

// Save writes an intent into the folder of the intents and returns its
// file, relative to the workspace. An intent that does not meet the rules
// gives a NotValidError and is not saved: a run would start from it.
func (d Desk) Save(in Intent, now time.Time) (string, error) {
	text, err := Text(in)
	if err != nil {
		return "", err
	}
	sess, err := ops.Open(d.Workspace, "")
	if err != nil {
		return "", err
	}
	return sess.SaveIntent(text, "", now)
}

// Text gives an intent as the text of its file. An intent that does not
// meet the rules gives a NotValidError: nothing is saved and no run starts
// from it.
func Text(in Intent) (string, error) {
	if check := Lint(in); !check.Pass {
		return "", &NotValidError{Findings: check.Findings}
	}
	text := doc(in).Markdown()
	if strings.TrimSpace(text) == "" {
		return "", errors.New("the intent has no text")
	}
	return text, nil
}
