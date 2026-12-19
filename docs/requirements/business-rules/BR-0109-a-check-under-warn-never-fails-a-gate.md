---
id: BR-0109
title: A check under warn never fails a gate
---
# BR-0109 A check under warn never fails a gate

## Statement
A check under warn never fails or holds its gate, whatever its outcome.

## Rationale
Not recorded.

## Enforced by
- `internal/gate/run.go` (`RunObserved`): a check under `on_fail: warn` that does not pass is reported as `warn`, or as `error` when it gave no verdict, and leaves the verdict of the gate alone. Tests: `internal/gate/run_test.go::TestRunAFailureUnderWarnIsReportedButDoesNotFailTheGateOrSkipJudges`, `internal/gate/approval_test.go::TestAMissingApprovalUnderWarnDoesNotHoldTheGate`.

## Applies to
- UC-0102
- UC-0103
- UC-0602
