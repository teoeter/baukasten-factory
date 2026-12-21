---
id: UC-0312
title: See and steer the runs of every run workspace from the home workspace
primary_actor: requester
status: implemented
---
# UC-0312 See and steer the runs of every run workspace from the home workspace

## Goal
The requester has runs in several run workspaces and wants one place that lists them all. The requester wants to act on a run by its id, without knowing in which folder it works.

## Actors
- [requester](../actors/requester.md) (primary)
- [approver](../actors/approver.md)
- [version-control](../actors/version-control.md)

## Preconditions
- The home workspace has at least one run workspace with a run, as UC-0311 describes.

## Main flow
1. The requester asks the factory in the home workspace for its runs.
2. The factory reads the records of the home workspace and of each of its run workspaces.
3. The factory lists every run, the newest first, with its status, its cost and its request, and marks each run that has a run workspace.
4. The factory shows a run as at work only when a program holds it: a run whose record says that it runs and whose program ended is shown as interrupted.
5. The requester names a run of a run workspace by its id and asks where it stands.
6. The factory answers from the record in the run workspace, as UC-0305 describes.

## Alternative flows
- 1a. The requester asks what waits for a person: the factory lists what waits in the home workspace and in each of its run workspaces, as UC-0406 describes. The use case ends.
- 1b. The requester asks for the sums or the costs of all runs: the factory counts the runs of the home workspace and of each of its run workspaces, as UC-0501 and UC-0504 describe. The use case ends.
- 2a. The folder of a run workspace is gone, because a person removed it without the factory: the factory lists the other runs and names the run workspace that is missing. The flow continues at step 3.
- 5a. The requester continues, stops, prompts, approves, rejects or leaves a run of a run workspace by its id: the factory does it in the run workspace of that run, as UC-0304, UC-0310, UC-0309, UC-0401 and UC-0307 describe. The use case ends.
- 5b. No run of the home workspace or of its run workspaces has the id: the factory reports a configuration error that says the run does not exist. The use case ends.
- 5c. The requester continues a run whose run workspace was removed: the factory starts nothing and says that the files of the run are gone. The use case ends.

## Postconditions
- No record is changed by listing or by reading.
- An action on a run changed only the run workspace of that run.

## Business rules
- BR-0207
- BR-0222

## Acceptance criteria

### Main flow
```gherkin
@AC-0312-01 @main
Scenario: The runs of the home workspace and of its run workspaces are one list
  # Verified by: cli/internal/cli/find_test.go::TestStatusAllListsTheRunsOfTheHomeWorkspaceAndItsRunWorkspaces
  Given a home workspace with one completed run, and a run workspace with a newer run that failed
  When the requester asks in the home workspace for its runs, without a terminal
  Then the failed run comes first and is marked as a run with a run workspace
  And the completed run comes second
  And the status of the failed run, asked for by its id in the home workspace, names its failed step
```

### 1a. What waits for a person
```gherkin
@AC-0312-02 @alt-1a
Scenario: A run that waits in a run workspace is listed in the home workspace
  # Verified by: cli/internal/cli/find_test.go::TestWaitingListsTheRunsOfRunWorkspaces
  Given a run workspace whose run waits for an approval
  When the approver asks in the home workspace what waits for a person
  Then the factory lists that run with its gate
```

### 1b. The sums and the costs
```gherkin
@AC-0312-03 @alt-1b
Scenario: The costs of a home workspace count the runs of its run workspaces
  # Verified by: cli/internal/cli/find_test.go::TestCostsCountTheRunsOfRunWorkspaces
  Given a home workspace with one run that cost one dollar, and a run workspace with a run that cost two dollars
  When the operator asks in the home workspace for the costs of all runs
  Then the factory shows three dollars for two runs
```

### 2a. A run workspace that is missing
```gherkin
@AC-0312-04 @alt-2a
Scenario: A run workspace whose folder is gone is named, and the other runs are listed
  # Verified by: core/ops/runs_test.go::TestAMissingRunWorkspaceIsNamedAndTheOtherRunsAreListed
  Given a home workspace with one run, and a run workspace whose folder a person deleted
  When the requester asks in the home workspace for its runs
  Then the factory lists the run of the home workspace
  And it names the run workspace that is missing
```

### 5a. An action on a run of a run workspace
```gherkin
@AC-0312-05 @alt-5a @BR-0222
Scenario: A run of a run workspace is continued by its id from the home workspace
  # Verified by: cli/internal/cli/find_test.go::TestResumeContinuesARunInItsRunWorkspace
  Given a run workspace whose run stopped after its first step
  When the requester continues that run by its id in the home workspace
  Then the run continues in its run workspace at its second step
  And the home workspace has no new record and no changed file
```

### 5b. No such run
```gherkin
@AC-0312-06 @alt-5b
Scenario: An id that no run has is a configuration error
  # Verified by: cli/internal/cli/find_test.go::TestAnIdThatNoRunHasIsAConfigurationError
  Given a home workspace with one run workspace
  When the requester asks where a run stands whose id no record has
  Then the factory reports a configuration error that says the run does not exist
```

### 5c. The run workspace was removed
```gherkin
@AC-0312-07 @alt-5c
Scenario: A run whose run workspace was removed cannot be continued
  # Verified by: core/ops/runworkspace_test.go::TestARunWhoseRunWorkspaceWasRemovedCannotBeContinued
  Given a failed run whose run workspace was removed, so that its record is in the home workspace
  When the requester continues that run
  Then the factory starts nothing
  And it says that the files of the run are gone
```

## Traceability
- Commands: `factory status --all`, and every command that names a run finds it from its home workspace: `factory status [run-id]`, `factory summary`, `factory console`, `factory prompt`, `factory stop`, `factory approve [--run <run-id>]`, `factory leave`, `factory changes`, `factory produce --resume <run-id>`. `factory waiting`, `factory stats`, `factory costs` and `factory decisions` count the run workspaces. `GET /runs` of the web API lists them with `run_workspace`, `at_work` and `interrupted`.
- Code: `core/ops/runs.go` (`Runs`, `AllRuns`, `RunWorkspaces`, `WorkspaceOf`), `core/ops/ops.go` (`LoadRun`), `core/ops/waiting.go`, `core/ops/costs.go`, `core/ops/approve.go` (`Decisions`), `cli/internal/cli/find.go`, `api/internal/view/run.go`
- Documents: [Several runs at once](../../run-the-factory.md#several-runs-at-once), ADR-0064, ADR-0065. The workbench lists only the runs of the workspace it was opened in: see the open items.
