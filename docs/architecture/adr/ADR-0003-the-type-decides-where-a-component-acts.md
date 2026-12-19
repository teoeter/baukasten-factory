---
id: ADR-0003
title: The type of a component decides where it acts
status: accepted
date: 2026-12-16
source: design
---
# ADR-0003 The type of a component decides where it acts

## Context
A package extends a step at both ends: guidance goes into the work of the step, and checks go to its gate. The design of the contracts, 2026-12-16, first had separate lists for the two ends (`checks` and `hooks`, with `provides`). On the same day it was reshaped to `components` and `extends`, with `with`. A contract defines each component once, with a type, and an entry of `extends` names the components it gives to one step. The design records the rule in its table "Decisions already made": where a component acts is decided by its type, not by the entry that names it, and one entry may mix both kinds.

## Decision
Each component of a contract has a `type`. The type alone decides where it acts:

- A `skill` or an `instruction` is guidance. It goes into the brief of the step and so into the context of the agent that does the work.
- An `action` is deterministic work of the step. It runs after the agent and before the gate (see ADR-0020).
- A `validator`, a `judge` or an `approval` is a check. It runs at the gate of the step (see ADR-0007 and ADR-0014).

One entry of `extends` may name components of every type. The brief of a step takes the guidance and the actions of the entry, and the gate takes its checks.

## Consequences
- A package author writes one entry for one step and does not split guidance from checks.
- A step that runs a loop has no work of its own. Guidance and actions addressed to it are skipped with a warning, and its checks still run at its gate.
- A step whose brief has no guidance starts no agent (BR-0005).
- The order of the checks at a gate follows from their types (BR-0102).
- The schema forbids the fields of one type on a component of another type, such as `run` on a skill.

## Alternatives
- Separate lists for the two ends of a step (`checks` and `hooks`, with `provides`): the first shape of the contract, replaced on 2026-12-16 by `components` and `extends`. The design gives no reason for the change.

## Evidence
- `schemas/contract.schema.yaml`
- `internal/contract/contract.go`
- `internal/step/step_test.go::TestResolveLeavesChecksOutOfTheBrief`
- `internal/gate/resolve_test.go::TestResolveTakesOnlyTheChecksOfAnEntryThatMixesComponents`
- `internal/step/step_test.go::TestResolveGivesNothingToAStepThatRunsALoop`
- `internal/step/step_test.go::TestAStepThatRunsALoopGetsNoActionsAndAWarning`
- `internal/contract/contract_test.go::TestParseRejectsComponentsWithFieldsOfAnotherType`
