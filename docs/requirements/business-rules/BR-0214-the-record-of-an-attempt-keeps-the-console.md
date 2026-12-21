---
id: BR-0214
title: The record of an attempt keeps the console of its session
---
# BR-0214 The record of an attempt keeps the console of its session

## Statement
The record of an attempt keeps one line for each tool call of its agent session, with the time, the tool, what the agent asked for and the output.

## Rationale
A person who reads why a gate failed, or who takes over a run, must see what the agent did. Today the engine shows the newest tool call while the session runs and keeps none of them.

## Enforced by
- `core/agent/claudecli`: reports each tool call of a session when it ended, with what came back.
- `core/runner/runner.go`, `execution.session`: writes one line for each call to `console.jsonl` in the directory of the attempt, and writes the file again from what it heard when the session ends (ADR-0038).
- `core/journal/console.go`, `core/ops/control.go` (`Console`), and the command `factory console`.
- `core/runner/console_test.go::TestTheConsoleOfASessionIsKeptWithTheAttempt`, `core/runner/console_test.go::TestTheConsoleHoldsOnlyWhatTheRunnerHeard`

## Applies to
- UC-0306
