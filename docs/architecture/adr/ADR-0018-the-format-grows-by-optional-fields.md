---
id: ADR-0018
title: The format grows by optional fields, without a new version
status: accepted
date: 2026-12-18
source: design
---
# ADR-0018 The format grows by optional fields, without a new version

## Context
The light factory needed more of the contract format: checks that see the change, deterministic work of a step, and later task files. The plan of the light factory, 2026-12-18, records as decision D3 optional additions to `fgc/v1alpha1` without a version bump: `only`, `context` and the component type `action`. Its reason: the format is an alpha draft, and every existing contract stays valid. Its global constraints repeat it: every format change is optional and leaves existing contracts valid, and `apiVersion` stays `fgc/v1alpha1`. The design of the task ledger, 2026-12-19, adds its format under the same rule ("all additions optional").

## Decision
The contract, the factory definition and the task file share the version `fgc/v1alpha1`, which each schema fixes as a constant. The format grows only by fields and values that are optional: `only` and `context` on a check, the types `approval` and `action`, `tools` on guidance, `requires` on a contract and on a step, `tasks` on a step that runs a loop, and the new kind `Tasks` for a task file. A contract that was valid before an addition stays valid after it. The runner settings are outside this format and have their own version, `factory-runner/v1alpha1` (see ADR-0012).

## Consequences
- A package author does not rewrite a contract when the engine learns something new.
- A contract does not say which additions it needs. An engine that does not know a field rejects it, because the schemas reject unknown keys.
- Nothing checks the rule beyond the constant `apiVersion`. No test proves that a contract written for an earlier state of the format still validates.
- BR-0006 follows from this decision.

## Alternatives
- A new version of the format for each addition: not taken, because the format is an alpha draft and every existing contract stays valid.

## Evidence
- `schemas/contract.schema.yaml`
- `schemas/factory.schema.yaml`
- `schemas/tasks.schema.yaml`
- `internal/contract/contract_test.go::TestParseReadsOnlyAndContextOfACheck`
- `internal/contract/contract_test.go::TestParseReadsAnAction`
- `internal/factory/factory_test.go::TestAStepThatRunsALoopCanNameItsTaskFiles`
