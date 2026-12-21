---
id: ADR-0039
title: A run is stopped through a request in its record
status: accepted
date: 2026-12-19
source: design
---
# ADR-0039 A run is stopped through a request in its record

## Context
A run stops today in two ways: the requester names a step to stop after before the run starts, or interrupts the program that runs it. The UX specification lets a person stop a run that is at work: after its current step, or now. The run may belong to the web API, to a terminal or to a job of a pipeline.

## Decision
A request to stop is a file in the directory of the run, `stop.json`: who asked, when, and whether the run stops after its current step or now. An operation of `core/ops` writes it, the command `factory stop` and the web API call that operation. The runner reads the request after each gate that passes, and when it finds one it records the run as stopped after that step and removes the request. For a stop now the runner looks for the request once a second while a session, an action or a gate runs and cancels it, as an interrupt does. The record of the run keeps the name of the person. A run that starts or continues removes a request that is still there: it was meant for the program that ran the run before.

The user accepted this decision on 2026-12-20.

## Consequences
- A stop reaches a run whatever program started it, also across two processes.
- A stop after the step loses no work: a run that continues does not do the step again (BR-0212).
- A stop now is seen within the interval at which the runner looks. It is not immediate.
- A request for a run that is not at work is refused by the operation.
- The record cannot tell a run at work from a run whose program was killed: both say `running`. A request for the second is written and never read. The next continuation of that run removes it.
- The request is below `.factory/`, a protected path: the tools of an agent that write files are refused there. A person may give the request while a session runs, so the check of the protected paths after the session leaves this one file out. An agent with a shell could write or remove it. The worst it reaches is that its own run stops, or that a person must ask again.

## Alternatives
- A signal to the process of the run. Not taken: the web API may not be the parent of that process, and a signal cannot say after the step.
- A channel inside the process of the web API. Not taken: it would not reach a run of a terminal, and no command could use it (ADR-0034).

## Evidence
- `docs/requirements/use-cases/UC-0310-stop-a-run-after-its-current-step.md`
- `docs/requirements/business-rules/BR-0212-a-run-asked-to-stop-after-its-step-stops-when-the-step-passed.md`
- `core/journal/stop.go`, `core/runner/runner.go` (`execution.watch`, `execution.stopAfter`, `execution.halt`), `core/ops/control.go` (`Stop`), `cli/internal/cli/control.go`
- `core/runner/stop_test.go::TestARunAskedToStopAfterItsStepStopsWhenTheStepPassed`, `core/runner/stop_test.go::TestARunAskedToStopNowEndsItsSessionAtOnce`, `core/runner/stop_test.go::TestARequestThatIsStillThereDoesNotStopTheNextRun`, `core/ops/control_test.go::TestStopRefusesARunThatIsNotAtWork`
