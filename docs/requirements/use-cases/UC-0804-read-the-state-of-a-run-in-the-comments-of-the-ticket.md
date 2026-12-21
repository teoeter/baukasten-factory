---
id: UC-0804
title: Read the state of a run in the comments of the ticket
primary_actor: requester
status: implemented
---
# UC-0804 Read the state of a run in the comments of the ticket

## Goal
The requester, and everyone who watches the ticket, wants to read in the ticket itself where its run stands and where its merge request is, without the extension.

## Actors
- [requester](../actors/requester.md) (primary)
- [ticket-system](../actors/ticket-system.md)
- [forge](../actors/forge.md)

## Preconditions
- The requester is signed in to the ticket system and to the forge in this browser, and may comment on the ticket.
- The settings of the extension do not turn the comment off.

## Main flow
1. The requester starts a run from a ticket (UC-0801).
2. The extension writes a comment to the ticket, under the name of the requester: the state of the run, each phase with its state and a link, and the id of the run.
3. While the run is at work, the extension reads its state once a minute, also when no ticket is open.
4. When a phase or a step changed its state, the extension writes the comment again, in place.
5. When the run ended, the comment holds the result, the link to the pipeline, and the link to the merge request or what failed.

## Alternative flows
- 2a. The settings turn the comment off: the extension writes nothing to the ticket. The use case ends.
- 2b. The ticket system refuses the comment: the run goes on, and the panel says why the comment is missing. The flow continues at step 3.
- 3a. The browser was closed while the run was at work: at its next start the extension reads the state and writes the comment. The flow continues at step 4.
- 4a. The state did not change since the comment was written: the extension writes nothing. The flow continues at step 3.

## Postconditions
- The ticket has one comment for the run, under the name of the requester, with the last state that the extension read.
- The extension wrote nothing else to the ticket system.

## Business rules
- BR-0801
- BR-0805

## Acceptance criteria

### Main flow
```gherkin
@AC-0804-01 @main @BR-0805
Scenario: The comment is written at the start and again when the state changed
  # Verified by: extension/src/background/runs.test.ts::the comment is written at the start and again only when the state changed
  Given a run that the extension started from the ticket "SHOP-12"
  When the run starts
  Then the ticket gets one comment with the state of the run
  When a step of the run passes its gate
  Then that comment is written again, and the ticket still has one comment
```

### 2a. The comment is turned off
```gherkin
@AC-0804-02 @alt-2a @BR-0805
Scenario: No comment is written when the settings turn it off
  # Verified by: extension/src/background/runs.test.ts::no comment is written when the settings turn it off
  Given settings that turn the comment off
  When the extension starts a run from a ticket and reads its state
  Then the ticket system is not asked to write
```

### 2b. The ticket system refuses the comment
```gherkin
@AC-0804-03 @alt-2b
Scenario: A comment that the ticket system refuses leaves a note, and the run goes on
  # Verified by: extension/src/background/runs.test.ts::a comment that Jira refuses leaves a note, and the run goes on
  Given a requester who may not comment on the ticket
  When the extension starts a run from the ticket
  Then the run is started and kept
  And its state carries a note that says why the comment is missing
```

### 3a. The browser was closed
```gherkin
@AC-0804-04 @alt-3a
Scenario: Every run at work is read when the alarm fires
  # Verified by: extension/src/background/runs.test.ts::every run at work is read when the alarm fires
  Given two tickets with a run at work and no open ticket
  When the alarm of the extension fires
  Then the state of both runs is read
  And each comment whose state changed is written again
```

### 4a. Nothing changed
```gherkin
@AC-0804-05 @alt-4a @BR-0805
Scenario: A state that did not change writes nothing
  # Verified by: extension/src/background/runs.test.ts::the comment is written at the start and again only when the state changed
  Given a run whose comment holds its state
  When the extension reads the same state again
  Then the ticket system is not asked to write
```

## Traceability
- Commands: none of a person. The extension sends `POST /rest/api/2/issue/<key>/comment` and `PUT /rest/api/2/issue/<key>/comment/<id>` to Jira
- Code: `extension/src/jira/comment.ts` (`commentOf`, `writeComment`), `extension/src/background/runs.ts` (`refresh`, `watch`), `extension/src/background/main.ts`
- Documents: [What the ticket shows](../../start-from-a-ticket.md#4-what-the-ticket-shows)
