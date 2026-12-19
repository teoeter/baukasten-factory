---
id: ADR-0019
title: Acceptance scenarios are written before the code, and the builder cannot change them
status: accepted
date: 2026-12-18
source: design
---
# ADR-0019 Acceptance scenarios are written before the code, and the builder cannot change them

## Context
The plan of the light factory, 2026-12-18, names gap G6: no test is outside the write access of the implementer. An agent that writes the code can also weaken the tests that judge it. Its decision D4 adds a step `outer/scenarios` between `plan` and `build`, with no `requires`. The reason: acceptance tests need the API that the plan fixes, and they must exist before the code. A factory without `go-acceptance` skips the step.

## Decision
The factory definition has the step `outer/scenarios` between `outer/plan` and `outer/build`. It requires no package. The package `go-acceptance` gives it an instruction to write acceptance scenarios from the specs and the plan, as Go tests in `app/acceptance/` named after the flows of the use cases, and checks of their form, their coverage and their fidelity. The runner settings of `go-factory` protect `specs/` and `plans/` at `outer/scenarios`, and protect `app/acceptance/` at `inner/implement`, `inner/verify`, `inner/refine` and `outer/review`. The check `go-test` runs the scenarios at every gate from `inner/verify` on.

## Consequences
- The agents that write and review the code cannot change the scenarios. A change to them fails the run with the reason `integrity` (see ADR-0011).
- When a scenario is wrong, the code cannot pass it. The run fails after the attempts of the inner loop, and a person repairs the scenario by hand and continues the run.
- A factory without `go-acceptance` has a step that starts no agent and whose gate has no checks.
- BR-0303 follows from this decision.

## Alternatives
None recorded.

## Evidence
- `packages/go-factory/factory.yaml`
- `packages/go-factory/runner.yaml`
- `packages/go-acceptance/contract.yaml`
- `internal/contract/contract_test.go::TestLoadTheGoAcceptanceContract`
- `internal/runner/runner_test.go::TestAnAgentThatChangesAPathItsStepProtectsStopsTheRun`
