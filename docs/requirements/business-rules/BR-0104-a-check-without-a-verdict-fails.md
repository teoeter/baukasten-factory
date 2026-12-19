---
id: BR-0104
title: A check that cannot give a verdict fails
---
# BR-0104 A check that cannot give a verdict fails

## Statement
A check that gives no verdict counts as a failed check, with the status error.

## Rationale
Not recorded.

## Enforced by
- `internal/check/validator.go` (`ValidatorRunner`): a validator that exits with an error, runs past its timeout, or prints a reply that is not JSON or lacks `pass` has no verdict. Test: `internal/check/validator_test.go::TestValidatorFailsClosed`.
- `internal/check/judge.go` (`JudgeRunner`): a judge without a rubric, a backend that fails, an artifact that cannot be read, or a score outside 0 to 1 has no verdict. Test: `internal/check/judge_test.go::TestJudgeFailsClosed`.
- `internal/check/approval.go` (`ApprovalRunner`): a recorded decision that is neither approved nor rejected has no verdict.
- `internal/gate/run.go` (`RunObserved`, `runOne`): an outcome with an error gets the status `error` and fails a gate under `block`. A check without a runner errors too. Test: `internal/gate/run_test.go::TestRunACheckThatErrorsFailsTheGate`.

## Applies to
- UC-0102
- UC-0103
- UC-0104
- UC-0502
- UC-0602
