---
id: ADR-0026
title: The factory definition ships in a package, and a workspace can replace it
status: accepted
date: 2026-12-17
source: inferred
---
# ADR-0026 The factory definition ships in a package, and a workspace can replace it

## Context
The design of the contracts, 2026-12-16, puts `factory.yaml` at the root of the project. The first commit of the engine in this repository, on 2026-12-17, already ships the factory definition in a package of its own, `go-factory`, and the plan of the light factory, 2026-12-18, says in its global constraints that only `packages/go-factory/factory.yaml` changes the shape. The reason for shipping the factory as a package is not recorded.

## Decision
A factory is a package with a `factory.yaml` at its root, installed with APM like every other package. The package `go-factory` ships the loops and steps of the example factory and its runner settings, and has no contract. The engine takes the factory definition of the workspace when there is one, and else the one that an installed package ships. A workspace with its own `factory.yaml` uses it, and `factory validate` warns that the factory package is not used. No definition, or more than one installed package that ships one without a choice, is a configuration error. `--factory` names another file. The runner settings follow the same rule: a `runner.yaml` in the workspace replaces the one of the factory package (see ADR-0012).

## Consequences
- An operator changes the factory by installing another factory package in place of `go-factory`, and the lockfile pins its version like any other package.
- A project can change the factory for itself alone with a `factory.yaml` of its own.
- The repository and the example workspace have no `factory.yaml` of their own.
- The factory definition stays the only place that names loops and steps (BR-0001).

## Alternatives
None recorded.

## Evidence
- `packages/go-factory/factory.yaml`
- `packages/go-factory/apm.yml`
- `core/internal/assembly/assembly.go`
- `core/internal/assembly/assembly_test.go::TestAnInstalledPackageShipsTheFactory`
- `core/internal/assembly/assembly_test.go::TestTheWorkspaceFactoryWinsOverAPackageAndSaysSo`
- `core/internal/assembly/assembly_test.go::TestLoadFailsWithoutAFactoryAndWithMoreThanOne`
- `cli/internal/cli/produce_test.go::TestTheFactoryComesFromAnInstalledPackage`
