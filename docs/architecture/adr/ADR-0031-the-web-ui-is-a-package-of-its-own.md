---
id: ADR-0031
title: The web UI is a package of its own that no Go module depends on
status: accepted
date: 2026-12-19
source: user
---
# ADR-0031 The web UI is a package of its own that no Go module depends on

## Context
The user said on 2026-12-19 that a web UI in React will come to the monorepo. It needs an interface to the engine that does not exist yet. The user chose to start with a scaffold only, and to give the interface its own spec.

## Decision
The web UI is the package `web/`: React and TypeScript, built with Vite and tested with Vitest, with npm and its own lock file. No Go module imports it or builds it, and the engine does not serve it. Until the interface to the engine has a use case and a decision record, the web UI shows a page that says what it will be.

## Consequences
- A change to the engine needs no Node. A change to the web UI needs no Go.
- `make check` checks the web UI only when its dependencies are installed. The CI installs them.
- The web UI will read the engine through an interface that a later decision names. Until then it shows no data of a run.

## Alternatives
- A web UI that reads runs through a new command `factory serve`. Not taken now: the user chose the scaffold, so that the interface gets its own spec.
- A JavaScript workspace at the root. Not taken: there is one JavaScript package.

## Evidence
- `web/package.json`
- `web/AGENTS.md`
- `web/src/App.test.tsx`
