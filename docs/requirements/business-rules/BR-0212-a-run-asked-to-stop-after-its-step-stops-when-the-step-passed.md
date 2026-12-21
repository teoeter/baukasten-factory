---
id: BR-0212
title: A run that is asked to stop after its step stops when that step has passed its gate
---
# BR-0212 A run that is asked to stop after its step stops when that step has passed its gate

## Statement
A run that a person asks to stop after its current step is recorded as stopped when that step has passed its gate.

## Rationale
A session that is cut off loses its work, and a run that continues pays for that work again. A stop after the gate loses nothing: the run continues at the next step.

## Enforced by
- `core/runner/runner.go`, `execution.stopAfter`: after each gate that passes, the runner reads the request to stop in the directory of the run. When there is one and a step is left, it records the run as stopped after that step and removes the request (ADR-0039).
- `core/ops/control.go`, `Stop`: writes the request, and refuses a run that is not at work.
- `core/runner/stop_test.go::TestARunAskedToStopAfterItsStepStopsWhenTheStepPassed`

## Applies to
- UC-0310
