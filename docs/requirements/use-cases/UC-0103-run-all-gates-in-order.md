---
id: UC-0103
title: Run all gates in the order of the factory
primary_actor: requester
status: implemented
---
# UC-0103 Run all gates in the order of the factory

## Goal
The requester wants to know whether the workspace passes every gate of the factory, and at which gate it stops first. One request checks the whole change, without a request for each step and without starting an agent.

## Actors
- [requester](../actors/requester.md) (primary)
- [judge-model](../actors/judge-model.md)
- [approver](../actors/approver.md)
- [version-control](../actors/version-control.md)

## Preconditions
- The packages of the workspace are installed and locked.
- The factory definition and the contracts of the installed packages are valid.
- The workspace holds the result of the steps.

## Main flow
1. The requester asks to run all gates of the factory.
2. The factory loads the factory definition and the contracts of the installed packages.
3. Version control names the files of the workspace that differ from its current commit.
4. The factory takes the steps in the order in which the factory reaches their gates, so that the steps of a loop come before the gate of the step that runs that loop.
5. The factory runs the gate of each step as in UC-0102, one gate after another, and reports the verdict and the checks of each gate.
6. The factory reports that the last gate passed, and the request succeeds.

## Alternative flows
- 1a. The requester gives a change request: the factory hands it to every check of every gate that reads the request, and continues at step 2.
- 1b. The requester names another base commit: the factory compares the files of the workspace with that commit at step 3, and continues at step 2.
- 2a. The factory definition or a contract is not valid, or a package is missing: the factory reports a configuration error and runs no gate. The use case ends.
- 3a. The change request cannot be read, or version control does not know the base commit: the factory reports a configuration error and runs no gate. The use case ends.
- 5a. A gate fails: the factory reports the verdict and the findings of that gate, runs no later gate, and reports a failure. The use case ends.
- 5b. A gate waits for the approval of a person: the factory reports that gate as pending, runs no later gate, and reports that it waits for approval. The approver decides as in UC-0401. The use case ends.
- 6a. The requester asked for the result in a machine-readable form: the factory reports nothing while the gates run, and gives the results of all gates that ran as one list at the end. The use case ends.

## Postconditions
- The requester has the verdict of every gate of the factory, in the order of the factory.
- The factory recorded no run, started no agent and changed no file of the workspace.

## Business rules
- BR-0101
- BR-0102
- BR-0103
- BR-0104
- BR-0105
- BR-0109
- BR-0110
- BR-0112
- BR-0207
- BR-0405

## Acceptance criteria

### Main flow
```gherkin
@AC-0103-01 @main
Scenario: The requester runs every gate and all of them pass
  # Verified by: internal/cli/cli_test.go::TestRunWalksEveryGateWhenAllPass
  Given a factory with five steps, where the step "outer/build" runs the loop "inner"
  And every check of every gate passes
  When the requester runs all gates
  Then the factory reports five gates
  And it reports "gate outer/review: PASS"
  And the command succeeds
```

### 1a. With a change request
```gherkin
@AC-0103-02 @alt-1a @BR-0110
Scenario: Every gate hands the change request to the checks that read it
  # Verified by: nothing yet
  Given a judge of a gate reads the change request
  When the requester runs all gates with a change request
  Then the judge model is asked for that judge
  And the judge is not reported as skipped
```

### 1b. With another base commit
```gherkin
@AC-0103-03 @alt-1b
Scenario: All gates compare the files with the base commit that the requester names
  # Verified by: nothing yet
  Given a check of a gate reads only the changed files
  And one file differs from an older commit and not from the current commit
  When the requester runs all gates with the older commit as the base
  Then the check reads that file
```

### 2a. The factory is not valid
```gherkin
@AC-0103-04 @alt-2a @BR-0207
Scenario: All gates are refused when a package that a contract requires is missing
  # Verified by: internal/cli/produce_test.go::TestAnInstallationWithAMissingPackageIsAConfigurationError
  Given a contract of an installed package requires the package "specs", which is not installed
  When the requester runs all gates
  Then the command reports a configuration error that names the missing package "specs"
```

### 3a. The base commit is unknown
```gherkin
@AC-0103-05 @alt-3a
Scenario: A base commit that version control does not know is a configuration error
  # Verified by: internal/gate/change_test.go::TestAnUnknownBaseIsAnError
  Given a workspace with a commit
  When the requester runs all gates with the base commit "0000000"
  Then the command reports a configuration error
  And no gate runs
```

### 5a. A gate fails
```gherkin
@AC-0103-06 @alt-5a @BR-0112 @BR-0207
Scenario: The run of all gates stops after the first gate that fails
  # Verified by: internal/cli/cli_test.go::TestRunStopsAfterTheFirstFailedGate
  Given the blocking validator of the gate of "inner/verify" fails
  When the requester runs all gates
  Then the factory reports "gate inner/verify: FAIL"
  And the factory reports nothing about the later gate "outer/review"
  And the command reports a failure
```

### 5b. A gate waits for an approval
```gherkin
@AC-0103-07 @alt-5b @BR-0112 @BR-0207
Scenario: The run of all gates stops at a gate that waits for an approval
  # Verified by: internal/cli/produce_test.go::TestGateWaitsForAnApprovalWithExitCode3
  Given an installed package attaches a blocking approval check to the gate of "outer/review"
  And no person approved its files
  When the requester runs all gates
  Then the factory reports the gate as "PENDING"
  And the command reports that it waits for approval
```

### 6a. The result as data
```gherkin
@AC-0103-08 @alt-6a
Scenario: The requester gets the results of all gates that ran in a machine-readable form
  # Verified by: nothing yet
  Given the gate of the second step of the factory fails
  When the requester runs all gates in a machine-readable form
  Then the factory gives a list with the results of the first two gates
  And the command reports a failure
```

## Traceability
- Commands: `factory run`, `--request-file <file>` (a dash reads the input), `--base <commit>`, `--json`, `--judge-timeout`, `--workspace`, `--factory`
- Code: `internal/cli/cli.go` (`runCmd`, `change`, `verdict`), `internal/ops/ops.go` (`Open`, `Change`), `internal/factory/factory.go` (`Walk`), `internal/gate/resolve.go` (`Resolve`), `internal/gate/run.go` (`RunObserved`), `internal/report/report.go` (`Text`, `JSON`)
- Documents: [Run all gates](../../run-the-factory.md#7-run-all-gates), [What a check can read of the change](../../run-the-factory.md#what-a-check-can-read-of-the-change), [Exit codes and flags](../../run-the-factory.md#exit-codes-and-flags)
