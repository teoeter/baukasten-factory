# AGENTS.md: extension

The browser extension of the factory, for Chrome: TypeScript on Manifest V3, built with Vite, tested with Vitest. On a ticket of Jira it shows a panel with the button `Start implementation`. It reads the ticket, starts a GitLab pipeline with the ticket as the request, or sends it to the web API, draws the run as a graph over the ticket, and writes the state of the run to one comment of the ticket (ADR-0055).

## What is here

- `src/content/`: the panel on the page of a ticket, in a shadow root: the button, the graph, the folded mark, the overlay.
- `src/options/`: the settings page.
- `src/background/`: the service worker. `runs.ts` joins the parts, `access.ts` holds what the browser lets the extension reach, `main.ts` holds the listeners and the alarm.
- `src/jira/`: the key of a page, the ticket, the request text, the comment of a run.
- `src/gitlab/`: the calls of GitLab with the session of the browser, and `log.ts`, the parser of the lines of a run.
- `src/factory/`: the calls of the web API.
- `src/workflow/`: the model of the graph, built from GitLab or from a run of the web API, and drawn as SVG.
- `src/settings/`: the shape of the settings, their check and their storage.
- `public/`: the manifest and the icons. `build.mjs`: the build in three parts. `icons.mjs`: writes the PNG icons again from `public/icons/icon.svg`. `check/`: the check in a real browser.

The guide for a person who uses it: [Start from a ticket](../docs/start-from-a-ticket.md).

The parts and what may call what: [the component view](../docs/architecture/c4/c3-extension-components.md).

## Boundaries

- No module of the repository imports this package, and it imports none. It has no Go.
- The extension is a client outside the factory. It holds no rule of the factory: it shows what GitLab, the log of a job and the web API say. It adds no job, no route and no command (ADR-0055).
- It keeps no token and no password (BR-0802, ADR-0056). The settings hold addresses, projects and choices.
- It reaches only the addresses of the settings, which the person allowed in the browser (BR-0801). The manifest names no site. Do not add `host_permissions`.
- Only `src/background/` calls GitLab, the web API and the comments of Jira. `src/content/` calls Jira only to read the ticket of its page.
- It writes to Jira only the one comment of a run (BR-0805).
- `src/gitlab/log.ts` reads the lines that `core/report/lines.go` prints. The files under `../core/runner/testdata/` hold them for both sides (ADR-0057): when a line changes, write the files again there, then change the parser.
- No dependency at run time: no framework, no component library, no library for the graph (ADR-0059). Build from the tokens in `src/styles/tokens.css`, a copy of the light theme of the web UI.
- A part that works out something is a pure function with a test next to it, `<name>.test.ts`. Write a test as `test("<title>", ...)` with double quotes: a use case names it by its file and its title, and `docs/docs_test.go` looks for it.
- Every state of the graph has a text and an icon, not only a colour. Motion stops with `prefers-reduced-motion`.

## Commands

```sh
npm ci                 # once, installs the dependencies from the lock file
npm run check          # typecheck, test and build: what CI runs
npm run build          # writes dist/, the folder to load in chrome://extensions
npm run check:browser  # builds, loads the extension in Chromium and walks the flow against stand-ins
```

`make check-extension` at the root runs `npm run check` when `node_modules/` is there.

## Check the extension in a browser

After a change that shows on the panel or the settings page, run `npm run check:browser` before you say the change is done. `check/standin.mjs` plays Jira and GitLab on the local machine: a ticket, the sign-in, the pipelines and a run that moves on. `check/browser.mjs` loads the built extension in Chromium, saves the settings, presses the button and follows the run to its end. It fails when a step does not show, and writes screenshots to `check/out/`. Read the screenshots.

- The stand-in of GitLab refuses a start without the session cookie, the token of its page and its own `Origin`, so the check holds what ADR-0056 says.
- The check never calls a real Jira, a real GitLab or a model.
- A missing browser: run `npx playwright-core install chromium` once.
- The check loads a copy of `dist/` whose manifest names the local machine as a host, because no person is there to answer the question of the browser.
