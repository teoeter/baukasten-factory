---
id: UC-0501
title: Sum up the runs of a workspace
primary_actor: factory-operator
status: implemented
---
# UC-0501 Sum up the runs of a workspace

## Goal
The factory operator wants to know how well the factory works over all recorded runs: how many completed, what they cost, where the work was done again, which checks failed and which findings came back. The operator compares these numbers before and after a change to an instruction, a rubric, a check or a model.

## Actors
- [factory-operator](../actors/factory-operator.md) (primary)

## Preconditions
- The workspace holds the records of zero or more runs.

## Main flow
1. The factory operator asks the factory to sum up the runs of the workspace.
2. The factory reads the record of every run of the workspace.
3. The factory counts the runs by status, the cost of all agent sessions, the number of sessions, and the cost for each completed run.
4. The factory counts the runs that were escalated to a person: the runs that failed because a gate still failed after the last attempt, because an action failed that no agent could repair, or because a task file was not valid.
5. The factory sums up each step in the order the runs reached it: the runs that reached it, the sessions for each run, how often its gate failed of the times it ran, in how many runs its first gate did not fail, and the cost for each run.
6. The factory lists each check that gave a verdict with how often it failed, the highest share of failures first, and the mean score of each judge.
7. The factory lists the refused tool calls and the findings that came back most often, each finding as its check and its rule or criterion, at most ten of these findings.
8. The factory shows the summary and reports success.

## Alternative flows
- 2a. The workspace holds no record of a run: the factory says that there are no runs and how to start one, and reports success. The use case ends.
- 2b. The record of a run cannot be read: the factory reports a configuration error that names the run, and shows no summary. The use case ends.
- 8a. The factory operator asked for a machine-readable form: the factory gives the same numbers as data. The use case ends.

## Postconditions
- The factory operator has the numbers of all recorded runs of the workspace.
- No record and no other file of the workspace changed.

## Business rules
- BR-0207

## Acceptance criteria

### Main flow
```gherkin
@AC-0501-01 @main
Scenario: The factory operator sums up two completed runs
  # Verified by: cli/internal/cli/produce_test.go::TestStatsSumsUpTheRunsOfTheWorkspace
  Given the workspace holds the records of two completed runs
  And each run had one agent session that cost $0.25
  When the factory operator asks the factory to sum up the runs
  Then the factory says "2 run(s): 2 completed"
  And it says "$0.50 in 2 agent session(s), $0.25 for each completed run"
  And it names the step "outer/specify" and the check "demo/format"
  And the command succeeds
```

### 2a. No runs
```gherkin
@AC-0501-02 @alt-2a
Scenario: A workspace without runs is summed up as no runs
  # Verified by: core/stats/stats_test.go::TestTextOfNoRunsSaysSo
  Given the workspace holds no record of a run
  When the factory operator asks the factory to sum up the runs
  Then the factory says that there are no runs
```

### 2b. A record that cannot be read
```gherkin
@AC-0501-03 @alt-2b @BR-0207
Scenario: A record of a run that is not valid stops the summary
  # Verified by: nothing yet
  Given the record of the run "r1" is not valid data
  When the factory operator asks the factory to sum up the runs
  Then the command reports a configuration error that names the run "r1"
  And no summary is shown
```

### 8a. The summary as data
```gherkin
@AC-0501-04 @alt-8a
Scenario: The factory operator gets the summary in a machine-readable form
  # Verified by: cli/internal/cli/produce_test.go::TestStatsSumsUpTheRunsOfTheWorkspace
  Given the workspace holds the records of two runs
  When the factory operator asks for the summary in a machine-readable form
  Then the factory gives the numbers as data
  And the data says that there are 2 runs
```

## Traceability
- Commands: `factory stats`, `--json`, `--workspace`
- Code: `cli/internal/cli/produce.go` (`statsCmd`), `core/journal/journal.go` (`All`), `core/stats/stats.go` (`Summarise`, `Text`)
- Documents: [Sum up the runs of a workspace](../../run-the-factory.md#sum-up-the-runs-of-a-workspace)
