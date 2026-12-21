---
id: ADR-0033
title: The web UI reaches the engine through a web API that is a module of its own
status: accepted
date: 2026-12-19
source: user
---
# ADR-0033 The web UI reaches the engine through a web API that is a module of its own

## Context
ADR-0031 made the web UI a package of its own and left its interface to the engine open, as item O-03. The UX specification now shows what the web UI must do: show a run live, record decisions, change the packages and tell people. The user said on 2026-12-19 that the API for the web UI must not be mixed with the core of the factory, and chose a module of its own that calls the engine in the same process.

## Decision
The interface is the web API: the Go module `api/` with its own program, `factory-api`. It imports `core` and `fgc`, as `cli/` does, and nothing imports it. The web UI talks only to the web API. The modules `core/` and `fgc/` get no HTTP, no person, no notification and no word about the web UI. What only a browser needs lives in `api/`: the routes, the name of the person, the notifications and the calls of the package manager.

## Consequences
- The dependency rule grows by one line: `api` imports `core` and `fgc`, and nothing imports `api`.
- A person who only uses the terminal or the pipeline installs no web server. The program `factory` does not grow.
- The web API can use only what `core` makes public. It cannot import `core/internal/`. A need of the web UI that the engine does not serve yet becomes an operation of `core/ops`: ADR-0034.
- There are two programs to build and to keep at the same version: `factory` and `factory-api`. Both come from the same commit of the monorepo.
- ADR-0031 stays: no Go module imports or builds `web/`. The web API can serve the built files of the web UI from a folder that the operator names, and it does not embed them.

## Alternatives
- The web API starts the program `factory` with `--json` and reads the run store, and imports no module of the engine. Not taken: the console of a live session would be limited to what the commands print, and every new action would need a flag first.
- A command `factory serve` in `cli/`. Not taken: the terminal program would carry the web server, and the user wants the API apart.
- Files that the engine writes for the page, without a server. Not taken: the web UI must record decisions and start runs, and a page cannot write to the workspace.

## Evidence
- `docs/architecture/ux/README.md`
- `docs/requirements/use-cases/UC-0701-open-the-web-ui-as-a-named-person.md`
- `docs/architecture/c4/c3-web-api-components.md`
- `api/go.mod`: the module imports `core` and `fgc`, and nothing imports it.
- `api/cmd/factory-api/main.go`
