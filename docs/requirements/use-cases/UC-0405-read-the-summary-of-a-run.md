---
id: UC-0405
title: Read the summary of a run
primary_actor: reviewer
status: implemented
---
# UC-0405 Read the summary of a run

## Goal
The reviewer reads on one page what a run was asked to do, what it changed, how its checks went and what is still open, so that they can review the change without the records of the run.

## Actors
- [reviewer](../actors/reviewer.md) (primary)
- [pipeline](../actors/pipeline.md)

## Preconditions
- The workspace holds the record of the run, and its factory definition loads.
- The run started from a commit that is in the repository of the workspace.

## Main flow
1. The reviewer asks the factory for the summary of a run, by its id or as the newest run.
2. The factory loads the record of the run.
3. The factory reads the files that changed since the commit that the run started from.
4. The factory prints one page: the request, what changed, the newest result of each check that ran with the score of each judge against its threshold, the findings that are still open, the report of the last agent, how each step went, and the cost.

## Alternative flows
- 1a. The reviewer reads the description of the merge request of the run: it holds the rest of the request and the summary of the run from its checks on, as the commit of the run carries it. The use case ends.
- 2a. The factory definition does not load, or no run with that id is recorded: the factory reports a configuration error and prints no page. The use case ends.
- 3a. The run did not start from a commit: the page says that what changed is not known, because the run did not start from a commit. The flow continues at step 4.
- 3b. The factory cannot read what changed, for example because the commit that the run started from is not in the repository: the factory reports a configuration error and prints no page. The use case ends.
- 3c. The run started from a commit and changed nothing: the page says under what changed that it is not known because the run did not start from a commit, while its last line names the commit that the run started from. The flow continues at step 4.
- 4a. The run worked through a task file: the page also lists each task with its title and its status after what changed. The use case ends.

## Postconditions
- The reviewer has the page about the run.
- The record of the run is unchanged.

## Business rules
None.

## Acceptance criteria

### Main flow
```gherkin
@AC-0405-01 @main
Scenario: The summary of a run has every section
  # Verified by: internal/report/summary_test.go::TestTheSummaryOfARunHasEverySection
  Given a run from an intent file that started from a commit, with two judges that passed and a step whose gate failed once
  When the reviewer asks for the summary of the run
  Then the page starts with the title of the request and the file of the request
  And it lists the files that changed
  And it lists each check that ran, with "pass, 0.85 of 0.80" for a judge
  And it lists the finding that is still open, the report of the last agent and how each step went
  And it ends with the refused tool calls, the cost, the run and the commit it started from
```

### 1a. In the merge request
```gherkin
@AC-0405-02 @alt-1a
Scenario: The description of the merge request holds the summary of the run
  # Verified by: nothing yet
  Given a merge request that the pipeline opened from the commit of a run
  When the reviewer reads its description
  Then it holds the rest of the request, the checks with the scores of the judges, and how the run went
  And it does not repeat the request heading or what changed
```

### 2a. No such run
```gherkin
@AC-0405-03 @alt-2a
Scenario: A run that is not recorded has no summary
  # Verified by: nothing yet
  Given a workspace without a run of the id "nope"
  When the reviewer asks for the summary of the run "nope"
  Then the command reports a configuration error
  And no page is printed
```

### 3a. Not started from a commit
```gherkin
@AC-0405-04 @alt-3a
Scenario: The summary of a run without a commit says so
  # Verified by: internal/report/summary_test.go::TestTheSummaryOfARunWithoutACommitSaysSo
  Given a run that did not start from a commit
  When the reviewer asks for the summary of the run
  Then the page says under what changed that it is not known, because the run did not start from a commit
```

### 3b. What changed cannot be read
```gherkin
@AC-0405-05 @alt-3b
Scenario: A run whose start commit is missing has no summary
  # Verified by: nothing yet
  Given a run whose start commit is not in the repository of the workspace
  When the reviewer asks for the summary of the run
  Then the command reports a configuration error
  And no page is printed
```

### 4a. A run with tasks
```gherkin
@AC-0405-06 @alt-4a
Scenario: The summary lists the tasks after what changed
  # Verified by: internal/report/tasks_test.go::TestTheSummaryListsTheTasksAfterWhatChanged
  Given a run that worked through a task file
  When the reviewer asks for the summary of the run
  Then the page lists each task with its title and its status, after what changed
```

### 3c. A run that changed nothing
```gherkin
@AC-0405-07 @alt-3c
Scenario: The summary of a run that changed nothing says it did not start from a commit
  # Verified by: nothing yet
  Given a run that started from a commit and left the workspace at that commit with no change
  When the reviewer asks for the summary of the run
  Then the page says under what changed that it is not known, because the run did not start from a commit
  And its last line names the commit that the run started from
```

## Traceability
- Commands: `factory summary [<run-id> | latest]`
- Code: `internal/cli/produce.go` (`summaryCmd`), `internal/ops/ops.go` (`Summary`), `internal/gate/change.go` (`Stat`), `internal/report/summary.go`, `packages/git-release/actions/commit-change/main.go` (`summary`), `packages/gitlab-pipeline/ci/factory-merge-request.gitlab-ci.yml`
- Documents: [Exit codes and flags](../../run-the-factory.md#exit-codes-and-flags), [What the commit carries](../../run-in-a-pipeline.md#2-what-the-commit-carries), [What the handoff checks](../../run-in-a-pipeline.md#6-what-the-handoff-checks)
