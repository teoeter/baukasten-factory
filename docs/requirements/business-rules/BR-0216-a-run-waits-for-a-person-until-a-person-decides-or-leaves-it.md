---
id: BR-0216
title: A run waits for a person until a person decides it or leaves it
---
# BR-0216 A run waits for a person until a person decides it or leaves it

## Statement
A run waits for a person in three cases: a gate waits for an approval, a step still failed its gate after the last attempt, or the run stopped at its cost limit. The wait ends when the run goes on, or when a person leaves the run as it is. A run that failed for another reason does not wait.

## Rationale
The terminal, the pipeline and the web UI must name the same runs when they say what waits. A run that a person looked at and left must not come up again each day.

## Enforced by
- `core/ops/waiting.go` (`WaitOf`, `Waits`): reads from the record of a run whether it waits for a person, and why. A run whose newest act is `left` does not wait (ADR-0040).
- `core/ops/waiting.go` (`Leave`): adds the act `left` with the name of the person, for a run that failed its gate or stopped at its cost limit only, and keeps the status of the run.
- `cli/internal/cli/decide.go`: `factory waiting` and `factory leave`. `api/internal/view/waiting.go` and `api/internal/runs/decide.go`: the routes `GET /waiting` and `POST /runs/{id}/leave`.
- `core/ops/waiting_test.go::TestARunWaitsForAPersonInThreeCases`, `core/ops/waiting_test.go::TestARunThatAPersonLeftWaitsForNobodyAndKeepsItsStatus`, `core/ops/waiting_test.go::TestOnlyARunThatFailedItsGateOrStoppedAtItsLimitCanBeLeft`, `api/internal/server/decide_test.go::TestWaitingGivesTheRunsThatWaitForAPerson`

## Applies to
- UC-0307
- UC-0308
- UC-0406
