---
id: BR-0703
title: The web API listens beyond the local machine only behind a sign-in proxy
---
# BR-0703 The web API listens beyond the local machine only behind a sign-in proxy

## Statement
The web API does not start on an address that other machines can reach unless the operator names the header that carries the name of the person.

## Rationale
Without a login of its own, a web API that any machine can reach would let anyone approve under any name. Containment belongs to the operator: ADR-0023. The factory only refuses the unsafe default.

## Enforced by
- Nothing yet. ADR-0036 says how: the program checks its address and its settings before it listens.

## Applies to
- UC-0701
