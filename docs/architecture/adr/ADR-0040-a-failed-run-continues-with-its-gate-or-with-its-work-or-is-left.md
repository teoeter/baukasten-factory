---
id: ADR-0040
title: A failed run continues with its gate or with its work, or is left, as a person chooses
status: accepted
date: 2026-12-19
source: design
---
# ADR-0040 A failed run continues with its gate or with its work, or is left, as a person chooses

## Context
A run that failed its gate after the last attempt can be continued today: it starts with the gate of the failed step, in case a person repaired the files, and gives the findings to the work when the gate fails again (UC-0304). The UX specification gives the person three choices: the files were repaired, the agent gets new attempts, or the run is left failed. With unchanged files the first way runs every judge of the gate once more before the agent starts, and a judge may give another score for the same content. Nothing today says that a person looked at a failed run and left it.

## Decision
To continue a failed run takes one more choice: with the gate, as today, or with the work. With the work, the runner starts the work of the failed step with the findings of the last gate in the record and a new count of attempts, and runs no check first. The work of a plain step is its agent. The work of a step that runs a loop is that loop, which starts over. Only a run that failed at a gate can continue with the work: for any other run the choice is refused. The record of the run says which way a person chose.

A third operation leaves a run as it is: the record keeps who left it and when, the status of the run does not change, and such a run no longer waits for a person. A run waits for a person when it waits for an approval, when it failed at a gate after the last attempt, or when it stopped at its cost limit (BR-0216). Only a run that waits in the second or the third way can be left. One operation of `core/ops` says which runs wait, so every face lists the same.

Each of the three is an operation of `core/ops` with a flag or a command: `factory produce --resume <run> --work`, `factory leave` and `factory waiting`.

The user accepted this decision on 2026-12-20.

## Consequences
- New attempts cost no extra calls of the judges, and the agent gets exactly the findings that the person read.
- The list of what waits for a person can be built from the records alone: a failed or stopped run that nobody left.
- A run that was left can still be continued later. To leave it only ends the wait. A run that is continued and fails again waits again.
- A run that failed for another reason, such as a changed protected file, is not listed as waiting. `factory status` shows it, as before.
- The agent of a step that works again may still do nothing useful when the findings are in files that it may not change. A person sees that in the findings before they choose.

## Alternatives
- Keep only the continuation with the gate. Not taken: it pays for the gate twice, and the findings the agent gets may differ from the ones the person read.
- Keep what was left in the web API. Not taken: the terminal and the pipeline would still see the run as waiting (ADR-0034).

## Evidence
- `docs/requirements/use-cases/UC-0307-take-over-a-run-that-failed-its-gate.md`
- `docs/requirements/use-cases/UC-0308-raise-the-cost-limit-of-a-run-that-stopped-at-it.md`
- `core/runner/runner.go` (`Options.Work`, `FailedGate`), `core/ops/waiting.go` (`WaitOf`, `Waits`, `Leave`), `core/journal/journal.go` (`ActLeft`, `Act.Work`)
- `cli/internal/cli/decide.go` (`factory waiting`, `factory leave`), `cli/internal/cli/produce.go` (`--work`)
- `core/runner/work_test.go::TestARunThatContinuesWithTheWorkStartsTheAgentWithTheFindingsAndRunsNoCheckFirst`, `core/runner/work_test.go::TestARunThatDidNotFailAtAGateDoesNotContinueWithTheWork`, `core/ops/waiting_test.go::TestARunThatAPersonLeftWaitsForNobodyAndKeepsItsStatus`
