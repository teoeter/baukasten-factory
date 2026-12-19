---
id: BR-0603
title: A model reviews an intent only when it meets the rules
---
# BR-0603 A model reviews an intent only when it meets the rules

## Statement
A model is asked to review an intent only when the intent meets the rules of an intent.

## Rationale
The guide says that the review works only when the intent meets the rules, so that the requester does not pay for a review of an intent that has an empty section.

## Enforced by
- `cli/internal/cli/intent.go` (`intentLintCmd`): the judge is asked only when the review is asked for and the rules found nothing. Test: `cli/internal/cli/intent_test.go::TestIntentLintAsksTheJudgeOnlyOnRequestAndOnlyWhenTheRulesPass`.
- `cli/internal/tui/review.go` (`update`, key `r`): with findings of the rules, the workbench asks no model. Test: `cli/internal/tui/intent_test.go::TestClaudeReviewsAnIntentOnlyWhenAskedAndOnlyWhenTheRulesPass`.

## Applies to
- UC-0202
