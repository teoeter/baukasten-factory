package intent

import (
	"strings"
	"testing"
	"time"
)

const claims = `# Intent: claims status self-service
Author: J. Ortiz (claims operations). Status: draft.

## Problem
Customers call the service desk to ask where their claim stands. One call in three is such a question.

## Proposed outcome
A customer sees the state of each of their claims on the portal, and the calls about it fall by half.

## Affected users and systems
Customers with an open claim, the service desk, the claims system and the customer portal.

## Constraints
A customer sees only their own claims. The claims system stays the only place where a claim changes.

## Open questions
None.
`

func rules(findings []Finding) []string {
	var out []string
	for _, f := range findings {
		out = append(out, f.Rule+" "+f.Section)
	}
	return out
}

func TestAnIntentWithAllFiveSectionsPasses(t *testing.T) {
	if findings := Lint(claims); len(findings) != 0 {
		t.Errorf("findings %+v, want none", findings)
	}
}

func TestTheTemplateNamesEverySectionAndFailsUntilItIsFilled(t *testing.T) {
	template := Template("ana")

	for _, s := range Sections {
		if !strings.Contains(template, "## "+s.Name+"\n<!-- "+s.Guide+" -->") {
			t.Errorf("the template lacks section %q with its guidance:\n%s", s.Name, template)
		}
	}
	if !strings.HasPrefix(template, "# Intent: <a short title>\nAuthor: ana. Status: draft.\n") {
		t.Errorf("the template starts with:\n%s", template)
	}
	got := rules(Lint(template))
	want := []string{"title ", "section-empty Problem", "section-empty Proposed outcome", "section-empty Affected users and systems", "section-empty Constraints", "section-empty Open questions"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("findings %v, want %v", got, want)
	}
}

func TestLintNamesWhatIsMissingAndWhere(t *testing.T) {
	text := strings.Replace(claims, "## Constraints\nA customer sees only their own claims. The claims system stays the only place where a claim changes.\n\n", "", 1)
	text = strings.Replace(text, "A customer sees the state of each of their claims on the portal, and the calls about it fall by half.", "TBD", 1)
	text = strings.Replace(text, "Author: J. Ortiz (claims operations). Status: draft.\n", "", 1)

	findings := Lint(text)

	got := rules(findings)
	want := []string{"author ", "placeholder Proposed outcome", "section-missing Constraints"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("findings %v, want %v", got, want)
	}
	if findings[1].Line != 6 || !strings.Contains(findings[1].Message, "TBD") {
		t.Errorf("the placeholder finding is %+v, want it at the heading in line 6 and naming TBD", findings[1])
	}
	if !strings.Contains(findings[2].Message, "## Constraints") {
		t.Errorf("the finding %q does not say which heading to add", findings[2].Message)
	}
}

func TestATextThatIsNoIntentSaysHowAnIntentStarts(t *testing.T) {
	findings := Lint("Customers can cancel an order.")

	if len(findings) != 6 || findings[0].Rule != "title" || !strings.Contains(findings[0].Message, "# Intent:") {
		t.Errorf("findings %+v, want the title and the five sections", findings)
	}
}

func TestHeadingsAreFoundWhateverTheirCaseAndNotInsideCode(t *testing.T) {
	text := strings.Replace(claims, "## Open questions\nNone.", "## OPEN QUESTIONS\nNone.\n\n```\n## Problem\n```", 1)

	if findings := Lint(text); len(findings) != 0 {
		t.Errorf("findings %+v, want none", findings)
	}
}

func TestNoneAnswersOnlyTheSectionsThatMayBeEmpty(t *testing.T) {
	text := strings.Replace(claims, "Customers call the service desk to ask where their claim stands. One call in three is such a question.", "None.", 1)
	text = strings.Replace(text, "A customer sees only their own claims. The claims system stays the only place where a claim changes.", "None.", 1)

	got := rules(Lint(text))

	if len(got) != 1 || got[0] != "placeholder Problem" {
		t.Errorf("findings %v, want only the problem", got)
	}
}

func TestADocIsWrittenAsTheMarkdownThatParseReads(t *testing.T) {
	doc := Parse(claims)

	if doc.Title != "claims status self-service" || doc.Author != "J. Ortiz (claims operations)" {
		t.Errorf("title %q, author %q", doc.Title, doc.Author)
	}
	if doc.Body["Open questions"] != "None." || !strings.HasPrefix(doc.Body["Problem"], "Customers call") {
		t.Errorf("bodies %+v", doc.Body)
	}
	if got := doc.Markdown(); got != claims {
		t.Errorf("markdown:\n%s\nwant:\n%s", got, claims)
	}
}

func TestADocWithGapsKeepsTheGuidanceWhereNothingIsWritten(t *testing.T) {
	doc := Doc{Title: "Cancel an order", Author: "ana", Body: map[string]string{"Problem": "Customers cannot cancel."}}

	text := doc.Markdown()

	if !strings.Contains(text, "## Problem\nCustomers cannot cancel.\n") || !strings.Contains(text, "## Constraints\n<!-- "+Sections[3].Guide+" -->\n") {
		t.Errorf("markdown:\n%s", text)
	}
}

func TestCleanDropsTheGuidanceThatWasLeftInTheText(t *testing.T) {
	text := strings.Replace(Template("ana"), "<!-- "+Sections[0].Guide+" -->", "Customers cannot cancel.", 1)

	clean := Clean(text)

	if strings.Contains(clean, "<!--") || !strings.Contains(clean, "## Problem\nCustomers cannot cancel.\n\n## Proposed outcome\n\n## Affected") {
		t.Errorf("clean text:\n%s", clean)
	}
	if !strings.HasSuffix(clean, "## Open questions\n") {
		t.Errorf("clean text ends with %q", clean[len(clean)-30:])
	}
}

func TestTheFileOfAnIntentIsNamedAfterTheDayAndTheTitle(t *testing.T) {
	day := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	for title, want := range map[string]string{
		"claims status self-service":    "intents/2026-12-18-claims-status-self-service/intent.md",
		"  Kunden können stornieren!  ": "intents/2026-12-18-kunden-k-nnen-stornieren/intent.md",
		"":                              "intents/2026-12-18-intent/intent.md",
		"<a short title>":               "intents/2026-12-18-a-short-title/intent.md",
		"a title that goes on and on and on until nobody wants to read the name of its folder": "intents/2026-12-18-a-title-that-goes-on-and-on-and-on-until/intent.md",
	} {
		if got := File(day, title); got != want {
			t.Errorf("File(%q) = %q, want %q", title, got, want)
		}
	}
}
