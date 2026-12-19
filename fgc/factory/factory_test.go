package factory

import (
	"strings"
	"testing"
)

const valid = `apiVersion: fgc/v1alpha1
kind: Factory
name: demo
entry: outer
loops:
  outer:
    steps:
      - id: specify
      - id: build
        loop: inner
      - id: review
  inner:
    steps:
      - id: implement
      - id: verify
`

func walk(f *Factory) string {
	var parts []string
	for _, a := range f.Walk() {
		parts = append(parts, a.String())
	}
	return strings.Join(parts, " ")
}

func TestWalkVisitsANestedLoopBeforeItsOwnersGate(t *testing.T) {
	f, err := Parse([]byte(valid))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	want := "outer/specify inner/implement inner/verify outer/build outer/review"
	if got := walk(f); got != want {
		t.Errorf("Walk = %s\nwant   %s", got, want)
	}
}

func TestHasKnowsEveryDeclaredAddress(t *testing.T) {
	f, err := Parse([]byte(valid))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	if !f.Has(Address{Loop: "inner", Step: "verify"}) {
		t.Error("Has(inner/verify) = false")
	}
	if f.Has(Address{Loop: "outer", Step: "verify"}) {
		t.Error("Has(outer/verify) = true; verify belongs to inner")
	}
	if f.Has(Address{Loop: "missing", Step: "verify"}) {
		t.Error("Has(missing/verify) = true")
	}
}

func TestParseRejectsInvalidFactories(t *testing.T) {
	cases := []struct {
		name    string
		old     string
		new     string
		wantErr string
	}{
		{"entry is not a loop", "entry: outer", "entry: nowhere", `entry loop "nowhere"`},
		{"step id repeated in a loop", "- id: review", "- id: specify", `step "specify" more than once`},
		{"step runs an undefined loop", "loop: inner", "loop: nowhere", `unknown loop "nowhere"`},
		{"loops reference each other", "      - id: verify\n", "      - id: verify\n        loop: outer\n", "cycle"},
		{"unknown key", "name: demo", "name: demo\nextra: 1", "extra"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !strings.Contains(valid, tc.old) {
				t.Fatalf("fixture does not contain %q", tc.old)
			}

			_, err := Parse([]byte(strings.Replace(valid, tc.old, tc.new, 1)))

			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("Parse error = %v, want one containing %q", err, tc.wantErr)
			}
		})
	}
}

func TestLoadTheFactoryOfThePackage(t *testing.T) {
	f, err := Load("../../packages/go-factory/factory.yaml")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	want := "outer/specify outer/plan outer/scenarios inner/implement inner/verify inner/refine outer/build outer/review outer/release outer/observe"
	if got := walk(f); got != want {
		t.Errorf("Walk = %s\nwant   %s", got, want)
	}
	if build, _ := f.StepAt(Address{Loop: "outer", Step: "build"}); build.Tasks != "plans/*.tasks.yaml" {
		t.Errorf("outer/build has tasks %q, want plans/*.tasks.yaml", build.Tasks)
	}
}

func TestAStepNamesThePackagesItReliesOn(t *testing.T) {
	src := strings.Replace(valid, "      - id: specify\n", "      - id: specify\n        requires: [spec-as-code]\n", 1)
	f, err := Parse([]byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	step, ok := f.StepAt(Address{Loop: "outer", Step: "specify"})
	if !ok || strings.Join(step.Requires, ",") != "spec-as-code" {
		t.Errorf("step = %+v, found %v; want outer/specify to require spec-as-code", step, ok)
	}
	if _, ok := f.StepAt(Address{Loop: "outer", Step: "nowhere"}); ok {
		t.Error("StepAt found a step the factory does not have")
	}
}

func TestRunsLoopIsTrueOnlyForAStepThatRunsALoop(t *testing.T) {
	f, err := Parse([]byte(valid))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	if !f.RunsLoop(Address{Loop: "outer", Step: "build"}) {
		t.Error("RunsLoop(outer/build) = false; build runs the inner loop")
	}
	if f.RunsLoop(Address{Loop: "outer", Step: "specify"}) {
		t.Error("RunsLoop(outer/specify) = true")
	}
	if f.RunsLoop(Address{Loop: "outer", Step: "missing"}) {
		t.Error("RunsLoop(outer/missing) = true")
	}
}

// withTasks gives the step outer/build of src the task glob.
func withTasks(src, glob string) string {
	return strings.Replace(src, "        loop: inner\n", "        loop: inner\n        tasks: \""+glob+"\"\n", 1)
}

func TestAStepThatRunsALoopCanNameItsTaskFiles(t *testing.T) {
	f, err := Parse([]byte(withTasks(valid, "plans/*.tasks.yaml")))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	build, _ := f.StepAt(Address{Loop: "outer", Step: "build"})
	if build.Tasks != "plans/*.tasks.yaml" {
		t.Errorf("tasks = %q, want the glob", build.Tasks)
	}
	if specify, _ := f.StepAt(Address{Loop: "outer", Step: "specify"}); specify.Tasks != "" {
		t.Errorf("specify has tasks %q, want none", specify.Tasks)
	}
}

const twoStepsWithTasks = `apiVersion: fgc/v1alpha1
kind: Factory
name: demo
entry: outer
loops:
  outer:
    steps:
      - id: build
        loop: inner
        tasks: "plans/*.tasks.yaml"
      - id: again
        loop: inner
        tasks: "plans/*.tasks.yaml"
  inner:
    steps:
      - id: implement
`

func TestTasksAreRejectedWhereTheyCannotWork(t *testing.T) {
	cases := map[string]struct{ src, want string }{
		"a step without a loop":        {strings.Replace(valid, "      - id: specify\n", "      - id: specify\n        tasks: \"plans/*.tasks.yaml\"\n", 1), "runs no loop"},
		"a glob that is not valid":     {withTasks(valid, "plans/[*.tasks.yaml"), "not a valid glob"},
		"a glob outside the workspace": {withTasks(valid, "../plans/*.tasks.yaml"), "outside the workspace"},
		"two steps with tasks":         {twoStepsWithTasks, "only one step"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := Parse([]byte(tc.src))

			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %v, want one that says %q", err, tc.want)
			}
		})
	}
}
