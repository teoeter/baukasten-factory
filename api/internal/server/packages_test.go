package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/api/internal/fixture"
	"github.com/teoeter/baukasten-factory/api/internal/packages"
	"github.com/teoeter/baukasten-factory/api/internal/view"
	"github.com/teoeter/baukasten-factory/core/factorytest"
	"github.com/teoeter/baukasten-factory/core/journal"
	"github.com/teoeter/baukasten-factory/core/ops"
)

// serveDesign serves the workspace of fixture.Design and gives the
// stand-in for the package manager that the server starts.
func serveDesign(t *testing.T) (*httptest.Server, string, *fixture.Apm) {
	t.Helper()
	ws := fixture.Design(t)
	apm := fixture.NewApm()
	ts, _ := serveWith(t, ws, ops.Engine{Judge: factorytest.Judge{Score: 0.9}, Agent: &factorytest.Agent{}}, apm)
	return ts, ws, apm
}

const addSecurity = `{"packages":[{"name":"go-security","marketplace":"baukasten"}]}`

func TestPackagesGivesEachPackageWithItsComponentsItsStepsAndWhatRequiresIt(t *testing.T) {
	ts, _, _ := serveDesign(t)
	var got view.Packages
	if res := get(t, ts, "/api/v1/packages", &got); res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	if !got.Valid || len(got.Packages) != 2 {
		t.Fatalf("the packages are %+v", got)
	}
	demo, strict := got.Packages[0], got.Packages[1]
	if demo.Name != "demo" || demo.Dir != "apm_modules/_local/demo" || !slices.Equal(demo.RequiredBy, []string{"strict"}) {
		t.Errorf("demo is %+v, want it required by strict", demo)
	}
	for _, c := range demo.Components {
		switch c.ID {
		case "writer":
			if c.Type != "skill" || !slices.Contains(c.Steps, view.StepRef{Loop: "outer", Step: "specify"}) {
				t.Errorf("writer is %+v, want a skill at outer/specify", c)
			}
		case "wording":
			if c.Type != "judge" || c.Threshold != 0.8 || !slices.Equal(c.Steps, []view.StepRef{{Loop: "outer", Step: "review"}}) {
				t.Errorf("wording is %+v, want a judge that needs 0.8 at outer/review", c)
			}
		}
	}
	if !slices.Equal(strict.Requires, []string{"demo"}) || !slices.Equal(strict.Steps, []view.StepRef{{Loop: "outer", Step: "review"}}) {
		t.Errorf("strict is %+v", strict)
	}
}

func TestAPackageGivesTheNumbersOfItsChecksInTheRuns(t *testing.T) {
	ts, _, _ := serveDesign(t)
	var one view.OnePackage
	if res := get(t, ts, "/api/v1/packages/demo", &one); res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	if one.Name != "demo" || one.Runs != 5 {
		t.Fatalf("the package is %s with %d runs", one.Name, one.Runs)
	}
	var wording *view.PackageCheck
	for i := range one.Checks {
		if one.Checks[i].Check == "wording" {
			wording = &one.Checks[i]
		}
	}
	if wording == nil || wording.Failed == 0 || wording.Ran < wording.Failed || wording.MeanScore == nil || wording.Threshold != 0.8 {
		t.Errorf("wording is %+v, want how often it failed, its mean score and its threshold", wording)
	}
	if !slices.ContainsFunc(one.Findings, func(f view.PackageFinding) bool { return f.Check == "wording" && f.Count > 1 }) {
		t.Errorf("the findings are %+v, want one of wording that came back", one.Findings)
	}

	var failed Error
	if res := get(t, ts, "/api/v1/packages/nothing", &failed); res.StatusCode != http.StatusNotFound || failed.Kind != KindNotFound {
		t.Errorf("status %d, %+v: want not-found for a package that is not installed", res.StatusCode, failed)
	}
}

func TestAPackageOfAWorkspaceWithoutRunsHasNoNumbers(t *testing.T) {
	ts := serve(t, fixture.DesignPlain(t))
	var one view.OnePackage
	get(t, ts, "/api/v1/packages/demo", &one)
	if one.Runs != 0 || len(one.Checks) != 0 || len(one.Components) == 0 {
		t.Errorf("the package is %+v, want its components and no numbers", one)
	}
}

func TestAPackageOfAMarketplaceIsAddedAndItsComponentsAreOnTheMap(t *testing.T) {
	ts, ws, _ := serveDesign(t)
	var offers Offers
	get(t, ts, "/api/v1/marketplaces/baukasten/packages", &offers)
	if len(offers.Packages) != 4 || !offers.Packages[0].Installed || offers.Packages[1].Name != "go-security" || offers.Packages[1].Installed {
		t.Fatalf("the offers are %+v", offers)
	}

	var done packages.Changed
	if res := send(t, ts, "POST", "/api/v1/packages", "ana", addSecurity, &done); res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	if !done.Valid || done.Commit == "" || done.Commit != git(t, ws, "rev-parse", "HEAD") {
		t.Errorf("done %+v, want a valid factory and the newest commit", done)
	}
	if who := git(t, ws, "log", "-1", "--format=%an|%cn|%s"); who != "ana|service|Add the package go-security to the factory" {
		t.Errorf("the commit is %q, want the person as author", who)
	}
	if files := git(t, ws, "show", "--name-only", "--format=", "HEAD"); !strings.Contains(files, "apm.yml") || !strings.Contains(files, "apm.lock.yaml") || strings.Contains(files, "specs/") {
		t.Errorf("the commit holds:\n%s\nwant the files of the package manager alone", files)
	}

	// The map shows the component on the step that the contract names.
	var f view.Factory
	get(t, ts, "/api/v1/factory", &f)
	onMap := false
	for _, step := range f.Steps {
		for _, inner := range step.Steps {
			if inner.Step != "implement" {
				continue
			}
			for _, p := range inner.Packages {
				onMap = onMap || (p.Name == "go-security" && p.Components[0].ID == "secure-go")
			}
		}
	}
	if !f.Valid || !onMap {
		t.Errorf("the factory is valid=%v and has go-security on inner/implement=%v", f.Valid, onMap)
	}
	get(t, ts, "/api/v1/marketplaces/baukasten/packages", &offers)
	if !offers.Packages[1].Installed {
		t.Error("the marketplace does not say that go-security is in the factory now")
	}
}

func TestAMarketplaceIsConnectedByItsAddressAndOnlyOnce(t *testing.T) {
	ts, _, _ := serveDesign(t)
	var list Marketplaces
	if res := send(t, ts, "POST", "/api/v1/marketplaces", "ana", `{"address":"acme/factory-packages"}`, &list); res.StatusCode != http.StatusCreated {
		t.Fatalf("status %d", res.StatusCode)
	}
	if len(list.Marketplaces) != 2 || list.Marketplaces[1].Name != "factory-packages" {
		t.Errorf("the marketplaces are %+v", list)
	}

	var failed Error
	if res := send(t, ts, "POST", "/api/v1/marketplaces", "ana", `{"address":"teoeter/baukasten"}`, &failed); res.StatusCode != http.StatusConflict || !strings.Contains(failed.Message, "connected already") {
		t.Errorf("status %d, %+v: want a conflict for a marketplace that is connected", res.StatusCode, failed)
	}
	if res := send(t, ts, "POST", "/api/v1/marketplaces", "ana", `{"address":"--name x"}`, &failed); res.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("status %d: want not-valid for an address that has no valid form", res.StatusCode)
	}
	if res := send(t, ts, "POST", "/api/v1/marketplaces", "ana", `{"address":"acme/nowhere"}`, &failed); res.StatusCode != http.StatusBadGateway || failed.Kind != KindToolFailed {
		t.Errorf("status %d, %+v: want tool-failed when the package manager cannot read it", res.StatusCode, failed)
	}
	get(t, ts, "/api/v1/marketplaces", &list)
	if len(list.Marketplaces) != 2 {
		t.Errorf("the marketplaces changed: %+v", list)
	}
	if res := get(t, ts, "/api/v1/marketplaces/nothing/packages", &failed); res.StatusCode != http.StatusNotFound {
		t.Errorf("status %d: want not-found for a marketplace that is not connected", res.StatusCode)
	}
}

func TestAFailedInstallShowsTheMessageOfThePackageManager(t *testing.T) {
	ts, ws, _ := serveDesign(t)
	head := git(t, ws, "rev-parse", "HEAD")
	var failed Error
	res := send(t, ts, "POST", "/api/v1/packages", "ana", `{"packages":[{"name":"license-check","marketplace":"baukasten"}]}`, &failed)
	if res.StatusCode != http.StatusBadGateway || failed.Kind != KindToolFailed || !strings.Contains(failed.Message, "Failed to download the package") {
		t.Errorf("status %d, %+v: want tool-failed with what the package manager said", res.StatusCode, failed)
	}
	if git(t, ws, "rev-parse", "HEAD") != head {
		t.Error("a failed install made a commit")
	}
}

func TestAPackageThatNeedsAMissingPackageShowsTheErrorAndNoRunStarts(t *testing.T) {
	ts, _, _ := serveDesign(t)
	var done packages.Changed
	send(t, ts, "POST", "/api/v1/packages", "ana", `{"packages":[{"name":"docs-review","marketplace":"baukasten"}]}`, &done)
	if done.Valid || len(done.Errors) != 1 || !strings.Contains(done.Errors[0], "requires package docs-style, which is not installed") {
		t.Fatalf("done %+v, want the error of the missing package", done)
	}
	var f view.Factory
	get(t, ts, "/api/v1/factory", &f)
	if f.Valid {
		t.Error("the factory counts as valid")
	}
	var failed Error
	if res := send(t, ts, "POST", "/api/v1/runs", "ana", `{"request":"Customers can cancel an order."}`, &failed); res.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("status %d: want no run from a factory that is not valid", res.StatusCode)
	}
	// The packages are listed all the same, so that a person can repair it.
	var list view.Packages
	get(t, ts, "/api/v1/packages", &list)
	if list.Valid || len(list.Errors) == 0 || len(list.Packages) != 3 {
		t.Errorf("the packages are %+v, want the three packages and the error", list)
	}
}

func TestPackagesChangeOnlyForAPersonAndNotOverFilesThatAreNotCommitted(t *testing.T) {
	ts, ws, apm := serveDesign(t)
	for _, req := range [][3]string{
		{"POST", "/api/v1/packages", addSecurity},
		{"DELETE", "/api/v1/packages/strict", ""},
		{"POST", "/api/v1/marketplaces", `{"address":"acme/factory-packages"}`},
		{"POST", "/api/v1/components", `{"loop":"outer","step":"review","skill":"house-rules"}`},
	} {
		var failed Error
		if res := send(t, ts, req[0], req[1], "", req[2], &failed); res.StatusCode != http.StatusUnauthorized || failed.Kind != KindNoPerson {
			t.Errorf("%s %s without a person: status %d, %+v", req[0], req[1], res.StatusCode, failed)
		}
	}

	manifest := filepath.Join(ws, "apm.yml")
	src, _ := os.ReadFile(manifest)
	if err := os.WriteFile(manifest, append(src, []byte("# edited by hand\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	var failed Error
	res := send(t, ts, "POST", "/api/v1/packages", "ana", addSecurity, &failed)
	if res.StatusCode != http.StatusConflict || !strings.Contains(failed.Message, "apm.yml has changes that are not committed") {
		t.Errorf("status %d, %+v: want a conflict that names apm.yml", res.StatusCode, failed)
	}
	if apm.Called("install") || apm.Called("uninstall") {
		t.Error("the package manager was started")
	}
}

func TestPackagesDoNotChangeWhileARunIsAtWork(t *testing.T) {
	ts, ws, apm := serveDesign(t)
	sess, err := ops.Open(ws, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := journal.Create(ws, "Cancel an order", sess.Factory.Walk(), fixture.Now); err != nil {
		t.Fatal(err)
	}
	var failed Error
	res := send(t, ts, "POST", "/api/v1/packages", "ana", addSecurity, &failed)
	if res.StatusCode != http.StatusConflict || !strings.Contains(failed.Message, "is at work") || apm.Called("install") {
		t.Errorf("status %d, %+v: want a conflict for the run at work, and no call of the package manager", res.StatusCode, failed)
	}
}

func TestRemovingARequiredPackageIsReportedWithTheError(t *testing.T) {
	ts, ws, apm := serveDesign(t)
	apm.Warning = "Integration cleanup failed: a file could not be removed"

	// The web UI names what requires the package before the person confirms.
	var one view.OnePackage
	get(t, ts, "/api/v1/packages/demo", &one)
	if !slices.Equal(one.RequiredBy, []string{"strict"}) {
		t.Fatalf("demo is required by %v, want strict", one.RequiredBy)
	}

	var done packages.Changed
	if res := send(t, ts, "DELETE", "/api/v1/packages/demo", "ana", "", &done); res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	if done.Valid || len(done.Errors) == 0 || !strings.Contains(done.Errors[0], "package strict requires package demo") {
		t.Errorf("done %+v, want the error that strict requires demo", done)
	}
	if len(done.Warnings) != 1 || done.Commit == "" {
		t.Errorf("done %+v, want the warning of the package manager and a commit", done)
	}
	if who := git(t, ws, "log", "-1", "--format=%an|%s"); who != "ana|Remove the package demo from the factory" {
		t.Errorf("the commit is %q", who)
	}
	// The package that required it goes next: nothing refuses it.
	if res := send(t, ts, "DELETE", "/api/v1/packages/strict", "ana", "", &done); res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	var failed Error
	if res := send(t, ts, "DELETE", "/api/v1/packages/strict", "ana", "", &failed); res.StatusCode != http.StatusNotFound {
		t.Errorf("status %d: want not-found for a package that is gone", res.StatusCode)
	}
}

func TestASkillIsPackedOntoAStepAndTheStepLoadsIt(t *testing.T) {
	ts, ws, apm := serveDesign(t)
	var skills view.Skills
	get(t, ts, "/api/v1/skills", &skills)
	if len(skills.Skills) != 1 || skills.Skills[0].Name != "house-rules" || skills.Skills[0].Description != "The rules of the house for a review." {
		t.Fatalf("the skills are %+v, want the one that no package ships", skills)
	}

	head := git(t, ws, "rev-parse", "HEAD")
	var seen packages.Packed
	send(t, ts, "POST", "/api/v1/components", "ana", `{"loop":"outer","step":"review","skill":"house-rules","preview":true}`, &seen)
	if seen.Written || !strings.Contains(seen.Entry, "type: skill") || !strings.Contains(seen.Entry, "step: review") || git(t, ws, "rev-parse", "HEAD") != head || apm.Called("install") {
		t.Fatalf("the preview is %+v, and it must change nothing", seen)
	}

	var packed packages.Packed
	if res := send(t, ts, "POST", "/api/v1/components", "ana", `{"loop":"outer","step":"review","skill":"house-rules"}`, &packed); res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	if !packed.Written || !packed.Valid || packed.Commit == "" || packed.Package != "team-skills" {
		t.Errorf("packed %+v", packed)
	}
	if who := git(t, ws, "log", "-1", "--format=%an|%s"); who != "ana|Pack the skill house-rules onto the step outer/review" {
		t.Errorf("the commit is %q", who)
	}

	var f view.Factory
	get(t, ts, "/api/v1/factory", &f)
	on := false
	for _, step := range f.Steps {
		if step.Step != "review" {
			continue
		}
		for _, p := range step.Packages {
			on = on || (p.Name == "team-skills" && p.Components[0].ID == "house-rules" && p.Components[0].Type == "skill")
		}
	}
	if !f.Valid || !on {
		t.Errorf("the factory is valid=%v and has the skill on outer/review=%v", f.Valid, on)
	}
	get(t, ts, "/api/v1/skills", &skills)
	if len(skills.Skills) != 0 {
		t.Errorf("the skills are %+v, want none: a package ships it now", skills)
	}

	var failed Error
	if res := send(t, ts, "POST", "/api/v1/components", "ana", `{"loop":"outer","step":"review","skill":"house-rules"}`, &failed); res.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(failed.Message, "already on the step") {
		t.Errorf("status %d, %+v: want not-valid for a skill that is on the step", res.StatusCode, failed)
	}
	if res := send(t, ts, "POST", "/api/v1/components", "ana", `{"loop":"outer","step":"ship","skill":"house-rules","preview":true}`, &failed); res.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("status %d: want not-valid for a step that is not there", res.StatusCode)
	}
}

func TestAPackingThatLeavesTheFactoryNotValidShowsTheErrors(t *testing.T) {
	ts, ws, _ := serveDesign(t)
	// A package that a contract requires goes missing between the preview
	// and the packing: the lock file of the workspace names it no longer.
	var done packages.Changed
	send(t, ts, "DELETE", "/api/v1/packages/demo", "ana", "", &done)
	if done.Valid {
		t.Fatal("the factory is valid without demo")
	}
	var failed Error
	res := send(t, ts, "POST", "/api/v1/components", "ana", `{"loop":"outer","step":"review","skill":"house-rules"}`, &failed)
	if res.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(failed.Message, "The factory is not valid") || !strings.Contains(failed.Message, "requires package demo") {
		t.Errorf("status %d, %+v: want not-valid with the error of the factory", res.StatusCode, failed)
	}
	if _, err := os.Stat(filepath.Join(ws, "team-skills")); err == nil {
		t.Error("the package of the workspace was written")
	}
}
