---
id: ADR-0006
title: Packages are distributed and locked with APM
status: accepted
date: 2026-12-16
source: design
---
# ADR-0006 Packages are distributed and locked with APM

## Context
The packages of a factory need a way to be published, versioned, installed and pinned. The design of the contracts, 2026-12-16, says in "Prior art" that the pattern builds on enterprise-ready technology instead of new infrastructure: Microsoft APM, the Agent Package Manager, distributes, versions and locks the packages, and the APM policy of an organisation controls which packages a team can install. The README adds that the lockfile makes two installations of the same project give the same factory.

## Decision
A package is an APM package. `apm.yml` names the packages of a workspace, and `apm install` copies them to `apm_modules/` and writes `apm.lock.yaml`. The engine reads only what APM installed. It takes the packages in the order of `dependencies` in the lockfile, finds each one under `apm_modules/<repo_url>`, and loads its `contract.yaml` when it has one. A package without a contract is ignored by the gates. A package directory that is missing is a configuration error that tells the operator to run `apm install`. The contract is found by convention: `apm.yml` of a package needs no extra keys.

## Consequences
- Only an installed package extends a step. The installed set is the allow-list (BR-0003).
- The order of the lockfile is the order in which the engine applies the packages.
- An edit to a package takes effect only after `apm install`, because the engine reads `apm_modules/`.
- `apm install` also copies the skills and instructions to `.claude/`. The engine does not read these copies, and the agent of a step does not see them (see ADR-0028).
- `apm.lock.yaml` hashes deployed files, and a root `contract.yaml` is not one of them. The design names this as a risk: a changed contract in `apm_modules/` would not be detected. The engine does not check it either.
- The layout of `apm_modules/` was verified on APM 0.27.0 with local packages only.

## Alternatives
- New infrastructure to distribute and lock packages: not taken. APM is enterprise-ready technology, and its policy already controls which packages a team can install.

## Evidence
- `core/internal/apm/apm.go`
- `core/internal/apm/apm_test.go::TestDiscoverReturnsContractPackagesInLockfileOrder`
- `core/internal/apm/apm_test.go::TestDiscoverErrors`
- `apm.yml`
- `apm.lock.yaml`
