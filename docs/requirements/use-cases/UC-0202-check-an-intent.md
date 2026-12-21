---
id: UC-0202
title: Check an intent
primary_actor: requester
status: implemented
---
# UC-0202 Check an intent

## Goal
The requester wants to know whether an intent says enough to build from, before the factory builds from it. The rules cost nothing. A review by the judge model is asked for only when the requester wants it.

## Actors
- [requester](../actors/requester.md) (primary)
- [judge-model](../actors/judge-model.md)

## Preconditions
- The requester has an intent, or a text meant as one, in a file or in the review of the workbench.

## Main flow
1. The requester gives the factory the file of an intent to check.
2. The factory checks the intent against the rules of an intent, without the judge model: the title, the author below it, and the five sections, each present and with text that is not a placeholder.
3. The factory reports that the intent meets the rules of an intent.

## Alternative flows
- 1a. The requester asks for the report as data: the factory gives the file, whether the intent passes, and the findings as data. The flow continues at step 2.
- 1b. The requester checks the intent in the review of the workbench: the factory checks it as in step 2 and shows a mark for the title and author and for each section, the findings below each mark, and the text of the intent. The flow continues at step 3.
- 2a. The file cannot be read: the factory reports a configuration error. The use case ends.
- 3a. The intent breaks a rule: the factory reports each finding with its line, its rule and what to write, and reports a failure. The use case ends.
- 3b. The requester asked for a review, and the intent breaks a rule: the factory reports the findings and a failure without asking the judge model. The use case ends.
- 3c. The requester asked for a review, and the intent meets the rules: the factory sends the intent and the rubric of an intent to the judge model, which gives a score from 0 to 1 and its findings, and the factory reports them and passes the intent at a score of 0.8 or more. The use case ends.
- 3d. The judge model scores the intent below 0.8: the factory reports the score, the findings of the judge model and a failure. The use case ends.
- 3e. The judge model gives no verdict: the factory reports a configuration error, or in the workbench shows the error and keeps the review without a score. The use case ends.
- 3f. In the workbench, the requester asks for a review: the factory asks first, and asks the judge model only on yes. It shows the score, whether the score reaches 0.8, and the findings of the judge model. The use case ends.
- 3g. In the workbench, the rules have findings and the requester asks for a review: the factory does not ask the judge model and says to write what the rules miss first. The flow continues at step 3.
- 3h. In the workbench, the requester edits the intent: the factory opens its text with the cursor at the first finding, and checks it again when the requester is done. The flow continues at step 3.
- 3i. In the workbench, the requester cancels the review while the judge model works: the review stays without a score. The use case ends.

## Postconditions
- The requester knows whether the intent meets the rules of an intent, and which line breaks which rule.
- The intent is unchanged: the check writes nothing.

## Business rules
- BR-0207
- BR-0603
- BR-0604

## Acceptance criteria

### Main flow
```gherkin
@AC-0202-01 @main
Scenario: An intent with all five sections meets the rules
  # Verified by: cli/internal/cli/intent_test.go::TestIntentLintPassesAnIntentWithAllSections
  Given a file with the title, the author and the five sections of an intent, each with text
  When the requester asks the factory to check it
  Then the factory reports that the intent meets the rules of an intent
  And the factory reports no failure
```

### 1a. The report as data
```gherkin
@AC-0202-02 @alt-1a
Scenario: The check gives its report as data
  # Verified by: cli/internal/cli/intent_test.go::TestIntentLintPrintsJSON
  Given a file with one sentence and no headings
  When the requester asks for the check with the report as data
  Then the report names the file and says that it does not pass
  And it lists six findings, the first for the title
  And the factory reports a failure
```

### 1b. In the review of the workbench
```gherkin
@AC-0202-03 @alt-1b
Scenario: The review of the workbench marks the title and each section
  # Verified by: cli/internal/tui/intent_test.go::TestWriteOpensTheTemplateAndTheReviewSaysWhatItLacks
  Given the template of an intent with nothing written in it
  When the requester sends it to the review
  Then the review marks the title and author and each section as failed
  And below each mark it says what to write
  And it says that the rules have 6 findings
```

### 2a. The file cannot be read
```gherkin
@AC-0202-04 @alt-2a @BR-0207
Scenario: A file that cannot be read is a configuration error
  # Verified by: nothing yet
  Given no file at the path the requester gives
  When the requester asks the factory to check it
  Then the factory reports a configuration error
```

### 3a. The intent breaks a rule
```gherkin
@AC-0202-05 @alt-3a @BR-0207
Scenario: A placeholder in a section is a finding with its line
  # Verified by: cli/internal/cli/intent_test.go::TestIntentLintFailsWithTheFindingsAndTheirLines
  Given an intent whose constraints say only "TBD"
  When the requester asks the factory to check it
  Then the factory reports the finding "placeholder" at the line of the constraints
  And it reports 1 finding
  And the factory reports a failure
```

### 3b. Review asked, rules broken
```gherkin
@AC-0202-06 @alt-3b @BR-0603
Scenario: The judge model is not asked about an intent that breaks a rule
  # Verified by: cli/internal/cli/intent_test.go::TestIntentLintAsksTheJudgeOnlyOnRequestAndOnlyWhenTheRulesPass
  Given an intent with a title and no sections
  When the requester asks for the check with a review
  Then the judge model is not asked
  And the factory reports a failure
```

### 3c. Review asked, rules met
```gherkin
@AC-0202-07 @alt-3c @BR-0604
Scenario: The judge model scores an intent that meets the rules
  # Verified by: cli/internal/cli/intent_test.go::TestIntentLintAsksTheJudgeOnlyOnRequestAndOnlyWhenTheRulesPass
  Given an intent that meets the rules
  And a judge model that scores it 0.9
  When the requester asks for the check with a review
  Then the factory reports the score 0.90
  And the factory reports no failure
```

### 3d. Score below 0.8
```gherkin
@AC-0202-08 @alt-3d @BR-0207 @BR-0604
Scenario: A score below 0.8 fails the check
  # Verified by: cli/internal/cli/intent_test.go::TestIntentLintAsksTheJudgeOnlyOnRequestAndOnlyWhenTheRulesPass
  Given an intent that meets the rules
  And a judge model that scores it 0.5 and finds that the problem names a solution
  When the requester asks for the check with a review
  Then the factory reports the score 0.50 below 0.80, and the finding of the judge model
  And the factory reports a failure
```

### 3e. No verdict
```gherkin
@AC-0202-09 @alt-3e @BR-0207
Scenario: A review without a verdict is a configuration error
  # Verified by: nothing yet
  Given an intent that meets the rules
  And a judge model that cannot be called
  When the requester asks for the check with a review
  Then the factory reports the error
  And the factory reports a configuration error
```

### 3f. Review in the workbench
```gherkin
@AC-0202-10 @alt-3f @BR-0604
Scenario: The workbench asks before it asks the judge model, and shows the score
  # Verified by: cli/internal/tui/intent_test.go::TestClaudeReviewsAnIntentOnlyWhenAskedAndOnlyWhenTheRulesPass
  Given the review shows an intent that meets the rules
  When the requester asks for a review and says no
  Then the judge model is not asked
  When the requester asks again and says yes, and the judge model scores it 0.5 with one finding
  Then the review shows the score 0.50 below 0.80 and the finding of the judge model
```

### 3g. Review refused while the rules have findings
```gherkin
@AC-0202-11 @alt-3g @BR-0603
Scenario: The workbench does not ask the judge model about an intent with findings
  # Verified by: cli/internal/tui/intent_test.go::TestClaudeReviewsAnIntentOnlyWhenAskedAndOnlyWhenTheRulesPass
  Given the review shows an intent whose constraints say only "TBD"
  When the requester asks for a review
  Then the factory says to write what the rules miss first
  And the judge model is not asked
```

### 3h. Edit at the first finding
```gherkin
@AC-0202-12 @alt-3h
Scenario: The requester edits the intent and the review checks it again
  # Verified by: cli/internal/tui/intent_test.go::TestClaudeReviewsAnIntentOnlyWhenAskedAndOnlyWhenTheRulesPass
  Given the review shows an intent whose constraints say only "TBD"
  When the requester edits the intent, writes "None." in place of "TBD" and is done
  Then the review marks the constraints as passed
  And it says that the intent meets the rules of an intent
```

### 3i. Cancel the review
```gherkin
@AC-0202-13 @alt-3i
Scenario: A review can be cancelled
  # Verified by: nothing yet
  Given the judge model works on a review that the requester asked for in the workbench
  When the requester cancels it
  Then the review stays without a score
```

## Traceability
- Commands: `factory intent lint <file> [--review] [--json] [--judge-timeout <duration>]`, `factory ui` (the review of an intent: `e`, `r`); the sheet `Start a run` of the web UI, which checks with `POST /intents/check` while the person writes and reviews with `POST /intents/review`
- Code: `core/intent/intent.go` (`Lint`, `Rubric`, `PassScore`), `core/intent/rubric.md`, `core/ops/intent.go` (`Engine.Review`), `core/check/claudecli`, `cli/internal/cli/intent.go` (`intentLintCmd`), `cli/internal/tui/review.go`, `cli/internal/tui/call.go`
- Documents: [Write the intent](../../run-the-factory.md#write-the-intent), [Give the intent in the workbench](../../run-the-factory.md#give-the-intent-in-the-workbench), [Say what to build: the intent](../../../README.md#say-what-to-build-the-intent)
