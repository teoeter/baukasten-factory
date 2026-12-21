---
id: BR-0203
title: A gate that fails at a step without an agent ends the run
---
# BR-0203 A gate that fails at a step without an agent ends the run

## Statement
A failed gate at a plain step that starts no agent ends the run without a retry, unless its loop goes back (BR-0220).

## Rationale
Without an agent, nothing can repair what the gate finds. So a package author attaches a check to the gate of a step whose agent can repair what the check finds.

## Enforced by
- `core/runner/runner.go` (`step`): a step whose work started no agent has no work, and its failed gate fails the run with the reason `gate`. Tests: `core/runner/runner_test.go::TestAFailedGateAtAStepWithoutWorkFailsAtOnce`, `cli/internal/cli/produce_test.go::TestARejectionNeedsAReasonAndFailsAGateWithoutWork`.

## Applies to
- UC-0301
- UC-0302
- UC-0401
- UC-0406
- UC-0604
