---
id: UC-0311
title: Produce several changes at once
primary_actor: requester
status: implemented
---
# UC-0311 Produce several changes at once

## Goal
The requester has several requests and wants the factory to work on them at the same time. No run may touch the files of another run, and the requester wants to keep working in their own workspace meanwhile.

## Actors
- [requester](../actors/requester.md) (primary)
- [factory-operator](../actors/factory-operator.md)
- [coding-agent](../actors/coding-agent.md)
- [version-control](../actors/version-control.md)

## Preconditions
- The home workspace is under version control, and its factory is valid.
- The packages of the home workspace are installed, and the list of the packages and its lock are committed.
- The operator set the limit of the runs at once to at least two.
- The home workspace may hold changes that are not committed.

## Main flow
1. The requester starts a run from a request and asks for a run workspace.
2. The factory checks that fewer runs are at work in the home workspace and its run workspaces than the limit allows.
3. The factory makes a run workspace: a worktree of the repository at the commit of the home workspace, with the installed packages of the home workspace.
4. The factory writes the request in the run workspace and starts the run there, as UC-0301 describes.
5. The requester starts a second run from another request in the same way, while the first run is at work.
6. Each run works in its own run workspace and ends with the release commit on the branch of its run, as UC-0402 describes.

## Alternative flows
- 1a. The requester does not ask for a run workspace: the run works in the workspace it is started in, as UC-0301 describes, whatever the limit is. A job of the pipeline starts its one run this way. The use case ends.
- 1b. The requester does not ask for a run workspace, and a run is at work in the workspace: the factory starts no run, names the run at work and says that a second run needs a run workspace. The use case ends.
- 2a. The limit is reached: the factory makes no run workspace and starts no run, and says how many runs are at work and what the limit is. The use case ends.
- 3a. The home workspace is not under version control: the factory starts no run and says that a run workspace needs version control. The use case ends.
- 3b. The list of the packages or its lock differs from the commit, or the packages are not installed: the factory makes no run workspace and says what to do first, to commit the change of the packages or to install them. The use case ends.
- 4a. The run cannot start, for example because the request looks like a path and names no file: the factory removes the run workspace that it made, and reports as UC-0301 does. The use case ends.
- 6a. A run fails, stops or waits for a person: its run workspace stays, and the run no longer counts against the limit. The run continues there later, as UC-0312 describes. The use case ends.

## Postconditions
- Each run has a run workspace that holds its record.
- Each completed run has its release commit on the branch of its run, in the repository of the home workspace.
- The home workspace is as it was: its files, its branch and its changes that are not committed.

## Business rules
- BR-0207
- BR-0222
- BR-0223
- BR-0224
- BR-0225
- BR-0403

## Acceptance criteria

### Main flow
```gherkin
@AC-0311-01 @main @BR-0222 @BR-0225
Scenario: Two runs work at once, each in a run workspace
  # Verified by: core/ops/admit_test.go::TestTwoRunsWorkAtOnceEachInARunWorkspace
  Given a home workspace under version control with a valid factory and a limit of two runs at once
  And the home workspace holds a change that is not committed
  When the requester starts a run with a run workspace
  And starts a second run with a run workspace while the first is at work
  Then each run works in a run workspace of its own, at the commit of the home workspace, with its packages
  And each run ends with its release commit on the branch of its run
  And the home workspace still has its branch and its change that is not committed
```

### 1a. No run workspace is asked for
```gherkin
@AC-0311-02 @alt-1a @BR-0224
Scenario: A run that asks for no run workspace works where it is started
  # Verified by: cli/internal/cli/runworkspace_test.go::TestProduceWithoutTheFlagMakesNoWorktree
  Given a workspace whose runner settings allow three runs at once
  When a run is started without an ask for a run workspace, and without a terminal
  Then the run works in the workspace it is started in
  And the repository has no new worktree
```

### 1b. A run is at work in the workspace
```gherkin
@AC-0311-03 @alt-1b @BR-0222
Scenario: A second run in the same workspace is refused
  # Verified by: core/ops/admit_test.go::TestASecondRunInTheSameWorkspaceIsRefused
  Given a workspace in which a run is at work
  When a second program starts a run in that workspace without an ask for a run workspace
  Then the factory starts no run
  And it names the run that is at work and says that a second run needs a run workspace
```

### 2a. The limit is reached
```gherkin
@AC-0311-04 @alt-2a @BR-0223
Scenario: A run over the limit of the runs at once is refused
  # Verified by: core/ops/admit_test.go::TestARunOverTheLimitOfTheRunsAtOnceIsRefused
  Given a home workspace without a limit in its runner settings, and one run at work in a run workspace
  When the requester starts a second run with a run workspace
  Then the factory makes no run workspace and starts no run
  And it says that one run is at work and that the limit is one
```

### 3a. No version control
```gherkin
@AC-0311-05 @alt-3a
Scenario: A workspace outside version control gets no run workspace
  # Verified by: core/ops/runworkspace_test.go::TestNoRunWorkspaceOutsideVersionControl
  Given a workspace that is not under version control
  When the requester starts a run with a run workspace
  Then the factory starts no run
  And it says that a run workspace needs version control
```

### 3b. The packages are not those of the commit
```gherkin
@AC-0311-06 @alt-3b @BR-0225
Scenario: A change of the packages that is not committed stops the run workspace
  # Verified by: core/ops/runworkspace_test.go::TestNoRunWorkspaceWhenTheLockOfThePackagesDiffersFromTheCommit
  Given a home workspace whose lock of the packages differs from its commit
  When the requester starts a run with a run workspace
  Then the factory makes no run workspace
  And it says that the change of the packages must be committed first
```

### 4a. The run cannot start
```gherkin
@AC-0311-07 @alt-4a
Scenario: A run workspace whose run cannot start is removed again
  # Verified by: cli/internal/cli/runworkspace_test.go::TestARunWorkspaceWhoseRunCannotStartLeavesNoWorktree
  Given a home workspace with a valid factory
  When the requester starts a run with a run workspace from a request that looks like a path and names no file
  Then the factory reports a configuration error
  And the repository has no new worktree
```

### 6a. A run that is not at work keeps its run workspace
```gherkin
@AC-0311-08 @alt-6a @BR-0223
Scenario: A run that waits for a person does not count against the limit
  # Verified by: core/ops/admit_test.go::TestARunThatWaitsDoesNotCountAgainstTheLimit
  Given a limit of one run at once, and a run in a run workspace that waits for an approval
  When the requester starts a second run with a run workspace
  Then the second run starts
  And the run workspace of the first run is still there
```

## Traceability
- Commands: `factory produce "<request>" --run-workspace`, `factory produce --intent <value> --run-workspace`, the global flag `--runs-folder <dir>`, and `max_runs` in the runner settings; `POST /runs` of the web API with `run_workspace`
- Code: `core/ops/runworkspace.go` (`RunWorkspace`, `CarryIntent`, `DropRunWorkspace`, `Home`), `core/ops/admit.go` (`Free`, `admit`, `RunsLimitError`), `core/journal/lock.go` (`Acquire`, `AtWork`, `Gate`), `core/internal/runcfg` (`MaxRuns`), `core/runner/runner.go` (`Admit`), `cli/internal/cli/produce.go`, `api/internal/runs/runs.go` (`Start`), `web/src/live/StartSheet.tsx`
- Documents: [Several runs at once](../../run-the-factory.md#several-runs-at-once), ADR-0063, ADR-0064, ADR-0065. The release in a worktree: `packages/git-release/actions/commit-change/main_test.go::TestTheChangeIsCommittedOnABranchOfTheRunInAWorktree`.
