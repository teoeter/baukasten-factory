---
id: ADR-0035
title: The interface of the web API is HTTP with JSON and server-sent events, written down in one OpenAPI file
status: accepted
date: 2026-12-19
source: design
---
# ADR-0035 The interface of the web API is HTTP with JSON and server-sent events, written down in one OpenAPI file

## Context
The web UI and the web API are built in two languages by two toolchains (ADR-0031, ADR-0033). They need one description of the interface that both are tested against. A run reports through events (ADR-0025), and the map of the UX follows a run without a reload.

## Decision
The web API serves resources as JSON over HTTP below `/api/v1`. The events of one run go to the browser as server-sent events, one message for each event of the runner, with a first message that holds the state of the run. The interface is one file, `api/openapi.yaml`. Each response it names has an example file under `api/testdata/`. The tests of the web API check that each route gives the form of its example, and the tests of the web UI load the same files. The web API writes no types for the web UI: the web UI keeps its own types and the examples keep the two in step.

## Consequences
- A change of the interface starts in `api/openapi.yaml` and its example, before the code of either side.
- Server-sent events need no library in the browser and pass a proxy as plain HTTP. They go one way: every action of a person is a request of its own.
- A run that another program started sends no events to the web API. The web API reads its record and sends a new state when the record changes.
- The web UI needs no generated client. A drift between the two sides shows as a failed test on the side that changed.
- The version is in the path. A change that breaks a client needs `/api/v2`.

## Alternatives
- A WebSocket for the events. Not taken: nothing the browser sends needs the same connection.
- GraphQL. Not taken: the standard library of Go serves JSON over HTTP, and the engine uses the standard library only.
- Types for the web UI generated from the OpenAPI file. Not taken now: it adds a tool to both builds. It can come when the examples no longer keep the two in step.
- Polling for the state of a run. Not taken: the console of a session would lag by the interval.

## Evidence
- `docs/architecture/c4/c4-web-api-resources.md`
- `docs/requirements/use-cases/UC-0702-see-the-factory-and-a-run-as-one-map.md`
- `api/openapi.yaml`, `api/testdata/`
- `api/internal/server/examples_test.go::TestTheServerGivesEachExample`, `api/internal/server/examples_test.go::TestTheOpenAPIFileNamesEveryRouteAndEveryExample`
- `web/src/api/examples.ts`, `web/src/api/client.test.ts`
- `api/internal/server/server_test.go::TestEventsSendTheStateOfTheRunAndThenEachChange`. The messages for the events of the runner are not built: the web API starts no run yet.
