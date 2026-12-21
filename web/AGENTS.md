# AGENTS.md: web

The web UI of the factory: React and TypeScript, built with Vite, tested with Vitest. It shows the factory and a run as one map, starts, stops and continues a run, and shows each agent session down to one tool call. In the console in full screen a person prompts the agent of a session that runs. The inbox lists every run that waits for a person and decides it. The costs show what the runs spent and save the cost limits. The design shows the packages on each step, one package on the map and the marketplace, and packs a skill onto a step. The notifications tell what needs a person: a mark at the bell, a list, a bar under the header, and the sheet of their rules. The search finds a run, a step, a package or something to do from any view, with `⌘K`. The view of the workspaces lists the workspaces that the web API serves and opens a folder of its machine as one more, in a file view. A row above the map moves between the runs at work, by a click or by the keys `1` to `9`. On a tablet the panel stands below the map. On a phone the live view shows the steps as one line with the step as a sheet at the bottom, and a decision and the notifications fill the page. The other views come phase by phase (ADR-0031).

## Boundaries

- No Go module imports or builds this package. It has no Go.
- The interface to the engine is the web API, the module `api/` (ADR-0033). Call only routes that `api/openapi.yaml` names, and add no server here. A screen whose route does not exist stays unbuilt. The tests load the examples of the web API from `../api/testdata/` through `src/api/examples.ts`: when an example changes, change `src/api/types.ts` with it (ADR-0035).
- The web UI holds no rule of the factory. It shows what the web API gives and sends what the person chose (ADR-0034).
- Build from the tokens of the UX specification, with plain CSS. No component library, no CSS framework, no router and no library for data (ADR-0046).
- The parts of the web UI and what may import what: [the component view](../docs/architecture/c4/c3-web-ui-components.md). The artboards, their use cases and their routes: [the UX specification](../docs/architecture/ux/README.md).
- Use npm and keep `package-lock.json`. Add a dependency only when the standard library of the browser and React cannot do it. The font Inter is such a dependency: `@fontsource-variable/inter`.
- A part of the header or of a panel that a later phase builds is shown disabled, and its title names the phase. A view without an artboard is not invented.
- Components are function components with types. Every component has a test next to it, `<Name>.test.tsx`. The tests use the matchers of Vitest only: `src/ui/testing.ts` has what they share.
- A screen as narrow as a phone gets other parts, not only other styles: ask `useMedia(phone)` of `src/ui/useMedia.ts`, and test it with `screenIs` of `src/ui/testing.ts`. What only moves or changes size is a media query in `src/styles/base.css`.
- A sheet over the map and the console in full screen each have an address of their own in `src/app/routes.ts`, so that the buttons back and forward of the browser work.
- The address names the workspace: `/w/<id>` in front of every address, or nothing for the first workspace (ADR-0069). Write an address without it, as `/inbox`: `Link` and `navigate` keep it inside the workspace of the page, and the client asks the web API below that workspace. Only `src/ui/place.ts` reads that part of an address. `/workspaces` belongs to no workspace.

## Commands

```sh
npm ci                 # once, installs the dependencies from the lock file
npm run dev            # serves the page with hot reload
npm run check          # typecheck, test and build: what CI runs
```

`make check-web` at the root runs `npm run check` when `node_modules/` is there.

## Check the page in a browser

After a change that shows on the page, check it in a browser with the Playwright CLI before you say the change is done (ADR-0032). Do both steps below. The skill `playwright-cli` lists every command. Run them in `web/`, so that `npx` finds the CLI of the lock file.

### 1. Test that it works

Use the page as a person would. Open it, click through the flow you changed, and read the snapshot and the console.

```sh
make -C .. build-api && ../bin/factory-api --workspace ../examples/orders   # in the background: the web API that the page asks
npm run dev                                       # in the background, prints the address
npx playwright-cli open http://localhost:5173     # opens the page and writes a snapshot
npx playwright-cli snapshot                       # the elements of the page, with refs such as e4
npx playwright-cli click e4                       # acts on an element by its ref
npx playwright-cli console                        # the messages of the console
```

- Every element and action of the change is in the snapshot and does what the use case says.
- The console shows no error and no warning.

### 2. Compare the design with the UX specification

The UX specification is in `docs/architecture/ux/`: one page that holds every artboard. Unpack it into one page for each artboard and serve the pages on the local machine, as [the UX README](../docs/architecture/ux/README.md) says. Take a screenshot of the page you built and of the same screen in the specification, at the same window size, and compare them.

```sh
npx playwright-cli resize 1440 900
npx playwright-cli screenshot --filename=built.png
npx playwright-cli goto "http://127.0.0.1:8399/<page>.html"
npx playwright-cli screenshot --filename=spec.png
npx playwright-cli close                          # closes the browser when you are done
```

- Read both images. Compare layout, spacing, type, colors, states and texts.
- Fix each difference, or name it when you report the change and say why it stays.
- A screen with no page in the specification: say so. Do not invent a design for it.

### Notes

- The CLI writes snapshots, logs and screenshots to `.playwright-cli/`. Git ignores it.
- A missing browser: run `npx playwright install chromium` once.
- `npm run check` does not run this loop. It is for your own check while you work.
