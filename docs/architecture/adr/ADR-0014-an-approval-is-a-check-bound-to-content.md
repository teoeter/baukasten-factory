---
id: ADR-0014
title: An approval is a check that is bound to the content
status: accepted
date: 2026-12-16
source: design
---
# ADR-0014 An approval is a check that is bound to the content

## Context
A run is dark by default: no person takes part. The design of the runner, 2026-12-16, wants any package to be able to make a run dim by asking a person for sign-off at a step it extends. Its table "Decisions already made" makes human approval a fifth component type of the contract format, `approval`. Like a validator and a judge, an approval is a check that is decided at a gate.

## Decision
An approval is a component of type `approval`, with the files that the person signs off as its `artifacts`, and no `run` and no `judge`. It runs at the gate after the validators and the judges, and only when every blocking validator and judge passed. It is otherwise `skipped`. A recorded approval holds a SHA-256 digest of the names and content of its files. Approved for the current digest is `pass`. Rejected for the current digest is `fail`, with the reason as a finding that goes back to the work. Anything else is `pending`. A gate with no blocking failure and a blocking approval that is pending is `pending`, and the run pauses with the status `awaiting-approval` and exit code 3. Under `warn` an approval never holds its gate. A person records the decision with `factory approve` into `.factory/approvals/<loop>/<step>/<package>.<check>.json`.

## Consequences
- Any package can put a person into the factory without a change to the factory or the engine. Removing `sign-off` from `apm.yml` runs the factory without one.
- An approval does not cover later changes. If a file changes after it, the gate asks again.
- An agent cannot approve, because `.factory/` is a protected path (see ADR-0011).
- Approval is not authentication. Anyone who can run `factory approve` in the workspace can approve, and the engine records the name it is given.
- BR-0102, BR-0401, BR-0402 and BR-0405 follow from this decision.

## Alternatives
- Rules on who is allowed to approve: out of scope. `factory approve` records the name it is given.

## Evidence
- `internal/check/approval.go`
- `internal/check/approval_test.go::TestAnApprovalDoesNotCoverLaterChanges`
- `internal/check/approval_test.go::TestARejectionFailsWithTheReasonAsFinding`
- `internal/gate/approval_test.go::TestApprovalsAreResolvedAfterJudges`
- `internal/gate/approval_test.go::TestAnApprovalIsNotAskedForAfterABlockingFailure`
- `internal/runner/runner_test.go::TestAnAgentThatApprovesItsOwnWorkStopsTheRun`
- `internal/runner/runner_test.go::TestAMissingApprovalPausesTheRunAndAnApprovalResumesIt`
- `packages/sign-off/contract.yaml`
