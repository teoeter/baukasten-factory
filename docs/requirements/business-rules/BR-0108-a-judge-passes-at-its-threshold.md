---
id: BR-0108
title: A judge passes when its score reaches its threshold
---
# BR-0108 A judge passes when its score reaches its threshold

## Statement
A judge passes when its score is at least its threshold.

## Rationale
Not recorded.

## Enforced by
- `internal/check/judge.go` (`JudgeRunner`): passes when the score is not less than the threshold. Tests: `internal/check/judge_test.go::TestJudgePassesWhenTheScoreReachesTheThreshold`, `internal/check/judge_test.go::TestJudgeFailsBelowTheThresholdAndKeepsFindings`.
- `internal/contract/contract.go` (`PassScore`): the threshold is 0.8 when the contract sets none, and an explicit 0 is kept. Tests: `internal/contract/contract_test.go::TestParseAppliesDefaults`, `internal/contract/contract_test.go::TestParseKeepsAnExplicitThresholdOfZero`.

## Applies to
- UC-0102
- UC-0502
- UC-0602
