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
- `core/check/judge.go` (`JudgeRunner`): passes when the score is not less than the threshold. Tests: `core/check/judge_test.go::TestJudgePassesWhenTheScoreReachesTheThreshold`, `core/check/judge_test.go::TestJudgeFailsBelowTheThresholdAndKeepsFindings`.
- `fgc/contract/contract.go` (`PassScore`): the threshold is 0.8 when the contract sets none, and an explicit 0 is kept. Tests: `fgc/contract/contract_test.go::TestParseAppliesDefaults`, `fgc/contract/contract_test.go::TestParseKeepsAnExplicitThresholdOfZero`.

## Applies to
- UC-0102
- UC-0502
- UC-0602
