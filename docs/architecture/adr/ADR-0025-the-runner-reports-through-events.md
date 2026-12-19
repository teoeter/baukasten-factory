---
id: ADR-0025
title: The runner reports through events, and the views only read them
status: accepted
date: 2026-12-17
source: design
---
# ADR-0025 The runner reports through events, and the views only read them

## Context
`factory produce` printed one line per event. A person who watched it saw nothing while an agent worked, could not see how much of the factory was left, and got a failed gate as a wall of unwrapped text. The design of the live view, 2026-12-17, makes a run readable while it happens without changing what a run does, what is recorded, or the exit codes. Its table "Decisions" says that the runner reports through typed events to a sink and no longer formats text, and that pipes, CI and `--json` get the lines of before, byte for byte, so that scripts and the existing tests do not change.

## Decision
The package `internal/progress` defines the events of a run and the interface `Sink`, with one method `Handle`. The runner emits events, such as a run that starts, an agent that starts, an action of the agent, a check that ends, a gate that ends, a task that starts and a run that fails. It calls the sink from one goroutine, in order. It prints nothing itself. Sinks only read the events: `report.Lines` prints the plain lines for a pipe or a log, `ui.Live` paints the live tree at a terminal, and the run screen of the workbench shows the same events. `--progress auto|live|plain` chooses the sink, and `auto` takes the live view only for a terminal that can show it.

## Consequences
- The view can be replaced without touching the runner. Bubble Tea and Lip Gloss are used by the views only.
- A pipeline and the existing tests get the plain lines unchanged.
- The model and the view of the live view are pure, so every screen is tested as text, and `factory status` builds one frame from the recorded run.
- A view that breaks gives a warning and the summary as lines. The run does not fail because its view did.
- BR-0207 follows from this decision.

## Alternatives
- A full-screen mode for the live view of `factory produce`: not taken. The view is inline, so that the tree stays in the scrollback when the run ends.
- Keys other than Ctrl-C in the live view: out of scope. The view is something to watch, not something to operate.

## Evidence
- `internal/progress/progress.go`
- `internal/report/lines.go`
- `internal/ui/live.go`
- `internal/runner/events_test.go::TestARunReportsEveryStepAsEvents`
- `internal/ui/model_test.go::TestAStepShowsItsAgentThenItsGateThenItsVerdict`
- `internal/cli/progress_test.go::TestTheLiveViewIsForATerminalThatCanShowIt`
- `internal/cli/produce_test.go::TestProduceJSONPrintsTheRunAndKeepsProgressOffStdout`
