---
id: ADR-0021
title: A model proposes the tasks, and the engine owns the ledger
status: accepted
date: 2026-12-19
source: design
---
# ADR-0021 A model proposes the tasks, and the engine owns the ledger

## Context
One `inner/implement` session worked through every task of the plan, so a big change ran out of time, budget or attempts. The research report on context rot and big tasks, 2026-12, found that every documented large build splits the request into a persisted list of small tasks, runs each task in a fresh session, and lets deterministic code own the list, the status of each task and the decision that the work is done. Agent success falls with the number of dependent steps in one session. Summaries that a model writes keep a small part of the literal working state, against most of it for mechanical extraction. The design of the task ledger, 2026-12-19, takes this over in its "Decisions": a model proposes the split, and the engine owns it.

## Decision
The plan agent writes a task file beside the plan. Validators check it at the gate of the plan. A step that runs a loop names its task files with `tasks` in the factory definition. When that step starts its work for the first time in a run, the engine copies the task file into the record of the run and reads only that copy afterwards. It runs the loop once per task, in the order of `needs` and then of the file, and records the status of each task in the record of the run (`todo`, `running`, `passed`, `failed`). No agent writes the status of a task. The engine keeps a snapshot of the workspace at the start and the end of each task as hidden git refs under `refs/factory/<run id>/<task id>/`, and writes the handoff between tasks from facts: the files that changed and the reports of the steps of the task. No person approves the split. Without a task file, the loop runs once, as before.

## Consequences
- A big change becomes a sequence of small passes, and a failure stays local to one task. A continued run starts at the task that did not pass.
- An agent cannot declare a task done. A task passes when the gates of its loop pass.
- The release stays one commit, because the snapshots touch no branch, no index and no `HEAD`.
- Each task adds `budget_usd_per_task` to the cost limit of the run.
- The split is visible in the merge request, and the validators of the package `tasks` check it.
- BR-0501 and BR-0502 follow from this decision.

## Alternatives
- An orchestrator that is a model, or planners that spawn planners: not adopted. The research report says the model belongs inside one step whose output is validated, not in control of the pipeline.
- A handoff that a model writes, or chained compaction: not adopted, because it loses most of the literal state.
- A completion signal that the agent declares itself: not adopted, because it recreates the premature completion that the gate exists to prevent.
- A re-plan step, criteria per flow, judges in the scope of a task: out of scope of the design of the task ledger. It gives no reason.

## Evidence
- `schemas/tasks.schema.yaml`
- `internal/ledger/ledger.go`
- `internal/runner/tasks.go`
- `internal/ledger/ledger_test.go::TestTasksRunInTheOrderOfTheirNeedsAndThenOfTheFile`
- `internal/runner/tasks_test.go::TestEachTaskRunsTheInnerLoopOnceInTheOrderOfItsNeeds`
- `internal/runner/tasks_test.go::TestAFailedTaskFailsTheRunAndAResumeContinuesAtIt`
- `internal/runner/tasks_test.go::TestTasksKeepSnapshotsInHiddenRefsAndLeaveHeadAlone`
- `internal/runner/task_context_test.go::TestTheReportsOfAnEarlierTaskGoToTheNextTaskOnlyThroughItsHandoff`
- `packages/tasks/contract.yaml`
