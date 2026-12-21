---
id: ADR-0038
title: The record of an attempt keeps the console of its session
status: accepted
date: 2026-12-19
source: design
---
# ADR-0038 The record of an attempt keeps the console of its session

## Context
The engine reads the stream of an agent session and turns it into events for the live view: the newest tool call and a short form of what it asks (ADR-0025). The record of the attempt keeps the brief, the report and the verdict of the gate, and none of the tool calls. The UX specification shows the console of every session, also of one that ended, with the output of each line.

## Decision
The engine writes the console of a session to the directory of its attempt as a file of lines, `console.jsonl`, one JSON object for each tool call: the time, the tool, what the agent asked for, the output, how long the call took, and whether the tool failed or the call was refused. The engine writes a line when its tool call ends, so a line always has its output. Output longer than 4000 bytes is cut, and the line says so. The runner sends each line as an event too, so that a live view and the record show the same. The record of the run names the attempt whose session runs now, so that a reader finds the console before the session ends. An operation of `core/ops` reads the console of an attempt, and the command `factory console` prints it.

The user accepted this decision on 2026-12-20.

## Consequences
- A person can read what a session did after it ended, in the web UI and at a terminal.
- The record of a run grows. The cut keeps one line small, and a session has at most as many lines as it has turns.
- The console is below `.factory/`, a protected path: the tools of an agent that write files are refused there (BR-0301). The runner writes the console while the session runs, so the check of the protected paths after the session leaves this one file out. In its place the runner writes the console again from what it heard when the session ends: what an agent with a shell wrote into the file is gone.
- An output can hold a secret that a tool printed. The console is as private as the workspace. The pipeline uploads the run records as job artifacts, so the operator must know that they hold tool output.
- A session of a run that was made before this change has no console, and the web UI says so.
- A tool call that still runs has no line yet. A live view shows it from the event of the runner, and a reader of the record sees it when it ends.
- The adapter of the agent reads two more parts of the stream of the Claude Code CLI: the result of a tool call, and the id of a call that was refused. Only the adapter knows that form (ADR-0009).

## Alternatives
- Keep the raw stream of the agent. Not taken: its form belongs to one product and changes with it (ADR-0009).
- Keep the lines in the web API. Not taken: a run that a command started would have no console, and only the engine records a run (Article 8).

## Evidence
- `docs/requirements/business-rules/BR-0214-the-record-of-an-attempt-keeps-the-console.md`
- `docs/requirements/use-cases/UC-0306-read-the-console-of-an-agent-session.md`
- `core/journal/console.go`, `core/runner/runner.go` (`execution.session`, `execution.changed`), `core/agent/claudecli/claudecli.go`, `core/ops/control.go`, `cli/internal/cli/control.go`
- `core/runner/console_test.go::TestTheConsoleOfASessionIsKeptWithTheAttempt`, `core/runner/console_test.go::TestTheRecordNamesTheAttemptWhoseSessionRuns`, `core/agent/claudecli/claudecli_test.go::TestRunReportsEachToolCallWithItsOutputWhenItEnded`
