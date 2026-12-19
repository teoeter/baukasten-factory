---
id: ADR-0008
title: A validator is a program that speaks a JSON protocol
status: accepted
date: 2026-12-16
source: design
---
# ADR-0008 A validator is a program that speaks a JSON protocol

## Context
The checks of a package must run inside a factory that does not know the package. The design of the contracts, 2026-12-16, defines in "Validator protocol" a deterministic check as a command of the package. It says that any language works, and that the examples use Go so that the project needs no second toolchain. A package with Go validators carries its own `go.mod` with the standard library only, which keeps the validators runnable from `apm_modules/` and out of `go build ./...` of the engine.

## Decision
A validator is the command in `run.exec` of its component. The engine runs it with the package directory as the working directory. It writes one JSON request on stdin: the check, the package, the loop, the step, the workspace and the paths of the artifacts, relative to the workspace. Optional keys say what the gate knows of the change: the request, the base commit, the changed files, the run, and the task when the gate runs inside one. The validator answers with one JSON object on stdout, `pass` and a list of findings, each with a message and optionally an artifact, a line and a rule. A run that exits non-zero, runs past its timeout (60 seconds by default) or prints invalid JSON is a failed check with the status `error`. An action speaks the same protocol and answers with `ok` in place of `pass` (see ADR-0020).

## Consequences
- A package author can write a validator in any language. The packages of this repository write them in Go with the standard library only.
- Each package that ships Go code keeps its own copy of the protocol in its `internal/protocol`, and adds a new key of the request when it needs it.
- Stderr is captured and shown when a check errors.
- A validator is code of a package that runs on the machine. `factory plan` shows every command before anything runs.
- BR-0104 follows from this decision.

## Alternatives
- Built-in declarative validators: out of scope. `run` is an object so that other kinds can be added beside `exec`.

## Evidence
- `internal/check/validator.go`
- `internal/check/check.go`
- `packages/go-tdd/internal/protocol/protocol.go`
- `internal/check/validator_test.go::TestValidatorGetsTheRequestOnStdinAndRunsInThePackageDirectory`
- `internal/check/validator_test.go::TestTheValidatorIsSentWhatTheGateKnowsAboutTheChange`
- `internal/check/validator_test.go::TestValidatorFailsClosed`
