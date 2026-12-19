// Package docs_test checks the requirements and the architecture documents
// against their own rules: ids, sections, references and links. It reads
// files only and starts no program.
package docs_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// A kind is one sort of document: where its files are and what its id looks like.
type kind struct {
	dir string
	id  *regexp.Regexp
}

var kinds = []kind{
	{"requirements/use-cases", regexp.MustCompile(`^UC-\d{4}$`)},
	{"requirements/business-rules", regexp.MustCompile(`^BR-\d{4}$`)},
	{"requirements/actors", regexp.MustCompile(`^[a-z][a-z-]*$`)},
	{"architecture/adr", regexp.MustCompile(`^ADR-\d{4}$`)},
}

var (
	frontMatterID = regexp.MustCompile(`(?m)^id: (\S+)$`)
	citedID       = regexp.MustCompile(`\b(?:UC|BR|ADR)-\d{4}\b`)
	heading       = regexp.MustCompile(`(?m)^## (.+)$`)
	criterion     = regexp.MustCompile(`@AC-(\d{4})-\d{2}\b`)
	verifiedBy    = regexp.MustCompile(`(?m)^\s*# Verified by: (.+)$`)
	testReference = regexp.MustCompile(`^(\S+)::(Test\w+)$`)
	alternative   = regexp.MustCompile(`(?m)^- (\d+[a-z])\. `)
	link          = regexp.MustCompile(`\]\(([^)\s#]+)(?:#[^)\s]*)?\)`)
)

var useCaseSections = []string{
	"Goal", "Actors", "Preconditions", "Main flow", "Alternative flows",
	"Postconditions", "Business rules", "Acceptance criteria", "Traceability",
}

var adrSections = []string{"Context", "Decision", "Consequences", "Alternatives", "Evidence"}

// read returns the text of every Markdown file of a directory by path,
// without the README that is its index.
func read(t *testing.T, dir string) map[string]string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	texts := map[string]string{}
	for _, path := range paths {
		if filepath.Base(path) == "README.md" {
			continue
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		texts[path] = string(raw)
	}
	return texts
}

// ids returns the id of every document, and reports a file whose id is
// missing, has the wrong form, is not the start of its name, or is taken.
func ids(t *testing.T) map[string]string {
	t.Helper()
	seen := map[string]string{}
	for _, k := range kinds {
		for path, text := range read(t, k.dir) {
			found := frontMatterID.FindStringSubmatch(text)
			if found == nil || !k.id.MatchString(found[1]) {
				t.Errorf("%s: the front matter needs an id of the form %s", path, k.id)
				continue
			}
			id, name := found[1], strings.TrimSuffix(filepath.Base(path), ".md")
			if name != id && !strings.HasPrefix(name, id+"-") {
				t.Errorf("%s: the file name must start with its id %s", path, id)
			}
			if other, taken := seen[id]; taken {
				t.Errorf("%s: the id %s is also the id of %s", path, id, other)
			}
			seen[id] = path
		}
	}
	return seen
}

func TestEveryDocumentHasAnIdThatItsFileNameStartsWith(t *testing.T) {
	ids(t)
}

func TestEveryUseCaseAndDecisionHasTheSectionsOfItsTemplateInOrder(t *testing.T) {
	for dir, want := range map[string][]string{
		"requirements/use-cases": useCaseSections,
		"architecture/adr":       adrSections,
	} {
		for path, text := range read(t, dir) {
			var got []string
			for _, found := range heading.FindAllStringSubmatch(text, -1) {
				got = append(got, found[1])
			}
			if !slices.Equal(got, want) {
				t.Errorf("%s: the sections are %q, the template has %q", path, got, want)
			}
		}
	}
}

func TestEveryCitedIdHasADocument(t *testing.T) {
	known := ids(t)
	files := []string{"../MISSION.md", "../CONSTITUTION.md"}
	for _, pattern := range []string{"requirements/*.md", "requirements/*/*.md", "architecture/*.md", "architecture/*/*.md"} {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, matches...)
	}
	for _, path := range files {
		raw, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range citedID.FindAllString(string(raw), -1) {
			if _, ok := known[id]; !ok {
				t.Errorf("%s: cites %s, and no document has that id", path, id)
			}
		}
		for _, found := range link.FindAllStringSubmatch(string(raw), -1) {
			target := found[1]
			if strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") {
				continue
			}
			if _, err := os.Stat(filepath.Join(filepath.Dir(path), target)); err != nil {
				t.Errorf("%s: the link to %s points at no file", path, target)
			}
		}
	}
}

func TestEveryAcceptanceCriterionBelongsToItsUseCaseAndNamesATestThatExists(t *testing.T) {
	for path, text := range read(t, "requirements/use-cases") {
		number := strings.TrimPrefix(frontMatterID.FindStringSubmatch(text + "\nid: UC-none\n")[1], "UC-")
		criteria := criterion.FindAllStringSubmatch(text, -1)
		if len(criteria) == 0 {
			t.Errorf("%s: a use case needs at least one acceptance criterion", path)
		}
		for _, found := range criteria {
			if found[1] != number {
				t.Errorf("%s: %s does not carry the number of its use case", path, found[0])
			}
		}
		flows := []string{"@main"}
		for _, found := range alternative.FindAllStringSubmatch(text, -1) {
			flows = append(flows, "@alt-"+found[1])
		}
		for _, flow := range flows {
			if !regexp.MustCompile(regexp.QuoteMeta(flow) + `\b`).MatchString(text) {
				t.Errorf("%s: no acceptance criterion carries the tag %s", path, flow)
			}
		}
		if blocks := strings.Count(text, "```gherkin"); blocks != len(criteria) {
			t.Errorf("%s: %d criteria in %d gherkin blocks; each flow gets a block of its own", path, len(criteria), blocks)
		}
		proofs := verifiedBy.FindAllStringSubmatch(text, -1)
		if len(proofs) != len(criteria) {
			t.Errorf("%s: %d criteria and %d lines \"# Verified by:\"; each criterion needs one", path, len(criteria), len(proofs))
		}
		for _, found := range proofs {
			proof := strings.TrimSpace(found[1])
			if proof == "nothing yet" {
				continue
			}
			reference := testReference.FindStringSubmatch(proof)
			if reference == nil {
				t.Errorf("%s: write \"# Verified by: <file>::<TestName>\" or \"# Verified by: nothing yet\", not %q", path, proof)
				continue
			}
			code, err := os.ReadFile(filepath.Join("..", reference[1]))
			if err != nil || !strings.Contains(string(code), "func "+reference[2]+"(") {
				t.Errorf("%s: %s has no test %s", path, reference[1], reference[2])
			}
		}
	}
}

func TestTheComponentViewNamesEveryPackageOfTheEngine(t *testing.T) {
	view, err := os.ReadFile("architecture/c4/c3-engine-components.md")
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir("../internal")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() && !strings.Contains(string(view), "internal/"+entry.Name()) {
			t.Errorf("the component view does not name internal/%s", entry.Name())
		}
	}
}
