---
id: ADR-0036
title: The environment of the operator signs the person in
status: accepted
date: 2026-12-19
source: user
---
# ADR-0036 The environment of the operator signs the person in

## Context
The UX specification says that only a signed-in person can answer, and records each decision under a name. The engine keeps the name it is given and checks nothing (BR-0402). Containment belongs to the operator (ADR-0023), and the operator runs the factory in an environment of their own. The user chose on 2026-12-19 that this environment signs the person in.

## Decision
The web API has no login, no session and no list of people. It takes the name of the person from one header of the request, which the operator names when starting the program and which the sign-in proxy of the operator sets. Without such a header the web API listens on the local machine only, and takes the name from the user name in the settings of version control. It refuses to start on an address that other machines can reach when no header is named, and it refuses a request that changes something when it has no name for it. The web API passes the name to each operation, and the record keeps it: for a decision as today, and for the start, the stop and the continuation of a run.

## Consequences
- The factory holds no password and no secret of a login.
- The operator must put a proxy before the web API to let a second person in. The proxy must remove the header from what a browser sends, or a person could name themself.
- The factory has no roles. Anyone the proxy lets in can approve, as anyone at the terminal can today. Who may approve stays a rule of the forge and of the operator: ADR-0015.
- The record of a run gets the name of the person for a start, a stop and a continuation. That is a change of `core/`, with a flag for the commands (BR-0213).

## Alternatives
- A login in the web API, with OIDC against the forge. Not taken: the factory would hold sessions and secrets, and would need its own rules of who is an approver.
- No name at all for now, with a name from a setting. Not taken: the UX records every decision under the name of the person who is at the browser.

## Evidence
- `docs/requirements/actors/sign-in-proxy.md`
- `docs/requirements/business-rules/BR-0702-the-web-api-acts-only-for-a-named-person.md`
- `docs/requirements/business-rules/BR-0703-the-web-api-listens-beyond-the-local-machine-only-with-a-sign-in-proxy.md`
- `api/internal/person/person.go`, `api/internal/person/person_test.go::TestOfNamesNobodyWhenTheHeaderIsMissing`
- `api/cmd/factory-api/main_test.go::TestAnAddressThatOthersReachIsRefusedWithoutTheHeaderOfThePerson`
- `api/internal/server/server.go` (`Server.by`), `api/internal/server/control_test.go::TestARunIsStartedStoppedAfterItsStepAndContinuedEachUnderAName`, `api/internal/server/control_test.go::TestARequestThatChangesSomethingWithoutAPersonIsRefused`
