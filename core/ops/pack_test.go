package ops

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/core/factorytest"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/fgc/contract"
	"github.com/teoeter/baukasten-factory/fgc/factory"
)

const houseRules = "---\nname: house-rules\ndescription: >-\n  The rules of the house\n  for a review.\n---\n# House rules\n\nSay what you found in short sentences.\n"

// withSkills is the workspace of the tests with two skills: one that a
// person wrote, and one that the lock file names as put there by a package.
func withSkills(t *testing.T) *Session {
	t.Helper()
	ws := withPackages(t)
	factorytest.Write(t, ws, ".claude/skills/house-rules/SKILL.md", houseRules)
	factorytest.Write(t, ws, ".claude/skills/house-rules/examples/good.md", "A good review.\n")
	factorytest.Write(t, ws, ".claude/skills/notes.md", "Not a skill: a file.\n")
	repository(t, ws)
	s, err := Open(ws, "")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func read(t *testing.T, s *Session, name string) string {
	t.Helper()
	src, err := os.ReadFile(filepath.Join(s.Workspace, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(src)
}

func TestSkillsListsTheSkillsThatNoPackageShips(t *testing.T) {
	s := withSkills(t)
	got, err := Skills(s.Workspace)
	if err != nil {
		t.Fatal(err)
	}
	want := []Skill{{Name: "house-rules", Description: "The rules of the house for a review.", Dir: ".claude/skills/house-rules"}}
	if !slices.Equal(got, want) {
		t.Errorf("the skills are %+v, want %+v: writer is a file of the package demo", got, want)
	}
	if none, err := Skills(t.TempDir()); err != nil || len(none) != 0 {
		t.Errorf("a workspace without skills gives %v, %v", none, err)
	}
}

func TestPackWritesTheSkillIntoAPackageOfTheWorkspaceThatExtendsTheStep(t *testing.T) {
	s := withSkills(t)
	packed, err := s.Pack(PackRequest{Skill: "house-rules", Step: review})
	if err != nil {
		t.Fatal(err)
	}
	if !packed.Written || packed.Package != "team-skills" || packed.Folder != "team-skills" {
		t.Errorf("packed %+v", packed)
	}
	wantFiles := []string{"team-skills/apm.yml", "team-skills/contract.yaml", "team-skills/.apm/skills/house-rules", "apm.yml"}
	if !slices.Equal(packed.Files, wantFiles) {
		t.Errorf("the files are %v, want %v", packed.Files, wantFiles)
	}
	wantEntry := "package: team-skills\ncomponents:\n  house-rules:\n    type: skill\n\nextends:\n  - loop: outer\n    step: review\n    with: [house-rules]\n"
	if packed.Entry != wantEntry {
		t.Errorf("the entry is\n%s\nwant\n%s", packed.Entry, wantEntry)
	}

	if got := read(t, s, "team-skills/.apm/skills/house-rules/SKILL.md"); got != houseRules {
		t.Errorf("the skill of the package is %q", got)
	}
	if got := read(t, s, "team-skills/.apm/skills/house-rules/examples/good.md"); got != "A good review.\n" {
		t.Errorf("the file beside the skill is %q", got)
	}
	if got := read(t, s, "team-skills/apm.yml"); !strings.Contains(got, "name: team-skills\n") {
		t.Errorf("the apm.yml of the package is %q", got)
	}
	c, err := contract.Load(filepath.Join(s.Workspace, "team-skills", "contract.yaml"))
	if err != nil {
		t.Fatalf("the contract is not valid: %v\n%s", err, read(t, s, "team-skills/contract.yaml"))
	}
	if c.Package != "team-skills" || c.Components["house-rules"].Type != contract.TypeSkill {
		t.Errorf("the contract is %+v", c)
	}
	if len(c.Extends) != 1 || c.Extends[0].Loop != "outer" || c.Extends[0].Step != "review" || !slices.Equal(c.Extends[0].With, []string{"house-rules"}) {
		t.Errorf("the contract extends %+v", c.Extends)
	}
	if got := read(t, s, "apm.yml"); !strings.Contains(got, "- ./team-skills\n") || !strings.Contains(got, "- ./demo\n") {
		t.Errorf("apm.yml of the workspace is\n%s", got)
	}
}

func TestPackOntoASecondStepKeepsThePackageAndItsComments(t *testing.T) {
	s := withSkills(t)
	if _, err := s.Pack(PackRequest{Skill: "house-rules", Step: review}); err != nil {
		t.Fatal(err)
	}
	// A person wrote a comment into the contract, and the changes are
	// committed, as after `apm install` and `factory packages commit`.
	file := filepath.Join(s.Workspace, "team-skills", "contract.yaml")
	src, _ := os.ReadFile(file)
	if err := os.WriteFile(file, []byte("# The skills of our team.\n"+string(src)), 0o644); err != nil {
		t.Fatal(err)
	}
	run(t, s.Workspace, "add", "--all")
	run(t, s.Workspace, "commit", "--quiet", "--message", "packed")

	specify := factory.Address{Loop: "outer", Step: "specify"}
	packed, err := s.Pack(PackRequest{Skill: "house-rules", Step: specify})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"team-skills/contract.yaml"}; !slices.Equal(packed.Files, want) {
		t.Errorf("the files are %v, want only the contract: the package and the skill are there", packed.Files)
	}
	got := read(t, s, "team-skills/contract.yaml")
	if !strings.HasPrefix(got, "# The skills of our team.\n") {
		t.Errorf("the comment is gone:\n%s", got)
	}
	c, err := contract.Load(file)
	if err != nil {
		t.Fatalf("%v\n%s", err, got)
	}
	if len(c.Components) != 1 || len(c.Extends) != 2 || c.Extends[1].Step != "specify" {
		t.Errorf("the contract is %+v", c)
	}
	if strings.Count(read(t, s, "apm.yml"), "team-skills") != 1 {
		t.Errorf("the package is in apm.yml twice:\n%s", read(t, s, "apm.yml"))
	}
}

func TestPackWithAPreviewWritesNothing(t *testing.T) {
	s := withSkills(t)
	packed, err := s.Pack(PackRequest{Skill: "house-rules", Step: review, Preview: true})
	if err != nil {
		t.Fatal(err)
	}
	if packed.Written || !strings.Contains(packed.Entry, "with: [house-rules]") || len(packed.Files) != 4 {
		t.Errorf("the preview is %+v", packed)
	}
	if status := run(t, s.Workspace, "status", "--porcelain"); strings.TrimSpace(status) != "" {
		t.Errorf("a preview changed the workspace: %q", status)
	}
}

func TestPackRefusesWhatItCannotPackAndWritesNothing(t *testing.T) {
	s := withSkills(t)
	refused := func(name string, r PackRequest, want string) {
		t.Helper()
		_, err := s.Pack(r)
		var pack *PackError
		if !errors.As(err, &pack) || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: the error is %v, want a PackError with %q", name, err, want)
		}
	}
	refused("a step that is not there", PackRequest{Skill: "house-rules", Step: factory.Address{Loop: "outer", Step: "ship"}}, "this factory has no step outer/ship")
	refused("a skill that is not there", PackRequest{Skill: "nothing", Step: review}, `the workspace has no skill "nothing"`)
	refused("a name that is no id", PackRequest{Skill: "House Rules", Step: review}, "cannot be the id of a component")
	refused("a folder outside the workspace", PackRequest{Skill: "house-rules", Step: review, Folder: "../elsewhere"}, "cannot hold the package of the workspace")
	refused("the folder of the installed packages", PackRequest{Skill: "house-rules", Step: review, Folder: "apm_modules/x"}, "cannot hold the package of the workspace")
	if status := run(t, s.Workspace, "status", "--porcelain"); strings.TrimSpace(status) != "" {
		t.Errorf("a refused packing changed the workspace: %q", status)
	}

	// The same skill at the same step a second time.
	if _, err := s.Pack(PackRequest{Skill: "house-rules", Step: review}); err != nil {
		t.Fatal(err)
	}
	run(t, s.Workspace, "add", "--all")
	run(t, s.Workspace, "commit", "--quiet", "--message", "packed")
	refused("a skill that is on the step", PackRequest{Skill: "house-rules", Step: review}, "the skill house-rules is already on the step outer/review")
	refused("a preview of it", PackRequest{Skill: "house-rules", Step: review, Preview: true}, "already on the step")
}

func TestPackWritesNothingOverChangesThatAreNotCommittedOrUnderARunAtWork(t *testing.T) {
	s := withSkills(t)
	factorytest.Write(t, s.Workspace, "apm.yml", read(t, s, "apm.yml")+"# edited by hand\n")
	_, err := s.Pack(PackRequest{Skill: "house-rules", Step: review})
	var uncommitted *UncommittedError
	if !errors.As(err, &uncommitted) || uncommitted.File != "apm.yml" {
		t.Fatalf("the error is %v, want an UncommittedError for apm.yml", err)
	}
	if _, err := os.Stat(filepath.Join(s.Workspace, "team-skills")); err == nil {
		t.Error("the package was written")
	}
	run(t, s.Workspace, "checkout", "--", "apm.yml")

	rec, err := journal.Create(s.Workspace, "Cancel an order", s.Factory.Walk(), now)
	if err != nil {
		t.Fatal(err)
	}
	var atWork *AtWorkError
	if _, err := s.Pack(PackRequest{Skill: "house-rules", Step: review}); !errors.As(err, &atWork) || atWork.Run != rec.ID {
		t.Fatalf("the error is %v, want an AtWorkError", err)
	}
	// A preview needs no free workspace: it writes nothing.
	if _, err := s.Pack(PackRequest{Skill: "house-rules", Step: review, Preview: true}); err != nil {
		t.Errorf("a preview was refused: %v", err)
	}
}
