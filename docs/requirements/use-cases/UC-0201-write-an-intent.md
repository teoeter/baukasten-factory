---
id: UC-0201
title: Write an intent
primary_actor: requester
status: implemented
---
# UC-0201 Write an intent

## Goal
The requester wants to say what should change and why, in the five sections of an intent, before anyone decides how. The factory builds from the intent, and the requester owns it.

## Actors
- [requester](../actors/requester.md) (primary)

## Preconditions
- The workspace has a factory that can run: its packages are installed and its factory definition is valid.
- The requester works in the workbench at a terminal, or, in flow 1a, without it.

## Main flow
1. The requester chooses to write an intent for a new run.
2. The factory opens the template of an intent in a text field: the title, the author, and the five sections, each with a line of guidance.
3. The requester writes the title and the text of each section below its heading.
4. The requester sends the intent to the review.
5. The factory checks the intent against the rules of an intent and shows a mark for the title and author and for each section, the findings and the text of the intent (UC-0202).
6. The requester saves the intent.
7. The factory writes the intent without its lines of guidance into a new folder below the folder of the intents, named after the day and the title.
8. The factory shows where the intent is saved.

## Alternative flows
- 1a. The requester works without the workbench: the requester asks for the template with a title, the factory writes it with the author and the lines of guidance into a new folder below the folder of the intents and reports its file, and the requester fills it in with an editor. The use case ends.
- 1b. The requester chooses the wizard: the factory asks for the title and then for each section in turn, each with a question, a line of guidance and an example, and the requester answers each. The flow continues at step 5.
- 3a. The requester pastes a complete intent into the template before writing in it: the pasted intent takes the place of the template. The flow continues at step 4.
- 3b. The requester leaves the template or the wizard after writing: the factory asks before it drops the text. On no, the text stays and the flow continues at step 3. On yes, nothing is saved and the use case ends.
- 6a. The requester leaves the review before saving: the factory asks before it leaves the intent. On no, the review stays and the flow continues at step 6. On yes, nothing is saved and the use case ends.
- 6b. The requester goes on to start a run, and the intent meets the rules: the factory saves the intent as in step 7 and opens the start of a run from it (UC-0301). The use case ends.
- 6c. The requester goes on to start a run, and the rules have findings: the factory asks first. On no, the review stays and the flow continues at step 6. On yes, the flow continues as in 6b.
- 7a. An intent of the same title was saved on the same day: the factory writes the intent into a new folder whose name ends with a number. The flow continues at step 8.
- 7b. The intent was saved before: the factory writes it into the same file again. The flow continues at step 8.
- 7c. The intent has no text: the factory saves nothing and says that the intent has no text. The flow continues at step 6.

## Postconditions
- The intent is a file below the folder of the intents of the workspace, in a folder named after the day and its title.
- The file holds the title, the author and the five sections, without the lines of guidance of the template.

## Business rules
- BR-0602

## Acceptance criteria

### Main flow
```gherkin
@AC-0201-01 @main @BR-0602
Scenario: The requester writes an intent in the workbench and saves it
  # Verified by: cli/internal/tui/intent_test.go::TestSaveWritesTheIntentIntoTheWorkspace
  Given a workspace with a factory that can run
  And the requester has pasted an intent with the title and the five sections into the template of the workbench
  When the requester sends the intent to the review and saves it
  Then the intent is written below the folder of the intents, in a folder named after the day and the title
  And the factory shows where the intent is saved
```

### 1a. The template without the workbench
```gherkin
@AC-0201-02 @alt-1a @BR-0602
Scenario: The requester gets the template of an intent as a file
  # Verified by: cli/internal/cli/intent_test.go::TestIntentNewWritesTheTemplateAndPrintsWhere
  Given a workspace with a factory that can run
  When the requester asks for the template of an intent with the title "Cancel an order" and the author "ana"
  Then the factory writes a new file below the folder of the intents, in a folder whose name ends with "cancel-an-order"
  And the file starts with the title and the line "Author: ana. Status: draft."
  And each section holds its line of guidance
  And the factory reports where the file is
```

### 1b. The wizard
```gherkin
@AC-0201-03 @alt-1b
Scenario: The wizard asks for the title and each section in turn
  # Verified by: cli/internal/tui/intent_test.go::TestTheWizardAsksForTheTitleAndEverySectionInTurn
  Given the requester has chosen the wizard for a new run
  When the requester answers the title and the sections one step at a time, and leaves the constraints empty
  Then each step shows its question, its line of guidance and an example
  And after the last step the review shows a mark for each section
  And the review reports one finding, for the constraints
```

### 3a. A pasted intent replaces the template
```gherkin
@AC-0201-04 @alt-3a
Scenario: A complete intent pasted into the template takes its place
  # Verified by: cli/internal/tui/intent_test.go::TestAPastedIntentTakesThePlaceOfTheTemplateAndPassesTheRules
  Given the template of an intent is open and nothing is written in it
  When the requester pastes a complete intent and sends it to the review
  Then the review shows the pasted intent and none of the template
  And the review says that the intent meets the rules of an intent
```

### 3b. Leave after writing
```gherkin
@AC-0201-05 @alt-3b
Scenario: The factory asks before it drops what the requester wrote
  # Verified by: cli/internal/tui/intent_test.go::TestTheWizardAsksBeforeItDropsWhatWasWritten
  Given the requester has written a title in the wizard
  When the requester leaves the wizard
  Then the factory asks whether to drop what was written
  And when the requester says no, the wizard stays at the step it was on
```

### 6a. Leave the review before saving
```gherkin
@AC-0201-06 @alt-6a
Scenario: The factory asks before it leaves an intent that is not saved
  # Verified by: cli/internal/tui/intent_test.go::TestAnIntentThatIsNotSavedAsksBeforeItIsLeft
  Given the review shows an intent that is not saved
  When the requester leaves the review
  Then the factory asks whether to leave the intent that is not saved
  And when the requester says no, the review stays
  And when the requester leaves again and says yes, the factory asks again how to give the intent
```

### 6b. Go on to start a run
```gherkin
@AC-0201-07 @alt-6b
Scenario: Going on from the review saves the intent and opens the start of a run
  # Verified by: cli/internal/tui/intent_test.go::TestARunStartsFromTheIntentAndRecordsItsFile
  Given the review shows an intent that meets the rules
  When the requester goes on to start a run
  Then the factory saves the intent below the folder of the intents
  And the factory opens the start of a run that names the title and the file of the intent
```

### 6c. Go on with findings
```gherkin
@AC-0201-08 @alt-6c
Scenario: The factory asks before it builds from an intent with findings
  # Verified by: cli/internal/tui/intent_test.go::TestAnIntentWithFindingsAsksBeforeTheFactoryBuildsFromIt
  Given the review shows an intent whose constraints say only "TBD"
  When the requester goes on to start a run
  Then the factory says that the rules have 1 finding and asks whether to go on
  And when the requester says no, the start of a run does not open
  And when the requester goes on again and says yes, the start of a run opens
```

### 7a. Same title on the same day
```gherkin
@AC-0201-09 @alt-7a @BR-0602
Scenario: A second intent of the same title gets a folder of its own
  # Verified by: core/ops/intent_test.go::TestSaveIntentKeepsTheFileOfAnotherIntentAndWritesItsOwnAgain
  Given an intent "Cancel an order" was saved today
  When the requester saves another intent "Cancel an order" that was not saved before
  Then the factory writes it into a new folder whose name ends with "-2"
```

### 7b. Save again
```gherkin
@AC-0201-10 @alt-7b
Scenario: An intent that was saved before is written into its file again
  # Verified by: core/ops/intent_test.go::TestSaveIntentKeepsTheFileOfAnotherIntentAndWritesItsOwnAgain
  Given an intent was saved
  When the requester changes its title and saves it again
  Then the factory writes it into the same file
  And the file holds the new title
```

### 7c. No text
```gherkin
@AC-0201-11 @alt-7c
Scenario: An intent without text is not saved
  # Verified by: core/ops/intent_test.go::TestSaveIntentWritesOnlyBelowTheFolderOfTheIntents
  Given an intent whose text is only white space
  When the requester saves it
  Then the factory saves nothing and says that the intent has no text
```

## Traceability
- Commands: `factory ui` (New run: Write or paste, Wizard; the review: `s`, `enter`, `esc`), `factory intent new [title] [--author <name>]`; the tab `Write an intent` of the sheet `Start a run` of the web UI, which saves the intent and starts the run in one request, `POST /runs` with `new_intent` (UC-0301, flow 1h); `POST /intents`, which saves an intent without a run
- Code: `core/intent/intent.go` (`Template`, `Doc.Markdown`, `Clean`, `File`), `core/ops/intent.go` (`SaveIntent`, `SaveTemplate`), `cli/internal/cli/intent.go` (`intentNewCmd`), `cli/internal/tui/intake.go`, `cli/internal/tui/compose.go`, `cli/internal/tui/wizard.go`, `cli/internal/tui/review.go`
- Documents: [Write the intent](../../run-the-factory.md#write-the-intent), [Give the intent in the workbench](../../run-the-factory.md#give-the-intent-in-the-workbench), [Say what to build: the intent](../../../README.md#say-what-to-build-the-intent)
