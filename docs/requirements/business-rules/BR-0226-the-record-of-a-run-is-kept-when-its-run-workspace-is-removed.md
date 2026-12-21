---
id: BR-0226
title: The record of a run is kept when its run workspace is removed
---
# BR-0226 The record of a run is kept when its run workspace is removed

## Statement
When the factory removes a run workspace, the record of every run of that run workspace and its decisions are in the home workspace afterwards.

## Rationale
The sums over all runs, the costs and the log of decisions are read from the records of a workspace. A run that worked in a run workspace must not be lost to them when its files go (ADR-0067, BR-0407).

## Enforced by
- `core/ops/runworkspace.go` (`RemoveRunWorkspace`): moves the records into the run store of the home workspace and adds the decisions to its log, before it removes the worktree. It refuses while a run is at work there, and while the run workspace holds changes that are not committed, unless the person says that they can go. Tests: `core/ops/runworkspace_test.go::TestRemovingARunWorkspaceKeepsTheRecordAndTheBranch`, `core/ops/runworkspace_test.go::TestARunWorkspaceWithARunAtWorkIsNotRemoved`, `core/ops/runworkspace_test.go::TestARunWorkspaceWithAChangeThatIsNotCommittedIsKept`, `cli/internal/cli/workspaces_test.go::TestWorkspacesRemoveKeepsTheRecord`.
- A person who removes a worktree with version control alone loses its records. Nothing holds the rule then: the list of the runs names such a run workspace as missing.

## Applies to
- UC-0313
