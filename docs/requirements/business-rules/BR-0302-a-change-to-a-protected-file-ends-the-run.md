---
id: BR-0302
title: A change to a protected file ends the run without a retry
---
# BR-0302 A change to a protected file ends the run without a retry

## Statement
A change to a protected path during an agent session or an action fails the run with the reason integrity, without a retry.

## Rationale
After such a change the run cannot be trusted until a person restores the files, for example with the package manager or with version control.

## Enforced by
- `internal/runner/runner.go` (`session`, `act`): a difference between the two snapshots fails the run with the reason `integrity` and names the changed files, before the gate runs. Tests: `internal/runner/runner_test.go::TestAnAgentThatChangesAProtectedFileStopsTheRun`, `internal/runner/runner_test.go::TestAnActionThatChangesAProtectedFileStopsTheRun`, `internal/runner/runner_test.go::TestAnAgentThatChangesAPathItsStepProtectsStopsTheRun`, `internal/runner/task_context_test.go::TestAnAgentThatChangesTheTaskFileStopsTheRun`.

## Applies to
- UC-0006
- UC-0301
- UC-0302
- UC-0603
