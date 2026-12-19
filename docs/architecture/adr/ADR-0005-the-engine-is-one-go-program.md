---
id: ADR-0005
title: The engine is one Go program
status: superseded by ADR-0029
date: 2026-12-16
source: inferred
---
# ADR-0005 The engine is one Go program

## Context
The design of the contracts, 2026-12-16, lists "Engine language: Go" in its table "Decisions already made", without a reason. The design of the runner, 2026-12-16, puts the runner into "new commands of the `factory` binary, in new packages", also without a reason. The reason for Go and for one program is not recorded.

## Decision
The engine is one Go module, `github.com/teoeter/baukasten-factory`, built into one program, `factory`, from `cli/cmd/factory`. Every part of the engine is a package under `internal/`: the assembly of the factory, the gates, the runner, the record of a run, the commands and the workbench. `factory` without a command opens the workbench at a terminal, and every other function is a command of the same program. The validators and actions of a package are not part of this module. Each package that ships Go code is a Go module of its own.

## Consequences
- An operator builds and installs one file, with `go build -o bin/factory ./cli/cmd/factory`.
- The validators of the packages are Go programs too, so the project needs no second toolchain. The design of the contracts gives this reason for writing the example validators in Go.
- A package keeps its Go code in a module of its own, so the validators run from `apm_modules/` and stay out of `go build ./...` of the engine. Each such package keeps its own copy of the protocol (see ADR-0008).
- The live view and the workbench bring Bubble Tea and Lip Gloss into the module. The design of the live view, 2026-12-17, names this as a risk and keeps them out of the runner, so that the view can be replaced.

## Alternatives
None recorded.

## Evidence
- `go.mod`
- `cli/cmd/factory/main.go`
- `cli/internal/cli/cli.go`
- `packages/go-tdd/go.mod`
- `cli/internal/cli/cli_test.go::TestTheWorkbenchOpensOnlyForAPersonAtATerminal`
