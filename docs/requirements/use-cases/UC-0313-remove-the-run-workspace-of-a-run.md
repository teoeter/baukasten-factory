---
id: UC-0313
title: Remove the run workspace of a run
primary_actor: requester
status: implemented
---
# UC-0313 Remove the run workspace of a run

## Goal
The requester is done with a run and wants its run workspace gone, to free the disk. The record of the run must stay, and so must the branch with the change.

## Actors
- [requester](../actors/requester.md) (primary)
- [version-control](../actors/version-control.md)

## Preconditions
- The home workspace has a run workspace, as UC-0311 describes.

## Main flow
1. The requester asks the factory to remove the run workspace of a run.
2. The factory checks that no run is at work in the run workspace, and that it holds no changes that are not committed.
3. The factory moves the record of each run of the run workspace, and its decisions, into the home workspace.
4. The factory removes the run workspace through version control.
5. The factory says that the run workspace is gone, and names the branch of the run, which stays.

## Alternative flows
- 1a. The requester asks which run workspaces there are: the factory lists each with its run, the status of that run, and whether it holds changes that are not committed. The use case ends.
- 1b. The run has no run workspace: the factory reports a configuration error that says so. The use case ends.
- 2a. A run is at work in the run workspace: the factory removes nothing and names the run. The use case ends.
- 2b. The run workspace holds changes that are not committed, because its run did not release: the factory removes nothing, says that the change would be lost, and says how to let it go. The use case ends.
- 2c. The requester says that the changes can go: the factory does not check for them. The flow continues at step 3.

## Postconditions
- The home workspace holds the record of each run of the removed run workspace, and its log of decisions holds their decisions.
- The sums and the costs of the home workspace still count these runs.
- The branch of the run and its commits are in the repository.
- The folder of the run workspace is gone, and its run cannot be continued.

## Business rules
- BR-0207
- BR-0222
- BR-0226
- BR-0407

## Acceptance criteria

### Main flow
```gherkin
@AC-0313-01 @main @BR-0226
Scenario: Removing a run workspace keeps the record and the branch of its run
  # Verified by: core/ops/runworkspace_test.go::TestRemovingARunWorkspaceKeepsTheRecordAndTheBranch
  Given a run workspace whose run completed with a release commit and one approval
  When the requester removes the run workspace of that run, without a terminal
  Then the folder of the run workspace is gone
  And the home workspace holds the record of the run, and its log of decisions holds the approval
  And the repository still has the branch of the run with its commit
```

### 1a. The run workspaces
```gherkin
@AC-0313-02 @alt-1a
Scenario: The run workspaces of a home workspace are listed with their runs
  # Verified by: cli/internal/cli/workspaces_test.go::TestWorkspacesListsEachRunWorkspaceWithItsRun
  Given a home workspace with a run workspace whose run failed and left a change that is not committed
  When the requester asks which run workspaces there are
  Then the factory lists that run workspace with its run and the status failed
  And it says that the run workspace holds changes that are not committed
```

### 1b. No run workspace
```gherkin
@AC-0313-03 @alt-1b
Scenario: A run that worked in the home workspace has no run workspace to remove
  # Verified by: core/ops/runworkspace_test.go::TestARunWithoutARunWorkspaceHasNoneToRemove
  Given a run that worked in the home workspace
  When the requester asks to remove the run workspace of that run
  Then the factory reports a configuration error that says the run has no run workspace
```

### 2a. A run is at work
```gherkin
@AC-0313-04 @alt-2a @BR-0222
Scenario: A run workspace with a run at work is not removed
  # Verified by: core/ops/runworkspace_test.go::TestARunWorkspaceWithARunAtWorkIsNotRemoved
  Given a run workspace in which a run is at work
  When the requester asks to remove it
  Then the factory removes nothing and names the run at work
```

### 2b. A change that is not committed
```gherkin
@AC-0313-05 @alt-2b
Scenario: A run workspace with a change that is not committed is kept
  # Verified by: cli/internal/cli/workspaces_test.go::TestWorkspacesRemoveRefusesAChangeThatIsNotCommitted
  Given a run workspace whose run failed and left a change that is not committed
  When the requester asks to remove it
  Then the factory removes nothing
  And it says that the change would be lost, and how to let it go
```

### 2c. The changes can go
```gherkin
@AC-0313-06 @alt-2c @BR-0226
Scenario: A run workspace is removed with its change when the requester says so
  # Verified by: core/ops/runworkspace_test.go::TestARunWorkspaceIsRemovedWithItsChangeWhenAsked
  Given a run workspace whose run failed and left a change that is not committed
  When the requester asks to remove it and says that the changes can go
  Then the folder of the run workspace is gone
  And the home workspace holds the record of the failed run
```

## Traceability
- Commands: `factory workspaces`, `factory workspaces remove <run-id>`, `factory workspaces remove <run-id> --discard`; `DELETE /runs/{id}/workspace` of the web API
- Code: `core/ops/runworkspace.go` (`RemoveRunWorkspace`, `UnreleasedError`, `Continuable`), `core/check/approval.go` (`AppendDecisions`), `cli/internal/cli/find.go` (`workspacesCmd`), `api/internal/runs/runs.go` (`RemoveWorkspace`)
- Documents: [Several runs at once](../../run-the-factory.md#several-runs-at-once), ADR-0067
