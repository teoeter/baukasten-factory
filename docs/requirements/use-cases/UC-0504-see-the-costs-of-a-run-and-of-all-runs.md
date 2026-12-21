---
id: UC-0504
title: See the costs of a run and of all runs
primary_actor: factory-operator
status: implemented
---
# UC-0504 See the costs of a run and of all runs

## Goal
The factory operator wants to see what a run costs at each step, what all runs cost together, and how that stands against the limits. The operator wants to change the limits in the same place.

## Actors
- [factory-operator](../actors/factory-operator.md) (primary)
- [requester](../actors/requester.md)

## Preconditions
- The person has opened the web UI, as UC-0701 describes.
- The workspace holds the records of its runs.

## Main flow
1. The operator opens the costs.
2. The web UI shows the newest run on the map with the cost of the agent sessions of each step, the cost of the run against its limit, the passes of the loop, the number of sessions, the step that cost the most and the share of each step.
3. The web UI says that the calls of the judges are not part of these numbers.
4. The web UI shows all runs: what they spent together, in how many sessions, and for each run its cost against its limit and where it stands.
5. The web UI shows the limits of the runner settings: for one run, more for each task, and for one agent session. A limit that the settings do not name is empty.

## Alternative flows
- 2a. The runner settings name no limit for a run: the web UI shows the cost and says that the run has no limit. The flow continues at step 3.
- 4a. A run stopped at its cost limit: the web UI marks it and leads to its decision, as UC-0308 describes. The flow continues at step 5.
- 1a. The operator opens the costs of another run: the web UI shows that run on the map. The flow continues at step 3.
- 5a. The operator changes a limit and saves: the factory checks the values, writes them to the runner settings of the workspace, and commits that file alone with the operator as author, as UC-0006 describes. The web UI says that they hold for every later run. The use case ends.
- 5b. A value is not a number, or is below zero, or each task adds to a limit that is not set: the web UI says which, and the factory writes nothing. An empty field or zero means no limit. The flow continues at step 5.
- 5c. The runner settings of the workspace have changes that are not committed, or a run of the workspace is at work: the factory writes nothing and says why. The flow continues at step 5.

## Postconditions
- The operator saw the cost of each step and of each run.
- The runner settings changed only when the operator saved valid limits.

## Business rules
- BR-0204
- BR-0210
- BR-0217
- BR-0701

## Acceptance criteria

### Main flow
```gherkin
@AC-0504-01 @main @BR-0204
Scenario: The costs show each step of a run and every run
  # Verified by: web/src/costs/Costs.test.tsx::the costs show the newest run on the map with the cost of each step
  Given a run with agent sessions at three steps and a limit, and two earlier runs
  When the operator opens the costs
  Then the web UI shows the cost of each of the three steps and the cost of the run against its limit
  And it names the step that cost the most
  And it lists the three runs, each with its cost against its limit
```

### 2a. No limit
```gherkin
@AC-0504-02 @alt-2a
Scenario: A run without a limit shows its cost alone
  # Verified by: web/src/costs/Costs.test.tsx::a run without a limit shows its cost and says that it has no limit
  Given runner settings without a limit for a run
  When the operator opens the costs
  Then the web UI shows the cost of the run and says that it has no limit
```

### 4a. A run at its limit
```gherkin
@AC-0504-03 @alt-4a @BR-0204
Scenario: A run at its limit leads to its decision
  # Verified by: web/src/costs/AllRuns.test.tsx::a run that stopped at its limit is marked and leads to its decision
  Given a run that stopped at its cost limit
  When the operator opens the costs
  Then the web UI marks that run and offers its decision
```

### 5a. Change the limits
```gherkin
@AC-0504-04 @alt-5a @BR-0210 @BR-0217
Scenario: A saved limit holds for the next run
  # Verified by: cli/internal/cli/costs_test.go::TestLimitsWritesTheCostLimitsAndCommitsTheRunnerSettingsAlone
  Given the costs with the limits of the runner settings
  When the operator changes the limit of a run and saves
  Then the runner settings of the workspace hold the new limit
  And one commit holds that file alone, with the operator as author
  And the next run stops at that limit
```

### 5b. A limit that is not valid
```gherkin
@AC-0504-05 @alt-5b
Scenario: A limit that is not valid is not written
  # Verified by: api/internal/server/costs_test.go::TestLimitsThatAreNotValidAreNotWritten
  Given the costs with the limits of the runner settings
  When the operator gives a limit that is below zero and saves
  Then the web UI names the value that is not valid
  And the runner settings do not change
```

### 1a. Another run
```gherkin
@AC-0504-06 @alt-1a
Scenario: The costs of another run show on the map
  # Verified by: web/src/costs/Costs.test.tsx::the address can name another run, and the costs lead back to the newest
  Given two runs with agent sessions
  When the operator opens the costs of the older run
  Then the web UI shows the cost of each step of that run
```

### 5c. The settings cannot be written now
```gherkin
@AC-0504-07 @alt-5c @BR-0217
Scenario: Settings with changes that are not committed are not written over
  # Verified by: api/internal/server/costs_test.go::TestRunnerSettingsWithChangesThatAreNotCommittedAreNotWrittenOver
  Given runner settings of the workspace that a person changed and did not commit
  When the operator changes a limit and saves
  Then the factory writes nothing and makes no commit
  And the web UI says that the runner settings have changes that are not committed
```

## Traceability
- Commands: `factory costs` prints what all runs spent, `factory status [run-id]` prints the cost of each step of one run, `factory limits` prints the three limits and `factory limits --run <usd> --task <usd> --session <usd> [--by <name>]` writes them. In the web UI: the address `/costs` for the newest run, `/costs/<id>` for another run, and `Save the budget`.
- Code: `core/ops/costs.go` (`CostOf`, `Costs`), `core/ops/limits.go` (`Limits`, `SetLimits`), `core/internal/runcfg/budgets.go` (`SetBudgets`), `core/report/run.go`, `cli/internal/cli/costs.go`. `api/internal/view/costs.go` builds the list of the runs and reads the limits, `api/internal/runs/limits.go` (`SetLimits`) writes them, `api/internal/server/costs.go` has the routes `GET /costs`, `GET /limits` and `PUT /limits`. `web/src/costs`: `Costs`, `AllRuns`, `BudgetForm`. `web/src/map/FactoryMap.tsx` draws the share of a step as a bar under it.
- Not as the artboard: the field `Warn the requester at, %` is drawn and disabled, because a warning is a notification of phase 6 of the web console. The cost of each step comes with `GET /runs/{id}`, which the live view uses too.
- Documents: [UX specification](../../architecture/ux/README.md), artboards "Costs on the map". ADR-0048 says who commits a file that the factory wrote for a person.
