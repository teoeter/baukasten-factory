---
id: UC-0002
title: Validate the factory and its contracts
primary_actor: factory-operator
status: implemented
---
# UC-0002 Validate the factory and its contracts

## Goal
The factory operator wants to know, before the first run and after each change to the packages, that the factory definition and every installed contract are valid and that the installation is complete. A configuration error found here does not stop a run later.

## Actors
- [factory-operator](../actors/factory-operator.md) (primary)
- [pipeline](../actors/pipeline.md)

## Preconditions
- The packages of the project are installed and locked.
- The engine is built.

## Main flow
1. The factory operator asks the factory to validate the factory.
2. The factory reads the record of the installed packages and finds each package it names among the installed packages.
3. The factory checks each contract against the contract format, and checks that each extension names components that the contract defines.
4. The factory checks that each contract is for the package that ships it, and that each skill, instruction and rubric it declares is a file inside that package.
5. The factory finds the factory definition and checks it against the factory format: the entry loop, the steps of each loop, the loops they run, and the task files.
6. The factory checks that every package that a contract or a step requires is installed, and that each package a step requires adds a blocking check to the gate of that step.
7. The factory reports that the factory, with where it comes from, and the number of contracts are valid.

## Alternative flows
- 1a. The pipeline asks for the validation before each of its jobs: the flow is the same, and a configuration error stops the job.
- 2a. The project has no record of the installed packages, or that record names a package that is not installed: the factory reports a configuration error that asks to install the packages, and the use case ends.
- 3a. A contract breaks the contract format, or an extension names a component that the contract does not define: the factory reports a configuration error that names the contract, and the use case ends.
- 4a. A contract is for another package, or it declares a skill, an instruction or a rubric that is not a file inside its package: the factory reports a configuration error that names the contract, and the use case ends.
- 5a. The project has no factory definition and no installed package ships one, or more than one installed package ships one: the factory reports a configuration error, and the use case ends.
- 5b. The factory definition breaks the factory format: the factory reports a configuration error that names the factory definition, and the use case ends.
- 5c. The project has a factory definition of its own and an installed package ships one too: the factory uses the one of the project, warns that the one of the package is not used, and the flow continues at step 6.
- 6a. A contract requires a package that is not installed: the factory reports a configuration error that names both packages, and the use case ends.
- 6b. A step requires a package that is not installed, or that adds no blocking check to the gate of that step: the factory reports a configuration error that names the step and the package, and the use case ends.
- 7a. A contract extends a step that the factory does not have: the factory warns that this extension never applies, and still reports the factory as valid.
- 7b. A contract gives skills, instructions or actions to a step that runs a loop: the factory warns that they are not loaded or run, and still reports the factory as valid.

## Postconditions
- The factory operator knows that the factory definition and every installed contract are valid.
- Every package that a contract or a step requires is installed.
- Nothing in the project has changed.

## Business rules
- BR-0001
- BR-0003
- BR-0004
- BR-0007
- BR-0008
- BR-0009
- BR-0111
- BR-0207

## Acceptance criteria

### Main flow
```gherkin
@AC-0002-01 @main
Scenario: A valid installation is reported as valid
  # Verified by: cli/internal/cli/cli_test.go::TestValidateAcceptsAValidWorkspace
  Given a project with a valid factory definition and one installed package with a valid contract
  When the factory operator asks the factory to validate the factory
  Then the command succeeds
  And the factory reports one valid contract
```

### 1a. The pipeline validates before each job
```gherkin
@AC-0002-02 @alt-1a @BR-0207
Scenario: A configuration error stops a job of the pipeline
  # Verified by: nothing yet
  Given a project whose installation is not complete
  When the pipeline asks the factory to validate the factory before a job
  Then the command reports a configuration error
  And the job stops
```

### 2a. Packages not installed
```gherkin
@AC-0002-03 @alt-2a @BR-0003
Scenario: A project without a record of the installed packages is a configuration error
  # Verified by: cli/internal/cli/cli_test.go::TestValidateFailsWithoutALockfile
  Given a project whose record of the installed packages is missing
  When the factory operator asks the factory to validate the factory
  Then the command reports a configuration error
  And the message asks to install the packages
```

### 3a. A contract breaks the format
```gherkin
@AC-0002-04 @alt-3a
Scenario: An extension that names an undefined component is rejected
  # Verified by: fgc/contract/contract_test.go::TestParseRejectsAnExtensionThatNamesAnUndefinedComponent
  Given a contract whose extension names a component that the contract does not define
  When the factory reads the contract
  Then the factory rejects the contract and names the component
```

### 4a. A contract declares what its package does not ship
```gherkin
@AC-0002-05 @alt-4a @BR-0007 @BR-0111
Scenario: A contract that does not match its package is rejected
  # Verified by: core/internal/apm/apm_test.go::TestDiscoverErrors
  Given an installed package whose contract is for another package, or declares a skill, an instruction or a rubric that the package does not ship
  When the factory reads the installed packages
  Then the factory reports an error that names the contract
```

### 5a. No factory definition, or more than one
```gherkin
@AC-0002-06 @alt-5a @BR-0001 @BR-0009
Scenario: The factory needs exactly one factory definition
  # Verified by: core/internal/assembly/assembly_test.go::TestLoadFailsWithoutAFactoryAndWithMoreThanOne
  Given a project without a factory definition of its own
  And either no installed package or two installed packages that ship a factory definition
  When the factory operator asks the factory to validate the factory
  Then the factory reports a configuration error
  And with two packages the message names both of them
```

### 5b. The factory definition breaks the format
```gherkin
@AC-0002-07 @alt-5b @BR-0001
Scenario: A factory definition that breaks the format is rejected
  # Verified by: fgc/factory/factory_test.go::TestParseRejectsInvalidFactories
  Given a factory definition whose entry loop is not defined, whose loop repeats a step, whose step runs an unknown loop, whose loops form a cycle, or that has an unknown key
  When the factory reads the factory definition
  Then the factory rejects it and says what is wrong
```

### 5c. The project overrides the factory of a package
```gherkin
@AC-0002-08 @alt-5c @BR-0001 @BR-0009
Scenario: The factory definition of the project wins and the factory says so
  # Verified by: core/internal/assembly/assembly_test.go::TestTheWorkspaceFactoryWinsOverAPackageAndSaysSo
  Given a project with a factory definition of its own
  And an installed package that ships a factory definition
  When the factory operator asks the factory to validate the factory
  Then the factory uses the factory definition of the project
  And the factory warns that the factory definition of the package is not used
```

### 6a. A package that a contract requires is missing
```gherkin
@AC-0002-09 @alt-6a @BR-0008
Scenario: A contract that requires a missing package is a configuration error
  # Verified by: cli/internal/cli/produce_test.go::TestAnInstallationWithAMissingPackageIsAConfigurationError
  Given an installed package whose contract requires a package that is not installed
  When the factory operator asks the factory to validate the factory
  Then the command reports a configuration error
  And the message names the missing package
```

### 6b. A package that a step requires is missing or does not block
```gherkin
@AC-0002-10 @alt-6b @BR-0004
Scenario: A step that requires a package needs a blocking check of that package
  # Verified by: core/internal/assembly/assembly_test.go::TestAStepRequiresABlockingCheckOfEachPackageItNames
  Given a step of the factory definition that requires a package
  And the package is not installed, or it adds no check to the gate of that step, or its check only warns
  When the factory operator asks the factory to validate the factory
  Then the factory reports a configuration error that names the step and the package
```

### 7a. A contract extends a step the factory lacks
```gherkin
@AC-0002-11 @alt-7a @BR-0001
Scenario: An extension of an unknown step gives a warning, not an error
  # Verified by: cli/internal/cli/cli_test.go::TestValidateWarnsAboutExtensionsOfStepsTheFactoryLacks
  Given an installed contract that extends a step that the factory does not have
  When the factory operator asks the factory to validate the factory
  Then the command succeeds
  And the factory warns and names the step
```

### 7b. A contract gives work to a step that runs a loop
```gherkin
@AC-0002-12 @alt-7b
Scenario: Guidance for a step that runs a loop gives a warning, not an error
  # Verified by: cli/internal/cli/cli_test.go::TestValidateWarnsAboutGuidanceForAStepThatRunsALoop
  Given an installed contract that gives a skill and an instruction to a step that runs a loop
  When the factory operator asks the factory to validate the factory
  Then the command succeeds
  And the factory warns and names the step
```

## Traceability
- Commands: `factory validate`, `factory validate --workspace <dir> --factory <file>`, job setup `.factory-tools` in `packages/gitlab-pipeline/ci/factory-tools.gitlab-ci.yml`
- Code: `cli/internal/cli/cli.go` (`validateCmd`), `core/ops/ops.go` (`Open`, `Warnings`), `core/internal/assembly`, `core/internal/apm`, `fgc/contract`, `fgc/factory`, `core/gate/resolve.go` (`UnknownAddresses`), `core/step/step.go` (`Warnings`), `fgc/schemas/contract.schema.yaml`, `fgc/schemas/factory.schema.yaml`
- Documents: [Validate the factory and the contracts](../../run-the-factory.md#3-validate-the-factory-and-the-contracts), [Set up the repository on GitLab](../../run-in-a-pipeline.md#3-set-up-the-repository-on-gitlab)
