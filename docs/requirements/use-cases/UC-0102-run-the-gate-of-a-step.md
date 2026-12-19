---
id: UC-0102
title: Run the gate of a step
primary_actor: requester
status: implemented
---
# UC-0102 Run the gate of a step

## Goal
The requester wants to know whether the result of one step passes the gate of that step, and which findings stop it. With the findings, the work of the step can be corrected and the gate run again.

## Actors
- [requester](../actors/requester.md) (primary)
- [judge-model](../actors/judge-model.md)
- [approver](../actors/approver.md)
- [version-control](../actors/version-control.md)

## Preconditions
- The packages of the workspace are installed and locked.
- The factory definition and the contracts of the installed packages are valid.
- The workspace holds the result of the step.

## Main flow
1. The requester asks to run the gate of one step, named by its loop and its step.
2. The factory loads the factory definition and the contracts of the installed packages.
3. The factory confirms that the factory definition has that step.
4. The factory collects the checks that the installed packages attach to the gate, each check once: validators first, then judges, then approvals.
5. Version control names the files of the workspace that differ from its current commit.
6. The factory runs each validator on the files of the workspace that its patterns match.
7. The judge model scores the files of each judge against the rubric of the judge.
8. The factory compares the score of each judge with the threshold of the judge.
9. The factory finds, for each approval check, an approval of a person for the current content of its files.
10. The factory reports that the gate passed, with the status of each check, and the request succeeds.

## Alternative flows
- 1a. The requester gives a change request: the factory hands it to every check that reads the request, and continues at step 2.
- 1b. The requester names another base commit: the factory compares the files of the workspace with that commit at step 5, and continues at step 2.
- 2a. The factory definition or a contract is not valid, or a package is missing: the factory reports a configuration error and runs no check. The use case ends.
- 3a. The factory definition has no such step: the factory reports a configuration error that names the gate. The use case ends.
- 4a. No check is attached to the gate: the factory runs no check, reports that the gate passed and that no checks are attached, and the request succeeds. The use case ends.
- 5a. The change request cannot be read, or version control does not know the base commit: the factory reports a configuration error and runs no check. The use case ends.
- 5b. The workspace has no version control or no commit: the factory has no base commit, every file counts as changed, and the flow continues at step 6.
- 6a. A blocking validator fails: the factory still runs every other validator, reports each judge and each approval as skipped, and reports that the gate failed, with the findings of each check. The use case ends, and the work of the step can be corrected and the gate run again.
- 6b. A blocking check gives no verdict, for example a validator that runs past its time limit: the factory gives the check the status error, and the check counts as failed, as in 6a for a validator and in 8a for a judge.
- 6c. No file is left for a check, also after the factory kept only the changed files: the check fails without running, and the check counts as failed, as in 6a for a validator and in 8a for a judge.
- 6d. No file is left for a check, and its entry says to skip the check in that case: the factory reports the check as skipped, and the flow continues with the next check.
- 6e. A check reads the change request, and the gate has none: the factory reports the check as skipped, and the flow continues with the next check.
- 6f. A check under warn fails: the factory reports it as a warning, or keeps the status error when it gave no verdict, the verdict of the gate stays as it is, and the flow continues with the next check.
- 8a. The score of a blocking judge is below its threshold: the factory reports each approval as skipped and reports that the gate failed, with the score and the findings of the judge. The use case ends.
- 9a. No person approved the current content of the files of a blocking approval check: the factory reports that the gate waits for approval. The approver decides as in UC-0401, and the requester runs the gate again. The use case ends.
- 9b. A person rejected the current content of the files of a blocking approval check: the factory reports that the gate failed, with the reason of the rejection as a finding. The use case ends.
- 10a. The requester asked for the result in a machine-readable form: the factory gives the verdict of the gate and the outcome of each check as data. The use case ends.

## Postconditions
- The requester has the verdict of the gate and the status and the findings of each check.
- The factory recorded no run and changed no file of the workspace.

## Business rules
- BR-0002
- BR-0101
- BR-0102
- BR-0103
- BR-0104
- BR-0105
- BR-0106
- BR-0107
- BR-0108
- BR-0109
- BR-0110
- BR-0207
- BR-0401
- BR-0405

## Acceptance criteria

### Main flow
```gherkin
@AC-0102-01 @main @BR-0207
Scenario: The gate of a step passes when its blocking validator passes
  # Verified by: internal/cli/cli_test.go::TestGateExitsZeroWhenItPasses
  Given an installed package attaches one blocking validator to the gate of "inner/verify"
  And the validator passes the files of the workspace
  When the requester runs the gate of "inner/verify"
  Then the factory reports "gate inner/verify: PASS"
  And the command succeeds
```

### 1a. With a change request
```gherkin
@AC-0102-02 @alt-1a @BR-0110
Scenario: A judge that reads the change request gets the request that the requester gives
  # Verified by: internal/cli/cli_test.go::TestGateGivesTheRequestFileToAJudgeThatReadsIt
  Given the judge of the gate of "outer/review" reads the change request
  When the requester runs the gate of "outer/review" with a change request
  Then the judge model is asked once
  And the factory reports "gate outer/review: PASS"
```

### 1b. With another base commit
```gherkin
@AC-0102-03 @alt-1b
Scenario: A check of the changed files gets only the files that differ from the base commit
  # Verified by: internal/gate/run_test.go::TestRunHandsACheckOnlyTheChangedFilesWhenItAsks
  Given two files of the workspace are committed
  And one of them was edited after that commit
  And a validator reads only the changed files
  When the gate runs with that commit as its base
  Then the validator reads the edited file only
```

### 2a. The factory is not valid
```gherkin
@AC-0102-04 @alt-2a @BR-0207
Scenario: The gate is refused when a package that a contract requires is missing
  # Verified by: nothing yet
  Given a contract of an installed package requires a package that is not installed
  When the requester runs the gate of a step
  Then the command reports a configuration error that names the missing package
  And no check runs
```

### 3a. The step does not exist
```gherkin
@AC-0102-05 @alt-3a @BR-0207
Scenario: The gate of a step that the factory does not have is refused
  # Verified by: internal/cli/cli_test.go::TestGateRejectsAnAddressTheFactoryLacks
  Given the factory definition has no step "inner/nowhere"
  When the requester runs the gate of "inner/nowhere"
  Then the command reports a configuration error that names "inner/nowhere"
```

### 4a. No check is attached
```gherkin
@AC-0102-06 @alt-4a @BR-0101
Scenario: A gate with no checks passes
  # Verified by: internal/gate/run_test.go::TestRunAnEmptyPlanPasses
  Given no installed package attaches a check to the gate
  When the gate runs
  Then the gate passes
  And its list of checks is empty
```

### 5a. The base commit is unknown
```gherkin
@AC-0102-07 @alt-5a
Scenario: A base commit that version control does not know is a configuration error
  # Verified by: internal/gate/change_test.go::TestAnUnknownBaseIsAnError
  Given a workspace with a commit
  When the requester runs the gate of a step with the base commit "0000000"
  Then the command reports a configuration error
  And no check runs
```

### 5b. No version control
```gherkin
@AC-0102-08 @alt-5b
Scenario: Without a base commit every file counts as changed
  # Verified by: internal/gate/change_test.go::TestAChangeWithoutABaseTouchesEveryFile
  Given a workspace without version control
  When the factory loads the change
  Then every file counts as changed
  And the change has no diff
```

### 6a. A blocking validator fails
```gherkin
@AC-0102-09 @alt-6a @BR-0103
Scenario: A failed blocking validator fails the gate and the judges do not run
  # Verified by: internal/gate/run_test.go::TestRunABlockingValidatorFailureFailsTheGateAndSkipsJudges
  Given the gate has two blocking validators and one blocking judge
  And the first validator fails with the finding "bad"
  When the gate runs
  Then the gate fails
  And both validators ran
  And the judge is reported as skipped and was not asked
  And the first validator carries the finding "bad"
```

### 6b. A check gives no verdict
```gherkin
@AC-0102-10 @alt-6b @BR-0104
Scenario: A blocking check that gives no verdict fails the gate with the status error
  # Verified by: internal/gate/run_test.go::TestRunACheckThatErrorsFailsTheGate
  Given the blocking validator of the gate times out
  When the gate runs
  Then the gate fails
  And the validator has the status error with the message "validator timed out"
```

### 6c. No file for a check
```gherkin
@AC-0102-11 @alt-6c @BR-0105
Scenario: A check with no files to read fails without running
  # Verified by: internal/gate/run_test.go::TestRunACheckWithNoArtifactsFailsWithoutRunning
  Given no file of the workspace matches the patterns of a blocking validator
  When the gate runs
  Then the validator does not run
  And it fails with the finding "no artifacts matched"
  And the gate fails
```

### 6d. No file, and the entry says skip
```gherkin
@AC-0102-12 @alt-6d @BR-0105
Scenario: A check with no files to read is skipped when its entry says skip
  # Verified by: internal/gate/run_test.go::TestRunACheckWithNoArtifactsIsSkippedUnderOnEmptySkip
  Given no file of the workspace matches the patterns of a blocking validator
  And its entry says to skip it when no file matches
  When the gate runs
  Then the validator does not run
  And it is reported as skipped with a finding that says why
  And the gate passes
```

### 6e. The check reads a request that is missing
```gherkin
@AC-0102-13 @alt-6e @BR-0110
Scenario: A judge that reads the change request is skipped when none is given
  # Verified by: internal/cli/cli_test.go::TestGateSkipsAJudgeThatReadsTheRequestWhenNoneIsGiven
  Given the judge of the gate of "outer/review" reads the change request
  When the requester runs the gate of "outer/review" without a change request
  Then the judge model is not asked
  And the factory reports the judge as skipped
  And the command succeeds
```

### 6f. A check under warn fails
```gherkin
@AC-0102-14 @alt-6f @BR-0109
Scenario: A failed check under warn does not fail the gate
  # Verified by: internal/gate/run_test.go::TestRunAFailureUnderWarnIsReportedButDoesNotFailTheGateOrSkipJudges
  Given a validator under warn fails
  And a blocking judge passes
  When the gate runs
  Then the validator is reported as a warning
  And the judge runs and passes
  And the gate passes
```

### 8a. A judge scores below its threshold
```gherkin
@AC-0102-15 @alt-8a @BR-0108
Scenario: A blocking judge passes with a score above its threshold and fails below it
  # Verified by: internal/cli/cli_test.go::TestGateRunsJudgesThroughTheConfiguredBackend
  Given the gate of "outer/review" has one blocking judge
  When the judge model gives the score 0.9 and the requester runs the gate
  Then the factory reports the score 0.90 and the command succeeds
  When the judge model gives the score 0.5 and the requester runs the gate again
  Then the command reports a failure
```

### 9a. The gate waits for an approval
```gherkin
@AC-0102-16 @alt-9a @BR-0401
Scenario: A gate with an approval waits until a person approves the current files
  # Verified by: internal/cli/produce_test.go::TestGateWaitsForAnApprovalWithExitCode3
  Given an installed package attaches a blocking approval check to the gate of "outer/review"
  When the requester runs the gate of "outer/review"
  Then the factory reports "gate outer/review: PENDING"
  And the command reports that it waits for approval
  When a person approves and the requester runs the gate again
  Then the approval check passes
  When a file of the approval check changes and the requester runs the gate again
  Then the command reports again that it waits for approval
```

### 9b. A person rejected
```gherkin
@AC-0102-17 @alt-9b
Scenario: A rejected approval fails the gate
  # Verified by: internal/gate/approval_test.go::TestARejectedApprovalFailsTheGate
  Given the gate has two blocking approval checks
  And a person rejected one of them and the other waits for a person
  When the gate runs
  Then the gate fails
```

### 10a. The result as data
```gherkin
@AC-0102-18 @alt-10a
Scenario: The requester gets the result of the gate in a machine-readable form
  # Verified by: internal/cli/cli_test.go::TestGateJSONIsAGateResult
  Given the blocking validator of the gate of "inner/verify" passes
  When the requester runs the gate of "inner/verify" in a machine-readable form
  Then the factory gives a gate result that passed
  And the result holds one check named "format"
```

## Traceability
- Commands: `factory gate --loop <loop> --step <step>`, `--request-file <file>` (a dash reads the input), `--base <commit>`, `--json`, `--judge-timeout`, `--workspace`, `--factory`
- Code: `internal/cli/cli.go` (`gateCmd`, `change`, `verdict`), `internal/ops/ops.go` (`Open`, `Change`, `Engine.Runners`), `internal/gate/resolve.go` (`Resolve`), `internal/gate/run.go` (`RunObserved`), `internal/gate/change.go` (`LoadChange`), `internal/check`, `internal/report/report.go` (`Text`)
- Documents: [Run the gate of a step](../../run-the-factory.md#6-run-the-gate-of-a-step), [What a check can read of the change](../../run-the-factory.md#what-a-check-can-read-of-the-change), [Exit codes and flags](../../run-the-factory.md#exit-codes-and-flags)
