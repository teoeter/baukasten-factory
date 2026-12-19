---
id: BR-0105
title: A check with no artifacts fails unless its entry says skip
---
# BR-0105 A check with no artifacts fails unless its entry says skip

## Statement
A check that has no file to read fails without running, unless its entry of the contract says to skip it.

## Rationale
An empty set at the step that must write the files means the files are missing, so the check fails. At a gate where the files may rightly be absent, such as a change that touches no specs, the entry can say `on_empty: skip`.

## Enforced by
- `schemas/contract.schema.yaml`: `on_empty` is `fail` by default, or `skip`.
- `internal/gate/run.go` (`RunObserved`, `runOne`): with no matching file, also after `only: changed`, the check is skipped under `on_empty: skip` and else fails with the finding "no artifacts matched" without running. Tests: `internal/gate/run_test.go::TestRunACheckWithNoArtifactsFailsWithoutRunning`, `internal/gate/run_test.go::TestRunACheckWithNoArtifactsIsSkippedUnderOnEmptySkip`, `internal/gate/run_test.go::TestRunFailsACheckOfChangedFilesWhenNothingChanged`, `internal/gate/run_test.go::TestRunSkipsACheckOfChangedFilesWhenNothingChangedAndOnEmptySaysSkip`.

## Applies to
- UC-0102
- UC-0103
- UC-0104
- UC-0602
