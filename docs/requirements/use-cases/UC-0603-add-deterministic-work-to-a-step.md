---
id: UC-0603
title: Add deterministic work to a step
primary_actor: package-author
status: implemented
---
# UC-0603 Add deterministic work to a step

## Goal
The package author wants a part of the work of a step that is the same every time, such as formatting, generating or committing, to be done by a program instead of a model. The work then costs no attempt of an agent, and it is done the same way in every run.

## Actors
- [package-author](../actors/package-author.md) (primary)
- [package-manager](../actors/package-manager.md)
- [coding-agent](../actors/coding-agent.md)

## Preconditions
- The package is in the list of the packages of the project.
- The factory definition has the step that the package means to extend.

## Main flow
1. The package author writes an action into the package: a program that reads a request, does its work on the workspace, and replies whether it did all of it and what it could not do.
2. The package author declares the action in the contract of the package with the command that runs it, and with the patterns of the files it works on.
3. The package author adds an entry to the contract that names the loop, the step and the action.
4. The package manager installs the package and locks its version.
5. The factory checks the contract against the format, and shows the action at the step in its plan.
6. At the step in a run, the coding agent of the step does its work first.
7. The factory runs the actions of the step in the order of the contract, each in the directory of its package, and hands each the request, the run, and the files of the workspace that its patterns match.
8. The action changes files of the workspace and replies that it did all of its work.
9. The factory records in the record of the run how the action ended, and runs the gate of the step.

## Alternative flows
- 3a. The entry names a step that runs another loop: the factory warns that the action is not run, and the step gets no action. The use case ends.
- 5a. The contract does not meet the format, for example an action without a command, an action that asks for tools, or an entry with only actions that sets a failure policy: the factory reports a configuration error. The use case ends.
- 6a. No installed package gives the step an instruction or a skill: no coding agent starts, and the actions alone are the attempt at the step. The flow continues at step 7.
- 7a. No file of the workspace matches the patterns of the action: the factory does not run it and records it as skipped. The flow continues at step 9.
- 7b. Some of the matching files are protected at the step: the factory leaves them out and hands the action the other files. When no file is left, the factory records the action as skipped and the flow continues at step 9. Else the flow continues at step 8.
- 8a. The action replies that it could not do all of its work, or it exits with an error, runs past its time limit or gives no reply: the factory runs no gate, and sends what the action could not do back to the coding agent of the step as the findings of its next attempt. The flow continues at step 6.
- 8b. The action fails at a step where no coding agent works: the run fails with the reason action, and a continued run does the actions of the step again. The use case ends.
- 8c. The action still fails after the last attempt of the step: the run fails with the reason gate. The use case ends.
- 8d. The action changes a protected file: the run fails with the reason integrity, without a retry and before the gate. The use case ends.

## Postconditions
- The work of the action is done in the workspace before the gate of the step runs.
- The record of the run holds the action with its status and its findings.

## Business rules
- BR-0005
- BR-0202
- BR-0206
- BR-0209
- BR-0301
- BR-0302
- BR-0303

## Acceptance criteria

### Main flow
```gherkin
@AC-0603-01 @main
Scenario: An action runs after the agent of its step and before the gate
  # Verified by: internal/runner/runner_test.go::TestAnActionRunsAfterTheAgentAndBeforeTheGate
  Given the installed package "demo" gives the action "fix" to the step "outer/specify"
  And the step "outer/specify" has guidance for a coding agent
  When the factory runs the step "outer/specify" in a run
  Then the coding agent works first, then the action, then the validators of the gate
  And the action gets the request, the id and the folder of the run
  And the run completes
```

### 3a. The step runs another loop
```gherkin
@AC-0603-02 @alt-3a
Scenario: An action for a step that runs another loop is not run
  # Verified by: internal/step/step_test.go::TestAStepThatRunsALoopGetsNoActionsAndAWarning
  Given an installed package gives an action to the step "outer/build"
  And the step "outer/build" runs another loop
  When the factory builds the brief of "outer/build"
  Then the brief has no actions
  And the factory warns about the entry
```

### 5a. The contract does not meet the format
```gherkin
@AC-0603-03 @alt-5a
Scenario: An action with the fields of another type is refused
  # Verified by: internal/contract/contract_test.go::TestParseRejectsAnActionWithFieldsOfAnotherType
  Given a contract declares an action that asks for tools, a rubric, only the changed files or the request
  When the factory reads the contract
  Then the factory refuses the contract
```

### 6a. The step has no agent
```gherkin
@AC-0603-04 @alt-6a @BR-0005
Scenario: A step with actions only starts no agent and records the attempt
  # Verified by: internal/runner/runner_test.go::TestAStepWithActionsOnlyStartsNoAgentAndIsRecorded
  Given the step "inner/verify" has an action and no instruction or skill
  When the factory runs a change through the factory
  Then no coding agent works on "inner/verify"
  And "inner/verify" has one attempt with the action "demo/fix" done
  And the run completes
```

### 7a. No file to work on
```gherkin
@AC-0603-05 @alt-7a
Scenario: An action with no file to work on is skipped
  # Verified by: internal/runner/runner_test.go::TestAnActionWithNoFileToWorkOnIsSkipped
  Given the action of the step "inner/verify" works on plans
  And the workspace has no plan
  When the factory runs the step "inner/verify"
  Then the action does not run
  And the record of the run holds the action as skipped
```

### 7b. Protected files are left out
```gherkin
@AC-0603-06 @alt-7b @BR-0303
Scenario: An action is not given the files that its step protects
  # Verified by: internal/runner/runner_test.go::TestAnActionIsNotGivenTheFilesItsStepProtects
  Given the step "inner/implement" protects the specifications
  And its action works on the specifications and on the code
  When the factory runs the action
  Then the action gets the code and none of the specifications
```

### 8a. The action could not do its work
```gherkin
@AC-0603-07 @alt-8a @BR-0202 @BR-0209
Scenario: A failed action sends its findings back to the agent of its step
  # Verified by: internal/runner/runner_test.go::TestAFailedActionSendsItsFindingsBackToTheAgent
  Given the action "demo/fix" of the step "outer/specify" fails once with "cannot tidy the spec"
  When the factory runs the step "outer/specify"
  Then the first attempt has the failed action and no gate
  And the second coding agent is told that the action could not do its work, with "cannot tidy the spec"
  And it is told that this is attempt 2 of 3
```

### 8b. The action fails at a step without an agent
```gherkin
@AC-0603-08 @alt-8b @BR-0209
Scenario: A failed action at a step without an agent fails the run
  # Verified by: internal/runner/runner_test.go::TestAFailedActionAtAStepWithoutAnAgentFailsTheRun
  Given the step "inner/verify" has an action and no coding agent
  And the action fails with "cannot tidy the code"
  When the factory runs the step "inner/verify"
  Then the run fails with the reason action
  And the step "inner/verify" is failed
```

### 8c. The attempts are used up
```gherkin
@AC-0603-09 @alt-8c @BR-0202 @BR-0209
Scenario: An action that fails in every attempt fails the run
  # Verified by: internal/runner/runner_test.go::TestAFailedActionUsesUpAnAttempt
  Given the step "outer/specify" has 2 attempts
  And its action fails every time
  When the factory runs the step "outer/specify"
  Then the coding agent works twice
  And the gate never runs
  And the run fails with the reason gate
```

### 8d. The action changes a protected file
```gherkin
@AC-0603-10 @alt-8d @BR-0301 @BR-0302
Scenario: An action that changes a protected file stops the run
  # Verified by: internal/runner/runner_test.go::TestAnActionThatChangesAProtectedFileStopsTheRun
  Given the action of the step "outer/specify" changes the list of the packages of the project
  When the factory runs the action
  Then the run fails with the reason integrity
  And the factory names the changed file
  And the gate of "outer/specify" does not run
```

## Traceability
- Commands: `apm install`, `factory validate`, `factory plan`, `factory step --loop <loop> --step <step>`, `factory produce`
- Code: `schemas/contract.schema.yaml`, `internal/contract/contract.go` (`Parse`, `IsAction`), `internal/step/step.go` (`Resolve`, `Warnings`), `internal/action/action.go` (`Exec`), `internal/runner/runner.go` (`work`, `act`, `runAction`), `packages/go-tdd/internal/protocol/protocol.go` (`ActionMain`), `packages/go-tdd/actions/gofmt-fix`, `packages/git-release/actions/commit-change`
- Documents: [Write your own package](../../../README.md#write-your-own-package), [What the runner does at each step](../../run-the-factory.md#what-the-runner-does-at-each-step)
