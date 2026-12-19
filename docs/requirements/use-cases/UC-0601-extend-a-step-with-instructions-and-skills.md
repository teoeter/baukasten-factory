---
id: UC-0601
title: Extend a step with instructions and skills
primary_actor: package-author
status: implemented
---
# UC-0601 Extend a step with instructions and skills

## Goal
The package author wants the agent of a step to know what the package knows, such as a template, a rule of the codebase or a way of working, without the factory operator knowing the inside of the package. The package names the step, and the factory gives the guidance to the agent of that step and of no other step.

## Actors
- [package-author](../actors/package-author.md) (primary)
- [package-manager](../actors/package-manager.md)
- [coding-agent](../actors/coding-agent.md)
- [factory-operator](../actors/factory-operator.md)

## Preconditions
- The package is in the list of the packages of the project.
- The factory definition has the step that the package means to extend.

## Main flow
1. The package author writes an instruction or a skill into the package.
2. The package author declares it in the contract of the package as a component of the type instruction or skill, with the tools the agent needs to follow it.
3. The package author adds an entry to the contract that names the loop, the step and the component.
4. The package manager installs the package and locks its version.
5. The factory checks the contract against the format, and checks that the package ships every instruction and skill that the contract declares.
6. The factory shows the component at the step in its plan, with the tools it needs.
7. The factory builds the brief of the step: the instructions and then the skills of every installed package, each with its package, its path and its content, and the union of the tools they need.
8. At the step in a run, the factory gives the brief to the coding agent of the step, with the tools that the guidance needs.

## Alternative flows
- 3a. The entry names a step that the factory definition does not have: the factory warns that the entry will never apply, and no agent gets the component. The use case ends.
- 3b. The entry names a step that runs another loop: the factory warns that the guidance is not loaded, and the brief of that step stays empty. The use case ends.
- 5a. The contract does not meet the format, for example an instruction that names files to check or an entry that names a component the contract does not define: the factory reports a configuration error. The use case ends.
- 5b. The package does not ship the file of an instruction or a skill that the contract declares: the factory reports a configuration error that names the component. The use case ends.
- 8a. The settings of the run deny a tool that the guidance needs: the coding agent does not get that tool, and the factory reports it as refused. The flow continues.

## Postconditions
- The brief of the step holds the instructions and skills of the package, and no brief of another step holds them.
- The coding agent of the step gets them in every attempt at the step.

## Business rules
- BR-0001
- BR-0002
- BR-0003
- BR-0007
- BR-0205

## Acceptance criteria

### Main flow
```gherkin
@AC-0601-01 @main @BR-0002 @BR-0003
Scenario: An instruction and a skill of a package reach the brief of their step
  # Verified by: cli/internal/cli/cli_test.go::TestStepPrintsInstructionsThenSkillsWithTheirContent
  Given the installed package "demo" ships the instruction "house-style" and the skill "writer"
  And its contract gives both to the step "outer/specify"
  When the brief of "outer/specify" is built
  Then the brief holds the instruction "demo/house-style" with its content
  And after it the skill "demo/writer" with its path and its content
```

### 3a. The step does not exist
```gherkin
@AC-0601-02 @alt-3a @BR-0001
Scenario: An entry for a step that the factory does not have is never applied
  # Verified by: cli/internal/cli/cli_test.go::TestValidateWarnsAboutExtensionsOfStepsTheFactoryLacks
  Given the contract of an installed package has an entry for the step "outer/audit"
  And the factory definition has no step "outer/audit"
  When the factory checks the factory and its contracts
  Then the factory warns about the entry for "outer/audit"
  And the command succeeds
```

### 3b. The step runs another loop
```gherkin
@AC-0601-03 @alt-3b
Scenario: Guidance for a step that runs another loop is not loaded
  # Verified by: cli/internal/cli/cli_test.go::TestValidateWarnsAboutGuidanceForAStepThatRunsALoop
  Given the contract of an installed package gives a skill and an instruction to the step "outer/build"
  And the step "outer/build" runs another loop
  When the factory checks the factory and its contracts
  Then the factory warns that the guidance for "outer/build" is not loaded
  And the command succeeds
```

### 5a. The contract does not meet the format
```gherkin
@AC-0601-04 @alt-5a
Scenario: A contract whose entry names an undefined component is refused
  # Verified by: fgc/contract/contract_test.go::TestParseRejectsAnExtensionThatNamesAnUndefinedComponent
  Given an entry of a contract names the component "ghost"
  And the contract does not define "ghost"
  When the factory reads the contract
  Then the factory refuses the contract with an error that names "ghost"
```

### 5b. The file of the guidance is missing
```gherkin
@AC-0601-05 @alt-5b @BR-0007
Scenario: A declared skill that the package does not ship is a configuration error
  # Verified by: cli/internal/cli/cli_test.go::TestValidateFailsWhenADeclaredSkillIsNotShipped
  Given the contract of an installed package declares the skill "ghost"
  And the package does not ship the skill "ghost"
  When the factory checks the factory and its contracts
  Then the command reports a configuration error that names the skill "ghost"
```

### 8a. A denied tool
```gherkin
@AC-0601-06 @alt-8a @BR-0205
Scenario: A tool that the guidance needs and the settings deny is refused
  # Verified by: core/runner/runner_test.go::TestAnAgentGetsTheToolsThatTheGuidanceOfItsStepNeeds
  Given an instruction of the step "inner/implement" needs a tool that runs the Go toolchain and a tool that fetches web pages
  And the settings of the run deny the tool that fetches web pages
  When the factory starts the coding agent of "inner/implement"
  Then the coding agent gets the tool that runs the Go toolchain and not the tool that fetches web pages
  And the factory reports that the tool that fetches web pages was refused
  And the coding agent of "outer/specify" does not get the tool that runs the Go toolchain
```

## Traceability
- Commands: `apm install`, `factory validate`, `factory plan`, `factory step --loop <loop> --step <step>`, `factory produce`
- Code: `fgc/schemas/contract.schema.yaml`, `fgc/contract/contract.go` (`Parse`), `core/internal/apm/apm.go` (`Installed`, `checkGuidance`), `core/step/step.go` (`Resolve`, `Warnings`), `core/gate/resolve.go` (`UnknownAddresses`), `core/internal/prompt/prompt.go` (`System`), `core/internal/runcfg/runcfg.go` (`Grant`), `core/runner/runner.go` (`work`, `session`)
- Documents: [Write your own package](../../../README.md#write-your-own-package), [See what the packages add to each step](../../run-the-factory.md#4-see-what-the-packages-add-to-each-step)
