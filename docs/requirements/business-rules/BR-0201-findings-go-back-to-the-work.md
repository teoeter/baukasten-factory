---
id: BR-0201
title: A failed gate sends its findings back to the work of its step
---
# BR-0201 A failed gate sends its findings back to the work of its step

## Statement
When a gate fails at a step that has work and attempts left, the findings of the gate go to the next try at that work, unless a check of the gate sends the run back to an earlier step (BR-0219).

## Rationale
One rule gives both levels of iteration one meaning. A plain step starts a new agent session with the findings, and a step that runs a loop runs that loop again, each of its agents with the findings. A finding says what is wrong and what to do about it, so it can be the next instruction of an agent.

## Enforced by
- `core/runner/runner.go` (`step`): the text of a failed gate becomes the findings of the next attempt, or the rework of the loop for a step that runs one. Tests: `core/runner/runner_test.go::TestAFailedGateSendsItsFindingsBackToTheAgent`, `core/runner/runner_test.go::TestAFailedGateAfterALoopRunsTheLoopAgain`.
- `core/internal/prompt/prompt.go` (`Task`): the task of the next session holds the findings and the rework. Test: `core/internal/prompt/prompt_test.go::TestTaskCarriesReportsFindingsAndRework`.

## Applies to
- UC-0301
- UC-0302
- UC-0307
- UC-0401
- UC-0604
