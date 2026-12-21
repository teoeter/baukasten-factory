---
id: UC-0204
title: Clarify an intent by interview
primary_actor: requester
status: implemented
---
# UC-0204 Clarify an intent by interview

## Goal
The requester knows roughly what should change but has no intent yet. They want to be asked what an analyst would ask, one question at a time, until the intent is clear, and then get the intent written from their answers.

## Actors
- [requester](../actors/requester.md) (primary)
- [analyst-model](../actors/analyst-model.md)

## Preconditions
- The workspace has a factory that can run: its packages are installed and its factory definition is valid.
- The requester works in the workbench at a terminal.
- The analyst model can be called on the account of the requester.

## Main flow
1. The requester chooses the interview for a new run.
2. The factory shows the opening question: what should change, and why.
3. The requester answers the question in a sentence or two.
4. The factory asks before the first call of the analyst model, and names the cost of a question and the limit of 12 questions.
5. The requester agrees.
6. The factory sends the questions and answers so far, with what each section of an intent holds, to the analyst model.
7. The analyst model replies with the next question and an answer that it suggests.
8. The factory shows the questions and answers so far, the next question with its suggestion, and the cost so far.
9. The requester answers the question, or takes the suggestion as the answer.
10. The factory and the analyst model repeat steps 6 to 9 until the analyst model can write every section.
11. The analyst model replies with the intent in place of a question.
12. The factory opens the review of the intent with the cost of the interview, without saving it (UC-0201, step 5).

## Alternative flows
- 3a. The requester sends no answer: the factory asks for an answer first, and says that "I do not know" is one. The flow continues at step 3.
- 5a. The requester does not agree: the factory does not ask the analyst model and the answer stays. The flow continues at step 3.
- 6a. The call to the analyst model fails, or its reply is neither a question nor an intent: the factory shows the error and keeps the answer in the field, to send it again. The flow continues at step 9.
- 6b. The requester cancels while the analyst model works: the answer stays in the field. The flow continues at step 9.
- 9a. The requester has had enough: the factory asks the analyst model to write the intent now, from what was said and the answer in the field. The flow continues at step 11.
- 9b. The requester leaves the interview after answering: the factory asks before it drops what was said. On no, the interview stays and the flow continues at step 9. On yes, nothing is kept and the use case ends.
- 10a. The interview has reached 12 questions: the factory tells the analyst model that the interview is over and asks it for the intent. The flow continues at step 11.

## Postconditions
- The review shows an intent written from the answers of the requester, and it is not saved yet.

## Business rules
None.

## Acceptance criteria

### Main flow
```gherkin
@AC-0204-01 @main
Scenario: The interview asks one question at a time and ends with the intent
  # Verified by: cli/internal/tui/intent_test.go::TestGrillMeAsksOneQuestionAtATimeAndEndsWithTheIntent
  Given the requester has chosen the interview for a new run
  And the factory shows the opening question as question 1 of at most 12
  When the requester answers it and agrees to the first call of the analyst model
  Then the factory shows the opening question with its answer, the next question with its suggestion, and the cost so far
  When the requester takes the suggestion as the answer
  Then the analyst model has been asked twice
  And the review opens with the intent, not saved, and the cost of the interview
```

### 3a. No answer
```gherkin
@AC-0204-02 @alt-3a
Scenario: The interview asks for an answer first
  # Verified by: cli/internal/tui/intent_test.go::TestGrillMeAsksOneQuestionAtATimeAndEndsWithTheIntent
  Given the factory shows the opening question
  When the requester sends no answer
  Then the factory asks for an answer first
  And the analyst model is not asked
```

### 5a. No to the first call
```gherkin
@AC-0204-03 @alt-5a
Scenario: The interview does not ask the analyst model when the requester does not agree
  # Verified by: nothing yet
  Given the requester has answered the opening question
  When the factory asks before the first call and the requester says no
  Then the analyst model is not asked
  And the answer stays in the field
```

### 6a. The call fails
```gherkin
@AC-0204-04 @alt-6a
Scenario: A failed call keeps the answer to send it again
  # Verified by: cli/internal/tui/intent_test.go::TestGrillMeKeepsTheAnswerWhenClaudeFails
  Given the analyst model reports that it is not logged in
  When the requester answers the opening question and agrees to the call
  Then the factory shows the error
  And the answer stays in the field
  And the interview is still at question 1
```

### 6b. Cancel while the analyst model works
```gherkin
@AC-0204-05 @alt-6b
Scenario: The requester cancels a question to the analyst model
  # Verified by: nothing yet
  Given the analyst model works on the next question
  When the requester cancels
  Then the factory says that the answer is still there
  And the answer stays in the field
```

### 9a. Had enough
```gherkin
@AC-0204-06 @alt-9a
Scenario: The requester stops the interview and gets the intent
  # Verified by: cli/internal/tui/intent_test.go::TestGrillMeWritesTheIntentWhenThePersonHasHadEnough
  Given the analyst model has three more questions to ask
  When the requester answers the opening question, asks for the intent now and agrees to the call
  Then the analyst model is asked once
  And the review opens with the intent
```

### 9b. Leave the interview
```gherkin
@AC-0204-07 @alt-9b
Scenario: The factory asks before it drops what was said
  # Verified by: cli/internal/tui/intent_test.go::TestGrillMeKeepsTheAnswerWhenClaudeFails
  Given the requester has written an answer in the interview
  When the requester leaves the interview
  Then the factory asks whether to leave the interview and drop what was said
```

### 10a. The limit of questions
```gherkin
@AC-0204-08 @alt-10a
Scenario: At 12 questions the analyst model is asked for the intent
  # Verified by: core/intent/claudecli/claudecli_test.go::TestAnInterviewAtItsLimitAsksForTheIntent
  Given an interview with 12 questions and answers
  When the factory asks the analyst model for its reply
  Then the factory tells the analyst model to write the intent now
```

## Traceability
- Commands: `factory ui` (New run: Grill me); the tab `Ask me questions` of the sheet `Start a run` of the web UI, which asks with `POST /intents/interview`. A pipeline has no command for an interview.
- Code: `cli/internal/tui/grill.go`, `cli/internal/tui/call.go`, `core/ops/intent.go` (`Engine.Interview`), `core/intent/analyst.go` (`Opening`, `MaxQuestions`, `Analyst.Interview`), `core/intent/claudecli`
- Documents: [Give the intent in the workbench](../../run-the-factory.md#give-the-intent-in-the-workbench), [In a terminal: the workbench](../../../README.md#in-a-terminal-the-workbench)
