---
id: ADR-0067
title: The records of a run workspace move to its home workspace when it is removed
status: accepted
date: 2026-12-21
source: design
---
# ADR-0067 The records of a run workspace move to its home workspace when it is removed

## Context
A run workspace holds the record of its run, because a run workspace is a workspace in full (ADR-0064) and the record of a run is files in its workspace (ADR-0013). Version control ignores the run store, so removing the worktree with version control alone deletes the record without a word. The sums over all runs, the costs and the log of decisions would then lose every run that worked in a run workspace (UC-0501, UC-0504, UC-0407).

A run workspace can also hold a change that no commit has: a run that failed or that waits has not released.

## Decision
The engine removes a run workspace when a person asks for it, in one operation.

- It refuses while a run is at work there.
- It refuses when the run workspace holds changes that are not committed, unless the person says that they can go.
- It moves the record of every run of the run workspace into the run store of the home workspace, and adds its decisions to the log of decisions of the home workspace.
- Then it removes the worktree. The branch of the run and its commits stay in the repository.

The engine removes no run workspace by itself, also not when its run completed.

## Consequences
- The sums, the costs and the decisions of a home workspace hold the runs of its removed run workspaces.
- A record that moved can be read. Its run cannot be continued, because its files are gone.
- A person removes run workspaces, or they stay and use disk space. A face shows which runs still have one.
- A person who removes a worktree with version control alone loses its records. The guide says so.

## Alternatives
- Remove the run workspace when its run completes. Not taken: a person may want to look at the files, and a run that failed must stay to be continued.
- Leave the records in the run workspace and lose them with it. Not taken: a finding that keeps coming back is read from the records of all runs (UC-0604).
- Write the record in the home workspace from the start. Not taken: see ADR-0064.

## Evidence
- The user left this decision to the design on 2026-12-21, with the words "you decide continue".
- UC-0313 and BR-0226.
- `core/check/approval.go`: the log of decisions is one file of the run store of a workspace.
- `core/ops/runworkspace.go` (`RemoveRunWorkspace`)
- `core/ops/runworkspace_test.go::TestRemovingARunWorkspaceKeepsTheRecordAndTheBranch`
- `core/ops/runworkspace_test.go::TestARunWhoseRunWorkspaceWasRemovedCannotBeContinued`
