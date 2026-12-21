# Components of the web UI

This view shows the parts of the web UI, the package `web/`, and how they depend on each other. It is level 3 of the C4 model: the components of one container of the [containers](c2-containers.md). It is for a person who builds or changes a screen. Phase 1 of the roadmap built `app`, `live`, `map`, `ui`, `api` and `styles`, as far as the live view needs them. Phase 2 built the rest of `live`: the sheet of a session, the console in full screen, and the sheets to start and to stop a run. Phase 3 built `inbox`: the list of what waits, a decision beside the map, and the sheets of the files, the findings and the record. The header counts the runs that wait. Phase 4 built `costs`: one run on the map with the cost of each step, all runs against their limits, and the form of the budget. The panel of a run at its cost limit raises the limit. Phase 5 built `design`: the factory with the packages above each step, the gate of a step with the entry of the contract before a skill is packed, one package on the map, and the marketplace. Phase 6 built `notifications`: the bell with its mark, the list of what needs the person and what happened, the bar under the header, and the sheet of the rules. Phase 7 built `search`: the overlay that the key `⌘K` opens over any view. The [UX specification](../ux/README.md) says what each screen shows.

## Folders

Every folder is below `web/src/`. A component is a function component with types and has its test next to it (`web/AGENTS.md`).

```mermaid
flowchart TB
  APP["app<br/>[Shell]<br/>Header, the four views, routes, theme, person"]
  LIVE["live<br/>[View]<br/>The run on the map, a step, a session,<br/>the console, start and stop"]
  INBOX["inbox<br/>[View]<br/>What waits, a decision, the files,<br/>the findings, the record"]
  DESIGN["design<br/>[View]<br/>Steps and components, a package,<br/>the marketplace, packing"]
  COSTS["costs<br/>[View]<br/>Costs on the map, all runs, the limits"]
  NOTES["notifications<br/>[View]<br/>The bell, the list, the bar, the rules"]
  SEARCH["search<br/>[Overlay]<br/>Find a run, a step, a package or an action"]
  MAP["map<br/>[Shared]<br/>The factory as SVG: line, loop, step, gate"]
  UI["ui<br/>[Shared]<br/>Chip, button, panel, sheet, tabs, field, diff"]
  API["api<br/>[Client]<br/>Requests, the events of a run, the types"]
  STYLES["styles<br/>[Tokens]<br/>The variables of the UX, light and dark"]

  APP --> LIVE
  APP --> INBOX
  APP --> DESIGN
  APP --> COSTS
  APP --> NOTES
  APP --> SEARCH
  LIVE --> MAP
  INBOX --> MAP
  DESIGN --> MAP
  COSTS --> MAP
  LIVE --> UI
  INBOX --> UI
  DESIGN --> UI
  COSTS --> UI
  NOTES --> UI
  SEARCH --> UI
  LIVE --> API
  INBOX --> API
  DESIGN --> API
  COSTS --> API
  NOTES --> API
  SEARCH --> API
  APP --> API
  MAP --> STYLES
  UI --> STYLES
```

| Folder | What it holds | Use cases |
|---|---|---|
| `app` | The header with the four views, the search field, the button for a new run, the bell, the switch of the theme and the person. On a screen as narrow as a phone the header is short: the live view leads to the inbox and the notifications, and every other view leads back to the live view. The table of routes over the History API. The theme, kept in the browser. | UC-0701 |
| `live` | The run on the map with its events. The panel of a step with the tabs for the console and the gate. The sheet of one session. The console in full screen with its filters, and the field that prompts the agent of a session that runs. The sheets to start and to stop a run. On a screen as narrow as a phone the steps are one line from top to bottom and the step is a sheet at the bottom. | UC-0702, UC-0306, UC-0310, UC-0309 |
| `inbox` | The list of what waits. A decision beside the map, for an approval, a failed gate and a cost limit. The files of an approval with their changes. The findings attempt by attempt. The record of decisions. The sentences of the inbox are in `words.ts`, and `useDecide` holds where a person stands with one approval: at the question, asked to confirm, writing a reason, or done. | UC-0406, UC-0307, UC-0308, UC-0407 |
| `design` | The map with the packages above each step. The gate of a step, the skills of the workspace and the packages of each marketplace that are not in the factory. The entry of the contract before a skill is packed. One package on the map, with its components, the numbers of its checks and its removal. The marketplace as a sheet. The sentences of the design are in `words.ts`. | UC-0605, UC-0606, UC-0607 |
| `costs` | The cost of each step on the map, the share of each step, all runs, and the form of the limits. The sentences of the costs are in `words.ts`. | UC-0504 |
| `notifications` | The bell and its mark. The list: what needs the person, then what happened, with `Decide` and `Later`. The bar under the header for the run that waits longest. The sheet of the rules: who is told, the chat channel of each rule, the quiet hours, a test message. The sentences are in `words.ts`. `app` asks for the notifications every five seconds and gives them to the bell, the bar and the list. | UC-0703, UC-0704 |
| `search` | The overlay that finds a run, a step, a package or something to do, by keyboard: the arrow keys move, the enter key opens, the escape key closes. `words.ts` writes the sentence of each result and knows where it leads. `app` opens it with the key `⌘K` or `Ctrl K` and from the field of the header. | UC-0705 |
| `map` | Draws a factory as SVG from its loops and steps: the line of the outer loop, the inner loop below its step, a gate between two steps, the state of a step, and what a view puts on a step: a cost as a bar under it, or the names of its packages above it, for which the map makes room. `StepLine` writes the same steps as one line from top to bottom, for a screen without room for the map. It knows no run and no route. | All views with a map |
| `ui` | The small parts that every view uses, written for the tokens: chip, button, panel, sheet, tabs, field, rows, the view of a diff, and the strip of the steps of a run. `useMedia` says whether the screen is as narrow as a phone. Each handles the keyboard and names itself to a screen reader. | All views |
| `api` | One function for each route of the web API, the stream of the events of a run, and the types of the answers. Its tests load the examples under `api/testdata/` (ADR-0035). | All views |
| `styles` | One style sheet with the variables of the UX specification for the light and the dark theme, and the font. | All views |

## Rules

- A view imports `map`, `ui` and `api`. A view does not import another view. `map` and `ui` import no view and no `api`.
- Only `api` calls the web API. A component gets its data as props or from a hook of `api`.
- The web UI holds no rule of the factory. It shows what the web API gives and sends what the person chose.
- Only the choice of the theme is kept in the browser. Everything else comes from the web API.

## Decisions

- [ADR-0031](../adr/ADR-0031-the-web-ui-is-a-package-of-its-own.md): why the web UI is a package that no Go module builds.
- [ADR-0032](../adr/ADR-0032-the-web-ui-is-checked-in-a-browser-with-playwright-cli.md): how a built screen is compared with its artboard.
- [ADR-0035](../adr/ADR-0035-the-interface-is-http-with-json-and-events-in-one-openapi-file.md): why `api` keeps its own types and loads the examples of the web API.
- [ADR-0046](../adr/ADR-0046-the-web-ui-is-built-from-the-tokens-of-the-ux-specification.md): why there is no component library, no router and no library for data.
