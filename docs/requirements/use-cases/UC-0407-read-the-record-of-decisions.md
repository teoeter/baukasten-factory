---
id: UC-0407
title: Read the record of decisions
primary_actor: approver
status: implemented
---
# UC-0407 Read the record of decisions

## Goal
The approver wants to read who decided what at the gates of the factory, when, and for which content.

## Actors
- [approver](../actors/approver.md) (primary)
- [factory-operator](../actors/factory-operator.md)

## Preconditions
- The person has opened the web UI, as UC-0701 describes.

## Main flow
1. The approver opens the record of decisions.
2. The web UI lists every decision, the newest first: when it was given, by whom, whether it approved or rejected, the run and the gate, the number of files and their digest, the reason of a rejection, and what followed for the run.
3. The web UI says how many decisions the record holds, and how many of them approved and rejected.

## Alternative flows
- 2a. No decision was recorded: the web UI says so. The use case ends.
- 2b. A file changed after an approval, and the gate asked again: the web UI shows the first approval with the note that it no longer counted, and the later decision as a line of its own. The flow continues at step 3.

## Postconditions
- The approver saw every decision of the workspace.
- Nothing changed.

## Business rules
- BR-0401
- BR-0407

## Acceptance criteria

### Main flow
```gherkin
@AC-0407-01 @main @BR-0407
Scenario: The record shows each decision with its person and its digest
  # Verified by: web/src/inbox/RecordSheet.test.tsx::the record shows each decision with its person, its time, its run and its digest
  Given an approval of one person and a rejection of another, at two runs
  When the approver opens the record of decisions
  Then the web UI shows both, the newest first
  And each has the person, the time, the run, the gate, the number of files and the digest
  And the rejection has its reason
```

### 2a. No decision
```gherkin
@AC-0407-02 @alt-2a
Scenario: An empty record says that nothing was decided
  # Verified by: web/src/inbox/RecordSheet.test.tsx::an empty record says that nothing was decided
  Given a workspace without a decision
  When the approver opens the record of decisions
  Then the web UI says that no decision was recorded
```

### 2b. An approval that no longer counted
```gherkin
@AC-0407-03 @alt-2b @BR-0401 @BR-0407
Scenario: Both decisions at one check are kept
  # Verified by: web/src/inbox/RecordSheet.test.tsx::both decisions at one check are kept, and the first says that it no longer counted
  Given an approval, a change to a file it covered, and a second approval at the same check
  When the approver opens the record of decisions
  Then the web UI shows both approvals, each with its digest
  And it says that the first no longer counted after the file changed
```

## Traceability
- Commands: `factory decisions` prints every decision, the newest first. In the web UI: the address `/inbox/record`, and `Decided today` under the list of the inbox.
- Code: `core/check/approval.go` (`Decided`, `LogDecision`, `Decisions`) keeps the log `.factory/approvals/decisions.jsonl`, `core/ops/approve.go` (`Decisions`), `cli/internal/cli/decide.go`. `api/internal/view/decision.go` (`Decisions`) adds the title and the status of the run and says which approval no longer counted, `api/internal/server/decide.go` has the route `GET /decisions`. `web/src/inbox/RecordSheet.tsx`.
- Documents: [UX specification](../../architecture/ux/README.md), artboards "The record of decisions". ADR-0041 says where the decisions are kept.
