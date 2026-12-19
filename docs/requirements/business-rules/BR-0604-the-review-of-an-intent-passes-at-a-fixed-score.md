---
id: BR-0604
title: The review of an intent passes at a fixed score
---
# BR-0604 The review of an intent passes at a fixed score

## Statement
The review of an intent passes when its score is at least 0.8, a value that no contract and no setting changes.

## Rationale
The rubric of an intent says that at a score of 0.8 a team can start and will not build the wrong thing.

## Enforced by
- `internal/intent/intent.go` (`PassScore`): the score from which a reviewed intent is good to build from. `internal/cli/intent.go` (`intentLintCmd`) and `internal/tui/review.go` (`lines`) compare the score with it. Tests: `internal/cli/intent_test.go::TestIntentLintAsksTheJudgeOnlyOnRequestAndOnlyWhenTheRulesPass`, `internal/tui/intent_test.go::TestAnIntentThatClaudeFindsGoodSaysSo`.

## Applies to
- UC-0202
