---
id: BR-0110
title: A check that reads the request is skipped without one
---
# BR-0110 A check that reads the request is skipped without one

## Statement
A check that asks for the change request is skipped at a gate that has none.

## Rationale
Not recorded.

## Enforced by
- `internal/gate/run.go` (`RunObserved`): after `only` and `on_empty`, a check whose `context` names `request` is reported as `skipped` when the gate has no request. Tests: `internal/gate/run_test.go::TestRunSkipsACheckThatNeedsARequestWhenThereIsNone`, `internal/cli/cli_test.go::TestGateSkipsAJudgeThatReadsTheRequestWhenNoneIsGiven`.

## Applies to
- UC-0102
- UC-0103
- UC-0104
- UC-0602
