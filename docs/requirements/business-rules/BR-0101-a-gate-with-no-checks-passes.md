---
id: BR-0101
title: A gate with no checks passes and says so
---
# BR-0101 A gate with no checks passes and says so

## Statement
A gate that no check is attached to passes, with a report that says it has no checks.

## Rationale
A step that no package extends has nothing to check, so passing is right for it. The report says so because the same happens when a package that the step relies on is missing; a step that must not pass that way names its packages under `requires`.

## Enforced by
- `internal/gate/resolve.go` (`Resolve`): a gate that no entry of `extends` addresses gets an empty plan. Test: `internal/gate/resolve_test.go::TestResolveAGateNobodyExtendsIsAnEmptyPlan`.
- `internal/gate/run.go` (`RunObserved`): a plan without checks has the verdict `pass` and an empty list of checks. Test: `internal/gate/run_test.go::TestRunAnEmptyPlanPasses`.
- `internal/report/report.go` (`Text`): prints "no checks attached" under the verdict.
- `internal/prompt/prompt.go` (`System`): tells the agent that no checks are attached to its gate. Test: `internal/prompt/prompt_test.go::TestSystemSaysSoWhenTheGateHasNoChecks`.

## Applies to
- UC-0003
- UC-0102
- UC-0103
