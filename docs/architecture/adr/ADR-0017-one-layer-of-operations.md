---
id: ADR-0017
title: The workbench at a terminal and the commands in a pipeline share one layer of operations
status: accepted
date: 2026-12-18
source: user
---
# ADR-0017 The workbench at a terminal and the commands in a pipeline share one layer of operations

## Context
The factory runs in two places. The plan of the light factory, 2026-12-18, records as decision D8, said by the user on that day: locally a person uses the workbench, and in the pipeline a job calls the CLI with one value, `factory produce --intent`, that is the path of an intent file or the request as text. The CLI decides which of the two it is, so that no pipeline script has to. The commit that added the workbench, on the same day, keeps the commands as the interface for a pipeline and moves what the commands did into one package that both call.

## Decision
The package `internal/ops` holds what a person or a pipeline can ask the factory to do: open a workspace, start a run, continue it, decide an approval, save and start from an intent, look at the plan. It prints nothing and reads no flags. The commands in `internal/cli` and the workbench in `internal/tui` both call it. The workbench does nothing that the command line cannot do, and every screen can show the command a pipeline would use. `factory` without a command opens the workbench only for a person at a terminal. In a pipe or a CI job it prints its help, and `factory ui` ends with exit code 2.

## Consequences
- What works in the workbench works in a pipeline, and the reverse.
- The rules of an operation are tested once, in `internal/ops`, and not per front end.
- A pipeline never gets a program that waits for keys.
- `--intent` decides between a path and a text in the engine, where it is tested.
- BR-0207 follows from this decision.

## Alternatives
- Each pipeline script decides whether its value is a path or a text: not taken, so that no pipeline script has to.

## Evidence
- `internal/ops/ops.go`
- `internal/tui/app.go`
- `internal/cli/cli.go`
- `internal/cli/cli_test.go::TestTheWorkbenchOpensOnlyForAPersonAtATerminal`
- `internal/cli/cli_test.go::TestWithoutACommandAndWithoutATerminalTheHelpIsPrinted`
- `internal/ops/intent_test.go::TestAnIntentThatIsAFileStartsTheRunFromIt`
- `internal/cli/produce_test.go::TestProduceTakesAnIntentThatIsAPathOrAText`
