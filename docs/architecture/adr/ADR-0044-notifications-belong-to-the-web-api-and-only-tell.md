---
id: ADR-0044
title: Notifications belong to the web API, and a notification only tells
status: accepted
date: 2026-12-19
source: user
---
# ADR-0044 Notifications belong to the web API, and a notification only tells

## Context
The UX specification tells people when a run waits for them: in the web UI, by push to a phone, by email and in a chat channel, with rules, reminders and quiet hours. The engine has no features of its own (Article 2) and names no outside system (ADR-0016). Sending a message needs an address or a secret and a network. The user chose on 2026-12-19 to build the web UI first, then one outgoing webhook for a chat channel, and email and push last.

## Decision
Notifications are part of the web API, not of the engine. The web API makes a notification from an event of a run or from a change of a record, keeps it, and then asks the channels of its rule. The web UI is always a channel. A chat channel is one HTTP request to an address that the operator gives. A message carries the question and a link to the web UI. Nothing in a message, and no reply to it, records a decision: only a person who is signed in decides, in the web UI. The rules are a file of the workspace (ADR-0037). Email and push are specified and come after the chat channel.

## Consequences
- The engine and the pipeline stay as they are. A factory without the web API tells nobody, as today.
- A run of a terminal or of a pipeline is noticed when its record changes, not at the moment of the event.
- The address of a chat channel is a secret of the operator. It is given to the program when it starts and is not written to the rules file.
- Email needs a mail server, and push needs keys and a service worker in the web UI. Both are settings of the operator and are not built yet.
- A reminder needs the web API to run. While it is down, nothing is sent, and the inbox shows what waits when it is up again.

## Alternatives
- Notifications as a package with an action. Not taken: an action runs at a step, and a run that waits or failed runs no step.
- The engine sends the messages. Not taken: Article 2, and the engine would hold addresses and secrets.
- The operator wires the messages outside the factory. Not taken: the user wants the inbox and one webhook from the factory.

## Evidence
- `docs/requirements/use-cases/UC-0703-be-told-what-needs-a-person.md`
- `docs/requirements/use-cases/UC-0704-set-who-is-told-and-how.md`
- `docs/requirements/business-rules/BR-0704-a-notification-only-tells.md`
- `api/internal/notify`, `api/internal/store`: built in phase 6. ADR-0051, ADR-0052 and ADR-0053 say how.
