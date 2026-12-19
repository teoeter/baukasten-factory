---
id: BR-0301
title: No agent changes what judges it
---
# BR-0301 No agent changes what judges it

## Statement
Every agent session and every action of a run works with the installed packages, the factory definition, the runner settings, the records of the factory, the settings of the coding agent and the intents as protected paths.

## Rationale
An agent must not be able to change what judges its work. A deny rule alone can be bypassed with a shell command, so a comparison of hashes before and after the session is what enforces it.

## Enforced by
- `internal/guard/guard.go` (`Protected`, `Take`, `Diff`): the fixed list of protected paths, and the hashes of every file below them. Tests: `internal/guard/guard_test.go::TestDiffReportsChangedAddedAndRemovedProtectedFiles`, `internal/guard/guard_test.go::TestAProtectedPathCreatedLaterIsAChange`, `internal/guard/guard_test.go::TestASymlinkIsRecordedByItsTargetAndNotFollowed`.
- `internal/ops/ops.go` (`protected`): adds the factory definition and the runner settings in use when they are files of the workspace that the fixed list does not cover.
- `internal/agent/claudecli/claudecli.go` (`Args`): each protected path is denied to `Edit` and `Write` in the session. Test: `internal/agent/claudecli/claudecli_test.go::TestRunStartsAnIsolatedHeadlessSession`.
- `internal/runner/runner.go` (`session`, `runAction`): hashes the protected paths before and after each agent session and each action. Tests: `internal/runner/runner_test.go::TestAnAgentThatChangesAProtectedFileStopsTheRun`, `internal/runner/runner_test.go::TestAnActionThatChangesAProtectedFileStopsTheRun`.

## Applies to
- UC-0006
- UC-0301
- UC-0603
