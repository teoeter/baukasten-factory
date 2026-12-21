---
id: UC-0708
title: Switch between the runs at work by name
primary_actor: requester
status: implemented
---
# UC-0708 Switch between the runs at work by name

## Goal
The requester has several runs at work at once and watches one of them on the map. The requester wants to move to another run at work with one click or one key, and to know each run by its name, not by its id.

## Actors
- [requester](../actors/requester.md) (primary)
- [approver](../actors/approver.md)
- [factory-operator](../actors/factory-operator.md)

## Preconditions
- The person has opened the web UI, as UC-0701 describes.
- Two or more runs are at work in the workspace that the web UI shows, each in a workspace of its own, as UC-0311 describes.

## Main flow
1. The requester opens the live view.
2. The web UI shows the newest run on the map. Above the map it shows a row with one tab for each run at work, in the order in which the runs started. A tab shows the name of its run, which is the first line of the request, and how many of its steps passed. Each of the first nine tabs shows its number. The tab of the run on the map is marked.
3. The requester chooses the tab of another run.
4. The web UI shows that run on the map and marks its tab, and its address names the run.
5. While runs start and end, the web UI renews the row without a reload.

## Alternative flows
- 2a. No run is at work, or one run is at work and the map shows it: the web UI shows no row. The use case ends.
- 2b. The map shows a run that is not at work: the row lists the runs at work and marks no tab. The flow continues at step 3.
- 2c. Two runs at work have the same name: each of their tabs also shows the time at which its run started. The flow continues at step 3.
- 2d. A run has no request with a first line: its tab shows the id of the run. The flow continues at step 3.
- 3a. The requester presses a key from `1` to `9` while no field has the focus and no sheet is open: the web UI shows the run of the tab with that number. A number without a tab does nothing. The flow continues at step 4.
- 3b. The requester types a digit in a field, or while a sheet is open: the web UI stays at its run. The use case ends.
- 5a. The run on the map ends: its tab leaves the row, and the map still shows that run. The use case ends.

## Postconditions
- The map shows the run that the requester chose.
- Nothing of any run changed.

## Business rules
- BR-0701

## Acceptance criteria

### Main flow
```gherkin
@AC-0708-01 @main @BR-0701
Scenario: A tab moves the map to another run at work
  # Verified by: web/src/app/App.test.tsx::a tab of the row moves the map to another run at work
  Given two runs at work, "Cancel an order" and "Refund an order", and the live view with the newest of them
  When the requester looks at the row of the runs at work
  Then the row has one tab for each run, in the order in which the runs started
  And each tab shows the name of its run and how many of its steps passed
  And the tab of the run on the map is marked
  When the requester chooses the tab of the other run
  Then the map shows the other run, its tab is marked, and the address names that run
```

### 2a. Nothing to switch to
```gherkin
@AC-0708-02 @alt-2a
Scenario: One run at work that the map shows gets no row
  # Verified by: web/src/live/RunSwitch.test.tsx::one run at work that the map shows gets no row
  Given one run at work
  When the requester opens the live view with that run
  Then the web UI shows no row of the runs at work
```

### 2b. The map shows a run that is not at work
```gherkin
@AC-0708-03 @alt-2b
Scenario: A run that ended shows the runs at work above it, and no tab is marked
  # Verified by: web/src/live/RunSwitch.test.tsx::a run that is not at work marks no tab
  Given a completed run and one run at work
  When the requester opens the live view with the completed run
  Then the row has the tab of the run at work
  And no tab is marked
```

### 2c. Two runs with the same name
```gherkin
@AC-0708-04 @alt-2c
Scenario: Two runs at work with the same name show when each started
  # Verified by: web/src/live/words.test.ts::two runs with the same name show when each started
  Given two runs at work with the name "Cancel an order", started at 12:30 and at 12:35
  When the requester opens the live view
  Then one tab says "Cancel an order" with 12:30 and the other says "Cancel an order" with 12:35
```

### 2d. A run without a name
```gherkin
@AC-0708-05 @alt-2d
Scenario: A run without a name is named by its id
  # Verified by: web/src/live/words.test.ts::a run without a name is named by its id
  Given two runs at work, one of them without a first line of a request
  When the requester opens the live view
  Then the tab of that run shows the id of the run
```

### 3a. The keys
```gherkin
@AC-0708-06 @alt-3a
Scenario: A digit shows the run of the tab with that number
  # Verified by: web/src/live/RunSwitch.test.tsx::a digit shows the run of the tab with that number
  Given three runs at work, and the live view with the first of the row
  When the requester presses the key 3
  Then the map shows the third run of the row
  When the requester presses the key 1
  Then the map shows the first run of the row
  When the requester presses the key 5
  Then the map still shows the first run of the row
```

### 3b. A key in a field
```gherkin
@AC-0708-07 @alt-3b
Scenario: A digit that is typed in a field or under a sheet moves to no run
  # Verified by: web/src/live/RunSwitch.test.tsx::a digit in a field or under a sheet moves to no run
  Given two runs at work and the live view with the first of the row
  When the requester types 2 in a field
  Then the map still shows the first run
  When a sheet is open and the requester presses the key 2
  Then the map still shows the first run
```

### 5a. The run on the map ends
```gherkin
@AC-0708-08 @alt-5a
Scenario: A run that ends leaves the row and stays on the map
  # Verified by: web/src/app/App.test.tsx::a run that ends leaves the row and stays on the map
  Given two runs at work, and the live view with the first
  When the first run ends
  Then the row has no tab of the first run, without a reload
  And the map still shows the first run
```

## Traceability
- Commands: none of its own. The list of the runs with what is at work is `factory status --all`. In the web UI: the row above the map in the live view, and the keys `1` to `9`.
- Code: `web/src/live/RunSwitch.tsx` is the row with its keys, `tabsOf` in `web/src/live/words.ts` names each tab, and `useRunsAtWork` in `web/src/api/useLive.ts` asks the route `GET /runs` every five seconds and keeps the runs that say `at_work`. `web/src/app/App.tsx` asks and gives the runs to the live view, so the row keeps its tabs when the map changes its run. The web API did not change.
- A run by a word of its name, from any view: the search of UC-0705 finds it.
- The row lists the runs of the workspace that the web UI shows, with its run workspaces. The runs of another workspace show when the person moves to that workspace, as UC-0707 describes.
- On a narrow screen the tabs go onto more lines, and a name that is wider than the screen is cut. It is a style, so a check in a browser shows it and no test does.
- Documents: ADR-0068. The [UX specification](../../architecture/ux/README.md) has no artboard for the row: its section "Parts without an artboard" holds the sketch.
