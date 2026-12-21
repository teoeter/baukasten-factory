---
id: ADR-0049
title: The web API saves an intent and starts its run in one request
status: accepted
date: 2026-12-20
source: user
---
# ADR-0049 The web API saves an intent and starts its run in one request

## Context
A run that starts from an intent took two requests: `POST /intents` saves the intent, and `POST /runs` starts the run from the file. The web UI sent both. A program that calls the web API had to send both too, and to handle what lies between them. When the start is refused after the intent was saved, the intent stays. A second try saves it again, in a second folder. The user asked on 2026-12-20 for one request that does both.

## Decision
`POST /runs` takes a third form of the request: `new_intent`, the intent taken apart, as `POST /intents` takes it. A request gives one of `intent`, `request` and `new_intent`.

With `new_intent`, the web API first checks everything that can refuse the run: the factory and the settings of the run, the step to start at and the step to stop after, the rules of an intent, the changes of the workspace that are not committed, and a run at work. Only then it saves the intent below the folder of the intents and starts the run from that file. The answer is the id of the run, and the record of the run names the file.

The package `api/internal/runs` does this with two operations of the engine in turn: `SaveIntent`, then `StartIntent`. The workbench runs the same two in the same order when a person goes on from the review of an intent to the start of a run (UC-0201, flow 6b). So the web API has no action that a command does not have (BR-0701).

`POST /intents` stays: it saves an intent without a run.

## Consequences
- A program starts a run from an intent with one request, and needs no path of a file.
- A request that is refused saves nothing, so a second try leaves no second folder.
- The web API looks for changes that are not committed before the save, and the engine looks again when it records the run. The file of the intent is no such change: it belongs to the run.
- When the host fails between the save and the record of the run, the intent stays without a run. A person starts a run from the file, or removes it.
- The sheet `Start a run` of the web UI sends this one request for an intent. When the web API refuses the start, the sheet has saved nothing.

## Alternatives
- Let `intent` take the path of a file or the intent itself. Not taken: one field with two forms is harder to describe in `api/openapi.yaml` and to check.
- Save first, and remove the file when the start is refused. Not taken: the web API would remove a file of the folder that the person owns.
- One operation in `core/ops` that saves and starts. Not taken: no command needs it, and the workbench asks the person between the two.

## Evidence
- `docs/requirements/use-cases/UC-0301-produce-a-change-from-a-request.md`, flows 1h and 1i
- `api/openapi.yaml` (`startRun`)
- `api/internal/runs/runs.go` (`Manager.Start`), `api/internal/intents/intents.go` (`Text`)
- `web/src/live/StartSheet.tsx`, `web/src/live/StartSheet.test.tsx::an intent that meets the rules starts a run with one request`
- `api/internal/server/intents_test.go::TestOneRequestSavesAnIntentAndStartsARunFromIt`, `api/internal/server/intents_test.go::TestAnIntentIsNotSavedWhenItsRunDoesNotStart`
