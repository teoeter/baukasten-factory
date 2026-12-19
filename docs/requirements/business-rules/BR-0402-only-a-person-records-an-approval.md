---
id: BR-0402
title: Only a person records an approval
---
# BR-0402 Only a person records an approval

## Statement
An approval written during an agent session or an action ends the run before a gate reads it.

## Rationale
By default no person takes part in a run. An approval check is how a package makes a person take part, and the engine never lets an agent record one. Who may approve is out of scope: an approval is not authentication.

## Enforced by
- `internal/check/approval.go` (`SaveApproval`, `LoadApproval`): decisions are kept below the records of the factory.
- `internal/guard/guard.go` (`Protected`): the records of the factory are a protected path. Test: `internal/runner/runner_test.go::TestAnAgentThatApprovesItsOwnWorkStopsTheRun`.
- `internal/ops/approve.go` (`Approve`): records the decision with the name that the person gives, without checking who it is. Test: `internal/ops/ops_test.go::TestApproveRecordsTheDecisionOfAPerson`.

## Applies to
- UC-0301
