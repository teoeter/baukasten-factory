// Package intent is the change request as a file: what should change and
// why, in the five sections of the intent.md that Anthropic's playbook for
// an AI-native software lifecycle describes. A person owns it; the factory
// reads it and its first step turns it into the specification.
//
// The package knows the format and nothing about a terminal: the template,
// the rules that a text must meet to be an intent, and the questions that
// help a person write one.
package intent

import (
	_ "embed"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Rubric is what a reviewer model scores an intent against: what the rules
// of Lint cannot see.
//
//go:embed rubric.md
var Rubric string

// PassScore is the score from which a reviewed intent is good to build from.
const PassScore = 0.8

// Section is one section of an intent.
type Section struct {
	// Name is the heading.
	Name string
	// Question is what a person is asked to fill the section.
	Question string
	// Guide says in a line what belongs in the section.
	Guide string
	// Example is a section as it could read.
	Example string
	// MayBeNone says "None." is an answer: there may be nothing to say.
	MayBeNone bool
}

// Sections are the sections of an intent, in their order.
var Sections = []Section{
	{
		Name:     "Problem",
		Question: "What is the problem?",
		Guide:    "What is wrong or missing today, and for whom. Describe the problem, not a solution.",
		Example:  "Customers call the service desk to ask where their claim stands. One call in three is such a question.",
	},
	{
		Name:     "Proposed outcome",
		Question: "What does success look like?",
		Guide:    "What is different when this is done, said so that someone can observe it.",
		Example:  "A customer sees the state of each of their claims on the portal, and the calls about it fall by half.",
	},
	{
		Name:     "Affected users and systems",
		Question: "Who and what is affected?",
		Guide:    "Who uses it, who else is affected, and which systems or data it touches.",
		Example:  "Customers with an open claim, the service desk, the claims system and the customer portal.",
	},
	{
		Name:      "Constraints",
		Question:  "Which limits apply?",
		Guide:     `What must hold: rules, deadlines, and what must not change. Write "None." if there are none.`,
		Example:   "A customer sees only their own claims. The claims system stays the only place where a claim changes.",
		MayBeNone: true,
	},
	{
		Name:      "Open questions",
		Question:  "What is still open?",
		Guide:     `What is not decided yet, and who can decide it. Write "None." if there are none.`,
		Example:   "Does a customer also see claims that were closed? The head of claims operations decides.",
		MayBeNone: true,
	},
}

// TitlePlaceholder stands in the template where the title goes.
const TitlePlaceholder = "<a short title>"

// Doc is an intent, taken apart.
type Doc struct {
	Title  string
	Author string
	// Status is how far the intent is. Empty means draft.
	Status string
	// Body is the text of each section, by its name.
	Body map[string]string
}

// Template is an intent with nothing written yet: every section holds its
// line of guidance.
func Template(author string) string {
	return Doc{Title: TitlePlaceholder, Author: author}.Markdown()
}

// Markdown writes the intent as a file. A section with nothing written holds
// its line of guidance as a comment, which Lint does not take for text.
func (d Doc) Markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Intent: %s\n", oneLine(d.Title))
	status := d.Status
	if status == "" {
		status = "draft"
	}
	if author := oneLine(d.Author); author != "" {
		fmt.Fprintf(&b, "Author: %s. Status: %s.\n", strings.TrimSuffix(author, "."), status)
	}
	for _, s := range Sections {
		body := strings.TrimSpace(d.Body[s.Name])
		if body == "" {
			body = "<!-- " + s.Guide + " -->"
		}
		fmt.Fprintf(&b, "\n## %s\n%s\n", s.Name, body)
	}
	return b.String()
}

func oneLine(text string) string { return strings.Join(strings.Fields(text), " ") }

var (
	titleLine   = regexp.MustCompile(`(?i)^#\s+intent\s*:\s*(.*)$`)
	authorLine  = regexp.MustCompile(`(?i)^author\s*:\s*(.*)$`)
	statusPart  = regexp.MustCompile(`(?i)\bstatus\s*:\s*(.*)$`)
	wholeLine   = regexp.MustCompile(`(?m)^[ \t]*<!--(?s:.*?)-->[ \t]*\n?`)
	withinLine  = regexp.MustCompile(`(?s)<!--.*?-->`)
	blankLines  = regexp.MustCompile(`\n{3,}`)
	notSlugRune = regexp.MustCompile(`[^a-z0-9]+`)
)

// Clean drops the comments of a text: the guidance of the template that a
// person left where they wrote nothing.
func Clean(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = withinLine.ReplaceAllString(wholeLine.ReplaceAllString(text, ""), "")
	return strings.TrimSpace(blankLines.ReplaceAllString(text, "\n\n")) + "\n"
}

// part is one section as it stands in a text.
type part struct {
	line int
	body string
}

// outline is what a text has of an intent.
type outline struct {
	hasTitle  bool
	title     string
	titleLine int
	author    string
	status    string
	parts     map[string]part
}

// read finds the title, the author and the sections of a text. A heading
// inside a code block is text.
func read(text string) outline {
	out := outline{parts: map[string]part{}}
	names := map[string]string{}
	for _, s := range Sections {
		names[strings.ToLower(s.Name)] = s.Name
	}

	lines := strings.Split(strings.ReplaceAll(withinLine.ReplaceAllStringFunc(text, blank), "\r\n", "\n"), "\n")
	current, fenced := "", false
	var body []string
	flush := func() {
		if current != "" {
			p := out.parts[current]
			p.body = strings.TrimSpace(strings.Join(body, "\n"))
			out.parts[current] = p
		}
		current, body = "", nil
	}
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			fenced = !fenced
		}
		switch {
		case fenced:
		case strings.HasPrefix(trimmed, "## "):
			flush()
			name, known := names[strings.ToLower(oneLine(strings.Trim(trimmed[3:], "# ")))]
			if _, seen := out.parts[name]; known && !seen {
				current = name
				out.parts[name] = part{line: i + 1}
			}
			continue
		case strings.HasPrefix(trimmed, "# "):
			flush()
			if m := titleLine.FindStringSubmatch(trimmed); m != nil && !out.hasTitle {
				out.hasTitle, out.title, out.titleLine = true, strings.TrimSpace(m[1]), i+1
			}
			continue
		case current == "" && out.author == "":
			if m := authorLine.FindStringSubmatch(trimmed); m != nil {
				rest := m[1]
				if at := statusPart.FindStringSubmatchIndex(rest); at != nil {
					out.status = strings.TrimRight(strings.TrimSpace(rest[at[2]:at[3]]), ". ")
					rest = rest[:at[0]]
				}
				out.author = strings.TrimSuffix(strings.TrimSpace(rest), ".")
			}
		}
		if current != "" {
			body = append(body, line)
		}
	}
	flush()
	return out
}

// blank keeps the line breaks of a comment and nothing else, so that the
// lines after it keep their numbers.
func blank(comment string) string { return strings.Repeat("\n", strings.Count(comment, "\n")) }

// Parse takes a text apart. What the text lacks is empty in the Doc.
func Parse(text string) Doc {
	out := read(text)
	doc := Doc{Title: out.title, Author: out.author, Status: out.status, Body: map[string]string{}}
	for name, p := range out.parts {
		doc.Body[name] = p.body
	}
	return doc
}

// Title is the title of an intent, or empty when the text has none.
func Title(text string) string {
	title := read(text).title
	if title == TitlePlaceholder {
		return ""
	}
	return title
}

// Finding is one thing a text lacks to be an intent.
type Finding struct {
	// Line is where a person looks, counted from one.
	Line int `json:"line"`
	// Section names the section the finding is about. It is empty for the
	// title and the author.
	Section string `json:"section,omitempty"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

// sayNothing are the words a person writes to fill a section later.
var sayNothing = []string{"tbd", "todo", "to do", "to be defined", "to be decided", "n/a", "na", "?", "-", "...", "…", "xxx"}

// Lint says what a text lacks to be an intent: the title, the author and
// the five sections, each with something written. The findings come in the
// order of the template. Whether what is written is any good is not a
// question for rules: see Rubric.
func Lint(text string) []Finding {
	out := read(text)
	var findings []Finding
	add := func(line int, section, rule, format string, args ...any) {
		findings = append(findings, Finding{Line: max(line, 1), Section: section, Rule: rule, Message: fmt.Sprintf(format, args...)})
	}

	switch {
	case !out.hasTitle:
		add(1, "", "title", "Start with the heading `# Intent: %s`.", TitlePlaceholder)
	case out.title == "" || strings.HasPrefix(out.title, "<"):
		add(out.titleLine, "", "title", "Give the intent a short title, as `# Intent: claims status self-service`.")
	}
	if out.hasTitle && out.author == "" {
		add(out.titleLine+1, "", "author", "Name the author below the title, as `Author: <name>. Status: draft.`: the person who answers questions about this intent.")
	}

	for _, s := range Sections {
		p, ok := out.parts[s.Name]
		said := strings.ToLower(strings.TrimRight(oneLine(p.body), ".! "))
		switch {
		case !ok:
			add(len(strings.Split(text, "\n")), s.Name, "section-missing", "Add the section `## %s`. %s", s.Name, s.Guide)
		case p.body == "":
			add(p.line, s.Name, "section-empty", "Nothing is written here yet. %s", s.Guide)
		case slices.Contains(sayNothing, said), !s.MayBeNone && (said == "none" || said == "nothing"):
			add(p.line, s.Name, "placeholder", "%q says nothing. %s", oneLine(p.body), s.Guide)
		}
	}
	return findings
}

// Dir is where the intents of a workspace are kept, relative to its root.
const Dir = "intents"

// maxSlug is how much of a title names the folder of an intent.
const maxSlug = 40

// File is where an intent of this title, written on this day, is kept,
// relative to the workspace.
func File(day time.Time, title string) string {
	slug := strings.Trim(notSlugRune.ReplaceAllString(strings.ToLower(title), "-"), "-")
	if len(slug) > maxSlug {
		slug = strings.Trim(slug[:maxSlug], "-")
	}
	if slug == "" {
		slug = "intent"
	}
	return path.Join(Dir, day.Format("2006-01-02")+"-"+slug, "intent.md")
}
