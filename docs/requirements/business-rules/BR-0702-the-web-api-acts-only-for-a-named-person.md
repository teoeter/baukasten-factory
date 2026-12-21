---
id: BR-0702
title: The web API acts only for a person whom the environment of the operator names
---
# BR-0702 The web API acts only for a person whom the environment of the operator names

## Statement
The web API refuses every request that changes the factory or a run when the environment of the operator names no person for it.

## Rationale
A decision is recorded with a name (BR-0213, BR-0402). The factory has no login: ADR-0036. So the name must come with the request, from the environment that signed the person in.

## Enforced by
- `api/internal/server/server.go`, `Server.by`: every route that changes something, or that costs a call of a model, asks for the person of the request first and answers 401 `no-person` when nobody is named (ADR-0036).
- `api/internal/person`: reads the name from the header that the operator names, or from the settings of version control on the local machine.
- `api/internal/server/control_test.go::TestARequestThatChangesSomethingWithoutAPersonIsRefused`, `api/internal/server/decide_test.go::TestADecisionWithoutAPersonIsRefused`

## Applies to
- UC-0406
- UC-0701
- UC-0709
- UC-0710
