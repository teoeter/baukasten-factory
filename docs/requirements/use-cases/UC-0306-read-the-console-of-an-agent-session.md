---
id: UC-0306
title: Read the console of an agent session
primary_actor: requester
status: implemented
---
# UC-0306 Read the console of an agent session

## Goal
The requester wants to see what an agent did in one session, line by line, while the session runs and after it ended. The requester wants to know why a gate failed, or what a session spent its turns on.

## Actors
- [requester](../actors/requester.md) (primary)
- [coding-agent](../actors/coding-agent.md)

## Preconditions
- The person has opened the web UI, as UC-0701 describes.
- The workspace holds a run with at least one agent session.

## Main flow
1. The requester chooses a step of a run on the map.
2. The web UI shows the newest agent session of that step: its state, its attempt, its cost and time against the limits of the step, its turns, its model, and how many tool calls it made and how many were refused.
3. The requester opens the console of the session.
4. The web UI shows one line for each tool call of the agent, with its time, its tool and what the agent asked for, and adds a line for each new tool call while the session runs.
5. The requester opens a line.
6. The web UI shows the output of that tool call.

## Alternative flows
- 2a. No agent works at the step: the web UI says that no package gives guidance to the step, and shows the checks of its gate. The use case ends.
- 3a. The requester asks for the brief, the task, the report or the gate of the session: the web UI shows what the agent was given before it started, the task of the attempt, the last message of the agent, or the checks of the gate with their results. The use case ends.
- 4a. The requester chooses a kind of line, or types a text to find: the web UI shows only the lines of that kind that hold the text, and says how many lines each kind has. The flow continues at step 5.
- 4b. The record of the session has no console, because the session ran before the factory kept it: the web UI says so and shows the report of the session. The use case ends.
- 4c. The requester asks the factory where the run stands, for the findings of the run or for the gate of the step: the web UI adds the question and the answer of the factory to the console as lines of their own. The flow continues at step 5.

## Postconditions
- The requester saw the tool calls of the session and the output of the ones that were opened.
- Nothing of the run changed.

## Business rules
- BR-0005
- BR-0214
- BR-0701

## Acceptance criteria

### Main flow
```gherkin
@AC-0306-01 @main @BR-0214
Scenario: The console shows each tool call of a session and its output
  # Verified by: web/src/live/FullConsole.test.tsx::a line opens to show the output of its tool call, and closes again
  Given a run whose agent session at a step made three tool calls
  When the requester chooses the step and opens the console
  Then the web UI shows one line for each tool call, each with its time, its tool and what the agent asked for
  When the requester opens the second line
  Then the web UI shows the output of the second tool call
```

### 2a. No agent at the step
```gherkin
@AC-0306-02 @alt-2a @BR-0005
Scenario: A step without guidance shows no session
  # Verified by: web/src/live/FullConsole.test.tsx::another step is one click away, and a step without an agent says so
  Given a run and a step that no package gives guidance to
  When the requester chooses that step
  Then the web UI says that no agent works at the step
  And it shows the checks of the gate of the step
```

### 3a. Brief, task, report or gate
```gherkin
@AC-0306-03 @alt-3a
Scenario: The requester reads what a session was given and what it reported
  # Verified by: web/src/live/SessionSheet.test.tsx::the brief, the task, the report and the gate of a session are one tab each
  Given a session of a step that works on a task
  When the requester asks for the brief of the session
  Then the web UI shows the instructions, the checks of the gate, the request, the reports of earlier steps and the findings to repair
  When the requester asks for the report
  Then the web UI shows the last message of the agent, or says that the session has not ended
```

### 4a. Filter and find
```gherkin
@AC-0306-04 @alt-4a
Scenario: The console shows only the lines that match
  # Verified by: web/src/live/FullConsole.test.tsx::the console shows only the lines of the kind that the person chose and that hold the text
  Given a console with lines for files and lines for programs
  When the requester chooses the lines for programs and types a text
  Then the web UI shows only the lines for programs that hold the text
```

### 4b. A record without a console
```gherkin
@AC-0306-05 @alt-4b
Scenario: An older session says that its console was not kept
  # Verified by: web/src/live/SessionSheet.test.tsx::a session whose record has no console says so and shows its report
  Given a session whose record has no console
  When the requester opens the console
  Then the web UI says that the record of this session has no console
  And it shows the report of the session
```

### 4c. Ask the factory
```gherkin
@AC-0306-06 @alt-4c @BR-0701
Scenario: A question to the factory is answered in the console
  # Verified by: web/src/live/FullConsole.test.tsx::a question to the factory is answered in the console
  Given the console of a session of a run that is at work
  When the requester asks the factory where the run stands
  Then the console shows the question as a line of the requester
  And it shows the state of the run, its steps passed and its cost as a line of the factory
```

## Traceability
- Commands: `factory console [run-id] --attempt <n> --output` prints the console at a terminal. In the web UI: the tab `Console` of a step, the address `/runs/<id>/sessions/<n>` for the sheet of a session, and `/runs/<id>/console` for the console in full screen.
- Code: `core/agent/claudecli` reports each tool call, `core/runner` writes the console, `core/journal/console.go` keeps it, `core/ops/control.go` reads it. `api/internal/view/attempt.go` builds a session and its console, and `api/internal/runs/command.go` answers a factory command. `web/src/live`: `SessionSheet`, `FullConsole`, `ConsoleLines`, `StepPanel`.
- Not built: a tool call that still runs has no line until it ends (ADR-0038). The cost and the turns of a session are known when it ends. The prompt to an agent is UC-0309.
- Documents: [UX specification](../../architecture/ux/README.md), artboards "Live: the factory as one map", "Sheet: one agent session and its console", "Console in full screen: read it and prompt the agent". ADR-0038 says where the console is kept.
