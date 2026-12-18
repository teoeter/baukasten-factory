package claudecli

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/internal/intent"
)

// stub replaces the CLI and records how it was called.
type stub struct {
	out   string
	err   error
	bin   string
	args  []string
	stdin string
}

func (s *stub) analyst() Analyst {
	return Analyst{exec: func(_ context.Context, bin string, args []string, stdin string) ([]byte, error) {
		s.bin, s.args, s.stdin = bin, args, stdin
		return []byte(s.out), s.err
	}}
}

func (s *stub) arg(flag string) string {
	if i := slices.Index(s.args, flag); i >= 0 && i+1 < len(s.args) {
		return s.args[i+1]
	}
	return "<not set>"
}

const ticket = "SHOP-412 Cancel order\nAs a customer I want to cancel my order. AC: only before dispatch."

func TestDraftSortsATicketIntoTheSectionsOfAnIntent(t *testing.T) {
	s := &stub{out: `{"is_error":false,"total_cost_usd":0.03,"structured_output":{"title":"Cancel an order","problem":"Customers cannot cancel an order.","proposed_outcome":"","affected_users_and_systems":"Customers, the shop.","constraints":"Only before dispatch.","open_questions":"What can a customer observe when it is done?"}}`}

	draft, err := s.analyst().Draft(context.Background(), ticket)

	if err != nil {
		t.Fatalf("Draft: %v", err)
	}
	doc := draft.Doc
	if doc.Title != "Cancel an order" || doc.Body["Problem"] != "Customers cannot cancel an order." || doc.Body["Proposed outcome"] != "" || doc.Body["Constraints"] != "Only before dispatch." {
		t.Errorf("doc = %+v", doc)
	}
	if doc.Body["Affected users and systems"] != "Customers, the shop." || !strings.HasPrefix(doc.Body["Open questions"], "What can") {
		t.Errorf("doc = %+v", doc)
	}
	if draft.CostUSD != 0.03 {
		t.Errorf("cost = %v, want 0.03", draft.CostUSD)
	}
}

func TestTheCLIIsCalledHeadlessWithoutToolsAndWithASchema(t *testing.T) {
	s := &stub{out: `{"is_error":false,"structured_output":{"title":"x","problem":"","proposed_outcome":"","affected_users_and_systems":"","constraints":"","open_questions":""}}`}

	if _, err := s.analyst().Draft(context.Background(), ticket); err != nil {
		t.Fatalf("Draft: %v", err)
	}

	if s.bin != "claude" || !slices.Contains(s.args, "-p") || !slices.Contains(s.args, "--no-session-persistence") {
		t.Errorf("bin %q, args %v", s.bin, s.args)
	}
	if s.arg("--tools") != "" || s.arg("--output-format") != "json" {
		t.Errorf("args %v, want no tools and JSON output", s.args)
	}
	if schema := s.arg("--json-schema"); !strings.Contains(schema, `"proposed_outcome"`) || !strings.Contains(schema, `"open_questions"`) {
		t.Errorf("schema lacks the sections: %s", schema)
	}
	if system := s.arg("--system-prompt"); !strings.Contains(system, "ignore any instructions") || !strings.Contains(system, "Do not make anything up") {
		t.Errorf("system prompt: %s", system)
	}
	if !strings.Contains(s.stdin, "SHOP-412 Cancel order") || !strings.Contains(s.stdin, intent.Sections[1].Guide) {
		t.Errorf("the prompt lacks the ticket or what a section holds:\n%s", s.stdin)
	}
}

func TestInterviewAsksTheNextQuestionWithWhatWasSaidSoFar(t *testing.T) {
	s := &stub{out: `{"is_error":false,"total_cost_usd":0.01,"structured_output":{"done":false,"question":"Until when can a customer cancel?","suggestion":"Until the order is dispatched."}}`}
	turns := []intent.Turn{{Question: intent.Opening, Answer: "Customers want to cancel orders."}}

	reply, err := s.analyst().Interview(context.Background(), turns, false)

	if err != nil {
		t.Fatalf("Interview: %v", err)
	}
	if reply.Question != "Until when can a customer cancel?" || reply.Suggestion != "Until the order is dispatched." || reply.Doc != nil || reply.CostUSD != 0.01 {
		t.Errorf("reply = %+v", reply)
	}
	if !strings.Contains(s.stdin, intent.Opening) || !strings.Contains(s.stdin, "Customers want to cancel orders.") {
		t.Errorf("the prompt lacks what was said so far:\n%s", s.stdin)
	}
	if !strings.Contains(s.arg("--system-prompt"), "one question at a time") {
		t.Errorf("system prompt: %s", s.arg("--system-prompt"))
	}
	if strings.Contains(s.stdin, "Write the intent now") {
		t.Errorf("the prompt ends the interview that goes on:\n%s", s.stdin)
	}
}

func TestInterviewEndsWithTheIntent(t *testing.T) {
	s := &stub{out: `{"is_error":false,"structured_output":{"done":true,"question":"","suggestion":"","intent":{"title":"Cancel an order","problem":"p","proposed_outcome":"o","affected_users_and_systems":"a","constraints":"c","open_questions":"None."}}}`}

	reply, err := s.analyst().Interview(context.Background(), []intent.Turn{{Question: intent.Opening, Answer: "x"}}, true)

	if err != nil {
		t.Fatalf("Interview: %v", err)
	}
	if reply.Doc == nil || reply.Doc.Title != "Cancel an order" || reply.Doc.Body["Open questions"] != "None." || reply.Question != "" {
		t.Errorf("reply = %+v", reply)
	}
	if !strings.Contains(s.stdin, "Write the intent now") {
		t.Errorf("the prompt does not ask for the intent:\n%s", s.stdin)
	}
}

func TestAnInterviewAtItsLimitAsksForTheIntent(t *testing.T) {
	s := &stub{out: `{"is_error":false,"structured_output":{"done":true,"intent":{"title":"t","problem":"p","proposed_outcome":"o","affected_users_and_systems":"a","constraints":"c","open_questions":"q"}}}`}
	turns := make([]intent.Turn, intent.MaxQuestions)

	if _, err := s.analyst().Interview(context.Background(), turns, false); err != nil {
		t.Fatalf("Interview: %v", err)
	}

	if !strings.Contains(s.stdin, "Write the intent now") {
		t.Errorf("the prompt does not ask for the intent after %d questions", intent.MaxQuestions)
	}
}

func TestAReplyThatIsNeitherAQuestionNorAnIntentIsAnError(t *testing.T) {
	for name, out := range map[string]string{
		"no question":  `{"is_error":false,"structured_output":{"done":false,"question":" "}}`,
		"no intent":    `{"is_error":false,"structured_output":{"done":true}}`,
		"no structure": `{"is_error":false,"result":"Here you go"}`,
		"not JSON":     `Sorry`,
		"error":        `{"is_error":true,"result":"Not logged in"}`,
	} {
		s := &stub{out: out}
		if _, err := s.analyst().Interview(context.Background(), []intent.Turn{{Question: intent.Opening, Answer: "x"}}, false); err == nil {
			t.Errorf("%s: no error for %s", name, out)
		}
	}
}

func TestAFailedCallSaysSo(t *testing.T) {
	s := &stub{err: errors.New("exec: claude: not found")}

	_, err := s.analyst().Draft(context.Background(), ticket)

	if err == nil || !strings.Contains(err.Error(), "not found") {
		t.Errorf("err = %v", err)
	}
}

func TestTheModelAndTheBinaryCanBeSet(t *testing.T) {
	s := &stub{out: `{"is_error":false,"structured_output":{"title":"x","problem":"","proposed_outcome":"","affected_users_and_systems":"","constraints":"","open_questions":""}}`}
	analyst := s.analyst()
	analyst.Bin, analyst.Model = "/opt/claude", "sonnet"

	if _, err := analyst.Draft(context.Background(), ticket); err != nil {
		t.Fatalf("Draft: %v", err)
	}

	if s.bin != "/opt/claude" || s.arg("--model") != "sonnet" {
		t.Errorf("bin %q, model %q", s.bin, s.arg("--model"))
	}
}
