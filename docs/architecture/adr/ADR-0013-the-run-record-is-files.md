---
id: ADR-0013
title: The record of a run is files in the workspace
status: accepted
date: 2026-12-16
source: design
---
# ADR-0013 The record of a run is files in the workspace

## Context
A run starts many agent sessions, and each attempt is a fresh session (see ADR-0028). The design of the runner, 2026-12-16, says that state lives in the workspace and in the journal, never in a conversation, so that every attempt can be reproduced from its recorded prompt. A run must also survive a pause for an approval, a stop and a crash, and continue where it was.

## Decision
Every run is recorded under `.factory/runs/<run id>/` in the workspace. The id is the start time plus four random hex digits. `run.json` holds the request, the status, the reason of a failure, the cost, the state of every step, the list of all attempts and, in task mode, the ledger of the tasks. It is rewritten at every change of state: the start of the run, before a session, after a gate, at a failure, at a stop and when the status of a task changes. Each attempt has a directory of its own, numbered in the order the attempts happened, with the system prompt, the task, the report of the agent and the result of the gate. The run also keeps `summary.md`, and in task mode a copy of the task file and a handoff per task. A continued run reads this record: steps that passed are not repeated, and the first step that did not pass starts with its gate when its work was already done.

## Consequences
- A person reads what every agent was told and what it did, from files.
- A run can be continued after a pause, a stop or a crash, with `factory produce --resume`.
- `factory status`, `factory summary` and `factory stats` read the records and need no running process.
- `.factory/` is ignored by git and is a protected path. The release commit leaves it out, so a run on a developer's machine leaves no record in the repository (see ADR-0015).
- New fields of the record are additions, so a record written before a change still loads.
- BR-0206 and BR-0501 follow from this decision.

## Alternatives
- An export of the runs as OpenTelemetry: left out by the plan of the light factory, 2026-12-18, because its conventions are not stable yet.

## Evidence
- `internal/journal/journal.go`
- `internal/journal/journal_test.go::TestARunSurvivesSaveAndLoad`
- `internal/runner/runner_test.go::TestEveryAttemptIsRecordedOnDisk`
- `internal/runner/runner_test.go::TestAttemptsAreNumberedInTheOrderTheyHappen`
- `internal/runner/runner_test.go::TestAResumedRunStartsAFailedStepWithItsGate`
- `internal/runner/runner_test.go::TestTheRunnerKeepsTheSummaryOfTheRunOnDisk`
- `packages/git-release/actions/commit-change/main_test.go::TestTheRecordsOfTheFactoryAreNotCommitted`
