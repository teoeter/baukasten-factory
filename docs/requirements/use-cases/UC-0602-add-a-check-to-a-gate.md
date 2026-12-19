---
id: UC-0602
title: Add a check to a gate
primary_actor: package-author
status: implemented
---
# UC-0602 Add a check to a gate

## Goal
The package author wants the gate of a step to check what the work of the step produced, by a rule that code can check or by a rubric that needs judgment. The package names the gate, and the factory runs the check there and reports its findings, without the factory operator knowing the inside of the package.

## Actors
- [package-author](../actors/package-author.md) (primary)
- [package-manager](../actors/package-manager.md)
- [judge-model](../actors/judge-model.md)

## Preconditions
- The package is in the list of the packages of the project.
- The factory definition has the step whose gate the package means to extend.

## Main flow
1. The package author writes the check into the package: a validator, which is a program that reads a request and replies with a verdict and findings, or a judge, which is a rubric with criteria.
2. The package author declares the check in the contract of the package with the patterns of the files it reads, and with the command of a validator or the rubric and the threshold of a judge.
3. The package author adds an entry to the contract that names the loop, the step and the check, and says whether a failure blocks the gate or only warns, and what happens when no file matches.
4. The package manager installs the package and locks its version.
5. The factory checks the contract against the format, and checks that the rubric of a judge is a file inside the package.
6. The factory shows the check at the gate of the step in its plan, with the validators before the judges.
7. At the gate of the step, the factory hands the check the files of the workspace that its patterns match, and the request and the change when the check asks for them.
8. The validator replies with its verdict and its findings, or the judge model gives a score and findings that the factory compares with the threshold.
9. The factory reports the check with its verdict and its findings in the result of the gate.

## Alternative flows
- 3a. The entry names a step that the factory definition does not have: the factory warns that the entry will never apply, and the check never runs. The use case ends.
- 3b. The package attaches the same check to the same gate more than once: the factory runs it once, with the stricter setting of each entry. The flow continues.
- 5a. The contract does not meet the format, for example a validator without files to read or a validator with a rubric: the factory reports a configuration error. The use case ends.
- 5b. The rubric of a judge is missing or outside the package: the factory reports a configuration error that names the check. The use case ends.
- 5c. A step requires the package, and the package attaches no blocking check to the gate of that step: the factory reports a configuration error. The use case ends.
- 7a. No file matches the patterns of the check: the check fails with the finding that no artifacts matched, without running. The flow continues at step 9.
- 7b. No file matches, and the entry says to skip: the factory reports the check as skipped, and the gate does not fail because of it. The flow continues at step 9.
- 7c. The check is a judge, and a blocking validator of the same gate failed or gave no verdict: the factory reports the judge as skipped. The flow continues at step 9.
- 7d. The check asks for the request, and the gate has none: the factory reports the check as skipped. The flow continues at step 9.
- 8a. The validator exits with an error, runs past its time limit, or replies without a verdict: the factory reports the check with the status error, as a failed check. The flow continues at step 9.
- 8b. The score of the judge is below its threshold: the check fails and keeps the findings of the judge. The flow continues at step 9.
- 8c. The check does not pass and its entry says warn: the factory reports it as a warning, or with the status error when it gave no verdict, and the gate does not fail because of it. The flow continues at step 9.

## Postconditions
- The gate of the step runs the check in every run and every time the gate is run alone.
- A blocking check that fails fails the gate, and its findings go back to the work of the step.

## Business rules
- BR-0001
- BR-0004
- BR-0102
- BR-0103
- BR-0104
- BR-0105
- BR-0106
- BR-0107
- BR-0108
- BR-0109
- BR-0110
- BR-0111

## Acceptance criteria

### Main flow
```gherkin
@AC-0602-01 @main @BR-0107
Scenario: A validator of a package reports its findings at the gate of its step
  # Verified by: internal/cli/cli_test.go::TestGateExitsOneAndPrintsFindingsWhenItFails
  Given the installed package "demo" attaches the validator "format" to the gate of "inner/verify"
  And the validator reads a specification of the workspace and finds a missing section on line 2
  When the gate of "inner/verify" runs
  Then the result of the gate lists "demo/format"
  And it shows the finding with the specification, the line 2, the rule "missing-section" and its message
  And the gate fails
```

### 3a. The step does not exist
```gherkin
@AC-0602-02 @alt-3a @BR-0001
Scenario: A check for a gate that the factory does not have never runs
  # Verified by: internal/cli/cli_test.go::TestValidateWarnsAboutExtensionsOfStepsTheFactoryLacks
  Given the contract of an installed package attaches a judge to the step "outer/audit"
  And the factory definition has no step "outer/audit"
  When the factory checks the factory and its contracts
  Then the factory warns about the entry for "outer/audit"
  And the command succeeds
```

### 3b. The same check twice
```gherkin
@AC-0602-03 @alt-3b @BR-0106
Scenario: A check attached twice by one package runs once and blocks
  # Verified by: internal/gate/resolve_test.go::TestResolveRunsACheckOncePerPackageAndBlockWins
  Given the package "a" attaches its validator "v" to "inner/verify" once under warn and once under block
  And the package "b" attaches its own validator "v" to "inner/verify" under warn
  When the factory resolves the gate of "inner/verify"
  Then the gate runs "a/v" once under block
  And it runs "b/v" under warn
```

### 5a. The contract does not meet the format
```gherkin
@AC-0602-04 @alt-5a
Scenario: A check with the fields of another type is refused
  # Verified by: internal/contract/contract_test.go::TestParseRejectsComponentsWithFieldsOfAnotherType
  Given a contract declares a validator without the patterns of the files it reads
  When the factory reads the contract
  Then the factory refuses the contract
```

### 5b. The rubric is not in the package
```gherkin
@AC-0602-05 @alt-5b @BR-0111
Scenario: A judge whose rubric is missing or outside its package is refused
  # Verified by: internal/apm/apm_test.go::TestDiscoverErrors
  Given the contract of an installed package declares a judge whose rubric is outside the package
  When the factory reads the installed packages
  Then the factory reports an error that the rubric must be a path inside the package
```

### 5c. A required package without a blocking check
```gherkin
@AC-0602-06 @alt-5c @BR-0004
Scenario: A required package whose check at the step only warns is a configuration error
  # Verified by: internal/assembly/assembly_test.go::TestAStepRequiresABlockingCheckOfEachPackageItNames
  Given the step "outer/specify" requires the package "specs"
  And "specs" attaches its check to the gate of "outer/specify" under warn
  When the factory loads the factory and its packages
  Then the factory reports that "specs" adds no blocking check to that gate
```

### 7a. No file to check
```gherkin
@AC-0602-07 @alt-7a @BR-0105
Scenario: A check with no matching file fails without running
  # Verified by: internal/gate/run_test.go::TestRunACheckWithNoArtifactsFailsWithoutRunning
  Given no file of the workspace matches the patterns of a blocking validator
  When the gate runs
  Then the validator does not run
  And it fails with the finding that no artifacts matched
  And the gate fails
```

### 7b. No file to check, and the entry says skip
```gherkin
@AC-0602-08 @alt-7b @BR-0105
Scenario: A check with no matching file is skipped when its entry says skip
  # Verified by: internal/gate/run_test.go::TestRunACheckWithNoArtifactsIsSkippedUnderOnEmptySkip
  Given no file of the workspace matches the patterns of a check
  And the entry of the check says to skip when no file matches
  When the gate runs
  Then the factory reports the check as skipped
  And the gate does not fail because of it
```

### 7c. A judge after a failed validator
```gherkin
@AC-0602-09 @alt-7c @BR-0102 @BR-0103
Scenario: A judge is skipped after a blocking validator of its gate failed
  # Verified by: internal/gate/run_test.go::TestRunABlockingValidatorFailureFailsTheGateAndSkipsJudges
  Given a gate with a blocking validator and a judge
  And the validator fails
  When the gate runs
  Then the factory reports the judge as skipped
  And the gate fails
```

### 7d. The check asks for a request that is not there
```gherkin
@AC-0602-10 @alt-7d @BR-0110
Scenario: A check that reads the request is skipped at a gate without one
  # Verified by: internal/gate/run_test.go::TestRunSkipsACheckThatNeedsARequestWhenThereIsNone
  Given a check whose contract asks for the request
  And the gate has no request
  When the gate runs
  Then the factory reports the check as skipped
```

### 8a. The validator gives no verdict
```gherkin
@AC-0602-11 @alt-8a @BR-0104
Scenario: A validator that gives no verdict has the status error
  # Verified by: internal/check/validator_test.go::TestValidatorFailsClosed
  Given a validator that exits with an error, prints a reply that is not a verdict, or runs past its time limit
  When the factory runs the validator
  Then the check has no verdict and an error
  And it does not pass
```

### 8b. The score is below the threshold
```gherkin
@AC-0602-12 @alt-8b @BR-0108
Scenario: A judge whose score is below its threshold fails and keeps its findings
  # Verified by: internal/check/judge_test.go::TestJudgeFailsBelowTheThresholdAndKeepsFindings
  Given a judge with a threshold
  And the judge model gives a score below that threshold with findings
  When the factory runs the judge
  Then the judge fails
  And its findings are kept
```

### 8c. The check only warns
```gherkin
@AC-0602-13 @alt-8c @BR-0109
Scenario: A check under warn that fails does not fail the gate
  # Verified by: internal/gate/run_test.go::TestRunAFailureUnderWarnIsReportedButDoesNotFailTheGateOrSkipJudges
  Given a validator whose entry says warn
  And the validator fails
  When the gate runs
  Then the factory reports the validator as a warning
  And the gate does not fail because of it
  And the judges of the gate still run
```

## Traceability
- Commands: `apm install`, `factory validate`, `factory plan`, `factory gate --loop <loop> --step <step>`, `factory run`, `factory produce`
- Code: `schemas/contract.schema.yaml`, `internal/contract/contract.go` (`Parse`), `internal/apm/apm.go` (`Installed`, `checkRubrics`), `internal/assembly/assembly.go` (`requiredAtSteps`), `internal/gate/resolve.go` (`Resolve`), `internal/gate/run.go` (`RunObserved`), `internal/check/validator.go` (`ValidatorRunner`), `internal/check/judge.go` (`JudgeRunner`), `packages/go-tdd/internal/protocol/protocol.go` (`Main`)
- Documents: [Write your own package](../../../README.md#write-your-own-package), [Run the gate of a step](../../run-the-factory.md#6-run-the-gate-of-a-step)
