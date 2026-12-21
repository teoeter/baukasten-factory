---
id: ADR-0032
title: The web UI is checked in a browser with the Playwright CLI while it is built
status: accepted
date: 2026-12-19
source: user
---
# ADR-0032 The web UI is checked in a browser with the Playwright CLI while it is built

## Context
The user said on 2026-12-19 that the agent that builds the web UI needs a loop to test its work in a browser. Vitest renders a component in jsdom. It does not show the page that Vite serves: the layout, the console and how a person clicks through it.

## Decision
`@playwright/cli` is a dev dependency of `web/`, pinned to one version in `package-lock.json`. The skill `playwright-cli` of `microsoft/playwright-cli` comes through APM from the `apm.yml` at the root, pinned to a commit. While it changes the web UI, the agent serves the page with `npm run dev` and opens, reads and clicks it with `npx playwright-cli` from `web/`. The agent checks two things. First, that the change works: the snapshot shows it, the clicks do what the use case says, and the console has no error. Second, that the design follows the UX specification in `docs/architecture/ux/`: the agent takes a screenshot of the built page and of the same screen in the specification at the same window size, compares them, and fixes or names each difference. The loop is for the person or the agent that builds the web UI. `npm run check` and the CI do not run it.

## Consequences
- The agent sees the page as a person does, through a snapshot of the page, the console and screenshots, without loading a large tool schema.
- A difference from the UX specification shows before the merge request, not in the review.
- Every person and agent uses the same version of the CLI, from the lock file.
- The browser comes from the cache of Playwright in the home folder, outside the repository. A machine without it needs `npx playwright install chromium` once.
- The CLI writes snapshots, logs and screenshots to `web/.playwright-cli/`. Git ignores this folder.
- No Go module and no step of the factory uses the CLI. The checks of the web UI stay typecheck, Vitest and build.

## Alternatives
- The Playwright MCP server. Not taken: it puts its tool schema and the full page tree into the context of the agent, and the CLI keeps them in files.
- A suite of end to end tests with `@playwright/test` in `npm run check`. Not taken now: the scaffold has one page that shows no data. It can come with the interface to the engine.
- A global install only. Not taken: the version would differ between machines, and the lock file would not name it.

## Evidence
- `web/package.json`
- `web/AGENTS.md`
- `apm.yml`
