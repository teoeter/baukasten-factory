---
id: ADR-0047
title: The web API answers only its own page
status: accepted
date: 2026-12-20
source: design
---
# ADR-0047 The web API answers only its own page

## Context
On the local machine the web API takes the person from the settings of version control, for every request that reaches its address (ADR-0036). A browser sends a request to that address for any page that asks it to, also for a page of another site that the person has open. Such a page could start or stop a run under the name of the person. Behind a sign-in proxy the same holds: the browser adds what signs the person in to a request that another site sent. A site can also point a name of its own at the local machine, and then the browser lets it read the answers. Open item O-44 asked for a rule before the first route that changes a run.

## Decision
The web API checks two things, with the standard library of Go.

- A request that changes something must come from the page that the web API serves. The web API refuses it when the browser says that another site sent it: the header `Sec-Fetch-Site`, and where a browser does not send it, the header `Origin` compared with the host of the request. A request without these headers is not from a browser and is let through: a program on the machine of the person already acts as the person.
- When no header of a sign-in proxy is named, every request must name a host of the local machine: `localhost`, `127.0.0.1` or `::1`. The web API refuses any other host.

A refused request gets the status 403 with the kind `forbidden`. The web API sends no header that would let another site read an answer.

The user accepted this rule on 2026-12-20, as the recommendation of open item O-44.

## Consequences
- A page of another site can neither change a run nor read the factory through the browser of the person.
- The web UI needs no token and keeps no secret. The check costs one comparison for each request.
- The dev server of the web UI passes the host of the page on to the web API, so the check holds there too.
- Behind a sign-in proxy the host is the name that the operator gave. The web API does not check it: the proxy decides which names reach it.
- A browser that sends neither header, which no current browser is, would not be protected.

## Alternatives
- A value that only the web UI knows, sent with each request that changes something. Not taken: the web API would hold state for each browser, and the check of where a request comes from gives the same protection.
- Ask for a content type that a page of another site cannot send without asking first. Not taken alone: it rests on a detail of the browser, and it does not stop a site that points its own name at the local machine.
- No rule, because the web API listens on the local machine only. Not taken: the browser is on the local machine too.

## Evidence
- `docs/requirements/business-rules/BR-0708-the-web-api-refuses-a-request-of-another-site.md`
- `api/internal/server/server.go` (`Server.guard`, `localHost`)
- `api/internal/server/control_test.go::TestARequestThatAnotherSiteSentIsRefused`, `api/internal/server/control_test.go::TestOnTheLocalMachineARequestMustNameTheLocalMachine`
- Open item O-44 asked for this rule. It is closed and removed from `docs/architecture/open-items.md`.
