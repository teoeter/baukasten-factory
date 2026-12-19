---
id: BR-0502
title: Tasks run one after another
---
# BR-0502 Tasks run one after another

## Statement
The tasks of a task file run one at a time, in the order of their needs and then of the file.

## Rationale
The research on agentic factories converged on one writer at a time, so no tasks run in parallel.

## Enforced by
- `core/internal/ledger/ledger.go` (`Order`): a topological order by `needs`, and among the tasks that are ready, the one that comes first in the file. Test: `core/internal/ledger/ledger_test.go::TestTasksRunInTheOrderOfTheirNeedsAndThenOfTheFile`.
- `core/runner/tasks.go` (`runTasks`): runs the loop for one task, and starts the next only after it passed. Test: `core/runner/tasks_test.go::TestEachTaskRunsTheInnerLoopOnceInTheOrderOfItsNeeds`.

## Applies to
- UC-0302
