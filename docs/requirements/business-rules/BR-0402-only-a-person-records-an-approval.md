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
- `core/check/approval.go` (`SaveApproval`, `LoadApproval`): decisions are kept below the records of the factory.
- `core/internal/guard/guard.go` (`Protected`): the records of the factory are a protected path. Test: `core/runner/runner_test.go::TestAnAgentThatApprovesItsOwnWorkStopsTheRun`.
- `core/ops/approve.go` (`Approve`): records the decision with the name that the person gives, without checking who it is. Test: `core/ops/ops_test.go::TestApproveRecordsTheDecisionOfAPerson`.
- `api/internal/server/decide.go`: the route `POST /runs/{id}/approvals` records under the name of the person of the request, and refuses a request without one. Test: `api/internal/server/decide_test.go::TestADecisionWithoutAPersonIsRefused`.

## Applies to
- UC-0301
- UC-0406
- UC-0703
- UC-0706
