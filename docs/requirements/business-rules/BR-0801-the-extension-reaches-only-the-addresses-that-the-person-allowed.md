---
id: BR-0801
title: The extension reaches only the addresses that the person named and allowed
---
# BR-0801 The extension reaches only the addresses that the person named and allowed

## Statement
The browser extension sends a request only to an address that the person named in its settings and allowed in the browser.

## Rationale
The extension acts with the session of the person on every site it reaches (ADR-0056). So it must reach no site but the ticket system, the forge and the web API of the person.

## Enforced by
- `extension/public/manifest.json`: the extension has no site of its own. Every site is an optional permission that the browser asks the person for.
- `extension/src/settings/settings.ts`, `origins`: the addresses to ask for are those of the settings and no others.
- `extension/src/options/options.ts`: the settings are saved only when the person allowed every address.
- `extension/src/background/access.ts`: the panel is registered for the address of the ticket system only, and the rule for `Origin` for the addresses of the settings only.
- `extension/src/settings/settings.test.ts`, the test "the settings ask only for the addresses that they name"

## Applies to
- UC-0801
- UC-0802
- UC-0803
- UC-0804
