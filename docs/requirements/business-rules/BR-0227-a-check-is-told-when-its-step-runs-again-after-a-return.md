---
id: BR-0227
title: A check is told when its step runs again after a return
---
# BR-0227 A check is told when its step runs again after a return

## Statement
The request of a check at the gate of a step says whether the step runs again after its loop went back, for the steps from the one the loop went back to up to the one before the gate that sent it.

## Rationale
After a return the workspace holds the work of the later steps of the earlier pass. A check that holds a step to its own part of the work reads the changed files of the run, so it would report that work as a change of the step that runs again, and no agent of that step could repair the finding. A run with a real model on 2026-12-21 failed this way: `scenario-form` of `go-acceptance` told the scenarios step three times to undo the code of the first pass (ADR-0061).

## Enforced by
- `core/runner/back.go` (`reworked`) and `core/runner/runner.go` (`step`): the request of each check holds `Rework` when a return of the same loop and the same task went back to this step or to one before it, from a step after it. Test: `core/runner/back_test.go::TestAGateIsToldThatItsStepRunsAgainAfterAReturn`.
- `core/check/validator.go` (`wireRun`): a validator reads it as `run.rework` of its request.
- `packages/go-acceptance/checks/scenario-form/main.go`: the rule `outside-acceptance` reports nothing when `run.rework` is set. Test: `packages/go-acceptance/checks/scenario-form/main_test.go::TestCodeOfAnEarlierPassIsNoChangeOfTheScenariosStep`.

## Applies to
- UC-0301
