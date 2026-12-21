---
id: ADR-0037
title: The web API serves one workspace and keeps its own state outside the run store
status: superseded by ADR-0066
date: 2026-12-19
source: design
---
# ADR-0037 The web API serves one workspace and keeps its own state outside the run store

## Context
A call of `factory` works in one workspace. The web UI shows the runs of a factory, its packages and its costs, which are all of one workspace. The web API also has state that is not part of a run: which notification a person read, what a person put aside, which notification was sent to a channel. The run store under `.factory/` belongs to the engine and is a protected path.

## Decision
One process of the web API serves one workspace, which the operator names when starting it. The web API writes nothing below `.factory/`: only the engine does, through its operations. State that belongs to a person or to the sending of notifications is kept in a data folder of the web API outside the workspace. Settings that a team shares, the rules of the notifications, are one file of the workspace under version control, as the runner settings are (Article 3).

## Consequences
- A second workspace needs a second process and a second address.
- Losing the data folder loses what was read and put aside. It loses no run and no decision.
- The rules file is a file of the workspace, so the operator must list it among the protected paths of the runner settings to keep an agent from changing it.
- A file that the web UI writes into the workspace is an uncommitted change. ADR-0048 says who commits it: the operation of the engine that wrote it.

## Alternatives
- State of the web API below `.factory/`. Not taken: the engine would share its store with a second writer.
- One web API for many workspaces. Not taken now: no use case asks for it, and each workspace has its own packages and limits.
- A database. Not taken: the engine keeps files (ADR-0013), and the state is small.

## Evidence
- `docs/architecture/c4/c2-containers.md`
- `docs/architecture/adr/ADR-0048-the-factory-commits-a-settings-file-that-a-person-saved-through-it.md`
- `api/cmd/factory-api/main.go`: one flag `--workspace`.
- The web API writes no file yet. The data folder and the rules file are not built: their use cases are `planned`.
