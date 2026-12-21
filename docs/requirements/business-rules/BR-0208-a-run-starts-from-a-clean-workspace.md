---
id: BR-0208
title: A run starts from a workspace without uncommitted changes
---
# BR-0208 A run starts from a workspace without uncommitted changes

## Statement
In a workspace under version control, a run does not start while there are changes that are not committed, unless the requester allows them.

## Rationale
A run starts from a commit. With changes that are not committed, the run could not tell its own changes from those of the person.

## Enforced by
- `core/ops/origin.go` (`Origin`) and `core/ops/ops.go` (`start`): the changes of the workspace are read before the run is recorded, and the file of the request does not count as one. The changed files are named from the workspace, also when the workspace is a folder below the root of the repository. Tests: `core/ops/ops_test.go::TestStartRefusesAWorkspaceWithChangesThatAreNotCommitted`, `core/ops/intent_test.go::TestTheFileOfTheRequestIsNoChangeThatStopsARun`, `core/ops/intent_test.go::TestTheFileOfTheRequestIsNoChangeInAWorkspaceBelowTheRootOfTheRepository`, `cli/internal/cli/produce_test.go::TestProduceRefusesAWorkspaceWithChangesThatAreNotCommitted`.
- A workspace outside a git repository has no such check. Test: `cli/internal/cli/produce_test.go::TestProduceRunsInAWorkspaceThatIsNotInARepository`.

## Applies to
- UC-0301
- UC-0702
