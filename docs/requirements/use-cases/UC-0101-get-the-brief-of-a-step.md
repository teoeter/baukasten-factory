---
id: UC-0101
title: Get the brief of a step
primary_actor: requester
status: implemented
---
# UC-0101 Get the brief of a step

## Goal
The requester wants to see what the agent of one step loads before it does the work: the instructions and the skills that the installed packages give to the step, and the tools they need. The factory starts no agent for this, so the requester can read the brief or hand it to an agent of their own.

## Actors
- [requester](../actors/requester.md) (primary)

## Preconditions
- The packages of the workspace are installed and locked.
- The factory definition and the contracts of the installed packages are valid.

## Main flow
1. The requester asks for the brief of one step, named by its loop and its step.
2. The factory loads the factory definition and the contracts of the installed packages.
3. The factory confirms that the factory definition has that step.
4. The factory collects the instructions and the skills that every installed package gives to the step, in the order of the packages, of their entries and of the listed components.
5. The factory collects the tools that these instructions and skills declare.
6. The factory shows the brief: the number of instructions and skills, the tools the agent needs, then each instruction and each skill with its package, its path and its content.

## Alternative flows
- 2a. The factory definition or a contract is not valid, or a package is missing: the factory reports a configuration error and shows no brief. The use case ends.
- 3a. The factory definition has no such step: the factory reports a configuration error that names the step. The use case ends.
- 4a. No installed package gives an instruction or a skill to the step: the factory says that the step has no skills or instructions, and the request succeeds. The use case ends.
- 4b. The step runs another loop: the factory gives the step an empty brief, also when a package gives it instructions or skills, and continues as in 4a.
- 6a. The requester asked for the brief in a machine-readable form: the factory gives the same brief as data, with the package, the name, the path and the content of each entry, the tools and the actions of the step. The use case ends.

## Postconditions
- The requester has the brief of the step.
- No agent started, and no file of the workspace changed.

## Business rules
- BR-0002
- BR-0207

## Acceptance criteria

### Main flow
```gherkin
@AC-0101-01 @main @BR-0002
Scenario: The requester gets the instructions and the skills of a step with their content
  # Verified by: cli/internal/cli/cli_test.go::TestStepPrintsInstructionsThenSkillsWithTheirContent
  Given an installed package gives the step "outer/specify" one instruction and one skill
  When the requester asks for the brief of "outer/specify"
  Then the factory shows the brief of "outer/specify"
  And the brief shows the instruction with its package and its content
  And after it the skill with its package, its path and its content
```

### 2a. The factory is not valid
```gherkin
@AC-0101-02 @alt-2a @BR-0207
Scenario: The brief of a step is refused when a package that a contract requires is missing
  # Verified by: nothing yet
  Given a contract of an installed package requires a package that is not installed
  When the requester asks for the brief of a step
  Then the command reports a configuration error that names the missing package
  And no brief is shown
```

### 3a. The step does not exist
```gherkin
@AC-0101-03 @alt-3a @BR-0207
Scenario: The brief of a step that the factory does not have is refused
  # Verified by: cli/internal/cli/cli_test.go::TestStepRejectsAnAddressTheFactoryLacks
  Given the factory definition has no step "outer/nowhere"
  When the requester asks for the brief of "outer/nowhere"
  Then the command reports a configuration error that names "outer/nowhere"
```

### 4a. No package gives guidance to the step
```gherkin
@AC-0101-04 @alt-4a
Scenario: A step that no package gives instructions or skills has an empty brief
  # Verified by: cli/internal/cli/cli_test.go::TestStepExitsZeroWhenTheStepLoadsNothing
  Given no installed package gives an instruction or a skill to the step "inner/verify"
  When the requester asks for the brief of "inner/verify"
  Then the factory says that "inner/verify" has no skills or instructions
  And the command succeeds
```

### 4b. The step runs another loop
```gherkin
@AC-0101-05 @alt-4b
Scenario: A step that runs another loop gets an empty brief
  # Verified by: core/step/step_test.go::TestResolveGivesNothingToAStepThatRunsALoop
  Given the step "outer/build" runs another loop
  And an installed package gives "outer/build" an instruction and a skill
  When the factory collects the brief of "outer/build"
  Then the brief has no instructions and no skills
```

### 6a. The brief as data
```gherkin
@AC-0101-06 @alt-6a
Scenario: The requester gets the brief of a step in a machine-readable form
  # Verified by: cli/internal/cli/cli_test.go::TestStepJSONIsABrief
  Given an installed package gives the step "outer/specify" one instruction and one skill
  When the requester asks for the brief of "outer/specify" in a machine-readable form
  Then the factory gives a brief for the loop "outer" and the step "specify"
  And the brief holds one instruction and one skill
  And the skill names its package, its name, its path and its content
```

## Traceability
- Commands: `factory step --loop <loop> --step <step>`, `--json`, `--workspace`, `--factory`
- Code: `cli/internal/cli/cli.go` (`stepCmd`), `core/ops/ops.go` (`Open`), `core/step/step.go` (`Resolve`), `core/report/report.go` (`Brief`), `core/internal/apm`
- Documents: [Get the brief of a step](../../run-the-factory.md#5-get-the-brief-of-a-step)
