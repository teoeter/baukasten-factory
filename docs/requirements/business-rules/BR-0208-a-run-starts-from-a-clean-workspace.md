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
- `internal/ops/origin.go` (`Origin`) and `internal/ops/ops.go` (`start`): the changes of the repository are read before the run is recorded, and the file of the request does not count as one. Tests: `internal/ops/ops_test.go::TestStartRefusesAWorkspaceWithChangesThatAreNotCommitted`, `internal/ops/intent_test.go::TestTheFileOfTheRequestIsNoChangeThatStopsARun`, `internal/cli/produce_test.go::TestProduceRefusesAWorkspaceWithChangesThatAreNotCommitted`.
- A workspace outside a git repository has no such check. Test: `internal/cli/produce_test.go::TestProduceRunsInAWorkspaceThatIsNotInARepository`.

## Applies to
- UC-0301
