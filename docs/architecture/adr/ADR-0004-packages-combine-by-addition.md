---
id: ADR-0004
title: Packages combine by addition, without overrides
status: accepted
date: 2026-12-16
source: design
---
# ADR-0004 Packages combine by addition, without overrides

## Context
Many packages can extend the same step. Federated means, in the words of the design of the contracts, 2026-12-16, that no central place lists what a step loads or what its gate checks. Both are the union of what every installed contract gives to that step. The design records the decision in its table "Decisions already made": combining packages is additive, and no package overrides or removes the contribution of another.

## Decision
A step gets the union of what the installed packages give it. The engine walks the packages in the order of the lockfile, the entries of `extends` in file order, and the components of an entry in listed order. The order of the lockfile fixes the sequence and nothing else. An id resolves inside the package that names it, so the components of two packages never collide. A component that one package gives to one step twice is kept once: for a check, `block` wins over `warn` and `on_empty: fail` wins over `skip`. There is no priority and no way to remove the entry of another package.

## Consequences
- A team adds a package without knowing the others. Nothing it ships can take away what another package checks.
- A package cannot contribute the skill or the check of another package.
- A factory cannot cap or reorder what a step loads, and cannot turn off one check of a package without removing the package.
- The team that operates a factory cannot change `on_fail`, `on_empty` or the threshold of a judge without forking the package.
- `factory plan` shows every contribution per step, because the installed set is the allow-list.
- BR-0002 and BR-0106 follow from this decision.

## Alternatives
- A precedence between packages: not needed, because extension is additive and the lockfile order only fixes the sequence. Left open: whether a factory needs to cap or reorder what a step loads.
- A per-step allow-list of packages in the factory definition: left open. Today the installed set is the allow-list.
- Operator overrides of `on_fail`, `on_empty` and the threshold of a judge: named as an open question and not answered.

## Evidence
- `internal/step/step_test.go::TestResolveCollectsInPackageThenEntryThenListedOrder`
- `internal/step/step_test.go::TestResolveKeepsAComponentGivenTwiceOnce`
- `internal/gate/resolve_test.go::TestResolveFollowsPackageThenEntryThenListedOrder`
- `internal/gate/resolve_test.go::TestResolveRunsACheckOncePerPackageAndBlockWins`
- `internal/gate/resolve_test.go::TestResolveCarriesOnEmptyAndFailWinsOverSkip`
- `internal/gate/resolve.go`
