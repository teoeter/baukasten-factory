---
id: UC-0308
title: Raise the cost limit of a run that stopped at it
primary_actor: factory-operator
status: implemented
---
# UC-0308 Raise the cost limit of a run that stopped at it

## Goal
The factory operator wants to decide whether a run that spent its cost limit may spend more, and to let it go on where it stopped.

## Actors
- [factory-operator](../actors/factory-operator.md) (primary)
- [requester](../actors/requester.md)

## Preconditions
- The person has opened the web UI, as UC-0701 describes.
- A run stopped because it reached its cost limit.

## Main flow
1. The inbox shows the run, as UC-0406 describes.
2. The operator opens the run. The web UI shows what the run spent, in how many sessions, the step it stopped at and how many steps are left.
3. The operator gives a new limit that is above what the run spent.
4. The web UI says how much more the run may spend, and that the limit holds for every later run too.
5. The operator confirms. The factory writes the new limit to the runner settings of the workspace, commits that file alone with the operator as author, and records the name of the operator in the run.
6. The factory continues the run at the step it stopped at, as UC-0304 describes.

## Alternative flows
- 3a. The new limit is not above what the run spent: the web UI says that the limit must be above it, and changes nothing. The flow continues at step 3.
- 3b. The operator leaves the run stopped: the factory records that with the name of the operator, spends nothing, and the run no longer waits in the inbox. The use case ends.

## Postconditions
- The runner settings of the workspace hold the new limit.
- The run goes on, and its record names the operator who raised the limit.

## Business rules
- BR-0204
- BR-0206
- BR-0210
- BR-0213
- BR-0216
- BR-0217
- BR-0701

## Acceptance criteria

### Main flow
```gherkin
@AC-0308-01 @main @BR-0204 @BR-0213
Scenario: A higher limit lets a stopped run go on
  # Verified by: api/internal/server/costs_test.go::TestAHigherLimitLetsARunThatStoppedAtItGoOn
  Given a run that stopped at a step because it spent its cost limit
  When the operator gives a limit above the cost of the run and confirms
  Then the runner settings of the workspace hold the new limit
  And the factory starts the step that the run stopped at
  And the record of the run names the operator
```

### 3a. A limit that is not above the cost
```gherkin
@AC-0308-02 @alt-3a
Scenario: A limit below the cost of the run is refused
  # Verified by: web/src/inbox/LimitPanel.test.tsx::a limit that is not above what the run spent is refused, and nothing is written
  Given a run that stopped after it spent its limit
  When the operator gives a new limit that is not above what the run spent
  Then the web UI says that the limit must be above the cost of the run
  And the runner settings do not change
```

### 3b. Leave it stopped
```gherkin
@AC-0308-03 @alt-3b @BR-0213 @BR-0216
Scenario: A run that is left stopped waits for nobody
  # Verified by: api/internal/server/decide_test.go::TestARunAtItsCostLimitThatIsLeftStoppedWaitsForNobody
  Given a run that stopped at its cost limit
  When the operator leaves the run stopped
  Then the record of the run names the operator
  And the inbox no longer shows the run
```

## Traceability
- Commands: `factory waiting` lists the run, `factory limits --run <usd>` raises the limit, `factory produce --resume <run-id>` continues the run, and `factory leave [run-id] [--by <name>]` leaves it stopped. In the web UI: the address `/inbox/<id>`, with `Raise to $<limit> and continue` and `Leave it stopped`.
- Code: `core/ops/limits.go` (`SetLimits`), `core/ops/waiting.go` (`WaitOf`, `Leave`), `cli/internal/cli/costs.go`, `cli/internal/cli/decide.go`. `api/internal/runs/limits.go` (`SetLimits`) writes the limit and `api/internal/runs/runs.go` (`Continue`) continues the run: the web UI asks for `PUT /limits` and then for `POST /runs/{id}/continue`. `api/internal/runs/decide.go` (`Leave`). `web/src/inbox/LimitPanel.tsx`.
- The field is the limit of one run. What the tasks of the run add to it stays, and the web UI says how much that is.
- Documents: [UX specification](../../architecture/ux/README.md), artboards "Inbox: a run at its cost limit". ADR-0048 says who commits the runner settings that the factory wrote.
