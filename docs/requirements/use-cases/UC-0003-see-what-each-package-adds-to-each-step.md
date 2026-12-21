---
id: UC-0003
title: See what each package adds to each step
primary_actor: factory-operator
status: implemented
---
# UC-0003 See what each package adds to each step

## Goal
The factory operator wants to see, for every step, what the installed packages give its agent, which actions it runs and which checks its gate runs, without running anything. The operator reads this before a run with a package that the operator does not know, because a gate runs commands on the machine and a package can ask for a shell tool.

## Actors
- [factory-operator](../actors/factory-operator.md) (primary)

## Preconditions
- The packages of the project are installed and locked.
- The factory definition and the installed contracts are valid.

## Main flow
1. The factory operator asks the factory for the plan of the factory.
2. The factory assembles the factory from the factory definition and the installed contracts.
3. The factory walks the steps in the order in which the factory reaches their gates: the steps of a loop come before the step that runs that loop.
4. For each step, the factory shows the instructions and then the skills that the installed packages give its agent, each with the name of its package.
5. For each step, the factory shows the tools that this guidance needs, and the actions that the step runs with their commands.
6. For each step, the factory shows the checks of its gate in the order in which they run, validators before judges and judges before approvals: each with its package, its type, its failure policy, the command, rubric or sign-off it runs, and what it reads of the change.
7. The factory runs no check, no action and no agent, and the command succeeds.

## Alternative flows
- 1a. The factory operator asks for machine-readable output: the factory prints the plan as a list of steps in JSON, with the names of the skills and instructions and without their content, and the flow ends at step 7.
- 2a. The installation is not complete or not valid: the factory reports a configuration error and shows no plan, and the use case ends.
- 2b. An installed contract extends a step that the factory does not have: the factory warns that the extension never applies, and the flow continues at step 3.
- 2c. An installed contract gives skills, instructions or actions to a step that runs a loop: the factory warns that they are not loaded or run, shows none of them at that step, and the flow continues at step 3.
- 6a. No installed package attaches a check to the gate of a step: the factory shows that the step has no checks attached, and the flow continues with the next step.

## Postconditions
- The factory operator knows what each package adds to each step, and each command that a gate or an action will run.
- Nothing has run, and nothing in the project has changed.

## Business rules
- BR-0001
- BR-0002
- BR-0003
- BR-0008
- BR-0101
- BR-0102

## Acceptance criteria

### Main flow
```gherkin
@AC-0003-01 @main @BR-0002
Scenario: The plan lists every step with what it loads and checks
  # Verified by: cli/internal/cli/cli_test.go::TestPlanListsEveryStepInWalkOrderWithWhatItLoadsAndChecks
  Given a valid factory with an installed package that gives an instruction and a skill to one step, a validator to the gate of a second step, and a judge to the gate of a third step
  When the factory operator asks the factory for the plan
  Then the command succeeds
  And the factory lists the steps in the order in which the factory reaches their gates
  And the first step loads the instruction and then the skill
  And the second step shows the validator with its command, and the third step shows the judge with its rubric
```

### 1a. Machine-readable plan
```gherkin
@AC-0003-02 @alt-1a
Scenario: The plan in JSON names the guidance without its content
  # Verified by: cli/internal/cli/cli_test.go::TestPlanJSONListsWhatEachStepLoadsWithoutContent
  Given a valid factory with five steps
  When the factory operator asks the factory for the plan in machine-readable output
  Then the factory prints a list of five steps that starts at the first step
  And each skill is named without its content
```

### 2a. The installation is not complete
```gherkin
@AC-0003-03 @alt-2a @BR-0008
Scenario: No plan for a factory whose installation is not complete
  # Verified by: cli/internal/cli/produce_test.go::TestAnInstallationWithAMissingPackageIsAConfigurationError
  Given an installed package whose contract requires a package that is not installed
  When the factory operator asks the factory for the plan
  Then the command reports a configuration error
  And the message names the missing package
```

### 2b. A contract extends a step the factory lacks
```gherkin
@AC-0003-04 @alt-2b @BR-0001
Scenario: An extension of an unknown step is named as a warning
  # Verified by: core/ops/ops_test.go::TestWarningsNameAnExtensionOfAStepTheFactoryLacks
  Given an installed contract that extends a step that the factory does not have
  When the factory assembles the factory
  Then the warnings of the factory name that step
```

### 2c. A contract gives work to a step that runs a loop
```gherkin
@AC-0003-05 @alt-2c
Scenario: A step that runs a loop loads nothing and the factory warns
  # Verified by: core/step/step_test.go::TestWarningsNamesEntriesThatGiveGuidanceToAStepThatRunsALoop
  Given an installed contract that gives guidance to a step that runs a loop
  When the factory assembles the factory
  Then the warnings of the factory name the package and that step
```

### 6a. A gate with no checks
```gherkin
@AC-0003-06 @alt-6a @BR-0101
Scenario: The plan shows a step whose gate has no checks
  # Verified by: cli/internal/cli/cli_test.go::TestPlanListsEveryStepInWalkOrderWithWhatItLoadsAndChecks
  Given a valid factory with a step to whose gate no installed package attaches a check
  When the factory operator asks the factory for the plan
  Then the factory shows that this step has no checks attached
```

## Traceability
- Commands: `factory plan`, `factory plan --json`. `factory packages` prints the same by package: each package with its components and the steps they sit on. In the web UI: the address `/design`, which draws the packages above each step (UC-0607).
- Code: `core/ops/packages.go` (`PackageList`), `cli/internal/cli/packages.go`, `web/src/design/Design.tsx`, with the tests `core/ops/packages_test.go::TestPackageListGivesEachPackageWithItsComponentsAndItsSteps` and `web/src/design/Design.test.tsx::the design shows the factory as blocks with the modules on each, and counts them`. `cli/internal/cli/cli.go` (`planCmd`), `core/ops/ops.go` (`Plan`, `Warnings`), `core/step/step.go` (`Resolve`, `Warnings`), `core/gate/resolve.go` (`Resolve`, `UnknownAddresses`), `core/report/report.go` (`Plan`, `PlanView`), `fgc/factory/factory.go` (`Walk`)
- Documents: [See what the packages add to each step](../../run-the-factory.md#4-see-what-the-packages-add-to-each-step)
