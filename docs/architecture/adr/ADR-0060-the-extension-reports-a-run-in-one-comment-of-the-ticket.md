---
id: ADR-0060
title: The extension reports the state of a run in one comment of the ticket
status: accepted
date: 2026-12-21
source: user
---
# ADR-0060 The extension reports the state of a run in one comment of the ticket

## Context
The graph on the ticket shows a run only to a person who has the extension. The people who watch the ticket see nothing. The user asked on 2026-12-21 that the state of a run is reported back to the ticket system and written to the comments of the ticket. A run changes its state about fifteen times: each step starts and passes its gate. The pipeline cannot write to the ticket system: it has no credentials for it. The mission says that a notification only tells (ADR-0044).

## Decision
The extension writes one comment for each run to the ticket of the run, and writes it again in place when the state changed.

- The comment is written when the run starts. It names the state of the run, each phase with its state and a link, the steps of the factory, and the id of the run.
- The service worker writes the comment, with the session of the person on the ticket system, so the comment carries the name of the person (ADR-0056).
- The comment is written again only when a phase or a step changed its state, not on every read.
- The report does not need an open ticket. While a run is at work, an alarm wakes the service worker once a minute. It reads the state of the run and writes the comment. With a ticket open, the panel asks every few seconds, and the same code runs.
- When the ticket system refuses the comment, the run goes on. The panel says why the comment is missing.
- The extension writes nothing else to the ticket system: no status of the ticket, no field and no link (BR-0805). A setting turns the comment off.

## Consequences
- Everyone who reads the ticket sees where the run stands and finds the merge request, without the extension.
- One comment for each run keeps the ticket readable. The ticket system tells the people who watch the ticket about the first comment, and not about each time it is written again.
- The report needs a running browser of the person who started the run, signed in to the forge and to the ticket system. When the browser was closed, the comment is written at its next start. A run whose browser never comes back keeps its last comment.
- The comment only tells. It records no decision and changes nothing in the factory.
- The text of the comment is wiki markup of Jira Data Center. Another ticket system needs another text.

## Alternatives
- A new comment for each change of state. Not taken: about fifteen comments for one run bury the ticket.
- A job of the pipeline that writes the comment. Not taken: the pipeline would need credentials for the ticket system, and each repository would have to hold them. It is the way to go for a report that must not depend on a browser.
- Change the status of the ticket, for example to "in progress". Not taken: the workflow of a ticket differs from project to project, and the user asked for the comments.

## Evidence
- `docs/requirements/use-cases/UC-0804-read-the-state-of-a-run-in-the-comments-of-the-ticket.md`, `docs/requirements/business-rules/BR-0805-the-extension-writes-one-comment-for-each-run.md`
- `extension/src/jira/comment.ts` (`commentOf`, `writeComment`), `extension/src/background/runs.ts` (`refresh`)
- `extension/src/background/main.ts`, the alarm
