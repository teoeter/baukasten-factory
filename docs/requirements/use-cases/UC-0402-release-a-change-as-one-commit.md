---
id: UC-0402
title: Release a change as one commit
primary_actor: requester
status: implemented
---
# UC-0402 Release a change as one commit

## Goal
The requester gets the change of a run as one commit on a branch of its own, with a message that says what was asked, how the checks went and where the change came from. The commit is what a pipeline and a reviewer read, because the records of the run stay in the workspace.

## Actors
- [requester](../actors/requester.md) (primary)
- [version-control](../actors/version-control.md)

## Preconditions
- An installed package gives the release step an action that commits the change, and no package gives that step an agent.
- The workspace is in a repository of version control, and the run started from a commit of it.
- The workspace is still at the commit that the run started from.
- Every step before the release step passed its gate, and the run changed files of the workspace.
- The branch of the run does not exist yet.

## Main flow
1. The requester runs a change through the factory, and the run reaches the release step.
2. The factory starts no agent at the release step and runs its release action.
3. The factory checks that the workspace is still at the commit that the run started from.
4. The factory creates the branch of the run, named after the run, and switches the workspace to it.
5. The factory writes the message of the commit: the title of the request as subject, the rest of the request, the summary of the run from its checks on, and trailers that name the run, the file of the request, the engine, the lock of the packages and the models.
6. The factory commits every change of the workspace except the records of the factory, as one commit on that branch with that message.
7. The factory runs the gate of the release step, and the run goes on to its next step.

## Alternative flows
- 3a. The workspace is already on the branch of the run and has no change left, as after an earlier commit of the same run: the factory commits nothing again. The flow continues at step 7.
- 3b. The workspace is no longer at the commit that the run started from: the release action fails and names both commits, no branch is made, and the run fails, because the release step has no agent that could repair it. The use case ends.
- 3c. The workspace has no change: the factory makes no branch and no commit. The flow continues at step 7.
- 3d. The workspace is already on the branch of the run and has changes, as after an earlier commit of the same run: the factory does not check the commit that the run started from, makes no branch, and adds a second commit to the branch of the run. The flow continues at step 5.
- 4a. Version control refuses to switch the branch, to add the files or to commit: the release action fails with what version control said, and the run fails. The use case ends.
- 4b. The branch of the run exists already and the workspace is not on it: the factory switches the workspace to that branch in place of creating it, and the commit goes on top of what the branch holds. The flow continues at step 5.
- 5a. The first line of the request is longer than 72 characters: the subject is the first 72 characters, and the body starts with the whole line. The flow continues at step 6.
- 7a. The gate of the release step has an approval check: the run waits for an approval after the commit was made, as in UC-0401. The use case ends.

## Postconditions
- The workspace is on the branch of the run, with one new commit on top of the commit that the run started from. After flow 3d or 4b the branch can hold more than one commit of the run.
- The commit holds the change of the run and none of the records of the factory.
- The workspace has no change left outside the records of the factory.
- Nothing is pushed: the branch exists in the workspace only.

## Business rules
- BR-0005
- BR-0209
- BR-0403
- BR-0404

## Acceptance criteria

### Main flow
```gherkin
@AC-0402-01 @main @BR-0403
Scenario: The change of a run is one commit on the branch of the run
  # Verified by: packages/git-release/actions/commit-change/main_test.go::TestTheChangeIsCommittedOnABranchOfTheRun
  Given a repository at the commit that a run started from
  And the run changed one file and added another
  And the record of the run names the request, the file of the request, the engine, the lock and two models
  When the release action of the run runs
  Then the workspace is on the branch named after the run
  And the subject of the newest commit is the request
  And the trailers name the run, the file of the request, the engine, the lock and the two models
  And the commit holds the two files only
  And the workspace has no change left
```

### 3a. Committed before
```gherkin
@AC-0402-02 @alt-3a
Scenario: A second call after the commit commits nothing
  # Verified by: packages/git-release/actions/commit-change/main_test.go::TestASecondCallAfterTheCommitIsDone
  Given a run whose change the release action committed on the branch of the run
  When the release action runs again
  Then it reports no finding
  And the branch holds the start commit and one commit of the change, no more
```

### 3b. The branch moved
```gherkin
@AC-0402-03 @alt-3b @BR-0209 @BR-0403
Scenario: A workspace that moved since the run started is refused
  # Verified by: packages/git-release/actions/commit-change/main_test.go::TestAMovedBranchIsRefused
  Given a run that started from a commit
  And another commit was made on the same branch after the run started
  When the release action runs
  Then it fails with a finding that the branch moved since the run started
  And the workspace stays on its branch
  And no branch of the run exists
```

### 3c. Nothing to commit
```gherkin
@AC-0402-04 @alt-3c
Scenario: A run without a change makes no branch and no commit
  # Verified by: packages/git-release/actions/commit-change/main_test.go::TestNothingToCommitIsDone
  Given a run that changed no file of the workspace
  When the release action runs
  Then it reports no finding
  And the workspace stays on its branch at the same commit
  And no branch of the run exists
```

### 4a. Version control refuses
```gherkin
@AC-0402-05 @alt-4a @BR-0209
Scenario: A refusal of version control fails the release
  # Verified by: nothing yet
  Given a run that reached the release step with a change
  And version control refuses to commit
  When the release action runs
  Then it fails with what version control said
  And the run fails at the release step
```

### 5a. A long first line
```gherkin
@AC-0402-06 @alt-5a
Scenario: A long first line is cut in the subject and kept whole in the body
  # Verified by: packages/git-release/actions/commit-change/main_test.go::TestALongRequestIsCutInTheSubjectAndKeptInTheBody
  Given a run whose request has a first line longer than 72 characters and more lines below it
  When the release action commits the change
  Then the subject is the start of the first line, at most 72 characters long
  And the body starts with the whole first line
  And the body holds the other lines of the request
```

### 7a. An approval at the release gate
```gherkin
@AC-0402-07 @alt-7a
Scenario: An approval check at the release gate holds the run after the commit
  # Verified by: nothing yet
  Given a factory whose release gate has an approval check
  When the run reaches the release step with a change
  Then the change is committed on the branch of the run
  And the run waits for an approval at the release gate
```

### 3d. New changes on the branch of the run
```gherkin
@AC-0402-08 @alt-3d @BR-0403
Scenario: New changes on the branch of the run become a second commit
  # Verified by: nothing yet
  Given a run whose change the release action committed on the branch of the run
  And the workspace is still on that branch and has a new change
  When the release action runs again
  Then it reports no finding
  And the branch holds a second commit of the run with the new change
```

### 4b. The branch of the run exists already
```gherkin
@AC-0402-09 @alt-4b
Scenario: An existing branch of the run is reused
  # Verified by: nothing yet
  Given a workspace at the commit that a run started from, with a change
  And a branch named after the run exists, and the workspace is not on it
  When the release action runs
  Then the workspace is on the existing branch of the run
  And the change is one new commit on top of what that branch held
```

## Traceability
- Commands: `factory produce` with the package `git-release` installed, which runs its action `commit-change` (`go run ./actions/commit-change`) at `outer/release`
- Code: `packages/git-release/contract.yaml`, `packages/git-release/actions/commit-change/main.go`, `core/runner/runner.go` (`act`, `summarise`), `core/internal/action`
- Documents: [What the commit carries](../../run-in-a-pipeline.md#2-what-the-commit-carries), [What the runner does at each step](../../run-the-factory.md#what-the-runner-does-at-each-step), [Exit codes and flags](../../run-the-factory.md#exit-codes-and-flags)
