---
id: UC-0702
title: See the factory and a run as one map
primary_actor: requester
status: partial
---
# UC-0702 See the factory and a run as one map

## Goal
The requester wants to see at one look where a run stands: which steps passed, which step works now, where a person is needed, what the run cost. UC-0303 covers watching a run at a terminal.

## Actors
- [requester](../actors/requester.md) (primary)
- [factory-operator](../actors/factory-operator.md)

## Preconditions
- The person has opened the web UI, as UC-0701 describes.
- The packages are installed, and the factory definition and the installed contracts are valid.

## Main flow
1. The requester opens the live view.
2. The web UI shows the newest run as a map: the steps of the outer loop in a line, the steps of the inner loop below the step that runs it, and a gate between two steps. Each step has its state: passed, works now, to do, failed, or waits for a person.
3. The web UI shows the request of the run, its state, how many steps passed, its cost against its limit and its time.
4. While the run goes on, the web UI renews the map without a reload: the step that works, the task of the inner loop, and the newest events of the run.
5. The requester chooses a step. The web UI shows its state, its attempts, the passes of the loop, its cost and time, and the newest lines of its console or the checks of its gate.

## Alternative flows
- 2a. The workspace has no run: the web UI shows the map of the factory without a run and offers to start one. The use case ends.
- 2b. The requester chooses another run: the web UI shows that run on the map. The flow continues at step 3.
- 2c. The screen is narrow: the web UI shows the steps as an upright line with the inner loop set in, and the step that was chosen below it. The flow continues at step 3.
- 4a. A command at a terminal or a job of a pipeline started the run: the web UI shows it from its record and renews the map when the record changes. The flow continues at step 5.
- 5a. The requester starts a new run: the web UI takes an intent or a sentence, as UC-0201 to UC-0204 describe, says for each part of the intent whether it meets the rules, shows the limits of the run and whether the workspace has changes that are not committed, and takes the step to start at and the step to stop after. The factory starts the run, as UC-0301 describes, and the map shows it. The use case ends.

## Postconditions
- The requester saw the state of every step of the run.
- Nothing of the run changed, unless the requester started one.

## Business rules
- BR-0001
- BR-0005
- BR-0208
- BR-0701

## Acceptance criteria

### Main flow
```gherkin
@AC-0702-01 @main @BR-0001
Scenario: The map shows each step of a run and follows the run
  # Verified by: web/src/live/Live.test.tsx::the map follows the run: a new state from the web API shows without a reload
  Given a run whose first three steps passed and whose fourth step runs the inner loop for the second of three tasks
  When the requester opens the live view
  Then the map shows three steps as passed and the fourth as at work on task 2 of 3
  And it shows the steps of the inner loop below the fourth step
  When the agent of a step of the inner loop ends and its gate passes
  Then the map shows that step as passed without a reload
```

### 2a. No run
```gherkin
@AC-0702-02 @alt-2a
Scenario: A workspace without a run shows the map of the factory
  # Verified by: web/src/live/Live.test.tsx::a workspace without a run shows the factory and says how to start one
  Given a valid factory and a workspace without a run
  When the requester opens the live view
  Then the web UI shows every step of the factory as to do
  And it offers to start a run
```

### 2b. Another run
```gherkin
@AC-0702-03 @alt-2b
Scenario: An earlier run is shown on the map
  # Verified by: nothing yet
  Given two runs
  When the requester chooses the earlier run
  Then the map shows the states of the steps of that run
```

### 2c. A narrow screen
```gherkin
@AC-0702-04 @alt-2c
Scenario: A phone shows the steps as an upright line
  # Verified by: nothing yet
  Given a screen as narrow as a phone
  When the requester opens the live view
  Then the web UI shows the steps one below the other
  And every step and its state can be read without a sideways scroll
```

### 4a. A run of another program
```gherkin
@AC-0702-05 @alt-4a
Scenario: A run that a command started is shown from its record
  # Verified by: api/internal/server/server_test.go::TestEventsSendTheStateOfTheRunAndThenEachChange
  Given a run that a command of the factory started in the same workspace
  When the requester opens the live view
  Then the map shows the steps of that run with their states
  When a step of that run passes
  Then the map shows that step as passed without a reload
```

### 5a. Start a run
```gherkin
@AC-0702-06 @alt-5a @BR-0208
Scenario: A run is started from the web UI
  # Verified by: web/src/live/StartSheet.test.tsx::an intent that meets the rules starts a run with one request
  Given a valid factory and a workspace without uncommitted changes
  When the requester writes an intent that meets the rules and starts the run
  Then the factory records a new run with that intent and the name of the requester
  And the map shows the first step as works now
```

## Traceability
- Commands: `factory-api --workspace <folder> --web <folder>`, then the address it prints.
- Code: `api/internal/view` builds the factory and the run. `api/internal/live` and the route `GET /api/v1/runs/{id}/events` renew the run. `web/src/map` draws the map, `web/src/live` is the view and the panel of a step.
- Code of a new run: `web/src/live/StartSheet.tsx` is the sheet at `/new`, `api/internal/runs` starts the run and `api/internal/intents` checks, drafts and saves the intent.
- Not built yet: a run is chosen by its address `/runs/<id>` only, and no screen lists the runs (2b): the costs of phase 4 and the search of phase 7 list them. A row above the map moves between the runs at work: UC-0708. The narrow screen (2c) comes in phase 7.
- Documents: [UX specification](../../architecture/ux/README.md), artboards "Live: the factory as one map", "Sheet: start a run", "Tablet: the map with the panel below", "Phone: the line, upright". ADR-0035 says how the events of a run reach the browser.
