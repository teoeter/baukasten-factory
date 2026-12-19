---
id: ADR-0020
title: Deterministic work of a step is a component of type action
status: accepted
date: 2026-12-18
source: design
---
# ADR-0020 Deterministic work of a step is a component of type action

## Context
The plan of the light factory, 2026-12-18, names gap G4: the work of a step is an agent or nothing, so the factory cannot end with a commit. It cites the blueprints of Stripe as evidence: deterministic nodes between agent nodes. Phase 4 of that plan adds a new component type, `action`, so that a step can do deterministic work. Decision D3 adds it to the format as an optional addition (see ADR-0018).

## Decision
A component of type `action` is a program of a package that does part of the work of a step without a model. It carries `run`, and it may carry `artifacts` and a description. It speaks the protocol of a validator and answers `ok` with findings in place of `pass` (see ADR-0008). The runner runs the actions of a step in the order of the contract, after the agent and the comparison of the protected paths, and before the gate. A step with actions and no guidance starts no agent and still runs its actions. An action whose patterns match no file is skipped. A failed action goes back to the agent like a failed gate and uses up an attempt. At a step without an agent it fails the run with the reason `action`. The guard compares the protected paths after an action as it does after an agent, and an action is not given the files that its step protects.

## Consequences
- A package can format code (`go-tdd/gofmt-fix`) or commit the change (`git-release/commit-change`) without a model.
- A factory can end with a commit (see ADR-0015).
- The brief of a step lists its actions, and the agent is told which actions follow its work.
- An action that changes a protected path fails the run with the reason `integrity` (BR-0302).

## Alternatives
None recorded.

## Evidence
- `internal/action/action.go`
- `schemas/contract.schema.yaml`
- `internal/contract/contract_test.go::TestParseReadsAnAction`
- `internal/runner/runner_test.go::TestAnActionRunsAfterTheAgentAndBeforeTheGate`
- `internal/runner/runner_test.go::TestAStepWithActionsOnlyStartsNoAgentAndIsRecorded`
- `internal/runner/runner_test.go::TestAFailedActionUsesUpAnAttempt`
- `internal/runner/runner_test.go::TestAFailedActionAtAStepWithoutAnAgentFailsTheRun`
- `internal/runner/runner_test.go::TestAnActionIsNotGivenTheFilesItsStepProtects`
- `packages/go-tdd/actions`
