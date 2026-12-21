---
id: BR-0204
title: A run stops when it reaches its cost limit
---
# BR-0204 A run stops when it reaches its cost limit

## Statement
A run fails with the reason budget before its next agent session once its sessions have spent its cost limit.

## Rationale
Every attempt is a new session that reads the workspace again. The limits contain the damage of a run that goes wrong, though they do not make a run cheap.

## Enforced by
- `core/core/internal/runcfg/runner.schema.yaml` and `core/internal/runcfg/runcfg.go` (`RunBudget`): the limit is `budget_usd`, plus `budget_usd_per_task` for each task of the run. Without `budget_usd` there is no limit. Tests: `core/internal/runcfg/runcfg_test.go::TestEachTaskAddsToTheBudgetOfARun`, `core/internal/runcfg/runcfg_test.go::TestWithoutARunBudgetTasksAddNoLimit`.
- `core/runner/runner.go` (`session`): no session starts when nothing of the limit is left, and a session gets at most what is left as its own budget. Test: `core/runner/runner_test.go::TestTheRunBudgetLimitsEverySessionAndThenStopsTheRun`.
- `core/runner/tasks.go` (`limit`): the limit grows with the tasks of the ledger. Test: `core/runner/tasks_test.go::TestEachTaskAddsToTheBudgetOfTheRun`.

## Applies to
- UC-0006
- UC-0301
- UC-0302
- UC-0308
- UC-0504
