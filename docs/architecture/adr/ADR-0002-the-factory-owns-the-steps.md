---
id: ADR-0002
title: A package declares the steps it extends, and the factory owns the steps
status: accepted
date: 2026-12-16
source: design
---
# ADR-0002 A package declares the steps it extends, and the factory owns the steps

## Context
In an enterprise one team runs the software factory, and many other teams own knowledge that it must apply. They can publish that knowledge as packages of agentic primitives, such as skills. An installed skill is passive, though. The design of the contracts, 2026-12-16, names three ways to make it act at a given point, and rejects all three: the agent chooses to call the skill, which is unreliable; the knowledge stays in context for every step, which is wasteful and still unreliable; or the factory team writes harness code that loads it, which means a factory change for every new package. A package had no way to declare where in the loop it applies. So every feature of a factory was built into that factory.

## Decision
The factory definition names the loops and the steps, and nothing else. Loop and step ids are the addresses that the factory publishes. A package ships a contract whose entries of `extends` name a loop and a step and the components that the package gives to that step. A package extends only the steps that exist. It cannot add, remove or reorder steps or loops. A step can name, under `requires`, the packages it relies on, and each of them must attach a blocking check to its gate.

## Consequences
- A team adds a feature to a factory it does not own by installing a package. The factory and the engine do not change.
- The team that operates the factory keeps the shape of the factory. The other teams control its content.
- A package written for a factory with other step ids gets none of its components applied there. The engine reports such an entry as a warning and skips it.
- A step that a factory relies on names its packages under `requires`, else a missing package leaves a gate that passes with nothing checked.
- BR-0001, BR-0003 and BR-0004 follow from this decision.

## Alternatives
- An agent that chooses to call an installed skill: unreliable.
- Knowledge that stays in the context of every step: wasteful, and still unreliable.
- Harness code in the factory that loads each package at its gate: a factory change for every new package.
- Warp Factories: its scorers belong to the factory and grade finished runs.
- Microsoft ACS: its YAML contracts hook runtime events of the agent, not steps of the SDLC.
- Hooks and lifecycle scripts of APM: they fire in the agent harness or at install time.
- Packages that add, remove or reorder steps or loops: out of scope, so that the shape stays with the team that operates the factory.
- Standard step names, or a map in the factory definition from the addresses of a package to its own: an open question. Today a mismatch is visible, through warnings and `requires`, but not closed.

## Evidence
- `fgc/schemas/factory.schema.yaml`
- `fgc/schemas/contract.schema.yaml`
- `packages/go-factory/factory.yaml`
- `core/gate/resolve.go`
- `core/gate/resolve_test.go::TestUnknownAddressesReportsEntriesThisFactoryCannotApply`
- `core/internal/assembly/assembly_test.go::TestAStepRequiresABlockingCheckOfEachPackageItNames`
