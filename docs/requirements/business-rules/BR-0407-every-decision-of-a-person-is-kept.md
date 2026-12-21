---
id: BR-0407
title: Every decision of a person is kept
---
# BR-0407 Every decision of a person is kept

## Statement
A decision of a person at a gate stays in the record of decisions when a later decision is given at the same check.

## Rationale
A person must be able to read who decided what, and for which content. Today the newest decision at a check replaces the one before it.

## Enforced by
- `core/check/approval.go` (`LogDecision`, `Decisions`): each decision is one line of `.factory/approvals/decisions.jsonl`, with the person, the time, the run, the step, the check, the number of files, the digest and the reason (ADR-0041). The folder is a protected path.
- `core/ops/approve.go` (`Approve`): adds the line after it wrote the decision of the check. A decision that is refused adds none.
- `cli/internal/cli/decide.go`: `factory decisions`. `api/internal/view/decision.go` (`Decisions`): the route `GET /decisions`.
- `core/ops/decisions_test.go::TestEveryDecisionIsAddedToTheLogAlsoASecondAtTheSameCheck`, `core/ops/decisions_test.go::TestADecisionThatIsRefusedIsNotInTheLog`, `api/internal/server/decide_test.go::TestDecisionsGivesTheRecordWithEachPersonAndDigest`

## Applies to
- UC-0313
- UC-0406
- UC-0407
