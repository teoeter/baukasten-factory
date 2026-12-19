---
id: UC-0104
title: Run the gates without a model
primary_actor: pipeline
status: implemented
---
# UC-0104 Run the gates without a model

## Goal
The pipeline wants to run the deterministic checks of every gate again on a clean machine, for a branch that a run made. It needs no model and no key for this, and it hands the change over only when these checks pass.

## Actors
- [pipeline](../actors/pipeline.md) (primary)
- [version-control](../actors/version-control.md)

## Preconditions
- The pipeline has the engine and the installed packages, and the factory definition and the contracts are valid.
- The branch of a run holds the change, with the commit of the run.
- The history of the branch is complete, so that version control knows the commit where the branch left the default branch.

## Main flow
1. The pipeline finds the base commit, where the branch left the default branch, and the change request of the run.
2. The pipeline asks the factory to run all gates with the validators only, with that base commit and that change request.
3. The factory loads the factory definition and the contracts of the installed packages.
4. Version control names the files of the workspace that differ from the base commit.
5. The factory takes the steps in the order in which the factory reaches their gates.
6. The factory runs the validators of each gate as in UC-0102.
7. The factory reports each judge and each approval as skipped, because only the validators were asked for, and asks no judge model and no person.
8. The factory reports that every gate passed, and the request succeeds.
9. The pipeline starts the job that opens the merge request, as in UC-0404.

## Alternative flows
- 2a. The pipeline asks for the gate of one step only: the factory runs the validators of that gate as in UC-0102, leaves out its judges and its approvals, and reports the verdict of that gate. The use case ends.
- 2b. The pipeline gives no change request: the factory reports each validator that reads the request as skipped, and the flow continues at step 3.
- 2c. The pipeline gives no base commit: the factory takes the current commit of the workspace as the base, so at step 4 only the changes that are not committed count as changed, and in a clean checkout a check of the changed files finds no file and fails, unless its entry says to skip it. The flow continues at step 3.
- 2d. The pipeline names a set of checks other than all checks or the validators: the factory reports a configuration error and runs no gate. The use case ends.
- 3a. The factory definition or a contract is not valid, or a package is missing: the factory reports a configuration error and runs no gate. The use case ends.
- 4a. The change request cannot be read, or version control does not know the base commit: the factory reports a configuration error and runs no gate. The use case ends.
- 6a. A blocking validator fails or gives no verdict: the factory reports that the gate failed, with its findings, runs no later gate, and reports a failure. The pipeline opens no merge request. The use case ends.

## Postconditions
- The pipeline knows that the validators of every gate passed for the change on the branch.
- No judge model and no person was asked, and no gate waits for an approval.
- The factory recorded no run and changed no file of the workspace.

## Business rules
- BR-0104
- BR-0105
- BR-0110
- BR-0112
- BR-0207

## Acceptance criteria

### Main flow
```gherkin
@AC-0104-01 @main @BR-0207
Scenario: The validators of the shipped packages pass a finished change on the branch of a run
  # Verified by: internal/cli/handoff_test.go::TestTheValidatorsOfTheShippedPackagesPassAFinishedChangeOnABranch
  Given the example workspace with the shipped packages, committed on the default branch
  And a branch of a run whose commit changes one file of the code
  When the pipeline runs all gates with the validators only and the commit of the default branch as the base
  Then the factory reports "gate outer/scenarios: PASS"
  And the command succeeds
```

### 2a. The gate of one step
```gherkin
@AC-0104-02 @alt-2a
Scenario: The gate of one step with the validators only asks no judge
  # Verified by: internal/cli/cli_test.go::TestGateWithChecksValidatorsNeedsNoJudge
  Given the gate of "outer/review" has one blocking judge
  And the judge model would give a score below the threshold
  When the pipeline runs the gate of "outer/review" with the validators only
  Then the factory reports the judge as skipped
  And the command succeeds
```

### 2b. No change request
```gherkin
@AC-0104-03 @alt-2b @BR-0110
Scenario: A validator that reads the change request is skipped when the pipeline gives none
  # Verified by: nothing yet
  Given a blocking validator of a gate reads the change request
  When the pipeline runs all gates with the validators only and without a change request
  Then the factory reports that validator as skipped
  And the validator does not run
```

### 2c. No base commit
```gherkin
@AC-0104-04 @alt-2c
Scenario: Without a base commit the current commit of the workspace is the base
  # Verified by: internal/ops/ops_test.go::TestChangeComparesWithTheCommitOfTheWorkspaceByDefault
  Given two files of the workspace are committed
  And one of them was edited after that commit and the edit is not committed
  When the factory loads the change without a base commit
  Then the change has a base commit
  And only the edited file counts as changed
```

### 2d. An unknown set of checks
```gherkin
@AC-0104-05 @alt-2d @BR-0207
Scenario: A set of checks other than all or the validators is refused
  # Verified by: internal/cli/cli_test.go::TestAnUnknownValueOfChecksIsAConfigurationError
  Given a valid factory
  When the pipeline runs the gate of "outer/review" with the set of checks "judges"
  Then the command reports a configuration error that says which sets of checks exist
```

### 3a. The factory is not valid
```gherkin
@AC-0104-06 @alt-3a @BR-0207
Scenario: All gates are refused when a package that a contract requires is missing
  # Verified by: internal/cli/produce_test.go::TestAnInstallationWithAMissingPackageIsAConfigurationError
  Given a contract of an installed package requires the package "specs", which is not installed
  When all gates run
  Then the command reports a configuration error that names the missing package "specs"
```

### 4a. The base commit is unknown
```gherkin
@AC-0104-07 @alt-4a
Scenario: A base commit that version control does not know is a configuration error
  # Verified by: internal/gate/change_test.go::TestAnUnknownBaseIsAnError
  Given a workspace with a commit
  When the pipeline runs all gates with the base commit "0000000"
  Then the command reports a configuration error
  And no gate runs
```

### 6a. A blocking validator fails
```gherkin
@AC-0104-08 @alt-6a @BR-0104
Scenario: A failed blocking validator fails the gate when only the validators run
  # Verified by: internal/gate/run_test.go::TestRunFailsWhenOnlyValidatorsAreAskedForAndABlockingValidatorFails
  Given the gate has a blocking validator, a blocking judge and a blocking approval check
  And the validator fails
  When the gate runs with the validators only
  Then the gate fails
  And the judge and the approval check are reported as skipped
  And neither of them was asked
```

## Traceability
- Commands: `factory run --checks validators --base <base> --request-file <file>`, `factory gate --loop <loop> --step <step> --checks validators`, `--checks all`, the job `factory-gates` in `packages/gitlab-pipeline/ci/factory-gates.gitlab-ci.yml` with `.factory-change` in `packages/gitlab-pipeline/ci/factory-tools.gitlab-ci.yml`, the job `factory-merge-request` (`needs: [factory-gates]`)
- Code: `internal/cli/cli.go` (`runCmd`, `gateCmd`, `onlyValidators`), `internal/gate/run.go` (`RunObserved`, `ValidatorsOnly`), `internal/gate/change.go` (`LoadChange`)
- Documents: [Exit codes and flags](../../run-the-factory.md#exit-codes-and-flags), [What the handoff checks](../../run-in-a-pipeline.md#6-what-the-handoff-checks), [Use some parts, or another forge](../../run-in-a-pipeline.md#8-use-some-parts-or-another-forge)
