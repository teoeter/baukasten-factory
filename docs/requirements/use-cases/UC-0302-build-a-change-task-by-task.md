---
id: UC-0302
title: Build a change task by task
primary_actor: requester
status: implemented
---
# UC-0302 Build a change task by task

## Goal
The requester wants a change that does not fit in one agent session built one task after the other. Each task gets a pass of the loop of its own, so that each session works on a small part of the change, and the engine, not a model, keeps the list of tasks and their status.

## Actors
- [requester](../actors/requester.md) (primary)
- [coding-agent](../actors/coding-agent.md)
- [version-control](../actors/version-control.md)

## Preconditions
- A step of the factory definition runs a loop and names the task files that its loop works through.
- The plan step of the run wrote a task file beside the plan: an installed package asks the agent of that step for it, and checks the file at the gate of that step.
- The run started from a commit of the workspace.

## Main flow
1. The requester starts a run, as UC-0301 describes, and the run passes the plan step.
2. The run reaches the step that runs the loop, and the factory looks for a task file of that step that the change touched and finds one.
3. The factory checks the task file, copies it into the record of the run with its hash, and records each task as to do.
4. When the run has a cost limit, the factory adds to it the amount that the settings of the run give each task.
5. The factory orders the tasks by their needs, and else by their order in the file.
6. For the next task, the factory keeps a snapshot of the workspace as the base of the task, records the task as running and reports that it started.
7. The factory runs the steps of the loop from the first one, with a new count of attempts at each step, as UC-0301 describes.
8. The factory tells each session of the loop its task, the use cases that are due and pending, and the handoffs of the tasks it needs, and it tells the checks and the actions of the loop the task too.
9. The gates of the loop pass, and the factory keeps a snapshot of the workspace as the head of the task.
10. The factory writes the handoff of the task with the files it changed and the reports of its steps, records the task as passed and reports it.
11. Steps 6 to 10 repeat for every task that has not passed.
12. After the last task passed, the factory runs the gate of the step on the whole change.
13. The gate passes, and the run goes on with the next step, as UC-0301 describes.

## Alternative flows
- 2a. The change touched no task file of the step: the factory runs the loop once without tasks. The flow continues at step 12.
- 2b. The change touched more than one task file of the step: the factory records the run as failed for its tasks and names the files. The use case ends.
- 2c. The run did not start from a commit: the factory takes the last task file in the order of the names, and keeps no snapshots of the tasks. The flow continues at step 3.
- 2d. The loop already ran in this run without a task file: the factory goes on without one, also when a task file appeared since. The flow continues at step 12.
- 3a. The task file is not valid, for example because its tasks need each other in a cycle: the factory records the step and the run as failed for its tasks, names the file and the rule, and starts no session in the loop. The use case ends.
- 6a. The factory cannot keep the snapshot of the base of a task: it records the run as failed for its tasks and keeps the task as to do, so that a continued run starts that task from the beginning. The use case ends.
- 7a. A session inside a task changes the task file: the factory records the run as failed for integrity, without a retry. The use case ends.
- 7b. A step of the loop fails inside a task, for example a gate that fails at a step without an agent: the factory records the task as failed and the run as failed with a message that names the task. A continued run, as UC-0304 describes, does not run the passed tasks again and goes on at the failed task where it stopped.
- 7c. The run stops inside a task after a step of the loop that the requester named: the factory keeps the task as running, and a continued run goes on with that task where it stopped.
- 7d. The requester interrupts the run in the middle of the loop inside a task: the factory keeps the task as running, and a continued run goes on with that task where it stopped.
- 7e. A gate of the loop waits for the approval of a person inside a task: the factory keeps the task as running, and a continued run goes on with that task where it waited.
- 12a. The gate of the step fails after the tasks and the step has passes left: the factory runs the loop once more without a task and gives the findings of the gate to its agents. The flow continues at step 12.
- 13a. A later gate of the run sends the run back to a step before this one, as UC-0301 flows 12f and 12g describe: when the run reaches this step again, the factory does not work through the tasks again. It runs the loop once without a task and gives the findings of that later gate to its agents. The flow continues at step 12.

## Postconditions
- The record of the run holds a copy of the task file, its hash and every task with the status passed.
- Every attempt inside a task names the task in the record of the run.
- Every task that passed has a handoff in the record of the run.
- When the run started from a commit, version control keeps a snapshot of the base and of the head of every task as a commit that no branch holds, and the current commit, the index and the branches of the workspace did not change.

## Business rules
- BR-0201
- BR-0202
- BR-0203
- BR-0204
- BR-0206
- BR-0220
- BR-0302
- BR-0501
- BR-0502

## Acceptance criteria

### Main flow
```gherkin
@AC-0302-01 @main @BR-0501 @BR-0502
Scenario: The shipped factory builds a change one task after the other
  # Verified by: cli/internal/cli/tasks_e2e_test.go::TestTheShippedFactoryBuildsAChangeTaskByTask
  Given a workspace under version control with the shipped packages installed
  And a task file that the change touched, whose task T2 needs task T1 and comes first in the file
  When the run works through the step that runs the inner loop
  Then the factory starts task T1 and then task T2, each with one session of the first step of the loop
  And the session of T2 is told its task and the handoff of T1
  And the record of the run lists T1 and T2 as passed, with a snapshot of the head of each
  And the current commit and the index of the workspace did not change
  And the gate of the step passes
```

### 2a. No task file
```gherkin
@AC-0302-02 @alt-2a
Scenario: Without a task file the loop runs once
  # Verified by: core/runner/tasks_test.go::TestWithoutATaskFileTheLoopRunsOnceAsBefore
  Given a step that names task files and a workspace without one
  When the run reaches that step
  Then the factory runs the loop once without a task
  And the record of the run holds no list of tasks
  And the run completes
```

### 2b. More than one task file
```gherkin
@AC-0302-03 @alt-2b
Scenario: Two task files that the change touched fail the run
  # Verified by: core/runner/tasks_test.go::TestMoreThanOneTaskFileThatTheChangeTouchedFailsTheRun
  Given a run that started from a commit and a change that touched two task files
  When the run reaches the step that names task files
  Then the factory records the run as failed for its tasks
  And the message names both files
```

### 2c. No commit
```gherkin
@AC-0302-04 @alt-2c
Scenario: Without a commit the last task file in the order of the names counts
  # Verified by: core/runner/tasks_test.go::TestWithoutACommitTheLastTaskFileCounts
  Given a run that did not start from a commit and two task files
  When the run reaches the step that names task files
  Then the factory works through the task file whose name comes last
```

### 2d. The loop ran without a task file
```gherkin
@AC-0302-05 @alt-2d
Scenario: A task file that appears after the loop ran is not taken
  # Verified by: core/runner/tasks_test.go::TestALoopThatRanWithoutATaskFileDoesNotTakeOneThatAppearsLater
  Given a run that stopped inside the loop, which ran without a task file
  And a task file that was written after that
  When the requester continues the run
  Then the factory runs the rest of the loop without a task
  And the record of the run holds no list of tasks
```

### 3a. The task file is not valid
```gherkin
@AC-0302-06 @alt-3a
Scenario: A task file whose tasks need each other fails the run at the step
  # Verified by: core/runner/tasks_test.go::TestAnInvalidTaskFileFailsTheRunAtTheStep
  Given a task file in which T1 needs T2 and T2 needs T1
  When the run reaches the step that names task files
  Then the factory records the step and the run as failed for its tasks
  And the message names the file and the cycle
  And no session of the loop starts
```

### 6a. No snapshot of the base
```gherkin
@AC-0302-07 @alt-6a
Scenario: A task whose base cannot be kept starts again when the run is continued
  # Verified by: core/runner/tasks_test.go::TestAResumeBeforeTheFirstSnapshotOfATaskStartsThatTask
  Given a workspace in which the snapshot of the base of task T1 cannot be written
  When the run reaches task T1
  Then the factory records the run as failed for its tasks and keeps T1 as to do
  When the cause is removed and the requester continues the run
  Then T1 gets a base that follows the commit of the run
  And the run completes with each task run once
```

### 7a. The task file changes
```gherkin
@AC-0302-08 @alt-7a @BR-0302 @BR-0501
Scenario: An agent that changes the task file ends the run
  # Verified by: core/runner/task_context_test.go::TestAnAgentThatChangesTheTaskFileStopsTheRun
  Given a session inside a task whose agent changes the task file
  When the session ends
  Then the factory records the run as failed for integrity
  And the message names the task file
```

### 7b. A task fails
```gherkin
@AC-0302-09 @alt-7b @BR-0203 @BR-0206
Scenario: A task whose gate fails at a step without an agent fails the run, and a continued run goes on at it
  # Verified by: core/runner/tasks_test.go::TestAFailedTaskFailsTheRunAndAResumeContinuesAtIt
  Given two tasks, and code of the second task that fails the gate of a step of the loop that has no agent
  When that gate fails
  Then the factory records the run as failed at once, without a retry
  And it records T1 as passed and T2 as failed, with a message that names T2
  When a person repairs the file and the requester continues the run
  Then T1 does not run again and T2 starts with that gate
  And the run completes
```

### 7c. The run stops after a named step inside a task
```gherkin
@AC-0302-10 @alt-7c
Scenario: A task in which the run stopped as asked goes on when the run is continued
  # Verified by: core/runner/tasks_test.go::TestAResumedRunClosesATaskWhoseLoopHadPassedAndGoesOn
  Given a run that stopped, as asked, after the last step of the loop inside task T1
  And T1 is recorded as running
  When the requester continues the run
  Then the factory records T1 as passed and goes on with T2
  And the run completes with one session of the first step of the loop for each task
```

### 7d. The run is interrupted inside a task
```gherkin
@AC-0302-12 @alt-7d
Scenario: A task in which the run was interrupted goes on when the run is continued
  # Verified by: nothing yet
  Given a run that the requester interrupted in the middle of the loop inside task T1
  When the requester continues the run
  Then the factory keeps T1 as running and goes on with it where it stopped
  And the steps of the loop that passed in T1 are not done again
```

### 7e. A gate waits for approval inside a task
```gherkin
@AC-0302-13 @alt-7e
Scenario: A task whose gate waited for approval goes on when the run is continued
  # Verified by: nothing yet
  Given a run that waits for approval at a gate of the loop inside task T1
  When the approver approves and the requester continues the run
  Then the factory keeps T1 as running and starts the waiting step with its gate
  And T1 passes when the gates of its loop pass
```

### 12a. The gate of the step fails after the tasks
```gherkin
@AC-0302-11 @alt-12a @BR-0201
Scenario: A failed gate after the tasks runs the loop once more without a task
  # Verified by: core/runner/tasks_test.go::TestAFailedGateAfterTheTasksRunsTheLoopOnceMoreWithoutATask
  Given two tasks that pass and a gate of the step that fails on their result
  When the gate of the step fails
  Then the factory runs the loop once more without a task, with the findings
  And the gate of the step passes on its second attempt
```

### 13a. A later gate sends the run back
```gherkin
@AC-0302-14 @alt-13a @BR-0220
Scenario: A step that worked through its tasks repairs the change without a task after a return
  # Verified by: core/runner/back_test.go::TestAStepThatWorkedThroughTasksRepairsTheChangeWithoutATaskAfterAReturn
  Given settings of the run that allow a return
  And two tasks that pass, and a gate of the last step that fails until the code is repaired
  When the gate of the last step sends the run back to the first step
  Then the factory runs the loop of the tasks once more without a task, with the findings of that gate
  And every task keeps the status passed
  And the run completes
```

## Traceability
- Commands: `factory produce "<request>"`, `factory produce --resume <run-id>`, `factory status`; the key `tasks` of a step in `factory.yaml`; `budget_usd_per_task` in `runner.yaml`
- Code: `core/runner/tasks.go`, `core/runner/runner.go`, `core/internal/ledger`, `core/journal`, `core/internal/prompt`, `core/gate`, `packages/tasks/contract.yaml`
- Documents: [Work through the plan task by task](../../run-the-factory.md#work-through-the-plan-task-by-task)
