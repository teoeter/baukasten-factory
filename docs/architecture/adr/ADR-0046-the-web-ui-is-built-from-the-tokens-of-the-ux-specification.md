---
id: ADR-0046
title: The web UI is built from the tokens of the UX specification, without a component library
status: accepted
date: 2026-12-19
source: design
---
# ADR-0046 The web UI is built from the tokens of the UX specification, without a component library

## Context
The UX specification is a set of artboards with one style sheet: colors as variables for a light and a dark theme, a few classes for chips, buttons, panels and the steps of the map, and drawings in SVG. `web/AGENTS.md` allows a dependency only when the browser and React cannot do the job, and ADR-0032 compares each built screen with its artboard.

## Decision
The web UI takes the variables of the UX specification as its design tokens, in one style sheet, with the light theme as the default and the dark theme as a class on the root. Its components are written for this UI and styled with plain CSS that uses the tokens. It adds no component library, no CSS framework, no router and no library for data: the routes are a small table over the History API, the data comes from `fetch` and `EventSource`. The map is SVG that the components draw from the factory definition, not a picture. The font is Inter, which the UX specification ships; the brand font it names first is used when the machine has it. In the words of the requirements a block is a step, a brick is a component and a module is a package; the web UI shows the words of the UX specification.

## Consequences
- A built screen can match its artboard closely, because both use the same variables.
- The lock file stays small, and a change of a library cannot move the design.
- The web UI writes its own dialog, sheet and focus handling. Each needs tests for the keyboard and for a screen reader, which a library would bring.
- A route table and a small store are code of this repository. When they grow past a few files, a later decision can take a library.
- A factory with other loops and steps than the artboards show must still draw. The map lays out any outer loop and one inner loop per step, and the comparison with the artboard uses the factory of the examples.

## Alternatives
- A component library with its own theme. Not taken: it would have to be bent to the artboards, and it is a large dependency.
- A utility CSS framework. Not taken: the UX specification already names its classes and variables.
- Copy the HTML of the artboards. Not taken: they are fixed pictures of one factory with sample data.

## Evidence
- `docs/architecture/ux/README.md`
- `web/AGENTS.md`
- `web/src/styles/tokens.css`, `web/src/styles/base.css`
- `web/src/map/layout.ts`, `web/src/map/layout.test.ts`: the factory of the artboard gets the positions of the artboard.
- `web/src/app/routes.ts`, `web/src/app/theme.ts`
- `web/package.json`: the one dependency beside React is the font, `@fontsource-variable/inter`.
