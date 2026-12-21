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
- `core/internal/guard/guard.go` (`Protected`, `Take`, `Diff`): the fixed list of protected paths, and the hashes of every file below them. Tests: `core/internal/guard/guard_test.go::TestDiffReportsChangedAddedAndRemovedProtectedFiles`, `core/internal/guard/guard_test.go::TestAProtectedPathCreatedLaterIsAChange`, `core/internal/guard/guard_test.go::TestASymlinkIsRecordedByItsTargetAndNotFollowed`.
- `core/ops/ops.go` (`protected`): adds the factory definition and the runner settings in use when they are files of the workspace that the fixed list does not cover.
- `core/agent/claudecli/claudecli.go` (`Args`): each protected path is denied to `Edit` and `Write` in the session. Test: `core/agent/claudecli/claudecli_test.go::TestRunStartsAnIsolatedHeadlessSession`.
- `core/runner/runner.go` (`session`, `runAction`): hashes the protected paths before and after each agent session and each action. Tests: `core/runner/runner_test.go::TestAnAgentThatChangesAProtectedFileStopsTheRun`, `core/runner/runner_test.go::TestAnActionThatChangesAProtectedFileStopsTheRun`.

## Applies to
- UC-0006
- UC-0301
- UC-0309
- UC-0603
