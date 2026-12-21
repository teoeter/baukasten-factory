package view

import (
	"github.com/teoeter/baukasten-factory/core/intent"
	"github.com/teoeter/baukasten-factory/core/ops"
)

// Start is what a person needs to know before a run starts: whether the
// workspace is clean, what a run may cost, and how an intent is written.
type Start struct {
	// Changed are the files of the workspace with changes that are not
	// committed. A run does not start while there are any (BR-0208).
	Changed []string `json:"changed"`
	// LimitUSD is the cost limit of a run, and LimitUSDPerTask what each
	// task of a plan adds. Zero means no limit.
	LimitUSD        float64 `json:"limit_usd"`
	LimitUSDPerTask float64 `json:"limit_usd_per_task"`
	// Intents is the folder of the workspace that holds the intents.
	Intents string `json:"intents"`
	// Sections are the sections of an intent, in their order.
	Sections []Section `json:"sections"`
	// Opening is the first question of an interview.
	Opening string `json:"opening"`
}

// Section is one section of an intent.
type Section struct {
	Name     string `json:"name"`
	Question string `json:"question"`
	Guide    string `json:"guide"`
	// MayBeNone says "None." is an answer.
	MayBeNone bool `json:"may_be_none"`
}

// Start reads what the sheet to start a run shows.
func (w Workspace) Start() Start {
	_, changed := ops.Origin(w.Dir)
	_, lim := w.open()
	out := Start{
		Changed:         append([]string{}, changed...),
		LimitUSD:        lim.base,
		LimitUSDPerTask: lim.perTask,
		Intents:         intent.Dir,
		Sections:        []Section{},
		Opening:         intent.Opening,
	}
	for _, s := range intent.Sections {
		out.Sections = append(out.Sections, Section{Name: s.Name, Question: s.Question, Guide: s.Guide, MayBeNone: s.MayBeNone})
	}
	return out
}
