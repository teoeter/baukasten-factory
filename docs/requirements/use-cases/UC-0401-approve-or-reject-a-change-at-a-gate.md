---
id: UC-0401
title: Approve or reject a change at a gate
primary_actor: approver
status: implemented
---
# UC-0401 Approve or reject a change at a gate

## Goal
The approver decides whether a change may pass a gate that waits for a person. An approval lets the run go on. A rejection sends the change back to the work with a reason.

## Actors
- [approver](../actors/approver.md) (primary)
- [requester](../actors/requester.md)

## Preconditions
- A package adds an approval check to a gate of the factory.
- A run waits at that gate for an approval, because no blocking check of the gate failed.
- The files that the approval check covers exist in the workspace.

## Main flow
1. The approver asks the factory to approve, under their name, without naming a gate.
2. The factory finds the gate that the newest run waits at.
3. The factory records an approval for each approval check of that gate, bound to the names and the contents of the files that the check covers as they are now.
4. The factory names each approval check it recorded with the number of its files, and says how to continue the run.
5. The requester continues the run.
6. The factory starts the waiting step with its gate, the approval check passes, and the run goes on with the next step.

## Alternative flows
- 1a. The approver rejects and gives a reason: the factory records a rejection with the reason in place of an approval. The flow continues at step 4.
- 1b. The approver rejects without a reason: the factory refuses with a configuration error and records nothing. The use case ends.
- 1c. The approver names the gate: the factory decides at that gate, also when no run waits there, and at step 4 it names no run to continue. The flow continues at step 3.
- 1d. The approver names one approval check of the gate: the factory records the decision for that check only. The flow continues at step 3.
- 1e. The approver approves in the workbench: the workbench asks the approver to confirm, records the approval for every approval check of the gate and continues the run itself. The flow continues at step 6.
- 1f. The approver answers anything but yes in the workbench: nothing is recorded and the run keeps waiting. The use case ends.
- 1g. The approver rejects in the workbench: the workbench asks for a reason, refuses an empty one, records the rejection and continues the run itself. The flow continues at step 6.
- 2a. No run is recorded, or the newest run waits at no gate: the factory refuses with a configuration error and records nothing. The use case ends.
- 3a. The approver names only a loop or only a step, a gate that the factory does not have, a gate without an approval check, or a check that the gate does not have: the factory refuses with a configuration error and records nothing. The use case ends.
- 3b. No file matches what an approval check covers: the factory refuses with a configuration error, because there is nothing to decide on. The decisions it recorded for the approval checks before that one stay. The use case ends.
- 6a. The decision is a rejection and the step has work: the gate fails with the reason as a finding, the work of the step is done again with that finding, and the new result waits for an approval again. The use case ends.
- 6b. The decision is a rejection and the step has no work: the gate fails with the reason as a finding, and the run fails. The use case ends.
- 6c. The files changed after the decision: the approval check waits again, and the gate waits for a new decision. The use case ends.
- 6d. A blocking check of the gate fails before the approval check: the factory skips the approval check, and the gate fails. The use case ends.

## Postconditions
- The decision is kept with the records of the factory, with the name of the approver, the time and a digest of the files it covers.
- The gate passes while the files keep the content that was approved.
- The run went on past the gate without new work at the waiting step.

## Business rules
- BR-0201
- BR-0203
- BR-0206
- BR-0401
- BR-0405

## Acceptance criteria

### Main flow
```gherkin
@AC-0401-01 @main @BR-0206
Scenario: An approval lets a waiting run go on to its end
  # Verified by: cli/internal/cli/produce_test.go::TestAnApprovalPausesTheRunUntilAPersonApproves
  Given a run that waits at a gate with one approval check that covers two files
  When the approver approves under the name "ana" without naming a gate
  Then the factory says that the check was approved at that gate for ana for 2 files
  And it says how to continue the run
  When the requester continues the run
  Then the run completes without a new agent session
```

### 1a. Reject with a reason
```gherkin
@AC-0401-02 @alt-1a
Scenario: A rejection is recorded with its reason
  # Verified by: core/ops/ops_test.go::TestARejectionNeedsAReason
  Given a run that waits at a gate with one approval check
  When the approver rejects with the reason "UC-002 misses the refund."
  Then the factory records a rejection for that check
  And the record holds the reason "UC-002 misses the refund."
```

### 1b. Reject without a reason
```gherkin
@AC-0401-03 @alt-1b
Scenario: A rejection without a reason is refused
  # Verified by: cli/internal/cli/produce_test.go::TestARejectionNeedsAReasonAndFailsAGateWithoutWork
  Given a run that waits at a gate with one approval check
  When the approver rejects without a reason
  Then the command reports a configuration error that asks for a reason
  And no decision is recorded
```

### 1c. Name the gate
```gherkin
@AC-0401-04 @alt-1c
Scenario: An approval at a named gate counts when no run waits there
  # Verified by: cli/internal/cli/produce_test.go::TestGateWaitsForAnApprovalWithExitCode3
  Given a gate with one approval check and no run that waits at it
  And the gate reports that it waits for approval
  When the approver approves at that gate by its loop and its step
  Then the factory records the approval
  And the gate passes when it runs again
```

### 1d. Name one check
```gherkin
@AC-0401-05 @alt-1d
Scenario: A decision for one named check leaves the other checks of the gate open
  # Verified by: nothing yet
  Given a gate with two approval checks
  When the approver approves one of them by its package and its name
  Then the factory records the approval for that check only
  And the other approval check still waits
```

### 1e. Approve in the workbench
```gherkin
@AC-0401-06 @alt-1e
Scenario: The workbench asks first and then lets the run go on
  # Verified by: cli/internal/tui/run_test.go::TestApproveAsksFirstAndThenTheRunGoesOnToItsEnd
  Given the workbench shows a run that waits at a gate for an approval
  When the approver asks to approve
  Then the workbench asks whether to approve the check for its files, as the approver
  And nothing is recorded yet
  When the approver answers yes
  Then the approval is recorded under the name of the approver
  And the run goes on and completes
```

### 1f. Do not confirm in the workbench
```gherkin
@AC-0401-07 @alt-1f
Scenario: Any answer but yes approves nothing
  # Verified by: cli/internal/tui/run_test.go::TestAnyAnswerButYesApprovesNothing
  Given the workbench asks whether to approve at a gate
  When the approver answers no, or closes the question
  Then no approval is recorded
  And the run still waits for an approval at that gate
```

### 1g. Reject in the workbench
```gherkin
@AC-0401-08 @alt-1g @BR-0203
Scenario: The workbench asks for the reason of a rejection and sends the run back
  # Verified by: cli/internal/tui/run_test.go::TestARejectionAsksForItsReasonAndSendsTheRunBack
  Given the workbench shows a run that waits at the gate of a step without an agent
  When the approver asks to reject and gives no reason
  Then the workbench says that a rejection needs a reason, and records nothing
  When the approver gives the reason "UC-002 misses the refund."
  Then the rejection is recorded with that reason
  And the run fails at that gate and shows the reason
```

### 2a. No run waits
```gherkin
@AC-0401-09 @alt-2a
Scenario: Without a recorded run an approval that names no gate is refused
  # Verified by: cli/internal/cli/produce_test.go::TestApproveNamesWhatItCannotDo
  Given a workspace with no recorded run
  When the approver approves without naming a gate
  Then the command reports a configuration error
```

### 3a. A gate or check that cannot be decided
```gherkin
@AC-0401-10 @alt-3a
Scenario: A gate or check that the factory cannot decide is refused
  # Verified by: cli/internal/cli/produce_test.go::TestApproveNamesWhatItCannotDo
  Given a factory with no approval check
  When the approver names only a loop, a gate that the factory does not have, or a gate without an approval check
  Then the command reports a configuration error each time
  When a package adds one approval check to the gate of the review step
  And the approver names a check that this gate does not have
  Then the command reports a configuration error that names that check
```

### 3b. No file to decide on
```gherkin
@AC-0401-11 @alt-3b
Scenario: An approval check that covers no file cannot be decided
  # Verified by: nothing yet
  Given a gate whose approval check covers files that do not exist
  When the approver approves at that gate
  Then the command reports a configuration error that says there is nothing to decide on
  And no decision is recorded for that check
```

### 6a. A rejection sends the work back
```gherkin
@AC-0401-12 @alt-6a @BR-0201 @BR-0401
Scenario: A rejection goes back to the work and the new result needs a new approval
  # Verified by: core/runner/runner_test.go::TestARejectionGoesBackToTheWorkAndTheNewResultNeedsApprovalAgain
  Given a run that waits for an approval at the gate of a step with an agent
  And a rejection with the reason "The refund rule is missing." is recorded for that gate
  When the run continues
  Then a second agent session starts and is given the reason
  And the run waits again for an approval of the new files
```

### 6b. A rejection at a step without work
```gherkin
@AC-0401-13 @alt-6b @BR-0203
Scenario: A rejection at a step without an agent fails the run
  # Verified by: cli/internal/cli/produce_test.go::TestARejectionNeedsAReasonAndFailsAGateWithoutWork
  Given a run that waits for an approval at the gate of a step without an agent
  And the approver rejected with the reason "UC-002 has no test." under the name "ana"
  When the requester continues the run
  Then the command reports a failure
  And the output shows the reason as a finding rejected by ana
```

### 6c. The files changed after the decision
```gherkin
@AC-0401-14 @alt-6c @BR-0401
Scenario: A change to the approved files makes the gate ask again
  # Verified by: cli/internal/cli/produce_test.go::TestGateWaitsForAnApprovalWithExitCode3
  Given an approval recorded at a gate, and the gate passes
  When a file that the approval covers changes
  And the gate runs again
  Then the command reports that it waits for approval
```

### 6d. A blocking check fails first
```gherkin
@AC-0401-15 @alt-6d @BR-0405
Scenario: An approval is not asked for after a blocking failure
  # Verified by: core/gate/approval_test.go::TestAnApprovalIsNotAskedForAfterABlockingFailure
  Given a gate with a blocking judge and an approval check
  When the judge fails
  Then the approval check is skipped and is not asked
  And the gate fails
```

## Traceability
- Commands: `factory approve [--loop <loop> --step <step>] [--check <package/check>] [--reject --reason "<reason>"] [--by <name>]`, `factory produce --resume <run-id>`, the keys `a`, `x` and `o` of the workbench (`factory ui`)
- Code: `cli/internal/cli/produce.go` (`approveCmd`), `core/ops/approve.go`, `core/check/approval.go`, `core/gate/run.go`, `core/runner/runner.go`, `cli/internal/tui/run.go`
- Documents: [Approve or reject](../../run-the-factory.md#approve-or-reject), [The workbench](../../run-the-factory.md#the-workbench)
