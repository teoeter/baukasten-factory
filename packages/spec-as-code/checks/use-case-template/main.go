// Command use-case-template is the validator behind the use-case-template
// check. It verifies that every use case file follows the template shipped
// with the spec-as-code skill.
package main

import (
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"spec-as-code/internal/protocol"
	"spec-as-code/internal/specdoc"
)

var (
	idPattern   = regexp.MustCompile(`^UC-\d{3}$`)
	stepPattern = regexp.MustCompile(`^\s*\d+[.)]\s+\S`)
	// flowPattern is the first line of an alternative flow: a list item that
	// starts with the step it branches from and a letter. The checks that
	// count the flows of a use case read this form.
	flowPattern = regexp.MustCompile(`^- \d+[a-z]\. \S`)

	// requiredSections lists the level-2 headings every use case must have,
	// in the order they must appear.
	requiredSections = []string{"Goal", "Actors", "Preconditions", "Main flow", "Postconditions", "Business rules"}
)

// The optional section and the two required sections it sits between.
const (
	alternativeFlows = "Alternative flows"
	mainFlow         = "Main flow"
	postconditions   = "Postconditions"
)

func main() {
	protocol.Main(check)
}

func check(docs []*specdoc.Doc) []protocol.Finding {
	var findings []protocol.Finding
	for _, doc := range docs {
		findings = append(findings, checkDoc(doc)...)
	}
	return findings
}

func checkDoc(doc *specdoc.Doc) []protocol.Finding {
	var findings []protocol.Finding
	add := func(line int, rule, format string, args ...any) {
		findings = append(findings, protocol.Finding{
			Artifact: doc.Path,
			Line:     line,
			Rule:     rule,
			Message:  fmt.Sprintf(format, args...),
		})
	}

	if !doc.HasFrontMatter {
		add(1, "front-matter-missing", "The file must open with a front matter block holding id, title and primary_actor.")
	} else {
		checkFrontMatter(doc, add)
	}
	checkSections(doc, add)
	return findings
}

func checkFrontMatter(doc *specdoc.Doc, add func(line int, rule, format string, args ...any)) {
	id := doc.Meta["id"]
	switch {
	case id == "":
		add(doc.MetaLine["id"], "id-format", "The front matter has no id. Use UC- followed by three digits, for example UC-001.")
	case !idPattern.MatchString(id):
		add(doc.MetaLine["id"], "id-format", "The id %q must be UC- followed by three digits, for example UC-001.", id)
	default:
		// These two rules compare against the id, so they only make sense once the id is well formed.
		base := path.Base(filepath.ToSlash(doc.Path))
		if base != id+".md" && !strings.HasPrefix(base, id+"-") {
			add(doc.MetaLine["id"], "id-filename", "The file name %q must start with the id %s.", base, id)
		}
		checkTitleHeading(doc, id, add)
	}

	if doc.Meta["title"] == "" {
		add(doc.MetaLine["title"], "title-missing", "The front matter needs a title.")
	}
	if doc.Meta["primary_actor"] == "" {
		add(doc.MetaLine["primary_actor"], "primary-actor-missing", "The front matter needs a primary_actor.")
	}
}

func checkTitleHeading(doc *specdoc.Doc, id string, add func(line int, rule, format string, args ...any)) {
	titled := false
	for _, h := range doc.Headings {
		if h.Level != 1 {
			continue
		}
		if titled {
			add(h.Line, "h1-extra", "A use case has one first-level heading, its title. Make %q a section.", h.Text)
			continue
		}
		titled = true
		if h.Text != id && !strings.HasPrefix(h.Text, id+" ") {
			add(h.Line, "h1-id", "The first heading must start with the id %s.", id)
		}
	}
	if !titled {
		add(0, "h1-id", "The file needs a first-level heading that starts with the id %s.", id)
	}
}

func checkSections(doc *specdoc.Doc, add func(line int, rule, format string, args ...any)) {
	headingLine := map[string]int{}
	for _, h := range doc.Headings {
		if h.Level != 2 {
			continue
		}
		key := strings.ToLower(h.Text)
		if _, seen := headingLine[key]; !seen {
			headingLine[key] = h.Line
		}
	}

	lastLine, lastTitle := 0, ""
	for _, title := range requiredSections {
		line, present := headingLine[strings.ToLower(title)]
		if !present {
			add(0, "missing-section", "Section %q is missing.", title)
			continue
		}
		if line < lastLine {
			add(line, "section-order", "Section %q must come after %q.", title, lastTitle)
			continue
		}
		lastLine, lastTitle = line, title
	}

	if line, present := headingLine[strings.ToLower(alternativeFlows)]; present {
		main, hasMain := headingLine[strings.ToLower(mainFlow)]
		post, hasPost := headingLine[strings.ToLower(postconditions)]
		if (hasMain && line < main) || (hasPost && line > post) {
			add(line, "section-order", "Section %q must sit between %q and %q.", alternativeFlows, mainFlow, postconditions)
		}
	}

	if lines, start, ok := doc.Section(mainFlow); ok && !hasNumberedStep(doc, lines, start) {
		add(start, "main-flow-empty", "The main flow needs at least one numbered step, for example \"1. The customer confirms the basket.\"")
	}
	if lines, start, ok := doc.Section(alternativeFlows); ok {
		checkAlternativeFlows(doc, lines, start, add)
	}
}

// checkAlternativeFlows reports each line of the section that starts
// something else than an alternative flow. An indented line goes on with the
// flow above it.
func checkAlternativeFlows(doc *specdoc.Doc, lines []string, start int, add func(line int, rule, format string, args ...any)) {
	for i, line := range lines {
		if doc.Fenced(start+i) || strings.TrimSpace(line) == "" {
			continue
		}
		if line[0] == ' ' || line[0] == '\t' || flowPattern.MatchString(line) {
			continue
		}
		add(start+i, "alternative-flow-form", "Write each alternative flow as one list item that starts with the step it branches from and a letter, for example \"- 2a. Payment is declined: the shop asks for another payment method.\"")
	}
}

// hasNumberedStep reports whether lines, which start at the 1-based line
// start of doc, hold a numbered step outside a code fence.
func hasNumberedStep(doc *specdoc.Doc, lines []string, start int) bool {
	for i, line := range lines {
		if !doc.Fenced(start+i) && stepPattern.MatchString(line) {
			return true
		}
	}
	return false
}
