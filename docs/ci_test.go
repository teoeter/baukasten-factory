package docs_test

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The repository runs its checks on two hosts (ADR-0071). Each file names
// the make targets in the commands of its jobs.
var pipelines = []string{"../.github/workflows/ci.yml", "../.gitlab-ci.yml"}

var (
	// The target check of the Makefile, with the checks it runs.
	checkTarget = regexp.MustCompile(`(?m)^check:(.*)$`)
	// A command of a job that runs make: "- run: make a b" on GitHub and
	// "- make a b" on GitLab. A comment that holds the word is no command.
	makeCommand = regexp.MustCompile(`(?m)^\s*-\s+(?:run:\s+)?make\s+(.+)$`)
)

// TestBothPipelinesOfTheRepositoryRunEveryCheckOfMakeCheck reads the target
// check of the Makefile and the two pipeline files. A file must run every
// check of the target, and no make target that the other file does not run.
//
// The checks of the web UI and of the extension are run without make: the
// make targets skip a folder without node_modules, and a job installs them
// first. So a file runs check-web when it runs `npm ci` and `npm run check`
// in the folder web, and check-extension likewise.
func TestBothPipelinesOfTheRepositoryRunEveryCheckOfMakeCheck(t *testing.T) {
	makefile, err := os.ReadFile("../Makefile")
	if err != nil {
		t.Fatal(err)
	}
	match := checkTarget.FindSubmatch(makefile)
	if match == nil {
		t.Fatal("the Makefile has no target check")
	}
	checks := strings.Fields(string(match[1]))
	if len(checks) == 0 {
		t.Fatal("the target check of the Makefile runs no check")
	}

	ran := map[string][]string{}
	for _, file := range pipelines {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		text := string(raw)
		var targets []string
		for _, command := range makeCommand.FindAllStringSubmatch(text, -1) {
			targets = append(targets, strings.Fields(command[1])...)
		}
		for _, folder := range []string{"web", "extension"} {
			if runsNpmCheck(text, folder) {
				targets = append(targets, "check-"+folder)
			}
		}
		slices.Sort(targets)
		ran[file] = slices.Compact(targets)

		for _, check := range checks {
			if !slices.Contains(ran[file], check) {
				t.Errorf("%s does not run %s, which `make check` runs", file, check)
			}
		}
	}

	if github, gitlab := ran[pipelines[0]], ran[pipelines[1]]; !slices.Equal(github, gitlab) {
		t.Errorf("the two pipelines run different checks:\n%s: %v\n%s: %v", pipelines[0], github, pipelines[1], gitlab)
	}
}

// runsNpmCheck reports whether one job of a pipeline file installs the
// dependencies of a folder and runs its check there. A job is in the folder
// by `working-directory: <folder>` on GitHub and by `cd <folder>` on GitLab.
func runsNpmCheck(text, folder string) bool {
	in := regexp.MustCompile(`(?m)^\s*(?:working-directory:|-\s+cd)\s+` + regexp.QuoteMeta(folder) + `\s*$`)
	for _, at := range in.FindAllStringIndex(text, -1) {
		// The commands of the job follow, up to the next job: a line that
		// starts a key at the left margin or two spaces in.
		rest := text[at[1]:]
		if end := regexp.MustCompile(`(?m)^(?:  )?[\w.-]+:\s*$`).FindStringIndex(rest); end != nil {
			rest = rest[:end[0]]
		}
		if strings.Contains(rest, "npm ci") && strings.Contains(rest, "npm run check") {
			return true
		}
	}
	return false
}
