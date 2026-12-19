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
- `schemas/runner.schema.yaml` and `internal/runcfg/runcfg.go` (`RunBudget`): the limit is `budget_usd`, plus `budget_usd_per_task` for each task of the run. Without `budget_usd` there is no limit. Tests: `internal/runcfg/runcfg_test.go::TestEachTaskAddsToTheBudgetOfARun`, `internal/runcfg/runcfg_test.go::TestWithoutARunBudgetTasksAddNoLimit`.
- `internal/runner/runner.go` (`session`): no session starts when nothing of the limit is left, and a session gets at most what is left as its own budget. Test: `internal/runner/runner_test.go::TestTheRunBudgetLimitsEverySessionAndThenStopsTheRun`.
- `internal/runner/tasks.go` (`limit`): the limit grows with the tasks of the ledger. Test: `internal/runner/tasks_test.go::TestEachTaskAddsToTheBudgetOfTheRun`.

## Applies to
- UC-0006
- UC-0301
- UC-0302
