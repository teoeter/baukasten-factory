package ops

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/core/check"
	"github.com/teoeter/baukasten-factory/core/factorytest"
	"github.com/teoeter/baukasten-factory/core/gate"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/fgc/factory"
)

// withPackages is the workspace of the tests with two more packages: one
// whose contract requires demo, and one that ships no contract. The lock
// file names one file that the package manager put into the workspace.
func withPackages(t *testing.T) string {
	t.Helper()
	ws := factorytest.Workspace(t, factorytest.Passing)
	for name, content := range map[string]string{
		"apm.yml": "name: shop\ndependencies:\n  apm:\n  - ./demo\n  - ./strict\n  - ./plain\n",
		"apm.lock.yaml": "lockfile_version: '1'\ndependencies:\n" +
			"- repo_url: _local/demo\n  source: local\n  deployed_files:\n  - .claude/skills/writer\n  - .claude/skills/writer/SKILL.md\n" +
			"- repo_url: _local/strict\n  source: local\n  deployed_files:\n  - .claude/rules/strict.md\n" +
			"- repo_url: _local/plain\n  source: local\n",
		"apm_modules/_local/demo/apm.yml":   "name: demo\nversion: 0.1.0\ndescription: Writes the specs and checks them.\n",
		"apm_modules/_local/strict/apm.yml": "name: strict\nversion: 0.2.0\n",
		"apm_modules/_local/strict/contract.yaml": "apiVersion: fgc/v1alpha1\nkind: Contract\npackage: strict\nrequires: [demo]\n" +
			"components:\n  strict-rules:\n    type: instruction\n    description: The strict rules of the house.\n" +
			"extends:\n  - loop: outer\n    step: review\n    with: [strict-rules]\n",
		"apm_modules/_local/strict/.apm/instructions/strict-rules.instructions.md": "Be strict.\n",
		"apm_modules/_local/plain/apm.yml":                                         "name: plain\nversion: 1.0.0\n",
		".claude/skills/writer/SKILL.md":                                           "---\nname: writer\n---\nWrite one use case per file.\n",
		".claude/rules/strict.md":                                                  "Be strict.\n",
		".gitignore":                                                               "apm_modules/\n.factory/\n",
	} {
		factorytest.Write(t, ws, name, content)
	}
	return ws
}

func TestPackageListGivesEachPackageWithItsComponentsAndItsSteps(t *testing.T) {
	s, err := Open(withPackages(t), "")
	if err != nil {
		t.Fatal(err)
	}
	list, err := s.PackageList()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 3 {
		t.Fatalf("%d packages, want the three of the lock file", len(list))
	}
	demo, strict, plain := list[0], list[1], list[2]

	if demo.Name != "demo" || demo.Version != "0.1.0" || demo.Description != "Writes the specs and checks them." || demo.Dir != "apm_modules/_local/demo" || demo.Key != "_local/demo" || !demo.Contract {
		t.Errorf("demo is %+v", demo)
	}
	if !slices.Equal(demo.RequiredBy, []string{"strict"}) {
		t.Errorf("demo is required by %v, want strict", demo.RequiredBy)
	}
	byID := map[string]ComponentInfo{}
	for _, c := range demo.Components {
		byID[c.ID] = c
	}
	if c := byID["writer"]; c.Type != "skill" || !slices.Equal(c.Steps, []factory.Address{{Loop: "outer", Step: "specify"}}) {
		t.Errorf("writer is %+v, want a skill at outer/specify", c)
	}
	if c := byID["wording"]; c.Type != "judge" || c.Threshold <= 0 || !slices.Equal(c.Steps, []factory.Address{{Loop: "outer", Step: "review"}}) {
		t.Errorf("wording is %+v, want a judge with its threshold at outer/review", c)
	}
	// The order of the factory: the inner loop of build comes before review.
	want := []factory.Address{{Loop: "outer", Step: "specify"}, {Loop: "inner", Step: "verify"}, {Loop: "outer", Step: "review"}}
	if got := demo.Steps; !slices.Equal(got, want) {
		t.Errorf("demo sits on %v, want %v", got, want)
	}

	if !slices.Equal(strict.Requires, []string{"demo"}) || len(strict.Components) != 1 || strict.Components[0].Description != "The strict rules of the house." {
		t.Errorf("strict is %+v", strict)
	}
	if plain.Contract || len(plain.Components) != 0 || plain.Version != "1.0.0" {
		t.Errorf("plain is %+v, want a package without a contract", plain)
	}
}

func TestPackagesReadsAWorkspaceWhoseFactoryIsNotValid(t *testing.T) {
	ws := withPackages(t)
	// demo is gone, and strict requires it.
	factorytest.Write(t, ws, "apm.lock.yaml", "lockfile_version: '1'\ndependencies:\n- repo_url: _local/strict\n  source: local\n- repo_url: _local/plain\n  source: local\n")
	if _, err := Open(ws, ""); err == nil {
		t.Fatal("the factory is valid, want it not valid")
	}
	list, err := Packages(ws)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].Name != "strict" || !slices.Equal(list[0].Requires, []string{"demo"}) || len(list[0].Components) != 1 {
		t.Errorf("the packages are %+v, want strict and plain with what their contracts say", list)
	}
	if len(list[0].Steps) != 0 {
		t.Errorf("strict sits on %v, want no step without a factory", list[0].Steps)
	}
}

func TestPackageListNamesTheStepsThatRequireAPackage(t *testing.T) {
	ws := withPackages(t)
	factorytest.Write(t, ws, "factory.yaml", strings.Replace(factorytest.FactoryYAML, "      - id: review\n", "      - id: review\n        requires: [demo]\n", 1))
	s, err := Open(ws, "")
	if err != nil {
		t.Fatal(err)
	}
	list, err := s.PackageList()
	if err != nil {
		t.Fatal(err)
	}
	if got := list[0].RequiredAt; !slices.Equal(got, []factory.Address{{Loop: "outer", Step: "review"}}) {
		t.Errorf("demo is required at %v, want outer/review", got)
	}
}

func TestNumbersOfGivesTheChecksAndTheFindingsOfOnePackage(t *testing.T) {
	score := 0.5
	verdict := func(pkg, id, kind string, pass bool) gate.CheckResult {
		r := gate.CheckResult{Package: pkg, Check: id, Type: kind, Status: check.StatusPass}
		if !pass {
			r.Status = check.StatusFail
			r.Findings = []check.Finding{{Criterion: "A person can read it", Message: "Too long."}}
		}
		if kind == "judge" {
			r.Score = &score
		}
		return r
	}
	run := func(pass bool) *journal.Run {
		return &journal.Run{Status: journal.Completed, Attempts: []journal.Attempt{{
			Seq: 1, Loop: "outer", Step: "review", Attempt: 1,
			Gate: &gate.Result{Checks: []gate.CheckResult{
				verdict("demo", "wording", "judge", pass),
				verdict("other", "lint", "validator", true),
			}},
		}}}
	}

	got := NumbersOf([]*journal.Run{run(true), run(false), run(false)}, "demo")
	if got.Runs != 3 || len(got.Checks) != 1 {
		t.Fatalf("the numbers are %+v, want three runs and the one check of demo", got)
	}
	if c := got.Checks[0]; c.Check != "demo/wording" || c.Ran != 3 || c.Failed != 2 || c.MeanScore == nil {
		t.Errorf("the check is %+v, want demo/wording, failed 2 of 3, with a mean score", c)
	}
	if len(got.Findings) != 1 || got.Findings[0].Key != "A person can read it" || got.Findings[0].Count != 2 {
		t.Errorf("the findings are %+v, want the one that came back twice", got.Findings)
	}
	if none := NumbersOf(nil, "demo"); none.Runs != 0 || len(none.Checks) != 0 {
		t.Errorf("a workspace without runs gives %+v", none)
	}
}

// log gives the subject, the author and the files of the last commit.
func lastCommit(t *testing.T, ws string) (message, author string, files []string) {
	t.Helper()
	message = run(t, ws, "log", "-1", "--format=%B")
	author = run(t, ws, "log", "-1", "--format=%an")
	for _, file := range strings.Split(run(t, ws, "show", "--name-only", "--format=", "HEAD"), "\n") {
		if file != "" {
			files = append(files, file)
		}
	}
	slices.Sort(files)
	return message, author, files
}

func TestCommitPackagesCommitsTheFilesOfThePackageManagerAlone(t *testing.T) {
	ws := withPackages(t)
	repository(t, ws)

	// The package manager added a package: both of its files change, and
	// it put one file into the workspace. A person edited another file.
	lock, _ := os.ReadFile(filepath.Join(ws, "apm.lock.yaml"))
	factorytest.Write(t, ws, "apm.lock.yaml", string(lock)+"- repo_url: _local/more\n  source: local\n  deployed_files:\n  - .claude/rules/more.md\n")
	factorytest.Write(t, ws, "apm_modules/_local/more/apm.yml", "name: more\n")
	factorytest.Write(t, ws, "apm.yml", "name: shop\ndependencies:\n  apm:\n  - ./demo\n  - ./strict\n  - ./plain\n  - ./more\n")
	factorytest.Write(t, ws, ".claude/rules/more.md", "More.\n")
	factorytest.Write(t, ws, "specs/a.md", "# A, edited by a person\n")

	saved, err := CommitPackages(ws, "ana", "Add the package more to the factory")
	if err != nil {
		t.Fatal(err)
	}
	message, author, files := lastCommit(t, ws)
	if saved.Commit == "" || saved.Commit != run(t, ws, "rev-parse", "HEAD") {
		t.Errorf("the commit is %q, want the head", saved.Commit)
	}
	if want := []string{".claude/rules/more.md", "apm.lock.yaml", "apm.yml"}; !slices.Equal(files, want) {
		t.Errorf("the commit holds %v, want %v", files, want)
	}
	if author != "ana" {
		t.Errorf("the author is %q, want the person", author)
	}
	for _, want := range []string{"Add the package more to the factory", "The factory and its contracts are valid.", "Saved by ana with the factory."} {
		if !strings.Contains(message, want) {
			t.Errorf("the message lacks %q:\n%s", want, message)
		}
	}
	if status := run(t, ws, "status", "--porcelain"); strings.TrimSpace(status) != "M specs/a.md" {
		t.Errorf("the status is %q, want the edit of the person alone", status)
	}

	// Nothing changed since: no second commit.
	again, err := CommitPackages(ws, "ana", "Add the package more to the factory")
	if err != nil || again.Commit != "" {
		t.Errorf("a second call gave %+v and %v, want no commit", again, err)
	}
}

func TestCommitPackagesTakesTheFilesOfARemovedPackageAndOfAPackedSkill(t *testing.T) {
	ws := withPackages(t)
	repository(t, ws)

	// The package manager removed strict, with the file it had put there.
	factorytest.Write(t, ws, "apm.lock.yaml", "lockfile_version: '1'\ndependencies:\n"+
		"- repo_url: _local/demo\n  source: local\n  deployed_files:\n  - .claude/skills/writer\n  - .claude/skills/writer/SKILL.md\n"+
		"- repo_url: _local/plain\n  source: local\n")
	factorytest.Write(t, ws, "apm.yml", "name: shop\ndependencies:\n  apm:\n  - ./demo\n  - ./plain\n")
	if err := os.Remove(filepath.Join(ws, ".claude/rules/strict.md")); err != nil {
		t.Fatal(err)
	}
	// And a package of the workspace was written.
	factorytest.Write(t, ws, "team-skills/apm.yml", "name: team-skills\n")
	factorytest.Write(t, ws, "team-skills/.apm/skills/house/SKILL.md", "House.\n")

	if _, err := CommitPackages(ws, "", "Remove the package strict from the factory", "team-skills"); err != nil {
		t.Fatal(err)
	}
	_, author, files := lastCommit(t, ws)
	want := []string{".claude/rules/strict.md", "apm.lock.yaml", "apm.yml", "team-skills/.apm/skills/house/SKILL.md", "team-skills/apm.yml"}
	if !slices.Equal(files, want) {
		t.Errorf("the commit holds %v, want %v", files, want)
	}
	if author != "test" {
		t.Errorf("the author is %q, want the user of version control when no person is named", author)
	}
	if status := run(t, ws, "status", "--porcelain"); strings.TrimSpace(status) != "" {
		t.Errorf("the status is %q, want nothing left", status)
	}
}

func TestCommitPackagesCommitsAFactoryThatIsNotValidAndSaysSo(t *testing.T) {
	ws := withPackages(t)
	repository(t, ws)
	// demo is gone, and strict requires it.
	factorytest.Write(t, ws, "apm.lock.yaml", "lockfile_version: '1'\ndependencies:\n- repo_url: _local/strict\n  source: local\n- repo_url: _local/plain\n  source: local\n")

	saved, err := CommitPackages(ws, "ana", "Remove the package demo from the factory")
	if err != nil || saved.Commit == "" {
		t.Fatalf("saved %+v, %v: want a commit", saved, err)
	}
	if message, _, _ := lastCommit(t, ws); !strings.Contains(message, "The factory is not valid after this change: package strict requires package demo") {
		t.Errorf("the message does not say that the factory is not valid:\n%s", message)
	}
}

func TestCommitPackagesLeavesTheFilesWhenTheCommitFails(t *testing.T) {
	ws := withPackages(t)
	repository(t, ws)
	hook := filepath.Join(ws, ".git", "hooks", "pre-commit")
	if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hook, []byte("#!/bin/sh\necho 'no commits today' >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	changed := "name: shop\ndependencies:\n  apm:\n  - ./demo\n  - ./strict\n"
	factorytest.Write(t, ws, "apm.yml", changed)

	_, err := CommitPackages(ws, "ana", "Remove the package plain from the factory")
	var refused *CommitError
	if !errors.As(err, &refused) || !refused.Packages || !strings.Contains(refused.Output, "no commits today") {
		t.Fatalf("the error is %v, want a CommitError of the packages with what version control said", err)
	}
	if !strings.Contains(err.Error(), "its files stay as they are") {
		t.Errorf("the error does not say that the files stay: %v", err)
	}
	if now, _ := os.ReadFile(filepath.Join(ws, "apm.yml")); string(now) != changed {
		t.Error("apm.yml was put back: it must stay as the package manager left it")
	}
	if status := run(t, ws, "status", "--porcelain"); strings.TrimSpace(status) != "M apm.yml" {
		t.Errorf("the status is %q, want the file changed and not staged", status)
	}
}

func TestCommitPackagesMakesNoCommitOutsideARepository(t *testing.T) {
	ws := withPackages(t)
	saved, err := CommitPackages(ws, "ana", "Add a package")
	if err != nil || saved.Commit != "" {
		t.Errorf("saved %+v, %v: want no commit and no error", saved, err)
	}
}

func TestPackagesFreeRefusesFilesThatAreNotCommittedAndARunAtWork(t *testing.T) {
	ws := withPackages(t)
	if err := PackagesFree(ws, "team-skills"); err != nil {
		t.Fatalf("outside a repository nothing can be uncommitted: %v", err)
	}
	repository(t, ws)
	if err := PackagesFree(ws, "team-skills"); err != nil {
		t.Fatalf("a clean workspace must be free: %v", err)
	}

	factorytest.Write(t, ws, "team-skills/contract.yaml", "edited by hand\n")
	var uncommitted *UncommittedError
	if err := PackagesFree(ws, "team-skills"); !errors.As(err, &uncommitted) || uncommitted.File != "team-skills" || !strings.Contains(err.Error(), "change the packages again") {
		t.Errorf("the error is %v, want an UncommittedError for the folder", err)
	}
	if err := PackagesFree(ws); err != nil {
		t.Errorf("a folder that the change does not write must not refuse it: %v", err)
	}
	factorytest.Write(t, ws, "apm.yml", "name: edited\n")
	if err := PackagesFree(ws); !errors.As(err, &uncommitted) || uncommitted.File != "apm.yml" {
		t.Errorf("the error is %v, want an UncommittedError for apm.yml", err)
	}
	run(t, ws, "checkout", "--", "apm.yml")

	s, err := Open(ws, "")
	if err != nil {
		t.Fatal(err)
	}
	rec, err := journal.Create(ws, "Cancel an order", s.Factory.Walk(), now)
	if err != nil {
		t.Fatal(err)
	}
	var atWork *AtWorkError
	if err := PackagesFree(ws); !errors.As(err, &atWork) || atWork.Run != rec.ID || !strings.Contains(err.Error(), "the packages cannot change under a session") {
		t.Errorf("the error is %v, want an AtWorkError for %s", err, rec.ID)
	}
}
