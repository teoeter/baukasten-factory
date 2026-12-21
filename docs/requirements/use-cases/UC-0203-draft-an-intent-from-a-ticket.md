---
id: UC-0203
title: Draft an intent from a ticket
primary_actor: requester
status: implemented
---
# UC-0203 Draft an intent from a ticket

## Goal
The requester has a ticket, or another text that asks for a change, and wants it sorted into the sections of an intent. Nothing is made up, so the gaps of the intent show what the ticket does not say.

## Actors
- [requester](../actors/requester.md) (primary)
- [analyst-model](../actors/analyst-model.md)

## Preconditions
- The workspace has a factory that can run: its packages are installed and its factory definition is valid.
- The requester has the text of the ticket in a file, or can paste it.
- The analyst model can be called on the account of the requester.

## Main flow
1. The requester gives the factory the text of a ticket.
2. The factory sends the text, with what each section of an intent holds, to the analyst model in one call without tools.
3. The analyst model sorts the text into a title and the five sections, and leaves a section empty where the text says nothing.
4. The factory writes the intent, with the requester as its author, into a new folder below the folder of the intents.
5. The factory reports the file of the intent.
6. The factory checks the intent against the rules of an intent and reports that it meets them.

## Alternative flows
- 1a. The workspace has no factory that can run, the file of the text cannot be read, or the text is empty: the factory does not ask the analyst model, saves nothing and reports a configuration error. The use case ends.
- 1b. The requester pastes the ticket in the workbench: the factory asks before it sends the text. On yes, steps 2 and 3 follow, and the factory opens the review of the intent with the cost of the call, without saving it (UC-0201, step 5). The use case ends.
- 1c. In the workbench, the requester says no when the factory asks before it sends the text: the factory does not ask the analyst model and the text stays. The flow continues at step 1.
- 1d. In the workbench, the requester sends no text: the factory asks for the ticket first. The flow continues at step 1.
- 3a. The call to the analyst model fails, or its reply has not the shape of an intent: the factory saves nothing and reports a configuration error, or in the workbench shows the error and keeps the text. The use case ends.
- 3b. In the workbench, the requester cancels while the analyst model works: the text stays and no review opens. The flow continues at step 1.
- 3c. The requester quits the workbench while the analyst model works: the factory asks first, and on yes stops the call and closes the workbench. The use case ends.
- 4a. An intent of the same title was saved on the same day: the factory writes the intent into a new folder whose name ends with a number. The flow continues at step 5.
- 6a. The intent has gaps: the factory lists each finding of the rules apart from the file of the intent, and reports a failure. The use case ends.

## Postconditions
- The intent is a file below the folder of the intents, with the requester as its author.
- A section that the text says nothing for is empty.

## Business rules
- BR-0207
- BR-0602

## Acceptance criteria

### Main flow
```gherkin
@AC-0203-01 @main @BR-0602
Scenario: A ticket that says enough becomes an intent that meets the rules
  # Verified by: nothing yet
  Given a workspace with a factory that can run
  And a ticket that says something for every section of an intent
  When the requester asks the factory to draft an intent from the ticket
  Then the analyst model gets the ticket once
  And the factory writes the intent with the requester as author below the folder of the intents
  And the factory reports the file and that the intent meets the rules of an intent
  And the factory reports no failure
```

### 1a. Nothing to draft from
```gherkin
@AC-0203-02 @alt-1a @BR-0207
Scenario: An empty text is refused without a call of the analyst model
  # Verified by: core/ops/intent_test.go::TestTheEngineAsksItsAnalyst
  Given a text of white space only
  When the requester asks the factory to draft an intent from it
  Then the factory refuses, as there is no text to write an intent from
  And the analyst model is not asked
```

### 1b. A ticket pasted in the workbench
```gherkin
@AC-0203-03 @alt-1b
Scenario: The workbench sorts a pasted ticket after a yes and opens the review
  # Verified by: cli/internal/tui/intent_test.go::TestATicketIsSortedIntoAnIntentByClaudeAfterAYes
  Given the requester has pasted a ticket that says nothing about the outcome
  When the requester sends it and says yes when the factory asks
  Then the analyst model gets the ticket once
  And the review opens with the intent, not saved, and the cost of the call
  And the review marks the proposed outcome as failed and reports 1 finding
```

### 1c. No to the call
```gherkin
@AC-0203-04 @alt-1c
Scenario: The workbench does not ask the analyst model when the requester says no
  # Verified by: cli/internal/tui/intent_test.go::TestATicketIsSortedIntoAnIntentByClaudeAfterAYes
  Given the requester has pasted a ticket
  When the requester sends it and says no when the factory asks
  Then the analyst model is not asked
```

### 1d. No text in the workbench
```gherkin
@AC-0203-05 @alt-1d
Scenario: The workbench asks for the ticket first
  # Verified by: cli/internal/tui/intent_test.go::TestATicketIsSortedIntoAnIntentByClaudeAfterAYes
  Given the requester has pasted nothing
  When the requester sends the text
  Then the factory asks to paste the ticket first
```

### 3a. The call fails
```gherkin
@AC-0203-06 @alt-3a @BR-0207
Scenario: A failed call of the analyst model is reported
  # Verified by: nothing yet
  Given a workspace with a factory that can run
  And the analyst model cannot be started
  When the requester asks the factory to draft an intent from a ticket
  Then the factory reports an error that says why
  And no intent is written
  And the factory reports a configuration error
```

### 3b. Cancel in the workbench
```gherkin
@AC-0203-07 @alt-3b
Scenario: The requester cancels while the analyst model works
  # Verified by: cli/internal/tui/intent_test.go::TestAQuestionToClaudeCanBeCancelled
  Given the analyst model works on a pasted ticket
  When the requester cancels
  Then the factory says that the text is still there
  And the ticket stays in the field and no review opens
```

### 3c. Quit while the analyst model works
```gherkin
@AC-0203-08 @alt-3c
Scenario: Quitting asks first and then stops the call
  # Verified by: cli/internal/tui/intent_test.go::TestQuitWaitsForAnAnswerBeforeItStopsAQuestionToClaude
  Given the analyst model works on a pasted ticket
  When the requester quits the workbench
  Then the factory asks whether to stop the work and quit
  And when the requester says yes, the workbench closes
```

### 4a. Same title on the same day
```gherkin
@AC-0203-09 @alt-4a @BR-0602
Scenario: A second intent of the same title gets a folder of its own
  # Verified by: core/ops/intent_test.go::TestSaveIntentKeepsTheFileOfAnotherIntentAndWritesItsOwnAgain
  Given an intent "Cancel an order" was saved today
  When the factory saves another intent "Cancel an order"
  Then it writes it into a new folder whose name ends with "-2"
```

### 6a. The draft has gaps
```gherkin
@AC-0203-10 @alt-6a @BR-0207
Scenario: A ticket that says nothing about the outcome gives a draft with a gap
  # Verified by: cli/internal/cli/intent_test.go::TestIntentDraftWritesAnIntentFromATicket
  Given a workspace with a factory that can run
  And a ticket that says nothing about the outcome
  When the requester asks the factory to draft an intent from it, with the author "ben"
  Then the factory writes the intent with the author "ben" and an empty proposed outcome
  And it reports the file of the intent
  And it lists the finding "section-empty" apart from the file
  And the factory reports a failure
```

## Traceability
- Commands: `factory intent draft <file|-> [--author <name>]`, `factory ui` (New run: From a ticket); the tab `From a ticket` of the sheet `Start a run` of the web UI, which drafts with `POST /intents/draft`
- Code: `core/ops/intent.go` (`Engine.Draft`, `SaveIntent`), `core/intent/analyst.go` (`Analyst`, `Draft`), `core/intent/claudecli`, `cli/internal/cli/intent.go` (`intentDraftCmd`), `cli/internal/tui/intake.go` (`ticket`), `cli/internal/tui/compose.go`, `cli/internal/tui/call.go`
- Documents: [Write the intent](../../run-the-factory.md#write-the-intent), [Give the intent in the workbench](../../run-the-factory.md#give-the-intent-in-the-workbench)
