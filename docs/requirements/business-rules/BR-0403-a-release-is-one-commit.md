---
id: BR-0403
title: A release is one commit on a branch of the run
---
# BR-0403 A release is one commit on a branch of the run

## Statement
A release commits the change of a run as one commit on a branch named after the run.

## Rationale
A run on the machine of a developer leaves no record in the repository, so the commit is the only thing that the pipeline can read. A forge fills a merge request from the commit of a branch with one commit.

## Enforced by
- `packages/git-release/contract.yaml`: gives the action `commit-change` to `outer/release`. The rule holds only where this package is installed.
- `packages/git-release/actions/commit-change/main.go`: commits every change but the records of the factory on `factory/<run id>`, refuses when the branch moved since the run started, and does nothing on a second call. Tests: `packages/git-release/actions/commit-change/main_test.go::TestTheChangeIsCommittedOnABranchOfTheRun`, `packages/git-release/actions/commit-change/main_test.go::TestTheRecordsOfTheFactoryAreNotCommitted`, `packages/git-release/actions/commit-change/main_test.go::TestASecondCallAfterTheCommitIsDone`, `packages/git-release/actions/commit-change/main_test.go::TestAMovedBranchIsRefused`.

## Applies to
None.
