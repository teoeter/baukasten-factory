---
id: UC-0004
title: Add or remove a package
primary_actor: factory-operator
status: implemented
---
# UC-0004 Add or remove a package

## Goal
The factory operator wants to change what the factory can do by adding a package or removing one, without a change to the factory definition or to the engine.

## Actors
- [factory-operator](../actors/factory-operator.md) (primary)
- [package-manager](../actors/package-manager.md)

## Preconditions
- The factory is assembled from installed packages and is valid.
- The package to add is available to the package manager.

## Main flow
1. The factory operator adds the package to the list of packages of the project.
2. The factory operator asks the package manager to install the packages.
3. The package manager copies the package, with its contract, to the installed packages and writes the record of the installed packages again.
4. The factory operator asks the factory to validate the factory.
5. The factory reads the installed packages in the order of that record, with the new package among them.
6. The factory checks the contract of the new package, and checks that every package that it requires is installed.
7. The factory reports the factory and the number of valid contracts, one more than before.
8. The factory operator asks the factory for the plan of the factory.
9. The factory shows the new package at each step that its contract extends, with the tools that its guidance needs.

## Alternative flows
- 1a. The factory operator removes a package from the list instead: after the install, the factory reads the installed packages without it, reports one valid contract less, and the plan shows the steps without what the package gave them; the flow continues at step 4.
- 2a. The factory operator does not install again: the record of the installed packages does not name the new package, and the factory assembles the factory and shows the plan without it.
- 5a. The record of the installed packages names a package that is not installed: the factory reports a configuration error that asks to install the packages, and the use case ends.
- 6a. The contract of the new package is not valid, or declares a skill, an instruction or a rubric that the package does not ship: the factory reports a configuration error that names the contract, and the use case ends.
- 6b. The new package requires a package that is not installed, or the removed package is one that another package requires: the factory reports a configuration error that names both packages, and the use case ends.
- 6c. The removed package is one that a step requires: the factory reports a configuration error that names the step and the package, and the use case ends.
- 9a. The contract of the new package extends a step that the factory does not have: the factory warns that the extension never applies, and the plan does not show it.

## Postconditions
- The record of the installed packages names the new package and its version.
- Each step that the contract of the new package extends gets what the package gives it, beside what the other packages give it.
- The factory definition and the engine are unchanged.

## Business rules
- BR-0001
- BR-0002
- BR-0003
- BR-0004
- BR-0007
- BR-0008

## Acceptance criteria

### Main flow
```gherkin
@AC-0004-01 @main @BR-0002 @BR-0003
Scenario: A new package shows at the steps that it extends, beside the packages that were there
  # Verified by: nothing yet
  Given a valid factory with an installed package that gives guidance to a step
  When the factory operator adds a second package whose contract gives an instruction and a tool to the same step, and installs the packages again
  And the factory operator asks the factory to validate the factory
  Then the factory reports one valid contract more than before
  When the factory operator asks the factory for the plan
  Then the step shows the guidance of both packages, and the tool that the new package asks for
```

### 1a. A package is removed
```gherkin
@AC-0004-02 @alt-1a @BR-0003
Scenario: A removed package no longer extends its steps
  # Verified by: nothing yet
  Given a valid factory with a package that attaches the only check to the gate of a step
  And no step and no other package requires that package
  When the factory operator removes the package and installs the packages again
  And the factory operator asks the factory for the plan
  Then the factory reports the factory as valid with one contract less
  And the plan shows that this step has no checks attached
```

### 2a. The package is not installed again
```gherkin
@AC-0004-03 @alt-2a @BR-0003
Scenario: A package that the record of the installed packages does not name extends no step
  # Verified by: nothing yet
  Given a package that is listed for the project but is not in the record of the installed packages
  When the factory operator asks the factory for the plan
  Then the plan shows no component of that package
```

### 5a. A locked package is not installed
```gherkin
@AC-0004-04 @alt-5a @BR-0003
Scenario: A locked package that is not installed is a configuration error
  # Verified by: core/internal/apm/apm_test.go::TestDiscoverErrors
  Given a record of the installed packages that names a package that is not installed
  When the factory reads the installed packages
  Then the factory reports an error that asks to install the packages
```

### 6a. The contract of the new package is not valid
```gherkin
@AC-0004-05 @alt-6a @BR-0007
Scenario: A contract that declares a skill its package does not ship is rejected
  # Verified by: cli/internal/cli/cli_test.go::TestValidateFailsWhenADeclaredSkillIsNotShipped
  Given an installed package whose contract declares a skill that the package does not ship
  When the factory operator asks the factory to validate the factory
  Then the command reports a configuration error
  And the message names the skill
```

### 6b. A package that another package requires is missing
```gherkin
@AC-0004-06 @alt-6b @BR-0008
Scenario: A package that requires a missing package is rejected
  # Verified by: core/internal/assembly/assembly_test.go::TestAPackageThatRequiresAMissingPackageIsRejected
  Given an installed package whose contract requires a package that is not installed
  When the factory operator asks the factory to validate the factory
  Then the factory reports a configuration error that names both packages
  And with the required package installed the factory is valid
```

### 6c. A package that a step requires is removed
```gherkin
@AC-0004-07 @alt-6c @BR-0004
Scenario: Removing a package that a step requires is a configuration error
  # Verified by: core/internal/assembly/assembly_test.go::TestAStepRequiresABlockingCheckOfEachPackageItNames
  Given a step of the factory definition that requires a package
  And the package is not installed
  When the factory operator asks the factory to validate the factory
  Then the factory reports a configuration error that names the step and the package
```

### 9a. The new package extends a step the factory lacks
```gherkin
@AC-0004-08 @alt-9a @BR-0001
Scenario: An extension of a step that the factory lacks never applies
  # Verified by: cli/internal/cli/cli_test.go::TestValidateWarnsAboutExtensionsOfStepsTheFactoryLacks
  Given an installed contract that extends a step that the factory does not have
  When the factory operator asks the factory to validate the factory
  Then the command succeeds
  And the factory warns and names the step
```

## Traceability
- Commands: `apm install`, `factory validate`, `factory plan`. `factory packages commit` keeps the change as one commit of the files of the package manager (ADR-0050). In the web UI: the marketplace adds a package and the view of one package removes it (UC-0606, UC-0607).
- Code: `core/ops/packages.go` (`CommitPackages`), `api/internal/packages` (`Desk.Install`, `Desk.Remove`), with the tests `core/ops/packages_test.go::TestCommitPackagesCommitsTheFilesOfThePackageManagerAlone`, `api/internal/packages/packages_test.go::TestInstallAddsAPackageValidatesAndCommitsTheChangeAlone` and `api/internal/packages/packages_test.go::TestRemoveTakesAPackageAwayAndReportsAFactoryThatIsNotValid`. `core/internal/apm/apm.go` (`Installed`), `core/internal/assembly/assembly.go` (`requiredPackages`, `requiredAtSteps`), `core/step`, `core/gate/resolve.go`, `cli/internal/cli/cli.go`
- Documents: [Add or remove a package](../../run-the-factory.md#add-or-remove-a-package), [After you change a package](../../run-the-factory.md#after-you-change-a-package)
