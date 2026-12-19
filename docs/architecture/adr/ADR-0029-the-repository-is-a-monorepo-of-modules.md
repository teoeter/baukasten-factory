---
id: ADR-0029
title: The repository is a monorepo of packages, and the engine is three Go modules
status: accepted
date: 2026-12-19
source: user
---
# ADR-0029 The repository is a monorepo of packages, and the engine is three Go modules

## Context
The engine was one Go module with every package under `internal/` (ADR-0005). The format, the engine and the terminal program could import each other in any direction, and the core of the engine carried Bubble Tea and Cobra. A web UI is to come, and the user asked on 2026-12-19 for a monorepo: the factory core one package, the Federated Gate Contracts another, the workbench and the commands a third, the examples a package of their own, and an agentic SDLC layout. The user chose a Go workspace of modules over one module with folders, and moved the workspace at the root into the examples.

## Decision
The repository is a monorepo. Each top directory is one package with one purpose, its own instructions for agents in an `AGENTS.md`, and its own checks:

- `fgc/`, the Go module `github.com/teoeter/baukasten-factory/fgc`: the format `fgc/v1alpha1`. Its schemas and the packages that load a contract and a factory definition. It imports no other module of the repository.
- `core/`, the module `.../core`: the engine without a terminal. It imports `fgc`. A package that `cli` or `evals` imports is public. Every other package is under `core/internal/`.
- `cli/`, the module `.../cli`: the program `factory`, built from `cli/cmd/factory`, with the commands, the workbench and the live view under `cli/internal/`. It imports `core` and `fgc`. Nothing imports it.
- `web/`: the web UI (ADR-0031).
- `packages/`: the APM packages, as before.
- `examples/`: workspaces that install the packages, each with its own `apm.yml`.
- `evals/` and `docs/`: a Go module each.

The modules find each other with a `replace` in each `go.mod`. The repository commits no `go.work`: Go looks for it in every parent directory, so it would take over the Go modules of the packages, of the examples and of the copies under `apm_modules/`, which it does not list. One program stays: `factory`. The settings of the runner are not part of the format (ADR-0012), so their schema moves to `core`.

## Consequences
- The compiler holds the direction `fgc` to `core` to `cli`. `core/go.mod` and `fgc/go.mod` name no module of Charm and not Cobra.
- An agent that works in one package reads the root `AGENTS.md` and the `AGENTS.md` of that package.
- `go install github.com/teoeter/baukasten-factory/cmd/factory@<version>` no longer works, because a module with a `replace` cannot be installed that way. The engine is built from a clone: `go build -o bin/factory ./cli/cmd/factory` in the clone. The jobs of the pipeline clone the repository anyway.
- `go test ./...` at the root no longer tests everything. `make check` does.
- The validators and actions of a package stay out of the engine, each package a Go module of its own, as ADR-0005 said.

## Alternatives
- One module with the folders `fgc/`, `core/` and `cli/`, and a test that fails on a forbidden import. Simpler to install with `go install`. Not taken: the user chose modules, so that the compiler holds the boundary and the core carries no terminal library.
- A committed `go.work`. Not taken, for the reason in the decision.

## Evidence
- `fgc/go.mod`
- `core/go.mod`
- `cli/go.mod`
- `cli/cmd/factory/main.go`
- `Makefile`
- `AGENTS.md`
- `docs/docs_test.go::TestEveryPackageOfTheMapHasInstructionsForAgents`
