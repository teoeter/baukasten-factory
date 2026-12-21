---
id: BR-0215
title: A prompt of a person counts against the limits of its step
---
# BR-0215 A prompt of a person counts against the limits of its step

## Statement
The cost, the turns and the time that a prompt of a person adds to an agent session count against the limits of that step and of the run.

## Rationale
A prompt makes a session longer. Without this rule a person could spend more than the operator allows by prompting.

## Enforced by
- `core/agent/claudecli`: a prompt is one more message on the input of the one process of the session. The cost limit and the time limit are those of that process, so a prompt spends from them (ADR-0045). The cost that the session reports is the cost of all its turns.
- `core/runner/runner.go`, `execution.session`: adds the cost of the session to the cost of the attempt and of the run, as for every session (BR-0204).
- `core/runner/prompt_test.go::TestAPromptCountsAgainstTheCostOfTheAttempt`, `core/agent/claudecli/claudecli_test.go::TestASessionThatEndsAtItsLimitWhileItAnswersAPromptEndsWithAnError`

## Applies to
- UC-0309
