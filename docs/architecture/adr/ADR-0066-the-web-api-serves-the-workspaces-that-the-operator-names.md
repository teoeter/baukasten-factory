---
id: ADR-0066
title: The web API serves the workspaces that the operator names
status: accepted
date: 2026-12-21
source: design
---
# ADR-0066 The web API serves the workspaces that the operator names

## Context
ADR-0037 gives each workspace a process of the web API and an address of its own. A person who has runs in several repositories then has several browser tabs, several inboxes and several bells. ADR-0037 left one web API for many workspaces out because no use case asked for it. ADR-0063 does: several runs at once, in several repositories or worktrees, seen from one place.

## Decision
One process of the web API serves the workspaces that the operator names when starting it, one or more. Each is a home workspace. The web API serves the run workspaces of a home workspace with it, and no other folder.

- Each home workspace has an id: the name of its folder and a short hash of its path.
- Every resource is below the id of its home workspace. The same paths without an id mean the first workspace that the operator named, so a web API that serves one workspace answers as before.
- A new resource lists the workspaces: the id, the name, the runs at work and the limit of the runs at once.
- A run of a run workspace is listed with the runs of its home workspace and is reached by its id there. The answer says that the run has a run workspace.
- A request to start a run can ask for a run workspace. A new action removes the run workspace of a run. Both are operations of the engine that a command runs too (ADR-0034).
- The state that the web API keeps outside the run store stays as ADR-0037 says, with one data folder for each home workspace. The rules of the notifications are those of the home workspace.
- The person is the same for every workspace: ADR-0036.

This decision supersedes ADR-0037. The second half of ADR-0037 is kept in it unchanged: the web API writes nothing below the run store, and keeps its own state outside the workspace.

## Consequences
- One address shows the runs of every repository that the operator named, and the web UI moves between them.
- The browser extension and every address that a person kept still work, because a path without an id means the first workspace.
- A workspace that the operator did not name is not served, however the request names it: BR-0709.
- The web API holds one manager of runs for each home workspace, and that manager knows the runs at work of each run workspace.
- The chat channel is one for the process. A message names the workspace of its run.
- The OpenAPI file gains the list of workspaces and a parameter for the id.

## Alternatives
- A process for each workspace, as ADR-0037 says, and a page of links. Not taken: each process has its own inbox, and a person would have to watch them all.
- The web API finds the repositories below a folder by itself. Not taken: the operator decides what is served, and a folder can hold repositories that have no factory.
- Add a workspace while the program runs, from the web UI. Not taken now: it would let a person of the web UI point the program at any folder of the machine.
- A run workspace as a workspace of its own in the list. Not taken: a person thinks of the runs of a repository, and the run workspace goes when the run is done.

## Evidence
- The user left this decision to the design on 2026-12-21, with the words "you decide continue".
- UC-0707 and BR-0709. The web UI does not show the choice of a workspace yet.
- `api/cmd/factory-api/main.go`: the flag `--workspace` is given once for each workspace, and each has a data folder of its own.
- `docs/architecture/adr/ADR-0037-the-web-api-serves-one-workspace-and-keeps-its-own-state-outside-the-run-store.md`
- `api/internal/server/workspaces.go`
- `api/internal/server/workspaces_test.go::TestTheWorkspacesThatTheOperatorNamedAreListed`
- `api/internal/server/workspaces_test.go::TestAWorkspaceThatIsNotServedIsNotFound`
- `api/cmd/factory-api/main_test.go::TestTheProgramServesEachWorkspaceThatIsNamed`
