// Package docs_test checks the requirements and the architecture documents
// against their own rules: ids, sections, values of the front matter,
// scenarios, references and links. It reads files only and starts no program.
package docs_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// A kind is one sort of document: where its files are, what its id looks
// like, and the template that gives its sections.
type kind struct {
	dir      string
	id       *regexp.Regexp
	template string
}

var kinds = []kind{
	{"requirements/use-cases", regexp.MustCompile(`^UC-\d{4}$`), "requirements/templates/use-case.md"},
	{"requirements/business-rules", regexp.MustCompile(`^BR-\d{4}$`), "requirements/templates/business-rule.md"},
	{"requirements/actors", regexp.MustCompile(`^[a-z][a-z-]*$`), "requirements/templates/actor.md"},
	{"architecture/adr", regexp.MustCompile(`^ADR-\d{4}$`), "architecture/templates/adr.md"},
}

var (
	frontMatter   = regexp.MustCompile(`(?s)\A---\n(.*?)\n---\n`)
	frontMatterID = regexp.MustCompile(`(?m)^id: (\S+)$`)
	citedID       = regexp.MustCompile(`\b(?:UC|BR|ADR)-\d{4}\b`)
	heading       = regexp.MustCompile(`(?m)^## (.+)$`)
	criterion     = regexp.MustCompile(`@AC-(\d{4})-\d{2}\b`)
	verifiedBy    = regexp.MustCompile(`(?m)^\s*# Verified by: (.+)$`)
	testReference = regexp.MustCompile(`^(\S+)::(Test\w+)$`)
	// A test of the web UI has no function name: it is named by its title.
	webTestReference = regexp.MustCompile(`^((?:web|extension)/\S+\.test\.tsx?)::(.+)$`)
	namedTest        = regexp.MustCompile(`([\w./-]+\.go)::(Test\w+)`)
	alternative      = regexp.MustCompile(`(?m)^- (\d+[a-z])\. `)
	link             = regexp.MustCompile(`\]\(([^)\s#]+)(?:#[^)\s]*)?\)`)
)

// read returns the text of every Markdown file of a directory by path,
// without the README that is its index. A directory without a document
// fails the test, so that no check passes because it found nothing.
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
	if len(texts) == 0 {
		t.Fatalf("%s holds no document, so the checks would find nothing: run the test from the directory docs, and keep the documents there", dir)
	}
	return texts
}

// scanned returns the files whose ids, links and named tests are checked:
// the mission, the constitution and every document of the requirements and
// the architecture. A missing mission or constitution fails the test.
func scanned(t *testing.T) []string {
	t.Helper()
	files := []string{"../MISSION.md", "../CONSTITUTION.md"}
	for _, path := range files {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s cannot be read: %v. The mission and the constitution belong at the root of the repository", path, err)
		}
	}
	for _, pattern := range []string{"requirements/*.md", "requirements/*/*.md", "architecture/*.md", "architecture/*/*.md"} {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, matches...)
	}
	return files
}

// headings returns the "## " headings of a text in order.
func headings(text string) []string {
	var found []string
	for _, match := range heading.FindAllStringSubmatch(text, -1) {
		found = append(found, match[1])
	}
	return found
}

// sections returns the headings of a template. A template that cannot be
// read, or has no heading, fails the test.
func sections(t *testing.T, template string) []string {
	t.Helper()
	raw, err := os.ReadFile(template)
	if err != nil {
		t.Fatalf("the template %s cannot be read, and the test takes the sections of its documents from it: %v", template, err)
	}
	want := headings(string(raw))
	if len(want) == 0 {
		t.Fatalf("the template %s has no heading \"## \": give it the sections of its documents", template)
	}
	return want
}

// field returns the value of a field of the front matter, or "" when the
// front matter does not have it.
func field(text, name string) string {
	found := frontMatter.FindStringSubmatch(text)
	if found == nil {
		return ""
	}
	for _, line := range strings.Split(found[1], "\n") {
		if value, ok := strings.CutPrefix(line, name+":"); ok {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

// hasTest tells whether a Go file, by its path from the root of the
// repository, holds a function of that name.
func hasTest(file, name string) bool {
	code, err := os.ReadFile(filepath.Join("..", file))
	return err == nil && strings.Contains(string(code), "func "+name+"(")
}

// hasWebTest reports whether the test file of the web UI has a test with
// this title, as Vitest names it: test("<title>", ...).
func hasWebTest(file, title string) bool {
	code, err := os.ReadFile(filepath.Join("..", file))
	return err == nil && strings.Contains(string(code), "test("+strconv.Quote(title)+",")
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

func TestEveryDocumentHasTheSectionsOfItsTemplateInOrder(t *testing.T) {
	for _, k := range kinds {
		want := sections(t, k.template)
		for path, text := range read(t, k.dir) {
			if got := headings(text); !slices.Equal(got, want) {
				t.Errorf("%s: the sections are %q, the template %s has %q", path, got, k.template, want)
			}
		}
	}
}

func TestEveryStatusKindAndSourceHasAValueThatItsTemplateAllows(t *testing.T) {
	oneOf := func(values ...string) func(string) bool {
		return func(value string) bool { return slices.Contains(values, value) }
	}
	for _, rule := range []struct {
		dir, field, want string
		valid            func(string) bool
	}{
		{"requirements/use-cases", "status", "implemented, partial or planned", oneOf("implemented", "partial", "planned")},
		{"requirements/actors", "kind", "person or system", oneOf("person", "system")},
		{"architecture/adr", "status", "accepted, proposed or superseded by ADR-nnnn", func(value string) bool {
			return value == "accepted" || value == "proposed" || strings.HasPrefix(value, "superseded by ADR-")
		}},
		{"architecture/adr", "source", "user, design or inferred", oneOf("user", "design", "inferred")},
	} {
		for path, text := range read(t, rule.dir) {
			if value := field(text, rule.field); !rule.valid(value) {
				t.Errorf("%s: the %s is %q; write %s, as the template says", path, rule.field, value, rule.want)
			}
		}
	}
}

func TestEveryGherkinBlockHoldsOneScenarioUnderAHeadingOfItsOwn(t *testing.T) {
	for path, text := range read(t, "requirements/use-cases") {
		lines := strings.Split(text, "\n")
		for i := 0; i < len(lines); i++ {
			if strings.TrimSpace(lines[i]) != "```gherkin" {
				continue
			}
			before := ""
			for j := i - 1; j >= 0 && before == ""; j-- {
				before = strings.TrimSpace(lines[j])
			}
			if !strings.HasPrefix(before, "### ") {
				t.Errorf("%s:%d: the gherkin block follows %q; put it right under a \"### \" heading that names its flow", path, i+1, before)
			}
			start, scenarios := i, 0
			for i++; i < len(lines) && strings.TrimSpace(lines[i]) != "```"; i++ {
				if strings.HasPrefix(strings.TrimSpace(lines[i]), "Scenario:") {
					scenarios++
				}
			}
			if i == len(lines) {
				t.Errorf("%s:%d: the gherkin block has no closing fence", path, start+1)
			}
			if scenarios != 1 {
				t.Errorf("%s:%d: the gherkin block holds %d lines \"Scenario:\"; give each flow a block with one scenario", path, start+1, scenarios)
			}
		}
	}
}

func TestEveryCitedIdHasADocumentAndEveryLinkHasAFile(t *testing.T) {
	known := ids(t)
	for _, path := range scanned(t) {
		raw, err := os.ReadFile(path)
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

func TestEveryTestThatADocumentNamesExists(t *testing.T) {
	for _, path := range scanned(t) {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		// The lines "# Verified by:" are checked with their criteria.
		text := verifiedBy.ReplaceAllString(string(raw), "")
		for _, found := range namedTest.FindAllStringSubmatch(text, -1) {
			if !hasTest(found[1], found[2]) {
				t.Errorf("%s: names %s, and %s has no test %s; write the path from the root of the repository and the name of a test that exists", path, found[0], found[1], found[2])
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
			if web := webTestReference.FindStringSubmatch(proof); web != nil {
				if !hasWebTest(web[1], web[2]) {
					t.Errorf("%s: %s has no test with the title %q", path, web[1], web[2])
				}
				continue
			}
			reference := testReference.FindStringSubmatch(proof)
			if reference == nil {
				t.Errorf("%s: write \"# Verified by: <file>::<TestName>\" or \"# Verified by: nothing yet\", not %q", path, proof)
				continue
			}
			if !hasTest(reference[1], reference[2]) {
				t.Errorf("%s: %s has no test %s", path, reference[1], reference[2])
			}
		}
	}
}

// engineModules are the Go modules of the engine, by their folder (ADR-0029).
var engineModules = []string{"fgc", "core", "cli"}

func TestTheComponentViewNamesEveryPackageOfTheEngine(t *testing.T) {
	view, err := os.ReadFile("architecture/c4/c3-engine-components.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, module := range engineModules {
		err := filepath.WalkDir(filepath.Join("..", module), func(path string, entry os.DirEntry, err error) error {
			if err != nil || !entry.IsDir() {
				return err
			}
			if entry.Name() == "testdata" {
				return filepath.SkipDir
			}
			if !hasGoCode(path) {
				return nil
			}
			name := filepath.ToSlash(strings.TrimPrefix(path, ".."+string(filepath.Separator)))
			if !strings.Contains(string(view), "`"+name+"`") {
				t.Errorf("the component view does not name the package %s", name)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// hasGoCode says whether a folder holds a Go file that is not a test.
func hasGoCode(dir string) bool {
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".go") && !strings.HasSuffix(entry.Name(), "_test.go") {
			return true
		}
	}
	return false
}

// A package of the monorepo is a folder at the root that is a Go module or a
// JavaScript package, and the two folders that hold packages and examples.
func TestEveryPackageOfTheMapHasInstructionsForAgents(t *testing.T) {
	root, err := os.ReadFile("../AGENTS.md")
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir("..")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() || strings.HasPrefix(name, ".") {
			continue
		}
		if !isPackage(filepath.Join("..", name)) && name != "packages" && name != "examples" {
			continue
		}
		if _, err := os.Stat(filepath.Join("..", name, "AGENTS.md")); err != nil {
			t.Errorf("%s/ is a package of the monorepo and has no AGENTS.md", name)
		}
		if !strings.Contains(string(root), "]("+name+"/AGENTS.md)") {
			t.Errorf("the map in AGENTS.md has no link to %s/AGENTS.md", name)
		}
	}
}

func isPackage(dir string) bool {
	for _, manifest := range []string{"go.mod", "package.json"} {
		if _, err := os.Stat(filepath.Join(dir, manifest)); err == nil {
			return true
		}
	}
	return false
}
