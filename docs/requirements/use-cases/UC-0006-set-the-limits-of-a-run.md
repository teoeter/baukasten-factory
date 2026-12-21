---
id: UC-0006
title: Set the limits of a run
primary_actor: factory-operator
status: implemented
---
# UC-0006 Set the limits of a run

## Goal
The factory operator wants to decide how the agents of a run work and how far they can go: the model, the tools, the attempts, the time and cost limits, and the paths that an agent must not change. Each run stays under an upper limit of cost, and no package can give an agent a tool that the factory operator denies.

## Actors
- [factory-operator](../actors/factory-operator.md) (primary)
- [requester](../actors/requester.md)
- [coding-agent](../actors/coding-agent.md)

## Preconditions
- The factory definition and the installed contracts are valid.

## Main flow
1. The factory operator writes the runner settings of the project: the cost limit of a run, what each task adds to it, how often a loop may go back, the denied tools, the settings for every step, and the settings of single steps.
2. The requester starts a run.
3. The factory reads the runner settings of the project.
4. The factory checks the runner settings against their format, checks that every step they name is a step of the factory, checks that every protected path is inside the project, and checks that a step that a check sends the run back to is an earlier step of the same loop.
5. Before each agent session, the factory takes the settings of its step: the settings for every step, with each field that the step sets laid over them.
6. The factory gives the agent the tools of its step and the tools that the guidance of the step needs, without the denied tools.
7. The factory gives the agent session the model, the time limit and the cost limit of its step, and at most what is left of the cost limit of the run.
8. The factory tells the agent the paths that its step protects, and refuses the agent session its edit and write tools for those paths and for the protected paths of the factory.
9. The factory repeats the work of a step at most as many times as the attempts of that step allow.

## Alternative flows
- 1a. The factory operator has the factory write the cost limits: the factory reads the runner settings that are in force, changes the limit of a run, what each task adds and the limit of an agent session, and keeps every other setting. It writes the runner settings of the project and commits that file alone with the operator as author. The flow continues at step 2.
- 1b. The factory operator sets how many runs may be at work at once: the factory starts no run while that many are at work in the home workspace and its run workspaces, as UC-0311 describes. Without the setting it is one. The flow continues at step 2.
- 3a. The project has no runner settings and the factory found the factory definition in an installed package: the factory reads the runner settings of that package, and the flow continues at step 4. When the factory operator named the file of that factory definition, the factory does not read them (UC-0005 flow 1c).
- 3b. Neither the project nor the package of the factory definition has runner settings: the factory uses the built-in settings, which give an agent read and edit tools, 3 attempts, 30 minutes for each session and no cost limit, and the flow continues at step 5.
- 3c. The requester names a file of runner settings for the run: the factory reads that file, and when the file does not exist it uses the built-in settings; the flow continues at step 4.
- 4a. The runner settings break their format, name a step that the factory does not have, protect a path outside the project, or send a run back to a step that is not an earlier step of the same loop: the factory reports a configuration error and starts no run, and the use case ends.
- 6a. The guidance of a step needs a tool that the runner settings deny: the factory leaves the tool out, reports it as refused, and the flow continues at step 7.
- 7a. The run works through tasks: the cost limit of the run grows by what each task adds, for every task of the plan, and the flow continues at step 8.
- 7b. The agent sessions of the run have spent its cost limit: the factory starts no further session, and the run fails because of its budget.
- 7c. The agent session ends with an error, for example because it reached its time limit: the session counts as an attempt, its cost counts against the cost limit of the run, no gate runs, and the next attempt is told what went wrong; the flow continues at step 9. When it was the last attempt of the step, no gate runs and the run fails at that step as if its gate had failed, and no later step starts.
- 7d. The run is interrupted while an agent session works: the run stops instead of trying again, and it can be continued later (UC-0304).
- 8a. An agent changes a protected path, one that its step protects or one of the fixed protected paths of the factory, by any means: the factory finds the change after the session, and the run fails without a further attempt.
- 9a. The work of a step uses up its attempts and the gate still fails: the run fails at that step, and no later step starts.
- 9b. The runner settings allow a loop to go back, and a gate fails that its step cannot repair: the run goes back to an earlier step of the loop, as UC-0301 flows 12f and 12g describe, at most as often as the settings allow.

## Postconditions
- Every agent session of the run had the settings of its step, without a denied tool.
- The agent sessions of the run spent no more than the cost limit of the run.

## Business rules
- BR-0202
- BR-0204
- BR-0205
- BR-0210
- BR-0211
- BR-0217
- BR-0219
- BR-0221
- BR-0223
- BR-0301
- BR-0302
- BR-0303

## Acceptance criteria

### Main flow
```gherkin
@AC-0006-01 @main @BR-0202
Scenario: A step takes the settings for every step and overrides single fields
  # Verified by: core/internal/runcfg/runcfg_test.go::TestAStepOverridesSingleFieldsAndInheritsTheRest
  Given runner settings whose settings for every step name a model, 2 attempts and a cost limit for a session
  And settings of one step that name its own tools and 4 attempts
  When the factory takes the settings of that step
  Then the step gets 4 attempts and its own tools
  And the step keeps the model and the cost limit of a session from the settings for every step
```

### 3a. The runner settings of the factory package
```gherkin
@AC-0006-02 @alt-3a @BR-0210
Scenario: The runner settings come from the package of the factory unless the project has its own
  # Verified by: cli/internal/cli/produce_test.go::TestTheRunnerSettingsComeFromTheFactoryPackageUnlessTheWorkspaceHasItsOwn
  Given a factory definition that comes from an installed package
  And runner settings of that package that name a step the factory does not have
  When the requester starts a run
  Then the command reports a configuration error that names the step
  And when the project has valid runner settings of its own, the run starts and completes
```

### 3b. No runner settings
```gherkin
@AC-0006-03 @alt-3b @BR-0202 @BR-0210
Scenario: Without runner settings the built-in settings apply
  # Verified by: core/internal/runcfg/runcfg_test.go::TestAMissingFileGivesTheBuiltInDefaults
  Given no runner settings
  When the factory takes the settings of a step
  Then the step gets the default model of the agent, 3 attempts and 30 minutes for a session
  And the agent gets read and edit tools only
  And the run has no cost limit
```

### 3c. A named file of runner settings
```gherkin
@AC-0006-04 @alt-3c @BR-0210
Scenario: The factory reads the runner settings from the file that is named
  # Verified by: nothing yet
  Given a file of runner settings that is not the default one
  When the requester starts a run and names that file
  Then the factory reads the runner settings from that file
```

### 4a. The runner settings are not valid
```gherkin
@AC-0006-05 @alt-4a @BR-0211
Scenario: Runner settings for a step the factory lacks are a configuration error
  # Verified by: cli/internal/cli/produce_test.go::TestProduceRejectsRunnerSettingsForAnUnknownStep
  Given runner settings that name a step the factory does not have
  When the requester starts a run
  Then the command reports a configuration error
  And the message names the step
```

### 6a. A denied tool
```gherkin
@AC-0006-06 @alt-6a @BR-0205
Scenario: A tool that the runner settings deny is not granted when a package asks for it
  # Verified by: core/runner/runner_test.go::TestAnAgentGetsTheToolsThatTheGuidanceOfItsStepNeeds
  Given an instruction of a package that needs a shell tool and a tool that the runner settings deny
  When the factory starts the agent of the step that loads the instruction
  Then the agent gets the shell tool beside the tools of its step
  And the agent does not get the denied tool
  And the factory reports that the runner settings deny the tool for that step
```

### 7a. Tasks raise the cost limit
```gherkin
@AC-0006-07 @alt-7a @BR-0204
Scenario: Each task adds to the cost limit of the run
  # Verified by: core/runner/tasks_test.go::TestEachTaskAddsToTheBudgetOfTheRun
  Given runner settings with a cost limit of 1 US dollar for a run and 0.5 US dollars for each task
  And a plan with two tasks
  When the run works through the tasks
  Then the cost limit of the run is 2 US dollars
  And the session of the second task may spend what is left of those 2 US dollars
  And the run completes
```

### 7b. The cost limit is spent
```gherkin
@AC-0006-08 @alt-7b @BR-0204
Scenario: The run stops when it has spent its cost limit
  # Verified by: core/runner/runner_test.go::TestTheRunBudgetLimitsEverySessionAndThenStopsTheRun
  Given runner settings with a cost limit of 1 US dollar for a run
  And an agent whose sessions cost 0.6 US dollars each and whose work does not pass the gate
  When the run starts
  Then the first session may spend the whole limit and the second only what is left
  And no third session starts
  And the run fails because of its budget
```

### 7c. An agent session ends with an error
```gherkin
@AC-0006-11 @alt-7c @BR-0202 @BR-0204
Scenario: An agent session that ends with an error uses up an attempt and skips the gate
  # Verified by: core/runner/runner_test.go::TestAnAgentErrorCountsAsAnAttemptAndSkipsTheGate
  Given an agent whose first session ends with the error that it timed out, after it spent 0.2 US dollars
  When the run starts
  Then the first attempt records the error and its cost, and no gate result
  And the second session is told what went wrong and that it is attempt 2 of 3
  And the cost of the failed session counts in the cost of the run
  And the run completes
```

### 7d. The run is interrupted
```gherkin
@AC-0006-12 @alt-7d
Scenario: An interrupted run stops instead of trying again
  # Verified by: core/runner/runner_test.go::TestACancelledRunStopsAndCanBeResumed
  Given a run whose first agent session is interrupted
  When the session ends
  Then the run stops after that one session
```

### 8a. A protected path is changed
```gherkin
@AC-0006-09 @alt-8a @BR-0301 @BR-0302 @BR-0303
Scenario: An agent that changes a protected path stops the run
  # Verified by: core/runner/runner_test.go::TestAnAgentThatChangesAPathItsStepProtectsStopsTheRun
  Given runner settings that protect the specifications at a step that writes code
  When the agent of that step changes a specification
  Then the run fails because of integrity
  And the message names the changed file
```

### 9a. The attempts are used up
```gherkin
@AC-0006-10 @alt-9a @BR-0202
Scenario: The run fails when the attempts of a step are used up
  # Verified by: core/runner/runner_test.go::TestARunFailsWhenTheAttemptsAreUsedUp
  Given the built-in limit of 3 attempts
  And an agent whose work never passes the gate of its step
  When the run starts
  Then the agent works 3 times at that step
  And the run fails at the gate of that step, and no later step starts
```

### 1a. The factory writes the cost limits
```gherkin
@AC-0006-13 @alt-1a @BR-0204 @BR-0217
Scenario: The factory writes the cost limits and commits the runner settings alone
  # Verified by: cli/internal/cli/costs_test.go::TestLimitsWritesTheCostLimitsAndCommitsTheRunnerSettingsAlone
  Given a project under version control whose runner settings name tools and a limit of a run
  When the factory operator has the factory set another limit of a run
  Then the runner settings hold the new limit and the same tools
  And one commit holds that file alone, with the operator as author
```

### 9b. A loop goes back as often as the settings allow
```gherkin
@AC-0006-14 @alt-9b @BR-0219 @BR-0221
Scenario: A loop goes back at most as often as the runner settings allow
  # Verified by: core/runner/back_test.go::TestALoopGoesBackAtMostAsOftenAsTheSettingsAllow
  Given runner settings that allow one return
  And a gate of the last step that never passes
  When the run starts
  Then the loop goes back once and runs again
  And the run fails at that gate when the attempts are used up a second time
  And the message says that the loop went back once
```

### 1b. The limit of the runs at once
```gherkin
@AC-0006-15 @alt-1b @BR-0223
Scenario: The runner settings say how many runs may be at work at once
  # Verified by: core/internal/runcfg/runcfg_test.go::TestMaxRunsIsOneWithoutTheSetting
  Given runner settings that name three runs at once
  When the factory reads the runner settings
  Then the limit of the runs at once is three
  And without the setting it is one
```

## Traceability
- Commands: `factory produce --runner <file>`, `factory ui --runner <file>`, `factory limits` to print and to write the three cost limits, `runner.yaml` of the workspace or of the package that ships the factory definition
- Code: `core/internal/runcfg`, `core/ops/ops.go` (`RunnerFile`, `Config`, `Runner`), `core/ops/limits.go` (`Limits`, `SetLimits`), `cli/internal/cli/costs.go`, `core/runner/runner.go` (`work`, `session`), `core/runner/back.go` (`backFrom`), `core/runner/tasks.go` (`limit`), `core/core/internal/runcfg/runner.schema.yaml`, `packages/go-factory/runner.yaml`
- Documents: [Settings: runner.yaml](../../run-the-factory.md#settings-runneryaml), [Exit codes and flags](../../run-the-factory.md#exit-codes-and-flags)
- Findings: F-06 in [Findings](../findings.md), for a session that ends with an error at the last attempt.
