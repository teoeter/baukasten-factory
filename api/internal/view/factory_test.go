package view

import (
	"strings"
	"testing"

	"github.com/teoeter/baukasten-factory/api/internal/fixture"
	"github.com/teoeter/baukasten-factory/core/factorytest"
)

func TestFactoryGivesTheStepsAsTheyNest(t *testing.T) {
	f := Workspace{Dir: fixture.Workspace(t)}.Factory()

	if !f.Valid || len(f.Errors) != 0 {
		t.Fatalf("valid %v, errors %v", f.Valid, f.Errors)
	}
	if f.Name != "demo" || f.Entry != "outer" {
		t.Fatalf("name %q, entry %q", f.Name, f.Entry)
	}
	var got []string
	for _, s := range f.Steps {
		got = append(got, s.Step)
	}
	if strings.Join(got, " ") != "specify build review" {
		t.Fatalf("steps of the entry loop: %v", got)
	}
	build := f.Steps[1]
	if build.RunsLoop != "inner" || len(build.Steps) != 2 {
		t.Fatalf("build runs %q with %d steps", build.RunsLoop, len(build.Steps))
	}
	if build.Steps[0].Loop != "inner" || build.Steps[0].Step != "implement" || build.Steps[1].Step != "verify" {
		t.Fatalf("steps of the inner loop: %+v", build.Steps)
	}
}

func TestFactoryGivesThePackagesAndTheChecksOfAStep(t *testing.T) {
	f := Workspace{Dir: fixture.Workspace(t)}.Factory()

	specify := f.Steps[0]
	if !specify.Agent {
		t.Error("specify has guidance, so an agent starts there")
	}
	if specify.MaxAttempts != 3 {
		t.Errorf("max attempts of specify: %d", specify.MaxAttempts)
	}
	if len(specify.Packages) != 1 || specify.Packages[0].Name != "demo" {
		t.Fatalf("packages of specify: %+v", specify.Packages)
	}
	want := []Component{{ID: "house-style", Type: "instruction"}, {ID: "writer", Type: "skill"}}
	if got := specify.Packages[0].Components; len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("components of demo at specify: %+v", got)
	}
	if len(specify.Checks) != 0 {
		t.Errorf("checks of specify: %+v", specify.Checks)
	}

	verify := f.Steps[1].Steps[1]
	if !verify.Agent {
		t.Error("verify has an instruction, so an agent starts there")
	}
	wantCheck := PlannedCheck{Package: "demo", Check: "format", Type: "validator", OnFail: "block"}
	if len(verify.Checks) != 1 || verify.Checks[0] != wantCheck {
		t.Fatalf("checks of verify: %+v", verify.Checks)
	}
	// Guidance first, then the checks: the order the engine loads them in.
	wantAt := []Component{{ID: "house-style", Type: "instruction"}, {ID: "format", Type: "validator"}}
	if got := verify.Packages; len(got) != 1 || len(got[0].Components) != 2 || got[0].Components[0] != wantAt[0] || got[0].Components[1] != wantAt[1] {
		t.Fatalf("packages of verify: %+v", verify.Packages)
	}

	// Build runs a loop and does no work of its own, and review has a judge
	// and no guidance: no agent starts at either.
	if f.Steps[1].Agent || f.Steps[2].Agent {
		t.Error("no agent starts at build or at review")
	}
}

func TestFactoryOfAWorkspaceThatDoesNotOpenIsNotValid(t *testing.T) {
	ws := fixture.Workspace(t)
	factorytest.Write(t, ws, "factory.yaml", "apiVersion: fgc/v1alpha1\nkind: Factory\nname: demo\nentry: nowhere\nloops: {}\n")

	f := Workspace{Dir: ws}.Factory()

	if f.Valid {
		t.Fatal("a factory whose entry names no loop must not be valid")
	}
	if len(f.Errors) == 0 || f.Errors[0] == "" {
		t.Fatalf("errors: %v", f.Errors)
	}
	if f.Steps == nil || f.Warnings == nil {
		t.Fatal("steps and warnings must be lists, also when empty: the web UI reads them")
	}
}
