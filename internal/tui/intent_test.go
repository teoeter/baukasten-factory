package tui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/teoeter/baukasten-factory/internal/check"
	"github.com/teoeter/baukasten-factory/internal/factorytest"
	"github.com/teoeter/baukasten-factory/internal/intent"
	"github.com/teoeter/baukasten-factory/internal/journal"
)

const savedAs = "intents/2026-12-18-cancel-an-order/intent.md"

// newRun opens the workbench on the menu of a new run.
func newRun(t *testing.T) *bench {
	t.Helper()
	b := open(t, factorytest.Workspace(t, factorytest.Passing))
	b.keys("enter")
	return b
}

// pasted opens the review of an intent that was pasted.
func pasted(t *testing.T, text string) *bench {
	t.Helper()
	b := newRun(t)
	b.keys("1")
	b.send(tea.PasteMsg{Content: text})
	b.keys("ctrl+s")
	return b
}

func TestANewRunAsksHowToGiveTheIntentAndSaysWhatAnIntentIs(t *testing.T) {
	b := newRun(t)

	b.has("factory › demo › New run",
		"How do you want to say what the factory should build?",
		"❯ 1 Write or paste the template of an intent, with a line of guidance per section",
		"2 From a ticket paste a Jira ticket · Claude sorts it and shows what it lacks",
		"3 Wizard one section at a time, each with a question and an example",
		"4 Grill me Claude asks one question at a time until the intent is clear",
		"5 Just a sentence a short request without an intent, for a small change",
		"This costs nothing.",
		"What an intent is",
		"Problem, Proposed outcome, Affected users and systems, Constraints, Open questions",
		"no agent may change it",
	)
	b.shows("↑↓ move · enter choose · esc back · ? help · q quit")
	b.golden("intake-100")
}

func TestEveryWayToGiveTheIntentSaysWhatHappensAndWhatItCosts(t *testing.T) {
	b := newRun(t)

	b.keys("down")
	b.has("❯ 2 From a ticket", "One call on your Claude account, a few cents.")
	b.keys("c")
	b.has("pipeline factory intent draft <file with the ticket>")

	b.keys("j", "j")
	b.has("❯ 4 Grill me", "one question at a time, and suggests an answer to each", "at most 12")

	b.keys("end")
	b.has("❯ 5 Just a sentence", `pipeline factory produce "<what to build>"`)
	b.keys("up", "up", "up", "up", "up")
	b.has("❯ 1 Write or paste", `pipeline factory intent new "<title>"`)

	b.keys("esc")
	b.lacks("› New run")
}

func TestWriteOpensTheTemplateAndTheReviewSaysWhatItLacks(t *testing.T) {
	b := newRun(t)

	b.keys("enter")
	b.has("factory › demo › New run › Write",
		"# Intent: <a short title>", "Author: ana. Status: draft.",
		"## Problem", "<!-- "+intent.Sections[0].Guide+" -->",
		"The lines in <!-- --> are guidance and are not saved.",
	)
	b.shows("ctrl+s review · ctrl+o editor · esc back · ctrl+c quit")

	b.keys("ctrl+s")
	b.has("factory › demo › New run › Review", "An intent without a title", "not saved",
		"✗ Title and author", "Give the intent a short title",
		"✗ Problem", "Nothing is written here yet. "+intent.Sections[0].Guide,
		"✗ the rules have 6 findings · e to write what is missing",
	)
	b.shows("e edit · r review by Claude · s save · enter go on to start · esc back · ? help · q quit")
}

func TestLettersAreTextWhileAnIntentIsWritten(t *testing.T) {
	b := newRun(t)
	b.keys("1")

	b.typed("q?c")

	b.has("# Intent: <a short title>q?c")
	if b.quit {
		t.Error("a q in the intent closed the workbench")
	}
	b.keys("esc")
	b.shows("? Drop what you wrote?")
}

func TestAPastedIntentTakesThePlaceOfTheTemplateAndPassesTheRules(t *testing.T) {
	b := pasted(t, factorytest.Intent)

	b.has("Cancel an order", "not saved",
		"✓ Title and author", "✓ Problem", "✓ Proposed outcome", "✓ Affected users and systems", "✓ Constraints", "✓ Open questions",
		"✓ meets the rules of an intent",
		"r asks Claude what rules cannot see",
		"── the intent", "# Intent: Cancel an order", "Customers cannot cancel an order.",
	)
	b.lacks("<a short title>", "<!--")
	b.golden("review-100")
}

func TestTheReviewScrollsWhenTheIntentIsLongerThanTheScreen(t *testing.T) {
	b := pasted(t, factorytest.Intent)
	b.send(tea.WindowSizeMsg{Width: 60, Height: 14})

	b.has("lines 1 to 9 of")
	b.lacks("## Open questions")

	b.keys("end")
	b.has("## Open questions", "None.")
	b.keys("home")
	b.has("lines 1 to 9 of", "Cancel an order")
}

func TestSaveWritesTheIntentIntoTheWorkspace(t *testing.T) {
	b := pasted(t, factorytest.Intent)

	b.keys("s")

	b.has("Saved "+savedAs+".", "Cancel an order "+savedAs)
	b.lacks("not saved")
	if saved, err := os.ReadFile(filepath.Join(b.ws, savedAs)); err != nil || string(saved) != factorytest.Intent {
		t.Errorf("saved %q, %v", saved, err)
	}
	b.keys("c")
	b.has("pipeline factory intent lint " + savedAs + " --review && factory produce --request-file " + savedAs)

	b.keys("esc")
	b.has("How do you want to say what the factory should build?")
}

func TestAnIntentThatIsNotSavedAsksBeforeItIsLeft(t *testing.T) {
	b := pasted(t, factorytest.Intent)

	b.keys("esc")
	b.shows("? Leave the intent? It is not saved: s saves it.")
	b.keys("n")
	b.has("✓ meets the rules of an intent")

	b.keys("esc", "y")
	b.has("How do you want to say what the factory should build?")
}

func TestARunStartsFromTheIntentAndRecordsItsFile(t *testing.T) {
	b := pasted(t, factorytest.Intent)

	b.keys("enter")
	b.has("factory › demo › New run › Review › Start",
		"The factory builds from the intent", "┃ Cancel an order", "┃ "+savedAs,
		"❯ [ Start the run ] 5 steps · no budget limit · the agents use your Claude account",
	)
	b.shows("tab next field · enter start · ctrl+s start · esc back · ? help · q quit")
	b.keys("c")
	b.has("pipeline factory produce --request-file " + savedAs)

	b.keys("enter")

	runs := b.runs()
	if len(runs) != 1 || runs[0].RequestFile != savedAs || runs[0].Request != strings.TrimSpace(factorytest.Intent) || runs[0].Status != journal.Completed {
		t.Fatalf("runs %+v, want one completed run from the intent", runs)
	}
	b.has("factory › demo › "+runs[0].ID, "✓ completed", "# Intent: Cancel an order")

	b.keys("esc")
	b.has("Runs 1 run · the newest completed")
}

func TestTheStepsOfARunFromAnIntentCanBeNarrowed(t *testing.T) {
	b := pasted(t, factorytest.Intent)
	b.keys("enter")

	b.keys("tab", "right")
	b.has("❯ Start at outer/specify")
	b.keys("tab", "tab")
	b.has("❯ [ Start the run ]")
	b.keys("shift+tab", "shift+tab", "shift+tab")
	b.has("❯ [ Start the run ]")

	b.keys("esc")
	b.has("✓ meets the rules of an intent", "Cancel an order "+savedAs)
}

func TestTheIntentOfARunIsNoChangeTheWorkbenchAsksAbout(t *testing.T) {
	ws := factorytest.Workspace(t, factorytest.Passing)
	factorytest.Commit(t, ws)
	b := open(t, ws)
	b.keys("enter", "1")
	b.send(tea.PasteMsg{Content: factorytest.Intent})

	b.keys("ctrl+s", "enter", "enter")

	b.lacks("not committed")
	if runs := b.runs(); len(runs) != 1 || runs[0].Origin.Dirty {
		t.Errorf("runs %+v, want one run that started clean", runs)
	}
}

func TestAnIntentWithFindingsAsksBeforeTheFactoryBuildsFromIt(t *testing.T) {
	b := pasted(t, strings.Replace(factorytest.Intent, "An order can be cancelled until it is dispatched.", "TBD", 1))

	b.has("✗ Constraints", `"TBD" says nothing.`, "✗ the rules have 1 finding")
	b.keys("enter")
	b.has("? The rules have 1 finding. A factory that has to guess builds the wrong thing. Go on anyway?")
	b.keys("n")
	b.lacks("Start the run")

	b.keys("enter", "y")
	b.has("The factory builds from the intent", "Start the run")
}

func TestClaudeReviewsAnIntentOnlyWhenAskedAndOnlyWhenTheRulesPass(t *testing.T) {
	b := pasted(t, strings.Replace(factorytest.Intent, "An order can be cancelled until it is dispatched.", "TBD", 1))
	b.keys("r")
	b.has("Write what the rules miss first")

	b.keys("e")
	b.has("factory › demo › New run › Review › Edit", "TBD")
	b.shows("ctrl+s done · ctrl+o editor · esc back · ctrl+c quit")
	b.keys("backspace", "backspace", "backspace")
	b.typed("None.")
	b.keys("ctrl+s")
	b.has("✓ Constraints", "✓ meets the rules of an intent")

	b.keys("r")
	b.shows("? Ask Claude to review the intent? One call on your Claude account, a few cents.")
	b.keys("n")
	if b.judge.calls != 0 {
		t.Fatalf("the judge was asked %d time(s) before the answer", b.judge.calls)
	}

	b.judge.score = 0.5
	b.judge.findings = []check.JudgeFinding{{Artifact: "intent.md", Criterion: "observable-outcome", Message: "Say how many calls are too many."}}
	b.keys("r", "y")
	if b.judge.calls != 1 {
		t.Fatalf("the judge was asked %d time(s), want once", b.judge.calls)
	}
	b.has("⚠ Claude scores it 0.50, below 0.80", "· observable-outcome: Say how many calls are too many.")
	b.lacks("r asks Claude what rules cannot see")
}

func TestAnIntentThatClaudeFindsGoodSaysSo(t *testing.T) {
	b := pasted(t, factorytest.Intent)

	b.keys("r", "y")

	b.has("✓ Claude scores it 0.90: good to build from")
}

func TestTheWizardAsksForTheTitleAndEverySectionInTurn(t *testing.T) {
	b := newRun(t)
	b.keys("3")

	b.has("factory › demo › New run › Wizard", "Step 1 of 6 · Title ●○○○○○", "What do you call this change?", "For example: claims status self-service")
	b.shows("tab next · ctrl+o editor · esc leave · ctrl+c quit")
	b.typed("Cancel an order")
	b.keys("enter")

	b.has("Step 2 of 6 · Problem ●●○○○○", intent.Sections[0].Question, intent.Sections[0].Guide, "For example: "+intent.Sections[0].Example)
	b.shows("tab next · shift+tab back · ctrl+o editor · esc leave · ctrl+c quit")
	b.golden("wizard-100")
	b.typed("Customers cannot cancel an order.")
	b.keys("tab")

	b.has("Step 3 of 6 · Proposed outcome")
	b.keys("shift+tab")
	b.has("Step 2 of 6 · Problem", "Customers cannot cancel an order.")
	b.keys("tab")
	b.typed("A customer cancels an order in the shop.")
	b.keys("tab")
	b.typed("Customers and the shop.")
	b.keys("tab")
	b.has("Step 5 of 6 · Constraints", `Write "None." if there are none.`)
	b.keys("tab")
	b.has("Step 6 of 6 · Open questions ●●●●●●")
	b.shows("tab review · shift+tab back · ctrl+o editor · esc leave · ctrl+c quit")
	b.typed("None.")
	b.keys("tab")

	b.has("factory › demo › New run › Review", "Cancel an order", "✓ Problem", "✗ Constraints", "✓ Open questions", "✗ the rules have 1 finding",
		"Author: ana. Status: draft.", "A customer cancels an order in the shop.")
	b.lacks("› Wizard")
}

func TestTheWizardAsksBeforeItDropsWhatWasWritten(t *testing.T) {
	b := newRun(t)
	b.keys("3", "esc")
	b.has("How do you want to say what the factory should build?")

	b.keys("3")
	b.typed("Cancel an order")
	b.keys("tab", "esc")
	b.shows("? Leave the wizard and drop what you wrote?")
	b.keys("n")
	b.has("Step 2 of 6 · Problem")
}

const ticketText = "SHOP-412 Cancel order\nAs a customer I want to cancel my order."

func TestATicketIsSortedIntoAnIntentByClaudeAfterAYes(t *testing.T) {
	b := newRun(t)
	b.analyst.Doc.Body["Proposed outcome"] = ""
	b.keys("2")

	b.has("factory › demo › New run › Ticket", "Paste the ticket as it is", "makes nothing up")
	b.shows("ctrl+s sort into an intent · ctrl+o editor · esc back · ctrl+c quit")
	b.keys("ctrl+s")
	b.has("Paste the ticket first.")

	b.send(tea.PasteMsg{Content: ticketText})
	b.keys("ctrl+s")
	b.shows("? Send this text to Claude? One call on your Claude account, a few cents.")
	b.keys("n")
	if b.analyst.Calls() != 0 {
		t.Fatalf("Claude was asked %d time(s) before the answer", b.analyst.Calls())
	}

	b.keys("ctrl+s", "y")

	if sources := b.analyst.Sources(); len(sources) != 1 || sources[0] != ticketText {
		t.Fatalf("Claude got %q, want the ticket once", sources)
	}
	b.has("factory › demo › New run › Review", "Cancel an order", "not saved · Claude cost $0.03",
		"✓ Problem", "✗ Proposed outcome", "Nothing is written here yet.", "✗ the rules have 1 finding", "Author: ana. Status: draft.")
	b.lacks("› Ticket")
}

func TestAQuestionToClaudeCanBeCancelled(t *testing.T) {
	b := newRun(t)
	b.analyst.Hold = make(chan struct{})
	b.keys("2")
	b.send(tea.PasteMsg{Content: ticketText})

	b.keys("ctrl+s", "y")
	b.has("Claude sorts the ticket into an intent", "esc cancels")
	b.shows("esc cancel · ctrl+c quit")
	b.typed("x")
	b.lacks("order.x")

	b.keys("esc")
	b.has("Cancelled. Your text is still here.", "SHOP-412 Cancel order")
	close(b.analyst.Hold)
	b.resume()
	b.has("factory › demo › New run › Ticket")
	b.lacks("› Review")
}

func TestQuitWaitsForAnAnswerBeforeItStopsAQuestionToClaude(t *testing.T) {
	b := newRun(t)
	b.analyst.Hold = make(chan struct{})
	b.keys("2")
	b.send(tea.PasteMsg{Content: ticketText})
	b.keys("ctrl+s", "y")

	b.keys("ctrl+c")
	b.has("? Work is going on. Stop it and quit?")
	b.keys("y")

	if !b.quit {
		t.Error("the workbench did not close after the question was stopped")
	}
}

func TestGrillMeAsksOneQuestionAtATimeAndEndsWithTheIntent(t *testing.T) {
	b := newRun(t)
	b.keys("4")

	b.has("factory › demo › New run › Grill me", "Question 1 of at most 12", "Q "+intent.Opening)
	b.shows("enter answer · esc back · ctrl+c quit")
	b.keys("enter")
	b.has("Write an answer first.")

	b.typed("Customers want to cancel orders.")
	b.keys("enter")
	b.shows("? Claude asks the questions on your Claude account: a cent or two each, at most 12. Start?")
	b.keys("y")

	b.has("Question 2 of at most 12 · Claude cost $0.01 so far",
		"Q "+intent.Opening, "A Customers want to cancel orders.",
		"Q Until when can a customer cancel?", "Claude suggests: Until it is dispatched. ctrl+y takes it")
	b.shows("enter answer · ctrl+y take suggestion · ctrl+d write the intent now · esc back · ctrl+c quit")
	b.golden("grill-100")

	b.keys("ctrl+y")
	b.has("┃ Until it is dispatched.")
	b.keys("enter")

	if b.analyst.Calls() != 2 {
		t.Errorf("Claude was asked %d time(s), want twice", b.analyst.Calls())
	}
	b.has("factory › demo › New run › Review", "Cancel an order", "not saved · Claude cost $0.03", "✓ meets the rules of an intent")
	b.lacks("› Grill me", "Start?")
}

func TestGrillMeWritesTheIntentWhenThePersonHasHadEnough(t *testing.T) {
	b := newRun(t)
	b.analyst.Questions = []string{"One?", "Two?", "Three?"}
	b.keys("4")
	b.typed("Customers want to cancel orders.")
	b.keys("ctrl+d")
	b.has("Start?")
	b.keys("y")

	b.has("› Review", "Cancel an order")
	if b.analyst.Calls() != 1 {
		t.Errorf("Claude was asked %d time(s), want once", b.analyst.Calls())
	}
}

func TestGrillMeKeepsTheAnswerWhenClaudeFails(t *testing.T) {
	b := newRun(t)
	b.analyst.Err = errors.New("claude reported an error: Not logged in")
	b.keys("4")
	b.typed("Customers want to cancel orders.")

	b.keys("enter", "y")

	b.has("✗ claude reported an error: Not logged in", "┃ Customers want to cancel orders.", "Question 1 of at most 12")

	b.keys("esc")
	b.shows("? Leave the interview and drop what was said?")
}

func TestNoLineOfTheIntentScreensIsWiderThanTheTerminal(t *testing.T) {
	for _, path := range [][]string{{"enter"}, {"enter", "1"}, {"enter", "1", "ctrl+s"}, {"enter", "2"}, {"enter", "3", "tab"}, {"enter", "4"}} {
		b := open(t, factorytest.Workspace(t, factorytest.Passing))
		b.keys(path...)
		for w := 40; w <= 140; w += 9 {
			for _, h := range []int{12, 20, 41} {
				b.send(tea.WindowSizeMsg{Width: w, Height: h})
				lines := strings.Split(b.screen(), "\n")
				if len(lines) != h {
					t.Fatalf("after %v at %d×%d: %d lines:\n%s", path, w, h, len(lines), b.screen())
				}
				for _, line := range lines {
					if n := len([]rune(line)); n > w {
						t.Fatalf("after %v at %d×%d: a line of %d cells: %q", path, w, h, n, line)
					}
				}
			}
		}
	}
}

func TestTheMenuStaysOnALowTerminalAndTheExplanationGoes(t *testing.T) {
	b := newRun(t)

	b.send(tea.WindowSizeMsg{Width: 100, Height: 14})

	b.has("5 Just a sentence", "This costs nothing.")
	b.lacks("What an intent is")
}
