---
id: BR-0221
title: A loop goes back at most as often as the runner settings allow
---
# BR-0221 A loop goes back at most as often as the runner settings allow

## Statement
One run of a loop goes back at most `max_returns` times, counted anew for each task and for each continued run, which is never without runner settings that set it.

## Rationale
A run that repairs itself must still end. Each return costs a pass of the loop, so the factory operator sets how many a run may take, beside the cost limit of the run (ADR-0061). A workspace without the setting keeps the behaviour it had: its run fails at the gate and waits for a person.

## Enforced by
- `core/core/internal/runcfg/runner.schema.yaml` and `core/internal/runcfg/runcfg.go`: `max_returns` is set at the top of the runner settings, and is 0 without them. Tests: `core/internal/runcfg/runcfg_test.go::TestAMissingFileGivesTheBuiltInDefaults`, `core/internal/runcfg/runcfg_test.go::TestAStepNamesTheStepThatRepairsACheck`.
- `core/runner/back.go` (`backFrom`): no return is left when the loop went back `max_returns` times, and the run then fails at the gate with a message that says how often it went back. Tests: `core/runner/back_test.go::TestALoopGoesBackAtMostAsOftenAsTheSettingsAllow`, `core/runner/back_test.go::TestWithoutTheSettingARunDoesNotGoBack`, `core/runner/back_test.go::TestTheReturnsOfALoopCountAnewForEachTask`.
- `core/journal/journal.go` (`Return`): the record of the run keeps each return. Test: `core/runner/back_test.go::TestTheRecordKeepsEachReturn`.

## Applies to
- UC-0006
- UC-0301
