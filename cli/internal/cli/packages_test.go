package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// withASkill is the workspace of the tests as a repository, with an apm.yml
// and one skill that no package ships.
func withASkill(t *testing.T) string {
	t.Helper()
	ws := workspace(t, passing)
	write(t, ws, "apm.yml", "name: shop\ndependencies:\n  apm:\n  - ./demo\n")
	write(t, ws, ".gitignore", "apm_modules/\n.factory/\n")
	write(t, ws, ".claude/skills/house-rules/SKILL.md", "---\nname: house-rules\ndescription: The rules of the house for a review.\n---\n# House rules\n")
	repository(t, ws)
	return ws
}

func TestPackagesPrintsEachPackageWithItsComponentsAndItsSteps(t *testing.T) {
	ws := workspace(t, passing)
	code, stdout, stderr := command(ws, "packages")
	if code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	for _, want := range []string{"demo 0.1.0  apm_modules/_local/demo", "writer", "skill", "outer/specify", "wording", "judge, needs 0.", "outer/review", "inner/verify"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("packages lacks %q:\n%s", want, stdout)
		}
	}

	_, stdout, _ = command(ws, "packages", "--json")
	var list []struct {
		Name       string `json:"name"`
		Dir        string `json:"dir"`
		Contract   bool   `json:"contract"`
		Components []struct {
			ID        string   `json:"id"`
			Type      string   `json:"type"`
			Threshold float64  `json:"threshold"`
			Steps     []string `json:"steps"`
		} `json:"components"`
	}
	if err := json.Unmarshal([]byte(stdout), &list); err != nil {
		t.Fatalf("%v\n%s", err, stdout)
	}
	if len(list) != 1 || list[0].Name != "demo" || !list[0].Contract || len(list[0].Components) != 4 {
		t.Fatalf("packages --json = %+v", list)
	}
	for _, c := range list[0].Components {
		if c.ID == "wording" && (c.Type != "judge" || c.Threshold <= 0 || len(c.Steps) != 1 || c.Steps[0] != "outer/review") {
			t.Errorf("wording is %+v", c)
		}
	}
}

func TestPackagesOfOnePackagePrintsTheNumbersOfItsChecks(t *testing.T) {
	ws := workspace(t, passing)
	code, stdout, _ := command(ws, "packages", "demo")
	if code != 0 || !strings.Contains(stdout, "no run was recorded, so the runs have no numbers for this package yet") {
		t.Errorf("code=%d, want a workspace without runs to say so:\n%s", code, stdout)
	}
	if code, _, stderr := command(ws, "packages", "nothing"); code == 0 || !strings.Contains(stderr, `no package "nothing" is installed`) {
		t.Errorf("code=%d stderr=%q, want an error for a package that is not installed", code, stderr)
	}

	if code, _, stderr := produce(ws, &writingAgent{}, "produce", "Customers can cancel an order."); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	code, stdout, stderr := command(ws, "packages", "demo")
	if code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	for _, want := range []string{"in 1 run(s):", "demo/wording failed 0 of 1, mean score 0.90, needs 0.", "demo/format failed 0 of"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("packages demo lacks %q:\n%s", want, stdout)
		}
	}
	_, stdout, _ = command(ws, "packages", "demo", "--json")
	var one struct {
		Name   string `json:"name"`
		Runs   int    `json:"runs"`
		Checks []struct {
			Check string `json:"check"`
			Ran   int    `json:"ran"`
		} `json:"checks"`
	}
	if err := json.Unmarshal([]byte(stdout), &one); err != nil {
		t.Fatalf("%v\n%s", err, stdout)
	}
	if one.Name != "demo" || one.Runs != 1 || len(one.Checks) == 0 {
		t.Errorf("packages demo --json = %+v", one)
	}
}

func TestPackListsTheSkillsAndShowsTheEntryBeforeItWrites(t *testing.T) {
	ws := withASkill(t)
	code, stdout, stderr := command(ws, "pack")
	if code != 0 || !strings.Contains(stdout, "house-rules  .claude/skills/house-rules") || !strings.Contains(stdout, "The rules of the house for a review.") {
		t.Fatalf("code=%d stderr=%q, want the skill of the workspace:\n%s", code, stderr, stdout)
	}

	code, stdout, stderr = command(ws, "pack", "house-rules", "--step", "outer/review", "--preview")
	if code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	for _, want := range []string{"would write team-skills/apm.yml, team-skills/contract.yaml", "package: team-skills", "type: skill", "with: [house-rules]"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("the preview lacks %q:\n%s", want, stdout)
		}
	}
	if status := git(t, ws, "status", "--porcelain"); status != "" {
		t.Errorf("a preview changed the workspace: %q", status)
	}

	if code, _, stderr := command(ws, "pack", "house-rules"); code == 0 || !strings.Contains(stderr, "--step loop/step") {
		t.Errorf("code=%d stderr=%q, want an error that asks for the step", code, stderr)
	}
	if code, _, stderr := command(ws, "pack", "house-rules", "--step", "outer/ship"); code == 0 || !strings.Contains(stderr, "is not a step of this factory") {
		t.Errorf("code=%d stderr=%q, want an error for a step that is not there", code, stderr)
	}
}

// The package manager is not started by the factory. This test does what
// `apm install` does for a package of the workspace: it copies the package
// below apm_modules and names it in the lock file.
func installFolder(t *testing.T, ws, folder string) {
	t.Helper()
	if err := os.CopyFS(filepath.Join(ws, "apm_modules", "_local", folder), os.DirFS(filepath.Join(ws, folder))); err != nil {
		t.Fatal(err)
	}
	lock, err := os.ReadFile(filepath.Join(ws, "apm.lock.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, ws, "apm.lock.yaml", string(lock)+"- repo_url: _local/"+folder+"\n  source: local\n  deployed_files:\n  - .claude/skills/house-rules\n  - .claude/skills/house-rules/SKILL.md\n")
}

func TestPackWritesThePackageAndPackagesCommitCommitsItAlone(t *testing.T) {
	ws := withASkill(t)
	code, stdout, stderr := command(ws, "pack", "house-rules", "--step", "outer/review")
	if code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	for _, want := range []string{"wrote team-skills/apm.yml", "apm install", "factory packages commit team-skills"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("pack lacks %q:\n%s", want, stdout)
		}
	}
	installFolder(t, ws, "team-skills")
	write(t, ws, "specs/a.md", "# A, edited by a person\n")

	code, stdout, stderr = command(ws, "packages", "commit", "team-skills", "--by", "ana", "--message", "Pack the skill house-rules onto outer/review")
	if code != 0 {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	if !strings.Contains(stdout, "committed 3 file(s) alone as ") {
		t.Errorf("packages commit says %q", stdout)
	}
	if author := git(t, ws, "log", "-1", "--format=%an: %s"); author != "ana: Pack the skill house-rules onto outer/review" {
		t.Errorf("the commit is %q", author)
	}
	files := git(t, ws, "show", "--name-only", "--format=", "HEAD")
	for _, want := range []string{"apm.yml", "apm.lock.yaml", "team-skills/apm.yml", "team-skills/contract.yaml", "team-skills/.apm/skills/house-rules/SKILL.md"} {
		if !strings.Contains(files, want) {
			t.Errorf("the commit lacks %s:\n%s", want, files)
		}
	}
	if strings.Contains(files, "specs/a.md") {
		t.Errorf("the commit holds the edit of a person:\n%s", files)
	}

	// The step loads the skill, and the skill left the list.
	_, stdout, _ = command(ws, "step", "--loop", "outer", "--step", "review")
	if !strings.Contains(stdout, "house-rules") {
		t.Errorf("the brief of the step does not name the skill:\n%s", stdout)
	}
	if _, stdout, _ = command(ws, "pack"); strings.Contains(stdout, "house-rules  ") {
		t.Errorf("a packed skill is still listed:\n%s", stdout)
	}
	if code, _, stderr := command(ws, "pack", "house-rules", "--step", "outer/review"); code == 0 || !strings.Contains(stderr, "already on the step outer/review") {
		t.Errorf("code=%d stderr=%q, want a second packing to be refused", code, stderr)
	}
	if _, stdout, _ := command(ws, "packages", "commit"); !strings.Contains(stdout, "nothing to commit") {
		t.Errorf("a second commit says %q", stdout)
	}
}

func TestPackagesCommitCommitsAFactoryThatIsNotValidAndSaysSo(t *testing.T) {
	ws := withASkill(t)
	// The package manager removed demo, and the factory has no contract.
	write(t, ws, "apm.yml", "name: shop\ndependencies:\n  apm: []\n")
	write(t, ws, "apm.lock.yaml", "lockfile_version: '1'\ndependencies:\n- repo_url: _local/gone\n  source: local\n")

	code, stdout, stderr := command(ws, "packages", "commit")
	if code == 0 || !strings.Contains(stderr, "the factory is not valid after this change") {
		t.Errorf("code=%d stderr=%q, want exit 1 and the error", code, stderr)
	}
	if !strings.Contains(stdout, "committed 2 file(s) alone") {
		t.Errorf("the change was not committed: %q", stdout)
	}
	if body := git(t, ws, "log", "-1", "--format=%B"); !strings.Contains(body, "The factory is not valid after this change") {
		t.Errorf("the message of the commit does not say so:\n%s", body)
	}
}
