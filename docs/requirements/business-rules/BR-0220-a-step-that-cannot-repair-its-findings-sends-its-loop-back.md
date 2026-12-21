---
id: BR-0220
title: A step that cannot repair its findings sends its loop back to its first step
---
# BR-0220 A step that cannot repair its findings sends its loop back to its first step

## Statement
When the gate of a step fails after the last attempt of the step, or at a step with no agent, the loop of the step runs again from its first step with the findings, while the loop has a return left.

## Rationale
The cause of a finding can be in the work of an earlier step: code that cannot pass because the plan left a part out. The step that found it cannot repair it, and a person would have to (ADR-0061). The loop runs again first, so that each earlier step does its part of the repair.

## Enforced by
- `core/runner/back.go` (`backFrom`): after a failed gate with no attempt left, or with no agent at the step, the run goes back to the first step of the loop that passed. A step that was skipped is not that step. Tests: `core/runner/back_test.go::TestAStepThatUsedUpItsAttemptsSendsItsLoopBackToItsFirstStep`, `core/runner/back_test.go::TestAStepWithoutAnAgentSendsItsLoopBack`, `core/runner/back_test.go::TestARunDoesNotGoBackToAStepThatWasSkipped`.
- `core/runner/runner.go` (`step`): a step that works through a task file runs its loop once without a task after a return. Test: `core/runner/back_test.go::TestAStepThatWorkedThroughTasksRepairsTheChangeWithoutATaskAfterAReturn`.

## Applies to
- UC-0301
- UC-0302
