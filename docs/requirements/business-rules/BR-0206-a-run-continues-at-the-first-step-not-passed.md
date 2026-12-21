---
id: BR-0206
title: A run continues at the first step that is not done
---
# BR-0206 A run continues at the first step that is not done

## Statement
A continued run starts at the first step that has not passed.

## Rationale
State lives in the workspace and in the record of the run, never in a conversation, so a run can go on where it stopped. A step whose work was done starts with its gate, because a person can repair a file or give an approval between two runs.

## Enforced by
- `core/journal/journal.go`: the record keeps the status of every step and whether its work was done. Test: `core/journal/journal_test.go::TestARunSurvivesSaveAndLoad`.
- `core/runner/runner.go` (`Run`, `step`): a step that passed or was skipped returns at once, and a step whose work was done starts with its gate. Tests: `core/runner/runner_test.go::TestUntilStopsTheRunAndAResumeDoesNotRepeatPassedSteps`, `core/runner/runner_test.go::TestAResumedRunStartsAFailedStepWithItsGate`, `core/runner/tasks_test.go::TestAFailedTaskFailsTheRunAndAResumeContinuesAtIt`.
- `core/ops/ops.go` (`Resumable`) and `cli/internal/cli/produce.go`: a completed run cannot be continued. Test: `cli/internal/cli/produce_test.go::TestProduceStopsWhereAskedAndResumes`.

## Applies to
- UC-0302
- UC-0304
- UC-0307
- UC-0308
- UC-0310
- UC-0401
- UC-0603
