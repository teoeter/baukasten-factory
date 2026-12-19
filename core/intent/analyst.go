package intent

import "context"

// Opening is the first question of every interview. It costs nothing: the
// analyst is asked only when a person has answered it.
const Opening = "What should change, and why? A sentence or two is enough to start."

// MaxQuestions is how many questions an interview asks at most, the opening
// included. Then the analyst writes the intent from what it has.
const MaxQuestions = 12

// Turn is one question of an interview and what the person answered.
type Turn struct {
	Question string
	Answer   string
}

// Reply is what the analyst says next in an interview: one more question,
// or the intent.
type Reply struct {
	// Question is the next question. It is empty when the interview is over.
	Question string
	// Suggestion is the answer the analyst would give, for the person to
	// take or to correct. It may be empty.
	Suggestion string
	// Doc is the intent, when the interview is over.
	Doc *Doc
	// CostUSD is what the call cost.
	CostUSD float64
}

// Draft is an intent written from another text.
type Draft struct {
	Doc Doc
	// CostUSD is what the call cost.
	CostUSD float64
}

// Analyst is the model that helps a person write an intent. It asks what an
// analyst would ask: scope, users, constraints, and what success looks like.
type Analyst interface {
	// Draft sorts a ticket, or any other text that asks for a change, into
	// the sections of an intent. It leaves a section empty where the text
	// says nothing: it does not make things up.
	Draft(ctx context.Context, source string) (Draft, error)
	// Interview takes what was asked and answered so far and replies with
	// the next question, one at a time. It replies with the intent when
	// nothing is left to ask, or when finish says the person has had enough.
	Interview(ctx context.Context, turns []Turn, finish bool) (Reply, error)
}
