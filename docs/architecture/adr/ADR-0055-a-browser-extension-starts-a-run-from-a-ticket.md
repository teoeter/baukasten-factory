---
id: ADR-0055
title: A browser extension starts a run from a ticket, as a package of its own
status: accepted
date: 2026-12-21
source: user
---
# ADR-0055 A browser extension starts a run from a ticket, as a package of its own

## Context
A requester reads a change request as a ticket in the ticket system, and starts a run somewhere else: in the form of a new pipeline of the forge, at a terminal or in the web UI. Each way means to copy the text of the ticket by hand. The user asked on 2026-12-21 for a Chrome extension that shows a big button on the ticket, starts the run from the ticket, and shows the run on the ticket. The ticket system is Jira, self-hosted, and the forge is GitLab, self-hosted.

ADR-0016 says that the engine and the packages of the factory name no forge, and that the package `gitlab-pipeline` is the only place that knows one. The extension must call the forge and the ticket system.

## Decision
The repository gets a package `extension/` at the root, beside `web/`: a browser extension for Chrome. It is a client outside the factory. It does what a person does by hand: it reads a ticket, and it starts a pipeline on the forge with the request, or sends the request to the web API. The person names one of the two targets in the settings.

- No module of the repository imports the extension, and the extension imports none. It has no Go, and it is no APM package.
- The extension knows the ticket system and the forge: today Jira Data Center and GitLab. `gitlab-pipeline` stays the only package of the factory that knows a forge. The engine, the web API, the web UI and the other packages still name none, and none of them names a ticket system.
- The extension holds no rule of the factory. It shows what the forge, the log of a job and the web API say (as ADR-0034 says for the web UI).
- The extension starts a run only through what exists: the pipelines of the forge with the variable `FACTORY_INTENT` or the input `intent` (UC-0403), and the route `POST /runs` of the web API (UC-0301). It adds no job, no route and no command.

## Consequences
- A requester starts a run with one click on the ticket, and the first line of the request names the ticket, so the commit and the merge request name it too.
- A second place in the repository now names GitLab, and the first one names Jira. A team with another ticket system or another forge writes the parts `src/jira/` or `src/gitlab/` anew. Nothing else in the repository changes.
- The extension follows the forge and the ticket system, not the factory: an upgrade of either can break it without a change in this repository.
- The checks of the repository grow by one package: `make check-extension`.
- The decision of the monorepo design of 2026-12-19, that the GitLab module does not start runs from issues, stands: the pipeline still starts from an input. The extension fills that input from a ticket.

## Alternatives
- A job of the pipeline that reads the ticket. Not taken: the job would need credentials for the ticket system, and the person would still start it by hand.
- A view of the web UI that takes the address of a ticket. Not taken: the web API would have to call the ticket system, and the person asked for the button on the ticket.
- An app of the ticket system (a Jira plugin). Not taken: it must be installed on the server of the ticket system by its administrator, and it could not use the session of the person on the forge.

## Evidence
- `docs/requirements/use-cases/UC-0801-start-a-run-from-a-ticket.md`, `docs/requirements/actors/ticket-system.md`
- `docs/architecture/c4/c3-extension-components.md`
- `extension/AGENTS.md`, `extension/public/manifest.json`
- `extension/src/background/runs.ts` (`start`)
