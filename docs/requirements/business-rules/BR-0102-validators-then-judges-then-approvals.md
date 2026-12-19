---
id: BR-0102
title: Validators run before judges, and judges before approvals
---
# BR-0102 Validators run before judges, and judges before approvals

## Statement
The checks of a gate run in three groups, in this order: validators, judges, approvals.

## Rationale
Not recorded.

## Enforced by
- `internal/gate/resolve.go` (`rank`): a stable sort puts validators first, then judges, then approvals, across all packages. Tests: `internal/gate/resolve_test.go::TestResolvePutsValidatorsBeforeJudgesAcrossPackages`, `internal/gate/approval_test.go::TestApprovalsAreResolvedAfterJudges`.

## Applies to
- UC-0003
- UC-0102
- UC-0103
- UC-0602
