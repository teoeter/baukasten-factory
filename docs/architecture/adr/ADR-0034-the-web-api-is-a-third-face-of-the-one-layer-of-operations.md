---
id: ADR-0034
title: The web API is a third face of the one layer of operations
status: accepted
date: 2026-12-19
source: user
---
# ADR-0034 The web API is a third face of the one layer of operations

## Context
ADR-0017 gave the commands and the workbench one layer of operations, `core/ops`, so that a person and a pipeline can do the same things. Article 11 of the constitution names these two faces. The web UI adds actions that no command has today: to stop a run after its current step, to give a failed step new attempts, to read the console of a session, to write the limits. The user decided on 2026-12-19 that each such change of the engine gets a command too.

## Decision
The web API is a third face of `core/ops`, beside the commands and the workbench. Every action of the web API on the factory or on a run is one operation of `core/ops`, and a command of `factory` runs the same operation. An action is first an operation with a test, then a command, then a route. The web API holds no rule of the factory: it turns a request into a call of an operation and an event of the runner into a message for the browser. Article 11 of the constitution now names the three faces.

## Consequences
- A test without a browser reaches everything the web UI can do.
- A pipeline can do what a person does in the web UI, for example stop a run after its step.
- The web UI cannot get ahead of the engine: a screen whose operation does not exist stays `planned`.
- What is not about the factory or a run needs no command: the name of the person, the notifications, what a person read or put aside, and the list of the marketplaces of the package manager.

## Alternatives
- Let the web API write the record of a run itself where an operation is missing. Not taken: only the engine records a run (Article 8).
- Keep new actions in `api/` until a second face needs them. Not taken: the rule of ADR-0017 would hold for two faces of three.

## Evidence
- `CONSTITUTION.md`, Article 11
- `docs/requirements/business-rules/BR-0701-the-web-api-offers-no-action-that-a-command-does-not-have.md`
- `api/internal/view/factory.go`, `api/internal/view/run.go`: every answer is built from `core/ops` and the public types of `core`.
- No route changes the factory or a run yet. The use cases of the actions are `planned`.
