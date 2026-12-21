---
id: UC-0309
title: Prompt a running agent
primary_actor: requester
status: implemented
---
# UC-0309 Prompt a running agent

## Goal
The requester wants to tell an agent something while its session runs: to ask what it did, or to point it at the part of its task that matters now.

## Actors
- [requester](../actors/requester.md) (primary)
- [coding-agent](../actors/coding-agent.md)

## Preconditions
- The person has opened the web UI, as UC-0701 describes, or sits at a terminal of the workspace.
- An agent session of a run is at work.

## Main flow
1. The requester reads the console of the session, as UC-0306 describes.
2. The requester writes a prompt and sends it.
3. The factory gives the prompt to the session and keeps it in the console of the attempt with the name of the requester.
4. The agent answers and goes on with its work. The console shows the prompt and the answer as lines of their own.
5. The session ends, and the gate of the step decides as after every session.

## Alternative flows
- 2a. The session has ended, or the step has no agent: the web UI offers no prompt, and the command refuses one. The use case ends.
- 2b. The prompt is empty or longer than 4000 bytes: the factory refuses it and says why. The flow continues at step 2.
- 3a. The prompt asks for a change to a file that the step protects: the agent is refused the change, and the console shows the refusal. The flow continues at step 5.
- 3b. The session ends before it takes the prompt: the console keeps the prompt as a line that says the session did not take it. The flow continues at step 5.
- 4a. The session reaches a limit of its step while it answers: the session ends as every session at its limit does. The flow continues at step 5.

## Postconditions
- The record of the attempt holds the prompt, the name of the requester and the answer.
- The gate of the step decided on the work as for every attempt.

## Business rules
- BR-0215
- BR-0301
- BR-0303
- BR-0304

## Acceptance criteria

### Main flow
```gherkin
@AC-0309-01 @main @BR-0215
Scenario: A prompt goes into the session and into the record
  # Verified by: core/runner/prompt_test.go::TestAPromptGoesIntoTheSessionAndIntoTheConsole
  Given an agent session that is at work
  When the requester sends a prompt
  Then the console shows the prompt with the name of the requester, and the answer of the agent
  And the record of the attempt holds both
  And the gate of the step runs when the session ends
```

### 2a. The session has ended
```gherkin
@AC-0309-02 @alt-2a
Scenario: A session that has ended takes no prompt
  # Verified by: core/ops/prompt_test.go::TestPromptRefusesASessionThatIsNotAtWork
  Given the console of a session that has ended
  When the requester looks for the prompt
  Then the web UI offers none
```

### 2b. A prompt that is empty or too long
```gherkin
@AC-0309-05 @alt-2b
Scenario: A prompt without a text is refused
  # Verified by: core/ops/prompt_test.go::TestPromptRefusesATextThatIsEmptyOrTooLong
  Given an agent session that is at work
  When the requester sends a prompt without a text, or one of more than 4000 bytes
  Then the factory refuses it and says why
  And the console has no new line
```

### 3a. A prompt against a protected file
```gherkin
@AC-0309-03 @alt-3a @BR-0304 @BR-0303
Scenario: A prompt does not lift what a step protects
  # Verified by: core/runner/prompt_test.go::TestAPromptLiftsNoProtection
  Given a session at a step that protects the acceptance scenarios
  When the requester prompts the agent to change an acceptance scenario
  Then the change is refused
  And the console shows the refusal as a line
```

### 3b. The session ends before it takes the prompt
```gherkin
@AC-0309-06 @alt-3b
Scenario: A prompt that came too late is kept as not taken
  # Verified by: core/runner/prompt_test.go::TestAPromptThatTheSessionDidNotTakeIsKeptAsNotTaken
  Given a session that ends without reading its prompts
  When the requester sent a prompt meanwhile
  Then the console holds the prompt with the name of the requester
  And the line says that the session did not take it
```

### 4a. The limit of the step is reached
```gherkin
@AC-0309-04 @alt-4a @BR-0215
Scenario: A prompt counts against the limit of the step
  # Verified by: core/runner/prompt_test.go::TestAPromptCountsAgainstTheCostOfTheAttempt
  Given a session that has nearly spent the limit of its step
  When the requester sends a prompt and the answer spends the rest
  Then the session ends at its limit
  And the cost of the answer is part of the cost of the attempt
```

## Traceability
- Commands: `factory prompt <text>`, `--run <run-id>`, `--attempt <n>`, `--by <name>`. In the web UI: `Prompt the agent` in the console in full screen, the address `/runs/<id>/console`. The route is `POST /runs/{id}/attempts/{seq}/prompts`.
- Code: `core/journal/prompt.go`, `core/ops/prompt.go` (`Prompt`), `core/runner/runner.go` (`session`, `hand`), `core/agent/agent.go`, `core/agent/claudecli/claudecli.go`, `cli/internal/cli/control.go`, `api/internal/runs`, `web/src/live/FullConsole.tsx`.
- More tests: `api/internal/server/control_test.go::TestAPromptIsGivenToTheSessionThatRuns` for the route, `web/src/live/FullConsole.test.tsx::a prompt is sent to the session that runs, and the console shows it under the name of the person` and `web/src/live/FullConsole.test.tsx::a session that has ended offers no prompt` for the web UI, `core/agent/claudecli/claudecli_test.go::TestRunGivesAPromptToTheRunningSession` and `core/agent/claudecli/claudecli_test.go::TestASessionThatEndedTakesNoPrompt` for the session of the Claude Code CLI, and `cli/internal/cli/produce_test.go::TestPromptAsksTheSessionThatRuns` for the command.
- Documents: [UX specification](../../architecture/ux/README.md), artboard "Console in full screen: read it and prompt the agent". ADR-0045 says how a prompt reaches a session. ADR-0054 says what an attempt is now.
