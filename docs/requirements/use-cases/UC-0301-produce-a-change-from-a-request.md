---
id: UC-0301
title: Produce a change from a request
primary_actor: requester
status: implemented
---
# UC-0301 Produce a change from a request

## Goal
The requester wants a change built from one request, through every step of the factory, without a command for each step. Each step is done by a coding agent and checked by the gate of the step.

## Actors
- [requester](../actors/requester.md) (primary)
- [coding-agent](../actors/coding-agent.md)
- [judge-model](../actors/judge-model.md)
- [version-control](../actors/version-control.md)

## Preconditions
- The packages are installed, and the factory definition and the installed contracts are valid.
- The settings of the run are valid for the steps of the factory.
- The workspace has no changes that are not committed.

## Main flow
1. The requester gives the factory a change request: a sentence, or the text of an intent.
2. The factory checks the factory definition, the installed contracts and the settings of the run.
3. The factory reads what the run starts from: the commit of the workspace, the installed packages and the version of the engine.
4. The factory records a new run, with one step for each gate in the order of the factory.
5. The factory takes the next step, and for a step that runs a loop it takes the steps of that loop first and the gate of the step after them.
6. The factory resolves the brief of the step: its instructions, its skills and its actions.
7. The factory gives the step the tools that the settings of the run give it and the tools that its guidance needs, without the tools that the settings deny.
8. The factory starts a new session of the coding agent with the brief, the checks of the gate, the change request, the reports of the earlier steps and the protected paths.
9. The coding agent does the work of the step and ends with a report.
10. The factory compares the protected paths with how they were before the session and finds no change.
11. The factory runs the actions of the step, in the order of the contract.
12. The factory runs the gate of the step, and tells its checks the change request and the files that the run changed.
13. The gate passes, and the factory records the step as passed, keeps the summary of the run and goes on at step 5.
14. After the gate of the last step passed, the factory records the run as completed.
15. The factory reports how the run ended: the request, the cost, the number of agent sessions and the status of each step.

## Alternative flows
- 1a. The request is in a file, such as an intent: the factory reads the request from the file, and records the file with the run when the file is in the workspace. The flow continues at step 2.
- 1b. The requester gives no request, or an empty request: the factory reports a configuration error and records no run. The use case ends.
- 1c. The requester gives the request as one value that looks like the path of a file, and no such file exists: the factory reports a configuration error and records no run. The use case ends.
- 1d. The requester names a step to start at: after step 4, the factory records the steps before that step as skipped, so that their work and their gates do not run, and step 5 takes that step first.
- 1e. The step to start at, or to stop after, is not a step of the factory: the factory reports a configuration error and records no run. The use case ends.
- 1f. The requester starts the run in the workbench: the workbench starts the same run and shows it as UC-0303 describes. The flow continues at step 2.
- 1g. The requester gives the request in two ways at once, for example as one value and as a file: the factory reports a configuration error and records no run. The use case ends.
- 1h. The requester gives the web API an intent that is not saved yet, with the request to start: the factory does steps 2 and 3, saves the intent below the folder of the intents as UC-0201 describes, reads the request from that file and records the file with the run. The flow continues at step 4.
- 1i. The intent of flow 1h does not meet the rules of an intent, or the run cannot start: the factory says why, saves no intent and records no run. The use case ends.
- 1j. A run is at work in the workspace: the factory records no run, names the run at work and says that a second run needs a run workspace, as UC-0311 describes. The use case ends.
- 2a. The factory definition, a contract or the settings of the run are not valid: the factory reports a configuration error and records no run. The use case ends.
- 3a. The workspace has changes that are not committed: the factory names them, reports a configuration error and records no run. The use case ends.
- 3b. The requester allows changes that are not committed: the factory records that the run started with such changes. The flow continues at step 4.
- 3c. The workspace is not under version control: the factory records no commit, and every gate of the run treats every file as changed. The flow continues at step 4.
- 3d. In the workbench, the workspace has changes that are not committed: the workbench asks first, starts the run only when the requester answers yes, and records the changes with the run. The flow continues at step 4.
- 5a. The step runs a loop and a task file of the change names its tasks: the factory runs the loop once for each task, as UC-0302 describes. The flow continues at step 12 with the gate of the step.
- 6a. No installed package gives the step an instruction or a skill: the factory starts no agent and continues at step 11 for the actions of the step, or at step 12 when the step has none.
- 8a. The sessions of the run have used up its cost limit: the factory starts no session and records the run as failed for its budget. The use case ends.
- 9a. The session ends with an error: the factory counts it as an attempt, runs no gate, and starts the next session with the error at step 8, or records the run as failed when the attempts are used up.
- 10a. The session changed a protected path: the factory records the run as failed for integrity and names the changed files, without a retry and without the gate. The use case ends.
- 11a. An action fails after the session: the factory runs no gate and gives the findings of the action to the next session at step 8, or records the run as failed when the attempts are used up.
- 11b. An action fails at a step without an agent: the factory records the run as failed for the action. The use case ends.
- 11c. An action changed a protected path: the factory records the run as failed for integrity and names the changed files, without the gate. The use case ends.
- 12a. The gate fails and the step has attempts left: the factory gives the findings of the gate to the next session of the step at step 8.
- 12b. The gate of a step that runs a loop fails and the step has passes left: the factory runs the loop again from its first step, with a new count of attempts at each step, and gives the findings of the gate to its agents.
- 12c. The gate fails, the attempts of the step are used up and its loop has no return left: the factory records the step and the run as failed at the gate and reports a failure. The use case ends.
- 12d. The gate fails at a step without an agent and its loop has no return left: the factory records the run as failed at once, because no agent can repair the findings, and reports a failure. The use case ends.
- 12f. A check of the gate fails, the settings of the run name an earlier step of the same loop for that check, and the loop has a return left: the factory records the return, puts the steps from that step up to this one back to the start with a new count of attempts, and gives the findings of the gate to their agents. The checks at the gates of the steps before this one are told that their step runs again. The flow continues at step 5 with that earlier step.
- 12g. The gate fails after the last attempt of the step, or at a step without an agent, and the loop has a return left: the factory records the return and runs the loop again from its first step, as flow 12f describes for a named step.
- 12e. The gate waits for the approval of a person: the factory records the run as waiting at that gate and reports that it waits for approval. The run goes on as UC-0401 and UC-0304 describe.

## Postconditions
- The record of the run says completed, and every step passed or was skipped.
- The record keeps every attempt: what the agent was given, its report, the result of the gate, the cost and the session.
- The record of the run names what the run started from: the commit, the installed packages and the version of the engine.
- The summary of the run is kept with its record.

## Business rules
- BR-0005
- BR-0201
- BR-0202
- BR-0203
- BR-0204
- BR-0205
- BR-0207
- BR-0208
- BR-0219
- BR-0220
- BR-0221
- BR-0222
- BR-0227
- BR-0228
- BR-0301
- BR-0302
- BR-0303
- BR-0402
- BR-0405
- BR-0601

## Acceptance criteria

### Main flow
```gherkin
@AC-0301-01 @main @BR-0005 @BR-0207
Scenario: A request goes through every step of the factory and the run completes
  # Verified by: cli/internal/cli/produce_test.go::TestProduceRunsAChangeThroughTheFactory
  Given a valid factory in which an installed package gives guidance to the first step only
  And a workspace without changes that are not committed
  When the requester gives the factory a change request
  Then the factory starts one agent session, at the step that has guidance
  And every gate of the factory passes
  And the factory records one run as completed
  And it reports the cost of the run and its agent sessions
```

### 1a. The request is in a file
```gherkin
@AC-0301-02 @alt-1a
Scenario: The factory reads the request from a file
  # Verified by: cli/internal/cli/produce_test.go::TestProduceReadsTheRequestFromAFile
  Given a file whose text is a change request of two lines
  When the requester gives the factory that file as the request
  Then the factory records a run with the text of the file as its request
  And the run completes
```

### 1b. No request
```gherkin
@AC-0301-03 @alt-1b
Scenario: A run needs a change request
  # Verified by: cli/internal/cli/produce_test.go::TestProduceNeedsARequest
  Given a valid factory
  When the requester gives no request, or a request of blanks only
  Then the factory reports a configuration error
```

### 1c. A path without a file
```gherkin
@AC-0301-04 @alt-1c
Scenario: A value that looks like a missing file is not taken as the request
  # Verified by: core/ops/intent_test.go::TestAnIntentThatLooksLikeAMissingFileIsRefused
  Given a workspace without the file that a value names
  When the requester gives that value as the request
  Then the factory refuses it and names the missing file
  And no run is recorded
```

### 1d. Start at a named step
```gherkin
@AC-0301-05 @alt-1d
Scenario: The steps before the step to start at are skipped
  # Verified by: core/runner/runner_test.go::TestFromSkipsTheStepsBeforeIt
  Given a factory whose first step has guidance
  When the requester starts a run at a later step of the inner loop
  Then the factory records the first step as skipped and starts no agent there
  And the run completes from the named step on
```

### 1e. An unknown step
```gherkin
@AC-0301-06 @alt-1e
Scenario: A step that the factory does not have is a configuration error
  # Verified by: cli/internal/cli/produce_test.go::TestProduceNeedsARequest
  Given a factory whose outer loop has no step called deploy
  When the requester starts a run at that step, or stops it after a step written without its loop
  Then the factory reports a configuration error
```

### 1f. Start in the workbench
```gherkin
@AC-0301-07 @alt-1f
Scenario: The workbench starts the run and shows it
  # Verified by: cli/internal/tui/request_test.go::TestTheStartButtonStartsTheRunAndShowsIt
  Given the workbench on the screen of a new run
  When the requester writes a request and chooses to start the run
  Then the factory records one run with that request
  And the run completes
  And the workbench shows the run as completed
```

### 1g. A request in two ways
```gherkin
@AC-0301-26 @alt-1g
Scenario: A request given in two ways at once is refused
  # Verified by: cli/internal/cli/produce_test.go::TestProduceRefusesAnIntentBesideARequest
  Given a valid factory
  When the requester gives the request as one value and also as an argument, or also as a file
  Then the factory reports a configuration error that says to give one of them
```

### 1h. An intent that is saved with the start
```gherkin
@AC-0301-27 @alt-1h
Scenario: One request to the web API saves an intent and starts the run from it
  # Verified by: api/internal/server/intents_test.go::TestOneRequestSavesAnIntentAndStartsARunFromIt
  Given a valid factory and an intent that meets the rules and is not saved
  When the requester asks the web API to start a run and gives the intent with the request
  Then the factory saves the intent below the folder of the intents
  And the factory records a run whose request is the text of that file, and names the file
```

### 1i. Nothing is saved when the run does not start
```gherkin
@AC-0301-28 @alt-1i
Scenario: An intent given with the start is not saved when the run does not start
  # Verified by: api/internal/server/intents_test.go::TestAnIntentIsNotSavedWhenItsRunDoesNotStart
  Given a valid factory and an intent that is not saved
  When the requester gives the intent with the request to start, and the intent does not meet the rules, a step to stop after is unknown, the workspace has changes that are not committed, or another run is at work
  Then the web API says why
  And the factory saves no intent and records no run
```

### 2a. A configuration that is not valid
```gherkin
@AC-0301-08 @alt-2a
Scenario: Settings for a step that the factory does not have stop the run before it starts
  # Verified by: cli/internal/cli/produce_test.go::TestProduceRejectsRunnerSettingsForAnUnknownStep
  Given settings of the run for a step that the factory does not have
  When the requester gives the factory a change request
  Then the factory reports a configuration error that names the step
```

### 3a. Changes that are not committed
```gherkin
@AC-0301-09 @alt-3a @BR-0208
Scenario: A workspace with changes that are not committed is refused
  # Verified by: cli/internal/cli/produce_test.go::TestProduceRefusesAWorkspaceWithChangesThatAreNotCommitted
  Given a workspace under version control with a file changed after the last commit
  When the requester gives the factory a change request
  Then the factory reports a configuration error that names the changed file and how to allow it
  And no run is recorded and no agent starts
```

### 3b. Changes are allowed
```gherkin
@AC-0301-10 @alt-3b @BR-0208
Scenario: A run that the requester allows to start with changes records them
  # Verified by: cli/internal/cli/produce_test.go::TestProduceRefusesAWorkspaceWithChangesThatAreNotCommitted
  Given a workspace under version control with a file changed after the last commit
  When the requester gives the factory a change request and allows the changes
  Then the run completes
  And the record of the run says that it started with changes that were not committed
```

### 3c. No version control
```gherkin
@AC-0301-11 @alt-3c
Scenario: A run starts in a workspace that is not under version control
  # Verified by: cli/internal/cli/produce_test.go::TestProduceRunsInAWorkspaceThatIsNotInARepository
  Given a workspace that is not under version control
  When the requester gives the factory a change request
  Then the run completes
  And the record of the run names the installed packages and no commit
```

### 3d. The workbench asks about changes
```gherkin
@AC-0301-12 @alt-3d @BR-0208
Scenario: The workbench asks before it starts a run in a workspace with changes
  # Verified by: cli/internal/tui/request_test.go::TestAWorkspaceWithChangesAsksBeforeARunStarts
  Given a workspace under version control with a file changed after the last commit
  When the requester starts a run in the workbench
  Then the workbench asks first and names the changed file
  And an answer other than yes records no run
  And the answer yes records a run that says it started with changes
```

### 5a. A loop with tasks
```gherkin
@AC-0301-13 @alt-5a
Scenario: A step whose loop has a task file runs the loop once for each task
  # Verified by: core/runner/tasks_test.go::TestEachTaskRunsTheInnerLoopOnceInTheOrderOfItsNeeds
  Given a step that runs a loop and a task file with two tasks
  When the run reaches that step
  Then the factory runs the loop once for each task
  And then runs the gate of the step
  And the run completes
```

### 6a. A step without guidance
```gherkin
@AC-0301-14 @alt-6a @BR-0005
Scenario: A step without guidance starts no agent and runs its actions
  # Verified by: core/runner/runner_test.go::TestAStepWithActionsOnlyStartsNoAgentAndIsRecorded
  Given a step that has an action and no instruction or skill
  When the run reaches that step
  Then the factory starts no agent at that step
  And it runs the action and records it as one attempt of the step
  And the run completes
```

### 8a. The cost limit is used up
```gherkin
@AC-0301-15 @alt-8a @BR-0204
Scenario: The run fails when its sessions have spent its cost limit
  # Verified by: core/runner/runner_test.go::TestTheRunBudgetLimitsEverySessionAndThenStopsTheRun
  Given settings of the run with a cost limit of 1 dollar
  And an agent whose session costs 0.60 dollars and whose work fails the gate
  When the run reaches its third attempt
  Then the factory starts no third session
  And it records the run as failed for its budget
  And the second session got only what was left of the limit
```

### 9a. The session ends with an error
```gherkin
@AC-0301-16 @alt-9a @BR-0202
Scenario: A session that ends with an error counts as an attempt and skips the gate
  # Verified by: core/runner/runner_test.go::TestAnAgentErrorCountsAsAnAttemptAndSkipsTheGate
  Given an agent whose first session ends with a time-out
  When the run reaches the first step
  Then the factory records the attempt with its error and its cost and runs no gate
  And the second session is told the error and that it is attempt 2 of 3
  And the run completes
```

### 10a. A protected path changed in a session
```gherkin
@AC-0301-17 @alt-10a @BR-0301 @BR-0302
Scenario: An agent that changes a protected file ends the run without a retry
  # Verified by: core/runner/runner_test.go::TestAnAgentThatChangesAProtectedFileStopsTheRun
  Given an agent that changes the contract of an installed package
  When the session ends
  Then the factory records the run as failed for integrity and names the changed file
  And it runs no gate and starts no further session
```

### 11a. An action fails after the session
```gherkin
@AC-0301-18 @alt-11a @BR-0202
Scenario: The findings of a failed action go back to the agent
  # Verified by: core/runner/runner_test.go::TestAFailedActionSendsItsFindingsBackToTheAgent
  Given a step with guidance and an action that fails the first time
  When the action fails after the first session
  Then the factory runs no gate for that attempt
  And the second session is told the findings of the action and that it is attempt 2 of 3
  And the run completes
```

### 11b. An action fails at a step without an agent
```gherkin
@AC-0301-19 @alt-11b
Scenario: A failed action at a step without an agent fails the run
  # Verified by: core/runner/runner_test.go::TestAFailedActionAtAStepWithoutAnAgentFailsTheRun
  Given a step with an action and without guidance
  When the action fails
  Then the factory records the step as failed and the run as failed for the action
  And the record names the action and its finding
```

### 11c. A protected path changed by an action
```gherkin
@AC-0301-20 @alt-11c @BR-0301 @BR-0302
Scenario: An action that changes a protected file ends the run
  # Verified by: core/runner/runner_test.go::TestAnActionThatChangesAProtectedFileStopsTheRun
  Given an action that changes a protected file
  When the action ends
  Then the factory records the run as failed for integrity and names the action and the file
  And it runs no gate
```

### 12a. The findings go back to the agent
```gherkin
@AC-0301-21 @alt-12a @BR-0201
Scenario: A failed gate sends its findings to the next session of the step
  # Verified by: core/runner/runner_test.go::TestAFailedGateSendsItsFindingsBackToTheAgent
  Given an agent whose first try fails the gate of the first step
  When the gate fails
  Then the second session is told the findings and that it is attempt 2 of 3
  And the gate passes after the second session
  And the run completes
```

### 12b. The loop runs again
```gherkin
@AC-0301-22 @alt-12b @BR-0201
Scenario: A failed gate after a loop runs the loop again
  # Verified by: core/runner/runner_test.go::TestAFailedGateAfterALoopRunsTheLoopAgain
  Given a step that runs an inner loop whose result fails the gate of the step the first time
  When the gate of the step fails
  Then the factory runs the inner loop a second time
  And its agent is told the findings of the gate and that it is attempt 1 of 3
  And the run completes after two passes of the loop
```

### 12c. The attempts are used up
```gherkin
@AC-0301-23 @alt-12c @BR-0202
Scenario: A run fails when the attempts of a step are used up
  # Verified by: core/runner/runner_test.go::TestARunFailsWhenTheAttemptsAreUsedUp
  Given an agent whose work always fails the gate of the first step
  When the third attempt fails the gate
  Then the factory records the step and the run as failed at the gate
  And no later step starts
```

### 12d. A step without an agent
```gherkin
@AC-0301-24 @alt-12d @BR-0203
Scenario: A failed gate at a step without an agent fails the run at once
  # Verified by: cli/internal/cli/produce_test.go::TestProduceFailsWhenAGateCannotBeRepaired
  Given a gate that fails at a step that no package gives guidance to
  When the run reaches that gate
  Then the factory records the run as failed and names the gate
  And the command reports a failure
```

### 12e. The gate waits for a person
```gherkin
@AC-0301-25 @alt-12e @BR-0405
Scenario: A gate that asks for an approval makes the run wait
  # Verified by: cli/internal/cli/produce_test.go::TestAnApprovalPausesTheRunUntilAPersonApproves
  Given an approval check at the gate of the last step
  When the run reaches that gate and every other check passed
  Then the factory records the run as waiting for approval
  And the command reports that it waits for approval
```

### 12f. A check sends the run back to the step that repairs it
```gherkin
@AC-0301-29 @alt-12f @BR-0219
Scenario: A failed check sends the run back to the step that its settings name
  # Verified by: core/runner/back_test.go::TestAFailedCheckSendsTheRunBackToTheStepThatItsSettingsName
  Given settings of the run that allow a return and name the first step for a check at the gate of the last step
  And specifications that fail that check until the first step works with its findings
  When the check fails at the gate of the last step
  Then the factory starts no further session at the last step
  And the run goes back to the first step, whose agent is told the findings of that gate
  And the steps after it run again, and the run completes
```

### 12f. The checks are told that their step runs again
```gherkin
@AC-0301-32 @alt-12f @BR-0227
Scenario: A check is told that its step runs again after a return
  # Verified by: core/runner/back_test.go::TestAGateIsToldThatItsStepRunsAgainAfterAReturn
  Given settings of the run that allow a return and name the first step for a check at the gate of the last step
  When the check fails at the gate of the last step and the run goes back to the first step
  Then the requests of the checks at the steps before the last step say that their step runs again
  And the request of the checks at the last step does not say so
```

### 12g. The loop runs again when a step cannot repair its findings
```gherkin
@AC-0301-30 @alt-12g @BR-0220 @BR-0221
Scenario: A step that used up its attempts sends its loop back to its first step
  # Verified by: core/runner/back_test.go::TestAStepThatUsedUpItsAttemptsSendsItsLoopBackToItsFirstStep
  Given settings of the run that allow a return
  And a gate of the last step that fails until the first step works with its findings
  When the last attempt of the last step fails the gate
  Then the factory records the return and runs the loop again from its first step
  And each agent of the loop is told the findings of that gate
  And the run completes
```

### 1j. A run is at work in the workspace
```gherkin
@AC-0301-31 @alt-1j @BR-0222
Scenario: A workspace with a run at work starts no second run
  # Verified by: core/ops/admit_test.go::TestASecondRunInTheSameWorkspaceIsRefused
  Given a workspace in which a run is at work
  When the requester gives the factory a second change request in that workspace
  Then the factory records no run
  And it names the run at work and says that a second run needs a run workspace
```

## Traceability
- Commands: `factory produce "<request>"`, `--request-file <file>`, `--intent <value>`, `--from <loop/step>`, `--until <loop/step>`, `--allow-dirty`, `--runner <file>`, `--model <loop/step>=<model>`, `--factory <file>`, `--workspace <dir>`, `--by <name>`; the workbench screen `New run`; the sheet `Start a run` of the web UI, which the web API runs as `POST /runs`: with `request` for a sentence, and with `new_intent` for an intent, which saves the intent and starts the run in one request
- Code: `api/internal/runs/runs.go` (`Start`), `api/internal/intents/intents.go` (`Text`), `web/src/live/StartSheet.tsx`, `cli/internal/cli/produce.go`, `core/ops/ops.go`, `core/ops/intent.go`, `core/ops/origin.go`, `core/runner/runner.go`, `core/runner/back.go`, `core/journal`, `core/internal/runcfg`, `core/internal/guard`, `cli/internal/tui/request.go`
- Documents: [Let the factory do the work](../../run-the-factory.md#let-the-factory-do-the-work), [What the runner does at each step](../../run-the-factory.md#what-the-runner-does-at-each-step), [Write the intent](../../run-the-factory.md#write-the-intent), [Exit codes and flags](../../run-the-factory.md#exit-codes-and-flags)
