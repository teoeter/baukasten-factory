---
id: ADR-0056
title: The extension acts with the sessions of the browser and keeps no token
status: accepted
date: 2026-12-21
source: user
---
# ADR-0056 The extension acts with the sessions of the browser and keeps no token

## Context
The extension must start a pipeline on the forge, read its state, and read and write on the ticket system. Each needs the rights of a person. A token of the forge with the scope `api` would do it, kept in the storage of the extension. The user was asked on 2026-12-21 and chose the session of the browser instead: nothing to paste, and nothing to keep. The question said that this rests on cookies and on a token of the page that the forge does not document for its API, and that an upgrade can break it.

## Decision
The extension keeps no token and no password. It acts as the person who is signed in to the forge and to the ticket system in this browser.

- The person names the address of the ticket system, of the forge and of the web API in the settings. The browser then asks the person to allow each address. The extension asks for no other site (BR-0801).
- The service worker of the extension sends its requests with the cookies of the browser. The browser adds the session cookie of a site that the person allowed.
- A request that changes something on the forge carries the token that the forge puts into each of its pages against forged requests. The service worker reads it from a page of the forge and sends it as the header `X-CSRF-Token`. When the page is the sign-in page, the extension says that the person must sign in.
- The forge and the ticket system may refuse a request whose header `Origin` is not their own address. The extension sets `Origin` to the address of the site on its own requests that change something there, with a rule of the browser that matches only requests of the extension to that address.
- The panel reads the ticket from inside the page of the ticket system, where the request is one of the site itself.

Checked on 2026-12-21 in Chromium 160 against a stand-in: a request of the service worker to an allowed address carries a session cookie that is marked `SameSite=Lax`, and the rule sets `Origin`. Not checked against a real GitLab or a real Jira.

## Consequences
- The extension holds nothing that a thief could use elsewhere. What it does carries the name of the person on the forge and on the ticket system.
- The extension acts with the whole session of the person, which is more than a token with one scope could. It is held to the addresses that the person allowed.
- None of this is a documented interface of the forge. An upgrade of the forge can break the start of a pipeline. The extension then says that the start failed and what the forge answered.
- A person who is signed out sees a link to the sign-in page, and nothing is started.
- The guide lists what to check on the first run against a real forge and a real ticket system.

## Alternatives
- A personal access token with the scope `api`, kept in the local storage of the extension. Not taken: the user chose the session. It is the fallback when an upgrade of the forge closes this way.
- A pipeline trigger token and a second token that reads. Not taken: two tokens for each project, and the pipeline would not carry the name of the person.
- Send the requests from a tab of the forge. Not taken: a tab of the forge would have to be open.

## Evidence
- `docs/requirements/business-rules/BR-0801-the-extension-reaches-only-the-addresses-that-the-person-allowed.md`, `docs/requirements/business-rules/BR-0802-the-extension-keeps-no-secret.md`
- `extension/src/gitlab/api.ts` (`csrfToken`, `startPipeline`), `extension/src/background/access.ts` (`originRules`)
- `extension/check/browser.mjs`, whose stand-in of the forge refuses a start without the session cookie, the token or its own `Origin`
- `docs/start-from-a-ticket.md`, section "Before the first run"
