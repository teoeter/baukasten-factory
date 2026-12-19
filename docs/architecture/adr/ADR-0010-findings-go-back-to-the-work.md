---
id: ADR-0010
title: In both loops a failed gate sends its findings back to the work of its step
status: accepted
date: 2026-12-16
source: design
---
# ADR-0010 In both loops a failed gate sends its findings back to the work of its step

## Context
The engine of the first version resolved the brief of a step and ran its gate, and a person or another harness had to start the agent in between. The design of the runner, 2026-12-16, closes that gap. A factory has two levels of iteration: an inner loop that runs inside a step of the outer loop. The design gives both levels one meaning with one rule, written in its section "The rule".

## Decision
A failed gate sends its findings back to the work of its step. The work is repeated, up to the attempt limit of the step.

- The work of a plain step is one agent session, started with the brief of the step, followed by the actions of the step.
- The work of a step that runs a loop is that loop: its steps in order, each with its own gate. When the gate of such a step fails, the loop runs again, and each of its agents gets the findings of that gate.
- A step whose brief has no guidance starts no agent. If its gate fails, nothing can repair it, and the run fails there without a retry.

An agent session that ends with an error counts as an attempt, its gate is not run, and the error is the finding for the next attempt. A failed action goes back to the agent like a failed gate.

## Consequences
- A package author attaches a check to the gate of a step whose work can repair what the check finds.
- A finding is the next instruction of an agent, so it must say what is wrong and what to do about it.
- `inner/verify` that fails gives its findings to its own agent. `outer/build` that fails runs the inner loop again.
- The attempt limit bounds the cost of a step that cannot be repaired.
- BR-0005, BR-0201, BR-0202 and BR-0203 follow from this decision.

## Alternatives
None recorded.

## Evidence
- `internal/runner/runner.go`
- `internal/runner/runner_test.go::TestAFailedGateSendsItsFindingsBackToTheAgent`
- `internal/runner/runner_test.go::TestAFailedGateAfterALoopRunsTheLoopAgain`
- `internal/runner/runner_test.go::TestAFailedGateAtAStepWithoutWorkFailsAtOnce`
- `internal/runner/runner_test.go::TestARunFailsWhenTheAttemptsAreUsedUp`
- `internal/runner/runner_test.go::TestAnAgentErrorCountsAsAnAttemptAndSkipsTheGate`
- `internal/runner/runner_test.go::TestAFailedActionSendsItsFindingsBackToTheAgent`
