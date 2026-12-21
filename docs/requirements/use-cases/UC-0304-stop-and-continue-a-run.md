---
id: UC-0304
title: Stop and continue a run
primary_actor: requester
status: implemented
---
# UC-0304 Stop and continue a run

## Goal
The requester wants to stop a run before its end and continue it later, without the steps that passed being done again. The requester also wants to continue a run that failed or that waited for a person, after a file was repaired or an approval was given.

## Actors
- [requester](../actors/requester.md) (primary)
- [coding-agent](../actors/coding-agent.md)
- [approver](../actors/approver.md)

## Preconditions
- The packages are installed, and the factory definition and the installed contracts are valid.
- The workspace holds the record of the runs that were started in it.

## Main flow
1. The requester starts a run and names a step to stop after, as UC-0301 describes.
2. The gate of that step passes, and the factory records the run as stopped after that step, as asked.
3. The factory reports where the run stopped.
4. Later, the requester asks the factory to continue the run, by its id or as the newest run.
5. The factory reads the record of the run and finds that the run is not completed.
6. The factory leaves out the steps that passed or were skipped, and gives every other step a new count of attempts.
7. The factory starts the first step that has not passed: with its gate when its work was done, and else with its work.
8. The run goes on as UC-0301 describes, and the factory adds its attempts and its cost to the same record of the run.
9. The factory records the run as completed.

## Alternative flows
- 1a. The requester interrupts the run at the terminal: the factory cuts off the agent session or the gate that runs, starts no retry, and records the run as stopped at that step. The flow continues at step 3.
- 1b. The requester stops the run in the workbench: the workbench asks first, and stops the run only when the requester answers yes. The flow continues at step 3, and in step 4 the requester continues the run in the workbench.
- 1c. The requester quits the workbench while a run goes on: the workbench asks first, stops the run, and when it closes it prints how the run stands and how to continue it. The flow continues at step 4.
- 1d. In the workbench, the step to stop after comes before the step to start at: the workbench says so and records no run. The use case ends.
- 4a. The run failed, and a person repaired a file before the requester continues it: the factory starts the failed step with its gate when its work was done, goes on when the gate passes, and else gives the findings to the work with a new count of attempts. The flow continues at step 8.
- 4b. The run waited for approval, and the approver decided as UC-0401 describes: the factory starts the waiting step with its gate, which passes on the approval without new work. The flow continues at step 8.
- 4c. The requester gives a request, the file of a request or a step to start at together with the run to continue: the factory reports a configuration error. The use case ends.
- 5a. The run is completed: the factory reports a configuration error, because there is nothing to continue. The use case ends.
- 5b. No run has that id, or the workspace has no run: the factory reports a configuration error that says the run does not exist, or how to start one. The use case ends.
- 7a. The work of the step was not done, for example because the run gave up on a failed action: the factory starts the step with a new session of its agent and runs its actions again. The flow continues at step 8.

## Postconditions
- The run has one record, which holds the attempts and the cost of every part of the run.
- The steps that passed before the stop were not done again.
- The record of the run says completed.

## Business rules
- BR-0202
- BR-0206

## Acceptance criteria

### Main flow
```gherkin
@AC-0304-01 @main @BR-0206
Scenario: A run stops after a named step and continues without doing it again
  # Verified by: cli/internal/cli/produce_test.go::TestProduceStopsWhereAskedAndResumes
  Given a valid factory whose first step has guidance
  When the requester starts a run and asks it to stop after the first step
  Then the factory records the run as stopped
  When the requester continues the newest run
  Then the run completes
  And no second agent session starts at the first step
```

### 1a. Interrupt the run
```gherkin
@AC-0304-02 @alt-1a
Scenario: An interrupted run is recorded as stopped
  # Verified by: core/runner/runner_test.go::TestACancelledRunStopsAndCanBeResumed
  Given a run whose first agent session is at work
  When the requester interrupts the run
  Then the factory records the run as stopped
  And no further session starts
```

### 1b. Stop in the workbench
```gherkin
@AC-0304-03 @alt-1b
Scenario: The workbench asks before it stops a run, and the run can go on later
  # Verified by: cli/internal/tui/run_test.go::TestStopAsksFirstAndTheRunCanGoOnLater
  Given the workbench shows a run whose agent is at work
  When the requester asks to stop the run and answers no
  Then the run goes on
  When the requester asks to stop the run and answers yes
  Then the workbench shows the step and the run as interrupted
  And the factory records the run as stopped
  When the requester asks to continue the run
  Then the same run completes, with one record
```

### 1c. Quit the workbench while a run goes on
```gherkin
@AC-0304-04 @alt-1c
Scenario: Quitting the workbench stops the run first
  # Verified by: cli/internal/tui/run_test.go::TestQuitWhileARunGoesOnStopsTheRunBeforeTheWorkbenchCloses
  Given the workbench shows a run whose agent is at work
  When the requester quits and confirms
  Then the factory records the run as stopped
  And the workbench closes and prints how to continue the run
```

### 1d. Stop before the start
```gherkin
@AC-0304-05 @alt-1d
Scenario: The workbench refuses a run that would stop before it starts
  # Verified by: cli/internal/tui/request_test.go::TestARunCannotStopBeforeItStarts
  Given the screen of a new run in the workbench
  When the requester chooses to start at the last step and to stop after the first step
  Then the workbench says that the run would stop before it starts
  And no run is recorded
```

### 4a. Continue a failed run
```gherkin
@AC-0304-06 @alt-4a @BR-0206
Scenario: A continued run starts a failed step with its gate
  # Verified by: core/runner/runner_test.go::TestAResumedRunStartsAFailedStepWithItsGate
  Given a run that failed because the work of its first step did not pass the gate in three attempts
  And a person who repaired the file by hand
  When the requester continues the run
  Then the gate of the first step passes without a new session at that step
  And the run completes
```

### 4b. Continue after an approval
```gherkin
@AC-0304-07 @alt-4b @BR-0206
Scenario: An approval lets a waiting run continue without new work
  # Verified by: core/runner/runner_test.go::TestAMissingApprovalPausesTheRunAndAnApprovalResumesIt
  Given a run that waits for approval at its last gate
  And an approval for the files as they are
  When the requester continues the run
  Then the run completes
  And no new agent session starts
```

### 4c. A request together with the run to continue
```gherkin
@AC-0304-08 @alt-4c
Scenario: A request cannot be given together with the run to continue
  # Verified by: cli/internal/cli/produce_test.go::TestProduceRefusesAnIntentBesideARequest
  Given a workspace with a run
  When the requester gives a request as one value and asks to continue the newest run
  Then the factory reports a configuration error that says to give one of them
```

### 5a. A completed run
```gherkin
@AC-0304-09 @alt-5a
Scenario: A completed run cannot be continued
  # Verified by: cli/internal/cli/produce_test.go::TestProduceStopsWhereAskedAndResumes
  Given a run that is completed
  When the requester asks to continue it
  Then the factory reports a configuration error that says there is nothing to continue
```

### 5b. No such run
```gherkin
@AC-0304-10 @alt-5b
Scenario: A run that does not exist is reported
  # Verified by: core/journal/journal_test.go::TestMissingRunsAreReported
  Given a workspace without runs
  When the factory looks for the newest run, or for a run by its id
  Then it says how to start a run, or that the run does not exist
  And an id that leaves the folder of the runs is refused
```

### 7a. The work was not done
```gherkin
@AC-0304-11 @alt-7a @BR-0202
Scenario: A continued run does the work of a step again when the run gave up on its action
  # Verified by: core/runner/runner_test.go::TestARunThatGaveUpOnAFailedActionRunsTheAgentAndTheActionAgainWhenResumed
  Given a run that failed because an action of its first step still failed after the last attempt
  When the action works again and the requester continues the run
  Then the factory starts a new session at the first step and runs its action once more
  And the run completes
```

## Traceability
- Commands: `factory produce "<request>" --until <loop/step>`, `factory produce --resume <run-id>`, `factory produce --resume latest`, Ctrl-C during `factory produce`; the keys `s` and `r` and quitting on the workbench screen `Run`; `Start at` and `Stop after` on the workbench screen `New run`; `factory stop` for a run at work (UC-0310); in the web UI `Continue the run` and the factory command `resume`, which the web API runs as `POST /runs/{id}/continue`
- Code: `api/internal/runs/runs.go` (`Continue`), `cli/internal/cli/produce.go`, `core/ops/ops.go` (`LoadRun`, `Resumable`), `core/runner/runner.go` (`Run`, `step`), `core/journal`, `cli/internal/tui/run.go`, `cli/internal/tui/request.go`
- Documents: [Stop, continue and look at a run](../../run-the-factory.md#stop-continue-and-look-at-a-run), [Watch a run](../../run-the-factory.md#watch-a-run), [The workbench](../../run-the-factory.md#the-workbench)
