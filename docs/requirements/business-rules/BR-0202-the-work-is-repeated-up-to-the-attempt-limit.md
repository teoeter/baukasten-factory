---
id: BR-0202
title: The work of a step is repeated up to its attempt limit
---
# BR-0202 The work of a step is repeated up to its attempt limit

## Statement
A step gets at most its attempt limit of tries at its work, counted anew in each pass of its loop, in each task and in each continued run.

## Rationale
Not recorded.

## Enforced by
- `schemas/runner.schema.yaml` and `internal/runcfg/runcfg.go`: `max_attempts` is set in the defaults or per step, and is 3 without runner settings. Tests: `internal/runcfg/runcfg_test.go::TestAMissingFileGivesTheBuiltInDefaults`, `internal/runcfg/runcfg_test.go::TestAStepOverridesSingleFieldsAndInheritsTheRest`.
- `internal/runner/runner.go` (`step`): the run fails with the reason `gate` when the attempts are used up. An agent error and a failed action each use up an attempt. `restart` and a continued run set the count back to zero. Tests: `internal/runner/runner_test.go::TestARunFailsWhenTheAttemptsAreUsedUp`, `internal/runner/runner_test.go::TestAnAgentErrorCountsAsAnAttemptAndSkipsTheGate`, `internal/runner/runner_test.go::TestAFailedActionUsesUpAnAttempt`.

## Applies to
- UC-0006
- UC-0301
- UC-0302
- UC-0304
- UC-0603
