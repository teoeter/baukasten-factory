---
id: BR-0708
title: The web API refuses a request of another site
---
# BR-0708 The web API refuses a request of another site

## Statement
The web API refuses a request that changes the factory or a run when a page of another site sent it. On the local machine it refuses every request that names a host that is not the local machine.

## Rationale
The browser of the person sends a request for any page that asks it to, and the web API takes the person from the environment, not from the request (BR-0702). Without this rule a page of another site could act under the name of the person.

## Enforced by
- `api/internal/server/server.go`, `Server.guard`: refuses a request that changes something when the browser says that another site sent it, and on the local machine every request that names another host. The answer is 403 `forbidden` (ADR-0047).
- `api/internal/server/control_test.go::TestARequestThatAnotherSiteSentIsRefused`, `api/internal/server/control_test.go::TestOnTheLocalMachineARequestMustNameTheLocalMachine`

## Applies to
- UC-0701
