---
id: UC-0503
title: Measure the factory on sample requests
primary_actor: factory-operator
status: implemented
---
# UC-0503 Measure the factory on sample requests

## Goal
The factory operator wants to send a fixed set of sample requests through the whole factory and get the numbers of these runs. The operator compares the numbers before and after a change to an instruction, a rubric, a check or a model.

## Actors
- [factory-operator](../actors/factory-operator.md) (primary)
- [coding-agent](../actors/coding-agent.md)
- [judge-model](../actors/judge-model.md)
- [package-manager](../actors/package-manager.md)
- [version-control](../actors/version-control.md)

## Preconditions
- The evaluation is a test program of the repository that the factory operator starts, and that runs the factory.
- The machine has the package manager, the command line of the coding agent, the version control and the Go toolchain.
- The coding agent and the judge model can be reached with the account of the factory operator.
- The repository holds at least one sample request.

## Main flow
1. The factory operator starts the evaluation of the requests.
2. The evaluation builds the engine from the repository and keeps it with the results of this session.
3. The evaluation makes a workspace for each sample request that installs the packages of the repository, without the package that asks a person for an approval.
4. The version control commits the empty workspace, so that the run starts from a commit.
5. The factory produces a change from each sample request in its own workspace, as in UC-0301, with the requests at the same time.
6. The evaluation keeps the output of each run in its workspace and reads the record of each run.
7. The evaluation sums up the runs as in UC-0501, and keeps the summary as text and as data with the results of this session.
8. The evaluation passes, because every run completed.

## Alternative flows
- 2a. A program that the evaluation needs is missing from the machine: the evaluation fails before any request runs. The use case ends.
- 3a. The repository holds no sample request: the evaluation fails. The use case ends.
- 5a. The factory does not start, or records no run for a request: the evaluation fails that request and leaves it out of the summary. The flow continues at step 7 with the other requests.
- 8a. A run did not complete: the evaluation fails, and names the status and the message of that run. The summary of step 7 is kept.

## Postconditions
- The summary of the runs of the sample requests is kept with the results of this session, as text and as data.
- The workspace of each request stays with the results, so that a person can look at its run.

## Business rules
None.

## Acceptance criteria

### Main flow
```gherkin
@AC-0503-01 @main
Scenario: The sample requests go through the factory and their runs are summed up
  # Verified by: evals/eval_test.go::TestRequests
  Given the repository holds sample requests
  When the factory operator starts the evaluation of the requests
  Then the factory produces a change from each request in its own workspace
  And every run completes
  And the summary of the runs is kept as text and as data with the results of the session
```

### 2a. A program is missing
```gherkin
@AC-0503-02 @alt-2a
Scenario: The evaluation of the requests stops when a program it needs is missing
  # Verified by: nothing yet
  Given the machine has no package manager
  When the factory operator starts the evaluation of the requests
  Then the evaluation fails before any request runs
  And it names the program that is missing
```

### 3a. No sample request
```gherkin
@AC-0503-03 @alt-3a
Scenario: The evaluation of the requests fails without a sample request
  # Verified by: nothing yet
  Given the repository holds no sample request
  When the factory operator starts the evaluation of the requests
  Then the evaluation fails
  And it says that there are no requests
```

### 5a. No run is recorded
```gherkin
@AC-0503-04 @alt-5a
Scenario: A request for which the factory records no run fails and is left out of the summary
  # Verified by: nothing yet
  Given the factory records no run for one sample request
  When the factory operator starts the evaluation of the requests
  Then the evaluation fails that request
  And the summary holds the runs of the other requests only
```

### 8a. A run did not complete
```gherkin
@AC-0503-05 @alt-8a
Scenario: A run that did not complete fails the evaluation and the summary is still kept
  # Verified by: nothing yet
  Given the run of one sample request fails at a gate
  When the factory operator starts the evaluation of the requests
  Then the evaluation fails and names the status and the message of that run
  And the summary of all runs is kept with the results of the session
```

## Traceability
- Commands: `go test -tags eval ./evals -run TestRequests -v -timeout 60m`, `factory produce --request-file <file> --progress plain`
- Code: `evals/eval_test.go` (`TestRequests`, `workspace`, `commit`), `evals/doc.go`, `evals/testdata/requests`, `internal/stats/stats.go`, `internal/journal/journal.go` (`Latest`)
- Documents: [Run the evals](../../run-the-factory.md#run-the-evals)
