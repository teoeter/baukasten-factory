---
id: ADR-0058
title: The extension reaches the web API as a program of the person
status: accepted
date: 2026-12-21
source: design
---
# ADR-0058 The extension reaches the web API as a program of the person

## Context
The second target of the extension is the web API: it sends the request of a ticket to `POST /runs` and reads the run from `GET /runs/{id}`. The web API refuses a request that changes something when the browser says that another site sent it (ADR-0047, BR-0708). The same record lets a request through that no browser page sent: a program on the machine of the person already acts as the person. The question was which of the two a request of the extension is.

## Decision
A request of the extension is a request of a program of the person, and the web API lets it through as it is. The web API does not change.

The person installed the extension, named the address of the web API in its settings and allowed that address in the browser. The browser marks a request that the service worker of such an extension sends as sent by no site: the header `Sec-Fetch-Site` has the value `none`. The guard of the web API lets such a request through, as it lets through a request of a command line program. The page of another site cannot send such a request: the browser marks its requests as `cross-site`.

Checked on 2026-12-21 in Chromium 160: the service worker of the extension sent `POST /api/v1/intents/check` to a web API on the local machine. The request carried `Sec-Fetch-Site: none` and `Origin: chrome-extension://<id>`, and the web API answered 200.

The web API names the person as for every request: on the local machine the user of version control, and behind a sign-in proxy the header of the proxy, which gets the session cookie that the browser adds (ADR-0036).

## Consequences
- The web API needs no flag and no list of extensions it trusts.
- Any extension that the person gave access to the address of the web API can act as the person there. That is what the access means in the browser, and it holds for every site the person allows an extension.
- The protection rests on the browser marking the request. A test of the web API holds the headers that Chromium sent, so a change of the guard that would refuse them shows.
- The extension starts a run with `request`, the ticket as text. It saves no intent and asks no analyst model.

## Alternatives
- A flag of the web API that names the extensions it trusts, by their id. Not taken: the request passes without it, and the id of an extension that is loaded unpacked differs on each machine.
- A token that the web API prints and the person pastes into the settings. Not taken: the web API would keep a secret, which ADR-0047 avoided, and the extension would keep one too (ADR-0056).

## Evidence
- `api/internal/server/control_test.go::TestARequestOfAnExtensionThatThePersonAllowedIsLetThrough`
- `api/internal/server/server.go` (`Server.guard`)
- `extension/src/factory/api.ts` (`startRun`, `readRun`)
- `docs/requirements/use-cases/UC-0801-start-a-run-from-a-ticket.md`, flow 6c
