---
id: BR-0103
title: Judges run only when no blocking validator failed
---
# BR-0103 Judges run only when no blocking validator failed

## Statement
The judges of a gate run only when no blocking validator of that gate failed or gave no verdict.

## Rationale
Not recorded.

## Enforced by
- `internal/gate/run.go` (`RunObserved`): a validator under `on_fail: block` that fails or errors marks the gate, and every judge after it is reported as `skipped`. A validator under `warn` does not. Tests: `internal/gate/run_test.go::TestRunABlockingValidatorFailureFailsTheGateAndSkipsJudges`, `internal/gate/run_test.go::TestRunAFailureUnderWarnIsReportedButDoesNotFailTheGateOrSkipJudges`.

## Applies to
- UC-0102
- UC-0103
- UC-0602
