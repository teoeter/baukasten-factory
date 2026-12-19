---
id: UC-0001
title: Assemble a factory from packages
primary_actor: factory-operator
status: implemented
---
# UC-0001 Assemble a factory from packages

## Goal
The factory operator wants a working factory in a new project, built only from installed packages: one package gives the loops and steps, and the others extend those steps. The operator connects no contract to the factory by hand.

## Actors
- [factory-operator](../actors/factory-operator.md) (primary)
- [package-manager](../actors/package-manager.md)
- [version-control](../actors/version-control.md)

## Preconditions
- The engine is built.
- The project is an empty repository of version control.
- The packages are available to the package manager, among them one package that ships a factory definition.
- The project has an empty list of packages.

## Main flow
1. The factory operator asks the package manager to install the package that ships the factory definition and the packages that extend its steps.
2. The package manager adds the packages to the list of packages of the project.
3. The package manager copies each package, with its contract, to the installed packages of the project.
4. The package manager writes the record of the installed packages, with the installed version of each package.
5. The factory operator asks the factory to validate the factory.
6. The factory reads the installed packages in the order of the record of the installed packages.
7. The factory takes the factory definition of the one installed package that ships one, because the project has no factory definition of its own.
8. The factory loads the contract of every installed package that ships one, and each contract extends the steps that it names.
9. The factory checks that every package that a contract or a step requires is installed, and that each package a step requires adds a blocking check to the gate of that step.
10. The factory reports the name of the factory, the package it comes from and the number of valid contracts.
11. The factory operator commits the factory, so that a run starts from a commit.

## Alternative flows
- 6a. The project has no record of the installed packages, or that record names a package that is not installed: the factory reports a configuration error that asks to install the packages, and the use case ends.
- 7a. No installed package ships a factory definition: the factory reports a configuration error that says there is no factory, and the use case ends.
- 9a. A contract requires a package that is not installed: the factory reports a configuration error that names both packages, and the use case ends.
- 9b. A step requires a package that is not installed, or that adds no blocking check to the gate of that step: the factory reports a configuration error that names the step and the package, and the use case ends.

## Postconditions
- The record of the installed packages names every installed package and its version.
- The factory has the loops and steps of the factory definition of the installed package.
- Each step gets what the installed contracts give it, in the order of the record of the installed packages.
- The factory and the record of the installed packages are committed.

## Business rules
- BR-0001
- BR-0002
- BR-0003
- BR-0004
- BR-0008
- BR-0009

## Acceptance criteria

### Main flow
```gherkin
@AC-0001-01 @main @BR-0001 @BR-0003
Scenario: A factory is assembled from the installed packages
  # Verified by: cli/internal/cli/produce_test.go::TestTheFactoryComesFromAnInstalledPackage
  Given a project without a factory definition of its own
  And an installed package that ships the factory definition and no contract
  And a second installed package that ships a contract
  When the factory operator asks the factory to validate the factory
  Then the factory reports the factory by name, with the package it comes from
  And the factory reports one valid contract
```

### 6a. Packages not installed
```gherkin
@AC-0001-02 @alt-6a @BR-0003
Scenario: A project without a record of the installed packages has no factory
  # Verified by: cli/internal/cli/cli_test.go::TestValidateFailsWithoutALockfile
  Given a project whose record of the installed packages is missing
  When the factory operator asks the factory to validate the factory
  Then the command reports a configuration error
  And the message asks to install the packages
```

### 7a. No package ships a factory definition
```gherkin
@AC-0001-03 @alt-7a @BR-0001 @BR-0009
Scenario: Without a factory definition there is no factory
  # Verified by: core/internal/assembly/assembly_test.go::TestLoadFailsWithoutAFactoryAndWithMoreThanOne
  Given a project without a factory definition of its own
  And no installed package that ships a factory definition
  When the factory operator asks the factory to validate the factory
  Then the factory reports that there is no factory
```

### 9a. A package that a contract requires is missing
```gherkin
@AC-0001-04 @alt-9a @BR-0008
Scenario: A contract that requires a missing package makes the factory invalid
  # Verified by: core/internal/assembly/assembly_test.go::TestAPackageThatRequiresAMissingPackageIsRejected
  Given an installed package whose contract requires a package that is not installed
  When the factory operator asks the factory to validate the factory
  Then the factory reports a configuration error that names both packages
  And with the required package installed the factory is valid
```

### 9b. A package that a step requires is missing or does not block
```gherkin
@AC-0001-05 @alt-9b @BR-0004
Scenario: A step that requires a package needs a blocking check of that package
  # Verified by: core/internal/assembly/assembly_test.go::TestAStepRequiresABlockingCheckOfEachPackageItNames
  Given a step of the factory definition that requires a package
  And the package is not installed, or it adds no check to the gate of that step, or its check only warns
  When the factory operator asks the factory to validate the factory
  Then the factory reports a configuration error that names the step and the package
```

## Traceability
- Commands: `apm init -y --target claude`, `apm install <path of a package> ...`, `factory validate`, `git commit`
- Code: `core/internal/assembly`, `core/internal/apm`, `fgc/factory`, `fgc/contract`, `cli/internal/cli/cli.go`
- Documents: `docs/start-a-new-factory.md`, section "3. Install the packages"; [Install the packages](../../run-the-factory.md#1-install-the-packages)
