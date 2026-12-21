---
id: UC-0406
title: See everything that waits for a person
primary_actor: approver
status: implemented
---
# UC-0406 See everything that waits for a person

## Goal
The approver wants one place that shows every run that waits for a person, and wants to decide there: with the run on the map, the files and the checks in view.

## Actors
- [approver](../actors/approver.md) (primary)
- [requester](../actors/requester.md)
- [factory-operator](../actors/factory-operator.md)

## Preconditions
- The person has opened the web UI, as UC-0701 describes.
- The workspace holds the records of its runs.

## Main flow
1. The approver opens the inbox.
2. The web UI lists every run that waits for a person: a run that waits for an approval at a gate, a run that failed a gate after its last attempt, and a run that stopped at its cost limit. Each has its kind, how long it waits, its step, its cost and its question.
3. The approver chooses a run that waits for an approval.
4. The web UI shows the run on the map beside the question: why the run stopped, how many files the approval covers, the checks that passed before, the scores of the judges and the cost.
5. The approver approves. The web UI names the number of files, says that the approval holds for the files as they are now, and asks to confirm.
6. The approver confirms. The factory records the approval with the name of the approver, as UC-0401 describes, and continues the run.
7. The web UI says where the run goes on, and offers the next run that waits.

## Alternative flows
- 2a. No run waits for a person: the web UI says so. The use case ends.
- 3a. The run failed its gate or stopped at its cost limit: the flow continues as UC-0307 or UC-0308 describes. The use case ends.
- 4a. The approver reads the files first: the web UI lists the files that the approval covers in groups, shows for each file its changes against the commit the run started from or the whole file, names the checks that passed on it, and marks the files that the approver opened. The flow continues at step 5, and the web UI says how many of the files the approver opened.
- 4b. The approver approved before, and a file changed since: the web UI says that the gate asks again, shows the files that changed, the digest that was approved and the digest now. The flow continues at step 5.
- 5a. The approver rejects: the web UI asks for a reason and records nothing without one. With a reason, the factory records the rejection, and the reason becomes a finding. At a step where no agent works, the run fails. The use case ends.
- 5b. The approver does not confirm: nothing is recorded, and the run keeps waiting. The flow continues at step 4.
- 6a. A file of the approval changed after the web UI showed the files: the factory records nothing and says that the files changed. The web UI shows the files as they are now. The flow continues at step 4.

## Postconditions
- The record of decisions holds the decision with the name of the approver, the time and the digest of the files.
- The run went on, or it failed with the reason of the approver.

## Business rules
- BR-0203
- BR-0401
- BR-0402
- BR-0405
- BR-0216
- BR-0407
- BR-0702

## Acceptance criteria

### Main flow
```gherkin
@AC-0406-01 @main @BR-0402 @BR-0407 @BR-0702
Scenario: An approver decides a run that waits, from the inbox
  # Verified by: api/internal/server/decide_test.go::TestAnApprovalIsRecordedUnderTheNameOfThePersonAndTheRunGoesOn
  Given a run that waits for an approval at a gate whose blocking checks passed
  When the approver opens the inbox and chooses the run
  Then the web UI shows the run on the map, the question, the number of files and the checks that passed
  When the approver approves and confirms
  Then the factory records the approval with the name of the approver and the digest of the files
  And the run goes on
```

### 2a. Nothing waits
```gherkin
@AC-0406-02 @alt-2a
Scenario: An empty inbox says that nothing waits
  # Verified by: web/src/inbox/Queue.test.tsx::an empty inbox says that no run waits for a person
  Given a workspace whose runs are completed
  When the approver opens the inbox
  Then the web UI says that no run waits for a person
```

### 3a. An escalation or a cost limit
```gherkin
@AC-0406-03 @alt-3a @BR-0216
Scenario: The inbox leads to the decision of each kind
  # Verified by: web/src/inbox/Queue.test.tsx::the inbox shows each run that waits, with its kind and its question
  Given a run that failed its gate after the last attempt, and a run that stopped at its cost limit
  When the approver opens the inbox
  Then the web UI shows both, each with its kind and its question
```

### 4a. Read the files first
```gherkin
@AC-0406-04 @alt-4a @BR-0401
Scenario: The approver reads the files that the approval covers
  # Verified by: web/src/inbox/FilesSheet.test.tsx::the sheet says how many files the person opened, and the approval covers all of them
  Given a run that waits for an approval that covers nine files
  When the approver opens three of them
  Then the web UI shows the changes of each against the commit the run started from
  And it says that the approver opened three of nine files
  And the approval, when given, covers all nine
```

### 4b. The gate asks again
```gherkin
@AC-0406-05 @alt-4b @BR-0401
Scenario: A change after an approval makes the gate ask again
  # Verified by: web/src/inbox/ApprovalPanel.test.tsx::when a file changed after an approval, the panel says that the gate asks again
  Given a run whose approver approved, and a file of the approval that changed after that
  When the approver opens the run in the inbox
  Then the web UI says that the approval does not hold for the new content
  And it shows the files that changed and both digests
```

### 5a. Reject
```gherkin
@AC-0406-06 @alt-5a @BR-0203
Scenario: A rejection needs a reason and fails a run at a step without an agent
  # Verified by: api/internal/server/decide_test.go::TestARejectionNeedsAReasonAndFailsARunAtAStepWithoutAnAgent
  Given a run that waits for an approval at a step where no agent works
  When the approver rejects without a reason
  Then the web UI says that a rejection needs a reason, and nothing is recorded
  When the approver rejects with a reason
  Then the factory records the rejection with the reason
  And the run fails at that step
```

### 5b. Not confirmed
```gherkin
@AC-0406-07 @alt-5b
Scenario: An approval that is not confirmed is not recorded
  # Verified by: web/src/inbox/ApprovalPanel.test.tsx::an approval that is not confirmed is not sent, and the question shows again
  Given a run that waits for an approval
  When the approver approves and then answers no
  Then the record of decisions holds no new decision
  And the run keeps waiting
```

### 6a. The files changed meanwhile
```gherkin
@AC-0406-08 @alt-6a @BR-0401
Scenario: An approval for files that changed meanwhile is not recorded
  # Verified by: api/internal/server/decide_test.go::TestAnApprovalForFilesThatChangedMeanwhileIsNotRecorded
  Given a run that waits for an approval, and an approver who has its files in view
  And a file of the approval that changes before the approver confirms
  When the approver confirms
  Then the factory records nothing and says that the files changed
  And the web UI shows the files as they are now
```

## Traceability
- Commands: `factory waiting` lists the runs that wait, and `factory changes [run-id] --file <path>` prints the changes of one file. In the web UI: the address `/inbox` for the list, `/inbox/<id>` for one decision beside the map, and `/inbox/<id>/files?path=<file>` for the files of an approval. The header counts the runs that wait at `Inbox`.
- Code: `core/ops/waiting.go` (`Waits`), `core/ops/approve.go` (`Decision.Expect`, `StaleError`), `core/ops/change.go` (`FileChange`), `core/check/approval.go`. `api/internal/view/waiting.go` builds the list, `api/internal/view/decision.go` (`Approvals`, `File`) builds what an approval covers, `api/internal/runs/decide.go` (`Decide`) records the decision and continues the run, `api/internal/server/decide.go` has the routes `GET /waiting`, `GET` and `POST /runs/{id}/approvals` and `GET /runs/{id}/files`. `web/src/inbox`: `Inbox`, `Queue`, `ApprovalPanel`, `FilesSheet`, `useDecide`.
- Not as the artboard: the files are in groups by their folder, because the factory does not know which file is a spec, a plan or code. The web UI does not say how a person was told: notifications are phase 6 of the web console. The layout for a phone is phase 7.
- Documents: [UX specification](../../architecture/ux/README.md), artboards "Inbox: everything that waits for you", "Inbox: a decision beside the map", "Approval: read the files before you approve", "Approval: the files changed, the gate asks again", "Phone: decide".
