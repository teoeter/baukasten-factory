---
id: ADR-0022
title: One agent writes at a time
status: accepted
date: 2026-12-18
source: design
---
# ADR-0022 One agent writes at a time

## Context
A factory could start several agents that write the same workspace at once, to finish a change sooner. The plan of the light factory, 2026-12-18, leaves out parallel writing agents and worktrees, because the research converged on one writer at a time. The research report on context rot and big tasks gives the reasons: parallel writer swarms bring conflicts, a tolerated rate of errors and high costs, and a factory that hands off to a reviewer of a merge request has little to gain from them. The design of the task ledger, 2026-12-19, keeps the rule for tasks in its decision 2: tasks run one after another, with no parallel tasks.

## Decision
The runner starts one agent session at a time. Steps run in the order of the factory, the steps of a loop run in order, and the tasks of a task file run one after another, in the order of `needs` and then of the file. Every agent works in the one workspace of the run.

## Consequences
- No two agents edit the same file at once, and no merge of their work is needed.
- A run takes as long as its sessions in a row.
- The handoff of a task to the next one is a fact the engine holds, not a merge (see ADR-0021).
- BR-0502 follows from this decision.

## Alternatives
- Parallel writing agents and worktrees: left out, because the research converged on one writer at a time.
- Parallel tasks that own disjoint files, run in waves: named by the research report as a later optimisation, not a starting point. Out of scope of the design of the task ledger.

## Evidence
- `internal/runner/runner.go`
- `internal/runner/tasks.go`
- `internal/ledger/ledger_test.go::TestTasksRunInTheOrderOfTheirNeedsAndThenOfTheFile`
- `internal/runner/tasks_test.go::TestEachTaskRunsTheInnerLoopOnceInTheOrderOfItsNeeds`
