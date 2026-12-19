---
id: BR-0601
title: No agent changes an intent
---
# BR-0601 No agent changes an intent

## Statement
A change to an intent saved in the folder of the intents, during an agent session or an action, ends the run.

## Rationale
The person owns the intent. It says what changes and why, before a person or an agent decides how.

## Enforced by
- `core/internal/guard/guard.go` (`Protected`): the folder `intents/` is a protected path of every session and action. A request file elsewhere in the workspace is not protected. Test of the mechanism, with another protected path: `core/runner/runner_test.go::TestAnAgentThatChangesAProtectedFileStopsTheRun`. No test changes an intent during a run.
- `core/ops/intent.go` (`SaveIntent`): the engine writes an intent only below `intents/`, into a new folder unless a file is named. Tests: `core/ops/intent_test.go::TestSaveIntentWritesOnlyBelowTheFolderOfTheIntents`, `core/ops/intent_test.go::TestSaveIntentKeepsTheFileOfAnotherIntentAndWritesItsOwnAgain`.

## Applies to
- UC-0301
