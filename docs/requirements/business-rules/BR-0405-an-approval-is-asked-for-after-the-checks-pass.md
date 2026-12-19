---
id: BR-0405
title: An approval is asked for only when no blocking check failed
---
# BR-0405 An approval is asked for only when no blocking check failed

## Statement
A gate asks for an approval only when no blocking check of that gate failed or gave no verdict.

## Rationale
Not recorded.

## Enforced by
- `internal/gate/run.go` (`RunObserved`): after a check under `on_fail: block` failed or errored, every approval is reported as `skipped`. A failure under `warn` does not stop it. Tests: `internal/gate/approval_test.go::TestAnApprovalIsNotAskedForAfterABlockingFailure`, `internal/gate/approval_test.go::TestAnApprovalIsStillAskedForAfterAFailureUnderWarn`.

## Applies to
- UC-0102
- UC-0103
- UC-0301
- UC-0401
