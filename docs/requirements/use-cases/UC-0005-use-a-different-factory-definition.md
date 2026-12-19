---
id: UC-0005
title: Use a different factory definition
primary_actor: factory-operator
status: implemented
---
# UC-0005 Use a different factory definition

## Goal
The factory operator wants the factory to run other loops and steps: those of another package that ships a factory definition, or those of a factory definition for one project only. The packages that extend the steps stay as they are.

## Actors
- [factory-operator](../actors/factory-operator.md) (primary)
- [package-manager](../actors/package-manager.md)

## Preconditions
- The factory is assembled from installed packages, and its factory definition comes from an installed package.
- The other factory definition is available, in a package or as a file.

## Main flow
1. The factory operator replaces, in the list of packages of the project, the package that ships the factory definition with the package that ships the other one.
2. The factory operator asks the package manager to install the packages.
3. The factory operator asks the factory to validate the factory.
4. The factory finds no factory definition in the project, and takes the one of the one installed package that ships one.
5. The factory checks the factory definition against the factory format, and checks the installed packages against its steps.
6. The factory reports the factory by its name and names the package that it comes from.

## Alternative flows
- 1a. The factory operator puts a factory definition into the project instead: the factory uses that one, warns that the factory definition of the installed package is not used, and the flow continues at step 5.
- 1b. The factory operator names the file of a factory definition when calling the factory: the factory uses that file, relative to the project or as an absolute path, and the flow continues at step 5.
- 1c. The file that the factory operator names is the factory definition inside an installed package: the factory uses it, but does not count it as coming from that package; it names the file, not the package, as the origin, and when a run starts it reads only the runner settings of the project, never those of the package. The flow continues at step 5.
- 4a. More than one installed package ships a factory definition, and the project has none: the factory reports a configuration error that names the packages and asks to install one of them or to name the one to use, and the use case ends.
- 4b. No installed package ships a factory definition, and the project has none: the factory reports a configuration error that says there is no factory, and the use case ends.
- 5a. The factory definition that the factory operator names does not exist: the factory reports a configuration error and does not fall back to the factory definition of a package, and the use case ends.
- 5b. A step of the factory definition requires a package that is not installed, or that adds no blocking check to the gate of that step: the factory reports a configuration error that names the step and the package, and the use case ends.
- 5c. An installed contract extends a step that the factory definition does not have: the factory warns that this extension never applies, and the flow continues at step 6.
- 5d. The factory definition breaks the factory format: the factory reports a configuration error that says what is wrong, and the use case ends.

## Postconditions
- Every command of the factory uses the loops and steps of the other factory definition.
- When a run starts, the factory reads the runner settings of the project, and without them the runner settings of the package that ships the factory definition. This holds only when the factory found the factory definition in that package itself, not when the factory operator named its file (flow 1c).

## Business rules
- BR-0001
- BR-0004
- BR-0009
- BR-0210

## Acceptance criteria

### Main flow
```gherkin
@AC-0005-01 @main @BR-0001 @BR-0009
Scenario: The factory definition comes from the installed package that ships one
  # Verified by: core/internal/assembly/assembly_test.go::TestAnInstalledPackageShipsTheFactory
  Given a project without a factory definition of its own
  And one installed package that ships a factory definition
  When the factory assembles the factory
  Then the factory uses the factory definition of that package
  And the factory names that package as the origin of the factory
```

### 1a. A factory definition for one project
```gherkin
@AC-0005-02 @alt-1a @BR-0001 @BR-0009
Scenario: The factory definition of the project wins and the factory says so
  # Verified by: core/internal/assembly/assembly_test.go::TestTheWorkspaceFactoryWinsOverAPackageAndSaysSo
  Given a project with a factory definition of its own
  And an installed package that ships a factory definition
  When the factory assembles the factory
  Then the factory uses the factory definition of the project
  And the factory warns that the factory definition of the package is not used
```

### 1b. A named factory definition
```gherkin
@AC-0005-03 @alt-1b @BR-0001 @BR-0009
Scenario: The factory reads the factory definition from the file that is named
  # Verified by: cli/internal/cli/cli_test.go::TestFactoryFlagAcceptsAnAbsolutePath
  Given a factory definition outside the project
  When the factory operator asks the factory to validate the factory and names that file by its absolute path
  Then the command succeeds
```

### 1c. A named factory definition inside a package
```gherkin
@AC-0005-09 @alt-1c @BR-0001 @BR-0009 @BR-0210
Scenario: A named factory definition inside a package does not bring the runner settings of that package
  # Verified by: nothing yet
  Given an installed package that ships a factory definition and runner settings
  And a project without runner settings of its own
  When the factory operator names the factory definition inside that package and the requester starts a run
  Then the factory names the file, not the package, as the origin of the factory
  And the factory uses the built-in runner settings, not those of the package
```

### 4a. More than one package ships a factory definition
```gherkin
@AC-0005-04 @alt-4a @BR-0001 @BR-0009
Scenario: Two packages that ship a factory definition are a configuration error
  # Verified by: core/internal/assembly/assembly_test.go::TestLoadFailsWithoutAFactoryAndWithMoreThanOne
  Given a project without a factory definition of its own
  And two installed packages that ship a factory definition
  When the factory assembles the factory
  Then the factory reports an error that names both packages
```

### 4b. No package ships a factory definition
```gherkin
@AC-0005-05 @alt-4b @BR-0001 @BR-0009
Scenario: Without a factory definition there is no factory
  # Verified by: core/internal/assembly/assembly_test.go::TestLoadFailsWithoutAFactoryAndWithMoreThanOne
  Given a project without a factory definition of its own
  And no installed package that ships a factory definition
  When the factory assembles the factory
  Then the factory reports that there is no factory
```

### 5a. The named factory definition is missing
```gherkin
@AC-0005-06 @alt-5a @BR-0009
Scenario: A named factory definition that does not exist is not replaced by another
  # Verified by: core/internal/assembly/assembly_test.go::TestANamedFactoryFileMustExist
  Given an installed package that ships a factory definition
  When the factory assembles the factory with a named factory definition that does not exist
  Then the factory reports an error
  And the factory does not use the factory definition of the package
```

### 5b. A required package is missing for the other factory
```gherkin
@AC-0005-07 @alt-5b @BR-0004
Scenario: A step of the other factory definition requires a package that does not block its gate
  # Verified by: core/internal/assembly/assembly_test.go::TestAStepRequiresABlockingCheckOfEachPackageItNames
  Given a factory definition whose step requires a package
  And the package is not installed, or it adds no check to the gate of that step, or its check only warns
  When the factory assembles the factory
  Then the factory reports a configuration error that names the step and the package
```

### 5c. Installed contracts extend steps the other factory lacks
```gherkin
@AC-0005-08 @alt-5c @BR-0001
Scenario: An extension of a step that the factory definition lacks gives a warning
  # Verified by: cli/internal/cli/cli_test.go::TestValidateWarnsAboutExtensionsOfStepsTheFactoryLacks
  Given an installed contract that extends a step that the factory definition does not have
  When the factory operator asks the factory to validate the factory
  Then the command succeeds
  And the factory warns and names the step
```

### 5d. The factory definition breaks the format
```gherkin
@AC-0005-10 @alt-5d @BR-0001
Scenario: A factory definition that breaks the format is rejected
  # Verified by: fgc/factory/factory_test.go::TestParseRejectsInvalidFactories
  Given a factory definition whose entry loop is not defined, whose loop repeats a step, whose step runs an unknown loop, whose loops form a cycle, or that has an unknown key
  When the factory reads the factory definition
  Then the factory rejects it and says what is wrong
```

## Traceability
- Commands: `apm install`, `factory validate`, `factory validate --factory <file>`, `--factory` on every command
- Code: `core/internal/assembly/assembly.go` (`Load`, `locate`, `Origin`), `core/internal/apm/apm.go` (`Installed`, `FactoryFile`), `fgc/factory`, `core/ops/ops.go` (`Open`, `RunnerFile`), `cli/internal/cli/cli.go`
- Documents: [Use a different factory](../../run-the-factory.md#use-a-different-factory), [Exit codes and flags](../../run-the-factory.md#exit-codes-and-flags)
