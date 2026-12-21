---
id: ADR-0059
title: The extension is plain TypeScript on Manifest V3, with the tokens of the UX specification
status: accepted
date: 2026-12-21
source: design
---
# ADR-0059 The extension is plain TypeScript on Manifest V3, with the tokens of the UX specification

## Context
The extension has three faces: a panel on the page of a ticket, with a graph, a settings page, and a service worker without a face. The panel runs inside a page of another product, whose styles and scripts it must not touch and that must not touch it. The web UI is built with React, from the tokens of the UX specification, with no component library (ADR-0046). The UX specification has no artboard for the extension. The user asked for a light, modern design.

## Decision
- The extension is written in TypeScript, for Manifest V3 of Chrome, built with Vite and tested with Vitest, as the web UI is. It has no dependency at run time: no React, no component library and no library for the graph.
- The panel and the settings page are plain DOM. The graph is one SVG that a function draws from the model of a run.
- The panel lives in a shadow root on the page of the ticket. The styles of the page do not reach it, and its styles do not reach the page. It is docked at the edge of the window, so it does not depend on the layout of the ticket system.
- The colours, the type and the states come from the light theme of the tokens of the UX specification, so the extension looks like the web UI. The panel uses the fonts of the system, because a font of the extension cannot be loaded inside a shadow root.
- The build has three parts: the content script as one file without imports, the service worker as a module, and the settings page. The script `build.mjs` runs Vite once for each.
- The parts that work out something are pure functions with tests: the request text, the parser of the log, the model of the graph, the SVG and the comment. The service worker joins them and is the only part that calls a site.
- Every state of the graph has a text and an icon, not only a colour, and motion stops when the person asked the system for less motion.

## Consequences
- The content script stays small, which matters because it loads on every page of the ticket system.
- Nothing of the web UI is shared as code. The tokens are a copy in `extension/src/styles/tokens.css`. A change of a token of the UX specification must be made in both.
- The panel has no artboard. A change of its look is checked in a browser against the tokens, not against a drawing.
- A browser other than Chrome, or one built on it, is not supported.

## Alternatives
- React, as in the web UI. Not taken: three small faces do not need it, and it would be loaded into every page of the ticket system.
- Put the button into the toolbar of the ticket. Not taken: it would depend on the page layout of one version of the ticket system. The user chose the docked panel on 2026-12-21.
- A library that draws graphs. Not taken: the graph is a row of nodes with lines, which a small function draws.

## Evidence
- `extension/package.json`, `extension/build.mjs`, `extension/public/manifest.json`
- `extension/src/styles/tokens.css`, `extension/src/content/panel.ts`, `extension/src/workflow/graph.ts`
- `docs/architecture/c4/c3-extension-components.md`
