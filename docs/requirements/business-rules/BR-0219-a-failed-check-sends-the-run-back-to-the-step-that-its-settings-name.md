---
id: BR-0219
title: A failed check sends the run back to the step that its settings name
---
# BR-0219 A failed check sends the run back to the step that its settings name

## Statement
When a blocking check fails at a gate, and the runner settings of that step name an earlier step of the same loop for the check, the run goes back to that step at once, while its loop has a return left.

## Rationale
A check can sit at a later gate than the step whose work repairs what it finds: a judge of the specs at the review, for example. The agent of the later step cannot repair such a finding, so an attempt there is spent for nothing (ADR-0061). The steps from the earlier step on start over, and each of their agents gets the findings of the gate.

## Enforced by
- `core/core/internal/runcfg/runner.schema.yaml` and `core/internal/runcfg/runcfg.go` (`Parse`): `back_to` of a step names, for single checks, a step of the same loop that comes before it. Any other step is a configuration error, as is a check that two steps are named for. Tests: `core/internal/runcfg/runcfg_test.go::TestAStepNamesTheStepThatRepairsACheck`, `core/internal/runcfg/runcfg_test.go::TestBackToNamesAnEarlierStepOfTheSameLoop`.
- `core/runner/back.go` (`backFrom`, `goBack`) and `core/runner/runner.go` (`loop`): the earliest step that a failed check names is where the loop goes on, and the steps up to the failed gate start over with its findings. Tests: `core/runner/back_test.go::TestAFailedCheckSendsTheRunBackToTheStepThatItsSettingsName`, `core/runner/back_test.go::TestARunDoesNotGoBackToAStepThatWasSkipped`.
- `core/runner/back.go` (`reworkOf`): a run that stopped after a return and is continued gives the steps that have yet to run again the same findings. Test: `core/runner/back_test.go::TestAContinuedRunKeepsTheFindingsOfItsLastReturn`.
- `core/internal/prompt/prompt.go` (`Task`): the task of each session after a return holds the findings. Test: `core/internal/prompt/prompt_test.go::TestTaskCarriesReportsFindingsAndRework`.

## Applies to
- UC-0006
- UC-0301
