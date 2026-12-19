---
id: BR-0209
title: A failed action is treated as a failed gate
---
# BR-0209 A failed action is treated as a failed gate

## Statement
A failed action ends the attempt at its step before the gate runs, with its findings going to the next attempt of the agent of the step, or ending the run when no agent works at that step.

## Rationale
At a step without an agent, running the same program again would give the same result, so nothing can repair a failed action there. The guide says that a failed action goes back to the agent like a failed gate, and gives no reason for it.

## Enforced by
- `internal/action/action.go` (`Exec`): an action that replies that it could not do all of its work fails with its findings, and an action that exits with an error, runs past its time limit or gives no valid reply fails with an error. Tests: `internal/action/action_test.go::TestAnActionThatSaysNoGivesItsFindings`, `internal/action/action_test.go::TestAnActionThatBreaksIsAnError`.
- `internal/runner/runner.go` (`act`, `step`): at a step with an agent, a failed action skips the gate, uses up an attempt and sends its findings to the next session, and the run fails with the reason `gate` when the attempts are used up. Tests: `internal/runner/runner_test.go::TestAFailedActionSendsItsFindingsBackToTheAgent`, `internal/runner/runner_test.go::TestAFailedActionUsesUpAnAttempt`.
- `internal/runner/runner.go` (`act`): at a step without an agent, a failed action fails the run with the reason `action`, and a continued run does the actions of that step again. Tests: `internal/runner/runner_test.go::TestAFailedActionAtAStepWithoutAnAgentFailsTheRun`, `internal/runner/runner_test.go::TestAResumedRunDoesTheActionsOfAFailedStepAgain`.

## Applies to
- UC-0402
- UC-0603
