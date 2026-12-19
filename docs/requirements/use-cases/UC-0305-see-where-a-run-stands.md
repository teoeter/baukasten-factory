---
id: UC-0305
title: See where a run stands
primary_actor: requester
status: implemented
---
# UC-0305 See where a run stands

## Goal
The requester wants to know where a run stands without starting or changing it: its status, what it cost, each step, and the findings of its gates. This tells the requester what to do next, for example to repair a file, approve, or continue the run.

## Actors
- [requester](../actors/requester.md) (primary)

## Preconditions
- The workspace holds the record of at least one run.

## Main flow
1. The requester asks the factory where a run stands, by its id or as the newest run.
2. The factory reads the record of the run.
3. The factory shows the status of the run, its request, its cost with the number of agent sessions and, when the record has them, the commit it started from and the note of the run.
4. The factory lists every step of the run with its status and the number of its agent sessions.

## Alternative flows
- 1a. The requester asks for the findings: the factory prints in full the newest result of a gate of the run that has findings, without the rest of the status. A check that only waits for a person has no findings. The use case ends.
- 1b. The requester asks for the findings, and no gate of the run has any: the factory says that the run has no findings. The use case ends.
- 1c. The requester names a gate: the factory prints in full the newest result of that gate in the run. The use case ends.
- 1d. The named gate has no result in the run: the factory reports a configuration error that names the gate. The use case ends.
- 1e. The requester asks for machine-readable output: the factory prints the record of the run, or the result of the gate when the findings were asked for, in machine-readable form. The use case ends.
- 1f. The requester looks at the runs in the workbench: the workbench lists every run of the workspace, the newest first, with its status, its age, its cost and its request, can filter them, and opens one to show its steps, how it ended and the step that needs a person. The use case ends.
- 2a. No run has that id, or the workspace has no run: the factory reports a configuration error that says the run does not exist, or how to start one. The use case ends.
- 3a. The output is a terminal that can show the live view, and the factory definition loads: in place of steps 3 and 4, the factory shows the run as the tree of the live view with the block that says how the run ended, and then the tasks of 4a. The use case ends.
- 4a. The run worked through a task file: the factory also lists the tasks of the run with their status, and names the step and the task file.

## Postconditions
- The record of the run is unchanged.

## Business rules
- BR-0207

## Acceptance criteria

### Main flow
```gherkin
@AC-0305-01 @main @BR-0207
Scenario: The status of the newest run shows its request, its cost and its steps
  # Verified by: cli/internal/cli/produce_test.go::TestStatusShowsTheLatestRun
  Given a workspace with one completed run, whose first step took one agent session
  When the requester asks where the newest run stands, without a terminal
  Then the factory shows that the run is completed, with its request
  And it lists the first step as passed with one agent session
  And it lists the last step as passed
```

### 1a. The findings
```gherkin
@AC-0305-02 @alt-1a
Scenario: The findings of the newest gate that has any are printed in full
  # Verified by: cli/internal/cli/progress_test.go::TestStatusPrintsTheFindingsOfTheNewestGateThatHasAny
  Given a run that failed at a gate whose check found a missing section in a file
  When the requester asks for the findings of the run
  Then the factory prints the failed result of that gate with the file, the line, the rule and the message
  And it prints no summary of the run
```

### 1b. No findings
```gherkin
@AC-0305-03 @alt-1b
Scenario: A run without findings says so
  # Verified by: cli/internal/cli/progress_test.go::TestStatusSaysSoWhenNoGateHasFindings
  Given a run whose gates all passed without findings
  When the requester asks for the findings of the run
  Then the factory says that the run has no findings
```

### 1c. A named gate
```gherkin
@AC-0305-04 @alt-1c
Scenario: The newest result of a named gate is printed
  # Verified by: cli/internal/cli/progress_test.go::TestStatusPrintsTheNewestResultOfTheGateThatIsNamed
  Given a run in which the gate of the first step passed
  When the requester names that gate
  Then the factory prints the result of that gate as passed
```

### 1d. A gate without a result
```gherkin
@AC-0305-05 @alt-1d
Scenario: A named gate that did not run is a configuration error
  # Verified by: cli/internal/cli/progress_test.go::TestStatusPrintsTheNewestResultOfTheGateThatIsNamed
  Given a run that failed before it reached the gate of its last step
  When the requester names that gate
  Then the factory reports a configuration error that names the gate
```

### 1e. Machine-readable output
```gherkin
@AC-0305-06 @alt-1e
Scenario: The findings in machine-readable form are the result of the gate
  # Verified by: cli/internal/cli/progress_test.go::TestStatusFindingsAsJSONIsTheGateResult
  Given a run that failed at a gate
  When the requester asks for the findings in machine-readable form
  Then the factory prints the result of that gate in machine-readable form, with its step and its failed status
```

### 1f. The runs in the workbench
```gherkin
@AC-0305-07 @alt-1f
Scenario: The workbench lists every run, the newest first
  # Verified by: cli/internal/tui/runs_test.go::TestRunsListsEveryRunNewestFirst
  Given a workspace with a completed run and a newer run that waits for approval
  When the requester opens the runs in the workbench
  Then the waiting run comes first, with its status, its age, its cost and its request
  And the completed run comes second
```

### 2a. No such run
```gherkin
@AC-0305-08 @alt-2a
Scenario: A workspace without runs says how to start one
  # Verified by: cli/internal/cli/produce_test.go::TestStatusShowsTheLatestRun
  Given a workspace without runs
  When the requester asks where the newest run stands
  Then the factory reports a configuration error that says how to start a run
```

### 3a. The tree at a terminal
```gherkin
@AC-0305-09 @alt-3a
Scenario: At a terminal the status is the tree of the live view
  # Verified by: nothing yet
  Given a run that waits for approval and a terminal that can show the live view
  When the requester asks where the run stands
  Then the factory shows the tree of the factory with the status of each step
  And the block that says that the run waits for approval and how to go on
```

### 4a. The tasks of the run
```gherkin
@AC-0305-10 @alt-4a
Scenario: The status of a run lists its tasks
  # Verified by: cli/internal/cli/tasks_test.go::TestStatusListsTheTasksOfARun
  Given a failed run whose task T1 passed and whose task T2 failed
  When the requester asks where the run stands
  Then the factory names the step and the task file of the tasks
  And it lists T2 as failed with its title
```

## Traceability
- Commands: `factory status [run-id]`, `factory status --findings`, `factory status --gate <loop/step>`, `factory status --json`, `--workspace <dir>`; the workbench screen `Runs`
- Code: `cli/internal/cli/produce.go` (`statusCmd`, `gateResult`), `core/ops/ops.go` (`LoadRun`), `core/journal`, `core/report/run.go`, `cli/internal/ui`, `cli/internal/tui/runs.go`
- Documents: [Stop, continue and look at a run](../../run-the-factory.md#stop-continue-and-look-at-a-run), [Watch a run](../../run-the-factory.md#watch-a-run), [The workbench](../../run-the-factory.md#the-workbench)
