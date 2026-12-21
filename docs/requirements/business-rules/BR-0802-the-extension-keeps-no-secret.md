---
id: BR-0802
title: The extension keeps no secret
---
# BR-0802 The extension keeps no secret

## Statement
The browser extension keeps no token, no password and no cookie of its own.

## Rationale
The user chose the session of the browser over a token on 2026-12-21 (ADR-0056). What the extension keeps is then worth nothing outside this browser.

## Enforced by
- `extension/src/settings/settings.ts`, `Settings`: the settings hold addresses, projects and choices, and no field for a secret.
- `extension/src/gitlab/api.ts`, `csrfToken`: the token of a page of the forge is read for one request and not kept.
- `extension/src/background/runs.ts`: what is kept for a run is the ticket, the project, the pipeline, the comment and the last state.
- `extension/src/settings/settings.test.ts`, the test "the settings hold no secret"

## Applies to
- UC-0801
- UC-0803
