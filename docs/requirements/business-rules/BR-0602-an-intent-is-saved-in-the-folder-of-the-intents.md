---
id: BR-0602
title: An intent is saved only in the folder of the intents
---
# BR-0602 An intent is saved only in the folder of the intents

## Statement
The factory saves an intent only below the folder of the intents of the workspace.

## Rationale
The README says that the person owns the intent, that it is saved below the folder of the intents, and that no agent can change it there.

## Enforced by
- `internal/ops/intent.go` (`SaveIntent`, `SaveTemplate`, `saveIntent`): a file outside the folder of the intents is refused, and an intent that was not saved before gets a new folder named after the day and its title. Tests: `internal/ops/intent_test.go::TestSaveIntentWritesOnlyBelowTheFolderOfTheIntents`, `internal/ops/intent_test.go::TestSaveIntentWritesTheFileNamedAfterTheDayAndTheTitle`, `internal/ops/intent_test.go::TestSaveIntentKeepsTheFileOfAnotherIntentAndWritesItsOwnAgain`, `internal/cli/intent_test.go::TestIntentNewWritesTheTemplateAndPrintsWhere`.

## Applies to
- UC-0201
- UC-0203
