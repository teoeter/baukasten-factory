---
id: BR-0108
title: A judge passes when its score reaches its threshold
---
# BR-0108 A judge passes when its score reaches its threshold

## Statement
A judge passes when its score is at least its threshold, which is 0.8 when its contract sets none.

## Rationale
Not recorded.

## Enforced by
- `internal/check/judge.go` (`JudgeRunner`): passes when the score is not less than the threshold. Tests: `internal/check/judge_test.go::TestJudgePassesWhenTheScoreReachesTheThreshold`, `internal/check/judge_test.go::TestJudgeFailsBelowTheThresholdAndKeepsFindings`.
- `internal/contract/contract.go` (`PassScore`): the threshold defaults to 0.8, and an explicit 0 is kept. Tests: `internal/contract/contract_test.go::TestParseAppliesDefaults`, `internal/contract/contract_test.go::TestParseKeepsAnExplicitThresholdOfZero`.

## Applies to
None.
