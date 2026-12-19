---
id: BR-0501
title: Only the engine records the status of a task
---
# BR-0501 Only the engine records the status of a task

## Statement
The status of a task is kept only in the record of the run, where the engine writes it.

## Rationale
The research report on context rot names premature completion as the failure that recurs most in long runs: an agent declares the job done, or a later session assumes it is. Its fix is to move the decision out of the model, so that deterministic code owns the task list, the status of each task and the decision that the work is done.

## Enforced by
- `schemas/tasks.schema.yaml`: a task has no status field, and unknown keys are rejected.
- `internal/ledger/ledger.go` (`Parse`): reads and checks a task file without any status. Test: `internal/ledger/ledger_test.go::TestATaskFileThatBreaksARuleIsRejected`.
- `internal/journal/journal.go`: the ledger of a run holds the status of each task. Test: `internal/journal/ledger_test.go::TestALedgerAndTheTaskOfAnAttemptSurviveSaveAndLoad`.
- `internal/runner/tasks.go` (`tasksOf`, `runTasks`): copies the task file into the record, reads only that copy, and sets each status. Test: `internal/runner/tasks_test.go::TestEachTaskRunsTheInnerLoopOnceInTheOrderOfItsNeeds`.
- `internal/runner/runner.go` (`work`) and `internal/guard/guard.go` (`Protected`): the task file is protected inside a task, and the records of the factory always. Tests: `internal/runner/task_context_test.go::TestTheTaskFileIsProtectedInsideATaskOnly`, `internal/runner/task_context_test.go::TestAnAgentThatChangesTheTaskFileStopsTheRun`.

## Applies to
- UC-0302
