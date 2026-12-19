---
id: ADR-0023
title: Containment belongs to the environment of the operator
status: accepted
date: 2026-12-18
source: user
---
# ADR-0023 Containment belongs to the environment of the operator

## Context
Agents and validators run commands on the machine. A step whose tools include a shell can run any command its allow-list matches, and `go test` runs code that an agent wrote. The design of the runner, 2026-12-16, names this as a known risk and leaves the isolation of a run in a git worktree or a container out of scope. The plan of the light factory, 2026-12-18, records in its global constraints that the user declined container and sandbox work on that day, and leaves out containers, sandboxes and egress rules for that reason.

## Decision
The factory contains no container, sandbox or network rule. The runner works in the workspace it is given, with the rights of the user who runs it. What the engine does protects the gate, not the machine: the protected paths (see ADR-0011), the allow-list of tools of each step, and the tools that the runner settings deny to every agent. Isolation is a matter of the environment in which an operator runs the factory.

## Consequences
- An operator who runs requests that are not trusted runs the factory in a container or a virtual machine. The README says so in its note on security.
- A package author ships code that runs on the machine of every factory that installs it. Install only packages you trust.
- The runner settings of `go-factory` deny the commands that install programs or change the Go settings of the user, because these are outside the workspace.

## Alternatives
- Containers, sandboxes and egress rules in the factory: declined by the user on 2026-12-18.
- Isolation of a run in a git worktree or a container: out of scope of the design of the runner, which gives no reason.

## Evidence
- `README.md`
- `packages/go-factory/runner.yaml`
- `core/internal/runcfg/runcfg.go`
- `core/internal/guard/guard.go`
