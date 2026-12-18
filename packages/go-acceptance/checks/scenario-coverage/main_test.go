package main

import (
	"slices"
	"strings"
	"testing"

	"go-acceptance/internal/fixture"
	"go-acceptance/internal/protocol"
)

const useCase = `---
id: UC-001
title: Place an order
primary_actor: customer
---
# UC-001 Place an order

## Main flow
1. The customer confirms the basket.

## Alternative flows
- 2a. The order is worth too little: the shop says how much is missing.
- 5a. The payment is declined: the shop asks for another method.

## Postconditions
- 9a. This line is outside the section.
`

const useCaseWithoutAlternatives = `---
id: UC-001
title: Place an order
primary_actor: customer
---
# UC-001 Place an order

## Main flow
1. The customer confirms the basket.

## Alternative flows

## Postconditions
- The order is recorded.
`

const useCase2 = "---\nid: UC-002\ntitle: Cancel an order\nprimary_actor: customer\n---\n# UC-002 Cancel an order\n\n## Main flow\n1. The customer cancels.\n\n## Alternative flows\n"

const uc1 = "specs/use-cases/UC-001-place-order.md"
const uc2 = "specs/use-cases/UC-002-cancel-order.md"

// scenarios returns a scenario file whose functions are the names, one every
// four lines from line 5.
func scenarios(names ...string) string {
	var b strings.Builder
	b.WriteString("package acceptance_test\n\nimport \"testing\"\n\n")
	for _, name := range names {
		b.WriteString("func " + name + "(t *testing.T) {\n\tt.Log(1)\n}\n\n")
	}
	return b.String()
}

func wantRules(t *testing.T, findings []protocol.Finding, err error, want ...string) {
	t.Helper()
	if want == nil {
		want = []string{}
	}
	if err != nil || !slices.Equal(fixture.Rules(findings), want) {
		t.Fatalf("findings = %+v, err = %v; want rules %v", findings, err, want)
	}
}

func TestEveryFlowWithAScenarioPasses(t *testing.T) {
	findings, err := check(fixture.Request(t, map[string]string{
		uc1: useCase, "app/acceptance/uc001_test.go": scenarios("TestUC001_Main", "TestUC001_Alt2a", "TestUC001_Alt5a"),
	}))

	wantRules(t, findings, err)
}

func TestAMissingMainFlowIsReported(t *testing.T) {
	findings, err := check(fixture.Request(t, map[string]string{
		uc1: useCase, "app/acceptance/uc001_test.go": scenarios("TestUC001_Alt2a", "TestUC001_Alt5a"),
	}))

	wantRules(t, findings, err, "missing-scenario")
	want := "The main flow of UC-001 has no scenario. Write TestUC001_Main in app/acceptance/."
	if findings[0].Message != want || findings[0].Artifact != uc1 {
		t.Fatalf("finding = %+v", findings[0])
	}
}

func TestAMissingAlternativeFlowIsReported(t *testing.T) {
	findings, err := check(fixture.Request(t, map[string]string{
		uc1: useCase, "app/acceptance/uc001_test.go": scenarios("TestUC001_Main", "TestUC001_Alt2a"),
	}))

	wantRules(t, findings, err, "missing-scenario")
	want := "Alternative flow 5a of UC-001 has no scenario. Write TestUC001_Alt5a in app/acceptance/."
	if findings[0].Message != want || findings[0].Artifact != uc1 {
		t.Fatalf("finding = %+v", findings[0])
	}
}

func TestAUseCaseWithoutAlternativeFlowsNeedsItsMainFlowOnly(t *testing.T) {
	findings, err := check(fixture.Request(t, map[string]string{
		uc1: useCaseWithoutAlternatives, "app/acceptance/uc001_test.go": scenarios("TestUC001_Main"),
	}))

	wantRules(t, findings, err)
}

func TestAScenarioOfAnUnknownFlowIsReported(t *testing.T) {
	path := "app/acceptance/uc001_test.go"
	findings, err := check(fixture.Request(t, map[string]string{
		uc1: useCase, path: scenarios("TestUC001_Main", "TestUC001_Alt2a", "TestUC001_Alt5a", "TestUC001_Alt9z", "TestUC007_Main"),
	}))

	wantRules(t, findings, err, "unknown-flow", "unknown-flow")
	if findings[0].Artifact != path || findings[0].Line != 17 || findings[1].Line != 21 {
		t.Fatalf("findings = %+v", findings)
	}
	want := "TestUC001_Alt9z names a flow that no use case has. Rename it, or remove it."
	if findings[0].Message != want {
		t.Fatalf("message = %q", findings[0].Message)
	}
}

func TestOnlyChangedUseCasesMustBeCovered(t *testing.T) {
	req := fixture.Request(t, map[string]string{
		uc1: useCase, uc2: useCase2, "app/acceptance/uc002_test.go": scenarios("TestUC002_Main"),
	})
	req.Base = "abc123"
	req.Changed = []string{uc2}

	findings, err := check(req)

	wantRules(t, findings, err)
}

func TestWithoutABaseEveryUseCaseMustBeCovered(t *testing.T) {
	findings, err := check(fixture.Request(t, map[string]string{
		uc1: useCase, uc2: useCase2, "app/acceptance/uc002_test.go": scenarios("TestUC002_Main"),
	}))

	wantRules(t, findings, err, "missing-scenario", "missing-scenario", "missing-scenario")
	for _, f := range findings {
		if f.Artifact != uc1 {
			t.Fatalf("finding = %+v", f)
		}
	}
}

func TestNoScenarioFilesAtAllReportsEveryFlow(t *testing.T) {
	findings, err := check(fixture.Request(t, map[string]string{uc1: useCase}))

	wantRules(t, findings, err, "missing-scenario", "missing-scenario", "missing-scenario")
}

func TestAScenarioFileThatDoesNotParseAddsNoNames(t *testing.T) {
	findings, err := check(fixture.Request(t, map[string]string{
		uc1: useCaseWithoutAlternatives, "app/acceptance/uc001_test.go": "package acceptance_test\n\nfunc (\n",
	}))

	wantRules(t, findings, err, "missing-scenario")
}

func TestAnUnreadableUseCaseIsAnError(t *testing.T) {
	req := fixture.Request(t, map[string]string{uc1: useCase})
	req.Artifacts = append(req.Artifacts, "specs/use-cases/UC-003-gone.md")

	if _, err := check(req); err == nil {
		t.Fatal("want an error for a use case that cannot be read")
	}
}
