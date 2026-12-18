package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/internal/check"
	"github.com/teoeter/baukasten-factory/internal/factorytest"
	"github.com/teoeter/baukasten-factory/internal/intent"
	"github.com/teoeter/baukasten-factory/internal/journal"
)

func write(t *testing.T, ws, name, content string) string {
	t.Helper()
	factorytest.Write(t, ws, name, content)
	return filepath.Join(ws, name)
}

func TestIntentNewWritesTheTemplateAndPrintsWhere(t *testing.T) {
	ws := workspace(t, passing)

	code, stdout, stderr := run(ws, nil, "intent", "new", "Cancel an order", "--author", "ana")

	if code != 0 || !strings.Contains(stdout, "intents/") || !strings.Contains(stdout, "-cancel-an-order/intent.md") {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	saved, err := os.ReadFile(filepath.Join(ws, strings.TrimSpace(stdout)))
	if err != nil || !strings.HasPrefix(string(saved), "# Intent: Cancel an order\nAuthor: ana. Status: draft.\n") || !strings.Contains(string(saved), "## Problem\n<!-- "+intent.Sections[0].Guide) {
		t.Errorf("saved %q, %v; want the template with its guidance", saved, err)
	}
}

func TestIntentLintPassesAnIntentWithAllSections(t *testing.T) {
	ws := workspace(t, passing)
	file := write(t, ws, "intents/a/intent.md", factorytest.Intent)

	code, stdout, stderr := run(ws, nil, "intent", "lint", file)

	if code != 0 || !strings.Contains(stdout, "meets the rules of an intent") {
		t.Errorf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestIntentLintFailsWithTheFindingsAndTheirLines(t *testing.T) {
	ws := workspace(t, passing)
	file := write(t, ws, "intents/a/intent.md", strings.Replace(factorytest.Intent, "An order can be cancelled until it is dispatched.", "TBD", 1))

	code, stdout, _ := run(ws, nil, "intent", "lint", file)

	if code != 1 || !strings.Contains(stdout, file+":13: placeholder: \"TBD\" says nothing.") || !strings.Contains(stdout, "1 finding") {
		t.Errorf("code=%d stdout=%q, want exit 1 and the finding at line 13", code, stdout)
	}
}

func TestIntentLintPrintsJSON(t *testing.T) {
	ws := workspace(t, passing)
	file := write(t, ws, "request.md", "Customers can cancel an order.\n")

	code, stdout, _ := run(ws, nil, "intent", "lint", file, "--json")

	var got struct {
		File     string           `json:"file"`
		Pass     bool             `json:"pass"`
		Findings []intent.Finding `json:"findings"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, stdout)
	}
	if code != 1 || got.Pass || got.File != file || len(got.Findings) != 6 || got.Findings[0].Rule != "title" {
		t.Errorf("code=%d, report %+v", code, got)
	}
}

func TestIntentLintAsksTheJudgeOnlyOnRequestAndOnlyWhenTheRulesPass(t *testing.T) {
	ws := workspace(t, passing)
	good := write(t, ws, "intents/a/intent.md", factorytest.Intent)
	bad := write(t, ws, "intents/b/intent.md", "# Intent: x\n")
	weak := &countingJudge{score: 0.5, finding: "The problem names a solution."}

	if code, _, _ := run(ws, weak, "intent", "lint", good); code != 0 || weak.calls != 0 {
		t.Fatalf("code=%d after %d judge call(s); want a pass without the judge", code, weak.calls)
	}
	if code, _, _ := run(ws, weak, "intent", "lint", bad, "--review"); code != 1 || weak.calls != 0 {
		t.Fatalf("code=%d after %d judge call(s); want the rules to fail before the judge is paid", code, weak.calls)
	}

	code, stdout, _ := run(ws, weak, "intent", "lint", good, "--review")
	if code != 1 || weak.calls != 1 || !strings.Contains(stdout, "review: 0.50, below 0.80") || !strings.Contains(stdout, "The problem names a solution.") {
		t.Errorf("code=%d calls=%d stdout=%q", code, weak.calls, stdout)
	}

	strong := &countingJudge{score: 0.9}
	if code, stdout, _ := run(ws, strong, "intent", "lint", good, "--review"); code != 0 || !strings.Contains(stdout, "review: 0.90") {
		t.Errorf("code=%d stdout=%q", code, stdout)
	}
}

func TestIntentDraftWritesAnIntentFromATicket(t *testing.T) {
	ws := workspace(t, passing)
	ticket := write(t, ws, "ticket.txt", "SHOP-412 Cancel order\nAs a customer I want to cancel my order.\n")
	doc := intent.Parse(factorytest.Intent)
	doc.Body["Proposed outcome"] = ""
	analyst := &factorytest.Analyst{Doc: doc}
	var out, errOut bytes.Buffer

	code := App{Stdout: &out, Stderr: &errOut, Analyst: analyst}.Run([]string{"intent", "draft", ticket, "--author", "ben", "--workspace", ws})

	file := strings.TrimSpace(out.String())
	if code != 1 || !strings.HasSuffix(file, "-cancel-an-order/intent.md") {
		t.Fatalf("code=%d stdout=%q stderr=%q; want exit 1 for a draft with a gap, and its file", code, out.String(), errOut.String())
	}
	saved, _ := os.ReadFile(filepath.Join(ws, file))
	if !strings.Contains(string(saved), "Author: ben. Status: draft.") || !strings.Contains(string(saved), "## Proposed outcome\n\n## Affected") {
		t.Errorf("saved:\n%s", saved)
	}
	if !strings.Contains(errOut.String(), "section-empty") || len(analyst.Sources()) != 1 || !strings.Contains(analyst.Sources()[0], "SHOP-412") {
		t.Errorf("stderr=%q sources=%v; want the gap on stderr and the ticket sent to the analyst", errOut.String(), analyst.Sources())
	}
}

func TestProduceRecordsTheFileOfTheRequest(t *testing.T) {
	ws := workspace(t, passing)
	file := write(t, ws, "intents/a/intent.md", factorytest.Intent)

	code, stdout, stderr := produce(ws, &writingAgent{}, "produce", "--request-file", file)

	if code != 0 {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	run, err := journal.Latest(ws)
	if err != nil || run.RequestFile != "intents/a/intent.md" || !strings.HasPrefix(run.Request, "# Intent: Cancel an order") {
		t.Errorf("run %+v, %v", run, err)
	}
	if !strings.Contains(stdout, "request: # Intent: Cancel an order (intents/a/intent.md)") {
		t.Errorf("the report does not name the intent:\n%s", stdout)
	}
}

// countingJudge gives every intent the same score and counts its calls.
type countingJudge struct {
	score   float64
	finding string
	calls   int
}

func (j *countingJudge) Evaluate(context.Context, check.JudgeRequest) (check.JudgeVerdict, error) {
	j.calls++
	verdict := check.JudgeVerdict{Score: j.score}
	if j.finding != "" {
		verdict.Findings = []check.JudgeFinding{{Artifact: "intent.md", Criterion: "problem-not-solution", Message: j.finding}}
	}
	return verdict, nil
}
