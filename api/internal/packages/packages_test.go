package packages_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/api/internal/fixture"
	"github.com/teoeter/baukasten-factory/api/internal/packages"
	"github.com/teoeter/baukasten-factory/core/ops"
)

var ctx = context.Background()

func desk(t *testing.T) (packages.Desk, *fixture.Apm, string) {
	t.Helper()
	ws := fixture.Design(t)
	apm := fixture.NewApm()
	return packages.Desk{Workspace: ws, Tool: apm.Run}, apm, ws
}

func git(t *testing.T, ws string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = ws
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimRight(string(out), "\n")
}

// gitOut runs git and gives what it printed, also when it failed.
func gitOut(ws string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = ws
	out, err := cmd.Output()
	return string(out), err
}

func TestMarketplacesAndBrowseReadWhatThePackageManagerPrints(t *testing.T) {
	d, _, _ := desk(t)
	list, err := d.Marketplaces(ctx)
	if err != nil || !slices.Equal(list, []packages.Marketplace{{Name: "baukasten", Source: "teoeter/baukasten"}}) {
		t.Fatalf("the marketplaces are %+v, %v", list, err)
	}
	offers, err := d.Browse(ctx, "baukasten")
	if err != nil || len(offers) != 4 {
		t.Fatalf("the offers are %+v, %v", offers, err)
	}
	if offers[0].Name != "demo" || !offers[0].Installed {
		t.Errorf("demo is %+v, want it marked as in the factory", offers[0])
	}
	if o := offers[1]; o.Name != "go-security" || o.Installed || o.Version != "0.1.0" || o.Description != "Keeps secrets and risky calls out of the code." {
		t.Errorf("go-security is %+v", o)
	}
	if _, err := d.Browse(ctx, "nothing"); !errors.Is(err, packages.ErrNotFound) {
		t.Errorf("a marketplace that is not connected gives %v, want ErrNotFound", err)
	}
	if _, err := d.Browse(ctx, "--help"); !errors.Is(err, packages.ErrNotFound) {
		t.Errorf("a name that is an option gives %v, want ErrNotFound", err)
	}
}

func TestConnectAddsAMarketplaceOnceAndSaysWhyNot(t *testing.T) {
	d, apm, _ := desk(t)
	list, err := d.Connect(ctx, "https://github.com/acme/factory-packages")
	if err != nil || len(list) != 2 || list[1].Name != "factory-packages" {
		t.Fatalf("the marketplaces are %+v, %v", list, err)
	}

	var conflict *packages.ConflictError
	for _, again := range []string{"teoeter/baukasten", "https://github.com/teoeter/baukasten.git", "baukasten"} {
		if _, err := d.Connect(ctx, again); !errors.As(err, &conflict) || !strings.Contains(conflict.Message, "The marketplace baukasten is connected already") {
			t.Errorf("%s: the error is %v, want a ConflictError", again, err)
		}
	}
	var notValid *packages.NotValidError
	for _, bad := range []string{"", "  ", "--name evil", "two words"} {
		if _, err := d.Connect(ctx, bad); !errors.As(err, &notValid) {
			t.Errorf("%q: the error is %v, want a NotValidError", bad, err)
		}
	}
	var tool *packages.ToolError
	if _, err := d.Connect(ctx, "acme/nowhere"); !errors.As(err, &tool) || !strings.Contains(tool.Message, "the repository was not found") {
		t.Errorf("the error is %v, want a ToolError with what the package manager said", err)
	}
	if list, _ := d.Marketplaces(ctx); len(list) != 2 {
		t.Errorf("a refused address changed the marketplaces: %+v", list)
	}
	adds := 0
	for _, call := range apm.Calls {
		if len(call) > 1 && call[1] == "add" {
			adds++
		}
	}
	if adds != 2 {
		t.Errorf("the package manager was asked to add %d times, want 2: only for an address that can be one", adds)
	}
}

func TestInstallAddsAPackageValidatesAndCommitsTheChangeAlone(t *testing.T) {
	d, _, ws := desk(t)
	before := git(t, ws, "status", "--porcelain")

	done, err := d.Install(ctx, "ana", []packages.Ref{{Name: "go-security", Marketplace: "baukasten"}})
	if err != nil {
		t.Fatal(err)
	}
	if !done.Valid || len(done.Errors) != 0 || done.Commit == "" || done.Commit != git(t, ws, "rev-parse", "HEAD") {
		t.Errorf("done %+v, want a valid factory and the newest commit", done)
	}
	if want := []string{"apm.yml", "apm.lock.yaml", ".claude/rules/secure-go.md"}; !slices.Equal(done.Files, want) {
		t.Errorf("the commit holds %v, want %v", done.Files, want)
	}
	if who := git(t, ws, "log", "-1", "--format=%an|%s"); who != "ana|Add the package go-security to the factory" {
		t.Errorf("the commit is %q", who)
	}
	if after := git(t, ws, "status", "--porcelain"); after != before {
		t.Errorf("the status changed from\n%s\nto\n%s", before, after)
	}
	list, err := ops.Packages(ws)
	if err != nil || !slices.ContainsFunc(list, func(p ops.PackageInfo) bool {
		return p.Name == "go-security" && len(p.Steps) == 1 && p.Steps[0].Step == "implement"
	}) {
		t.Errorf("the packages are %+v, %v: want go-security on inner/implement", list, err)
	}
}

func TestInstallReportsAFactoryThatIsNotValidAndStillCommits(t *testing.T) {
	d, _, ws := desk(t)
	done, err := d.Install(ctx, "ana", []packages.Ref{{Name: "docs-review", Marketplace: "baukasten"}})
	if err != nil {
		t.Fatal(err)
	}
	if done.Valid || len(done.Errors) != 1 || !strings.Contains(done.Errors[0], "package docs-review requires package docs-style, which is not installed") {
		t.Errorf("done %+v, want the error of the missing package", done)
	}
	if done.Commit == "" || !strings.Contains(git(t, ws, "log", "-1", "--format=%B"), "The factory is not valid after this change") {
		t.Errorf("the change was not committed with a message that says so: %+v", done)
	}
}

func TestInstallThatFailsShowsWhatThePackageManagerSaidAndChangesNothing(t *testing.T) {
	d, apm, ws := desk(t)
	head := git(t, ws, "rev-parse", "HEAD")

	var tool *packages.ToolError
	_, err := d.Install(ctx, "ana", []packages.Ref{{Name: "license-check", Marketplace: "baukasten"}})
	if !errors.As(err, &tool) || !strings.Contains(tool.Message, "Failed to download the package") || !strings.Contains(tool.Message, "apm install license-check@baukasten") {
		t.Fatalf("the error is %v, want a ToolError with the command and what the package manager said", err)
	}
	if git(t, ws, "rev-parse", "HEAD") != head {
		t.Error("a failed install made a commit")
	}

	var notValid *packages.NotValidError
	for _, refs := range [][]packages.Ref{nil, {{Name: "--force", Marketplace: "baukasten"}}, {{Name: "go-security", Marketplace: ""}}} {
		if _, err := d.Install(ctx, "ana", refs); !errors.As(err, &notValid) {
			t.Errorf("%v: the error is %v, want a NotValidError", refs, err)
		}
	}
	installs := 0
	for _, call := range apm.Calls {
		if call[0] == "install" {
			installs++
		}
	}
	if installs != 1 {
		t.Errorf("the package manager was started %d times, want once", installs)
	}
}

func TestAChangeIsRefusedForFilesThatAreNotCommittedAndForARunAtWork(t *testing.T) {
	d, apm, ws := desk(t)
	manifest := filepath.Join(ws, "apm.yml")
	src, _ := os.ReadFile(manifest)
	if err := os.WriteFile(manifest, append(src, []byte("# edited by hand\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	var conflict *packages.ConflictError
	_, err := d.Install(ctx, "ana", []packages.Ref{{Name: "go-security", Marketplace: "baukasten"}})
	if !errors.As(err, &conflict) || !strings.Contains(conflict.Message, "apm.yml has changes that are not committed") {
		t.Fatalf("the error is %v, want a ConflictError for apm.yml", err)
	}
	if _, err := d.Remove(ctx, "ana", "strict"); !errors.As(err, &conflict) {
		t.Errorf("the error is %v, want a ConflictError", err)
	}
	if apm.Called("install") || apm.Called("uninstall") {
		t.Error("the package manager was started")
	}

	// A run of this program at work refuses the change too.
	git(t, ws, "checkout", "--", "apm.yml")
	d.Idle = func(func() error) error { return &packages.ConflictError{Message: "Run x is at work."} }
	if _, err := d.Install(ctx, "ana", []packages.Ref{{Name: "go-security", Marketplace: "baukasten"}}); !errors.As(err, &conflict) || apm.Called("install") {
		t.Errorf("the error is %v, want the ConflictError of the run at work and no call", err)
	}
}

func TestRemoveTakesAPackageAwayAndReportsAFactoryThatIsNotValid(t *testing.T) {
	d, apm, ws := desk(t)
	apm.Warning = "Integration cleanup failed: a file could not be removed"

	// strict requires demo: without demo the factory is not valid.
	done, err := d.Remove(ctx, "ana", "demo")
	if err != nil {
		t.Fatal(err)
	}
	if done.Valid || len(done.Errors) == 0 || !strings.Contains(done.Errors[0], "package strict requires package demo") {
		t.Errorf("done %+v, want the error that strict requires demo", done)
	}
	if !slices.Equal(done.Warnings, []string{"Integration cleanup failed: a file could not be removed"}) {
		t.Errorf("the warnings are %v, want what the package manager warned of", done.Warnings)
	}
	if !slices.Contains(done.Files, ".claude/skills/writer") || !slices.Contains(done.Files, "apm.lock.yaml") {
		t.Errorf("the commit holds %v, want the lock file and the skill that demo had put there", done.Files)
	}
	if who := git(t, ws, "log", "-1", "--format=%an|%s"); who != "ana|Remove the package demo from the factory" {
		t.Errorf("the commit is %q", who)
	}

	// The person removes the package that required it: the change is not
	// refused, since the first one is committed.
	done, err = d.Remove(ctx, "ana", "strict")
	if err != nil {
		t.Fatal(err)
	}
	if list, _ := ops.Packages(ws); len(list) != 0 {
		t.Errorf("the packages are %+v, want none", list)
	}
	if _, err := d.Remove(ctx, "ana", "strict"); !errors.Is(err, packages.ErrNotFound) {
		t.Errorf("a package that is not installed gives %v, want ErrNotFound", err)
	}
	_ = done
}

func TestPackShowsTheEntryThenWritesInstallsValidatesAndCommits(t *testing.T) {
	d, apm, ws := desk(t)
	head := git(t, ws, "rev-parse", "HEAD")

	seen, err := d.Pack(ctx, "ana", "house-rules", "outer", "review", true)
	if err != nil {
		t.Fatal(err)
	}
	if seen.Written || !seen.Valid || seen.Package != "team-skills" || !strings.Contains(seen.Entry, "with: [house-rules]") || len(seen.Writes) != 4 || len(seen.Files) != 0 || seen.Commit != "" {
		t.Errorf("the preview is %+v", seen)
	}
	if git(t, ws, "rev-parse", "HEAD") != head || apm.Called("install") {
		t.Fatal("a preview changed the workspace or started the package manager")
	}

	packed, err := d.Pack(ctx, "ana", "house-rules", "outer", "review", false)
	if err != nil {
		t.Fatal(err)
	}
	if !packed.Written || !packed.Valid || packed.Commit == "" || packed.Entry != seen.Entry {
		t.Errorf("packed %+v", packed)
	}
	if who := git(t, ws, "log", "-1", "--format=%an|%s"); who != "ana|Pack the skill house-rules onto the step outer/review" {
		t.Errorf("the commit is %q", who)
	}
	files := git(t, ws, "show", "--name-only", "--format=", "HEAD")
	for _, want := range []string{"apm.yml", "apm.lock.yaml", "team-skills/apm.yml", "team-skills/contract.yaml", "team-skills/.apm/skills/house-rules/SKILL.md"} {
		if !strings.Contains(files, want) {
			t.Errorf("the commit lacks %s:\n%s", want, files)
		}
	}

	// The step loads the skill, and the skill left the list.
	sess, err := ops.Open(ws, "")
	if err != nil {
		t.Fatal(err)
	}
	plans, _ := sess.Plan()
	loads := false
	for _, p := range plans {
		if p.Addr.String() == "outer/review" && p.Brief != nil {
			for _, s := range p.Brief.Skills {
				loads = loads || (s.Package == "team-skills" && s.Name == "house-rules")
			}
		}
	}
	if !loads {
		t.Error("the brief of outer/review does not name the skill")
	}
	if skills, _ := ops.Skills(ws); len(skills) != 0 {
		t.Errorf("the skills are %+v, want none: the package ships it now", skills)
	}

	var notValid *packages.NotValidError
	if _, err := d.Pack(ctx, "ana", "house-rules", "outer", "review", false); !errors.As(err, &notValid) || !strings.Contains(notValid.Message, "already on the step outer/review") {
		t.Errorf("a second packing gives %v, want a NotValidError", err)
	}
	if _, err := d.Pack(ctx, "ana", "nothing", "outer", "review", true); !errors.As(err, &notValid) {
		t.Errorf("a skill that is not there gives %v, want a NotValidError", err)
	}
}
