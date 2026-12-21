# UX specification

This directory holds the UX specification of the web UI: what each screen shows and how it looks. It is for a person or an agent who builds or reviews a screen of `web/`. ADR-0032 says how a built screen is compared with it, and ADR-0046 says how the web UI takes its style from it.

## The file

[Factory admin console - Page 2.html](<Factory admin console - Page 2.html>) is one page that holds 28 artboards, each in a frame of its own with its title above it. It needs a browser with JavaScript: the page unpacks itself when it opens. An artboard is a picture of one factory with sample data. Some artboards react to a click, to show the states of one screen.

The file is 12 MB and cannot be read as text. To compare a screen with its artboard, unpack the file into one page for each artboard and serve the pages on the local machine. The browser of the Playwright CLI opens no `file:` address.

```sh
python3 docs/architecture/ux/unpack.py <folder>                      # prints which page is which artboard
python3 -m http.server 8399 --bind 127.0.0.1 --directory <folder>    # then open http://127.0.0.1:8399/<page>
```

Name a folder outside the repository: the pages are copies of what the file holds.

## Words

The UX specification speaks to the person who uses the web UI. The requirements use the words of the factory. The web UI shows the words of the UX specification.

| UX specification | Requirements | Meaning |
|---|---|---|
| block | step | One step of a loop, drawn as a block on the map. |
| brick | component | A skill, an instruction, an action or a check that a package adds to a step. |
| module | package | An installed package with its contract. |
| map | the factory as a map | The steps of the outer loop in a line, with the inner loop below the step that runs it. |
| console | console of a session | The tool calls of one agent session, line by line. |
| inbox | what waits for a person | The runs that wait for an approval, failed their gate, or stopped at their cost limit. |
| escalation | a run that failed its gate | A step that still failed after its last attempt. |

The UX specification also says "the console" for the whole web UI in a few texts, such as "Console inbox". The requirements say "the web UI" for that.

## Artboards

`Route` is the address of the screen in the web UI. `Phase` is the phase of the roadmap that builds it. A use case with the status `planned` is not built yet.

| # | Artboard | Size | Use case | Route | Phase |
|---|---|---|---|---|---|
| 1 | Live: the factory as one map | 1440 x 900 | UC-0702, UC-0306 | `/`, `/runs/:id` | 1 |
| 2 | Inbox: a decision beside the map | 1440 x 900 | UC-0406 | `/inbox/:id` | 3 |
| 3 | Design: blocks and bricks | 1440 x 1060 | UC-0605 | `/design` | 5 |
| 4 | Costs on the map | 1440 x 900 | UC-0504 | `/costs`, `/costs/:id` | 4 |
| 5 | Live, dark theme | 1440 x 900 | UC-0701 | every route | 1 |
| 6 | Inbox: a run that failed its gate | 1440 x 900 | UC-0307 | `/inbox/:id` | 3 |
| 7 | Inbox: a run at its cost limit | 1440 x 900 | UC-0308 | `/inbox/:id` | 3, the new limit in 4 |
| 8 | Sheet: one agent session and its console | 1440 x 900 | UC-0306 | `/runs/:id/sessions/:seq` | 2 |
| 9 | Console in full screen: read it and prompt the agent | 1440 x 900 | UC-0306, UC-0309 | `/runs/:id/console` | 2, the prompt in 7 |
| 10 | Design: one module on the map | 1440 x 1000 | UC-0607 | `/design/packages/:name` | 5 |
| 11 | Design: browse the marketplace and add packages | 1440 x 1060 | UC-0606 | `/design/marketplace` | 5 |
| 12 | Find or do anything | 1440 x 900 | UC-0705 | over every route | 7 |
| 13 | Sheet: start a run | 1440 x 1040 | UC-0702, UC-0201, UC-0301 | `/new` | 2 |
| 14 | Sheet: notification rules | 1440 x 1240 | UC-0704 | `/notifications/rules` | 6 |
| 15 | Tablet: the map with the panel below | 834 x 1194 | UC-0702 | `/` | 7 |
| 16 | Phone: the line, upright | 390 x 844 | UC-0702 | `/` | 7 |
| 17 | Phone: decide | 390 x 844 | UC-0406 | `/inbox/:id` | 7 |
| 18 | Notifications: what needs you, then what happened | 1440 x 1000 | UC-0703 | `/notifications` | 6 |
| 19 | A reminder arrives: a bar under the header | 1440 x 900 | UC-0703 | every route | 6 |
| 20 | The same notification as an email and in a chat channel | 1440 x 900 | UC-0703, UC-0706 | outside the web UI | 6, the email in 7 |
| 21 | Phone: the notification on the lock screen | 390 x 844 | UC-0706 | outside the web UI | 7 |
| 22 | Phone: notifications | 390 x 844 | UC-0703 | `/notifications` | 7 |
| 23 | Inbox: everything that waits for you | 1440 x 900 | UC-0406 | `/inbox` | 3 |
| 24 | Approval: read the files before you approve | 1440 x 1000 | UC-0406 | `/inbox/:id/files` | 3 |
| 25 | Approval: the files changed, the gate asks again | 1440 x 900 | UC-0406 | `/inbox/:id` | 3 |
| 26 | Escalation: the findings, attempt by attempt | 1440 x 1000 | UC-0307 | `/inbox/:id/findings` | 3 |
| 27 | Stop a run: after the step, or now | 1440 x 900 | UC-0310 | `/runs/:id/stop` | 2 |
| 28 | The record of decisions | 1440 x 900 | UC-0407 | `/inbox/record` | 3 |

The first frame of the file, "Artboard 1", is empty.

## Tokens

Every artboard uses the same variables. The light theme is the default. The dark theme changes the values under one class on the root.

| Variable | Light | Dark | Used for |
|---|---|---|---|
| `--bg` | `#eef6f6` | `#001b1f` | The page behind the panels, with a grid of dots under the map. |
| `--card` | `#ffffff` | `#00292e` | Panels, the header, a step that passed. |
| `--line` | `#d6ebeb` | `#004b5a` | Borders of panels and rows. |
| `--line2` | `#cccccc` | `#067079` | The border of a step, the line between steps. |
| `--tx` | `#001b1f` | `#eef6f6` | Text. |
| `--mu` | `#666666` | `#999999` | Labels and secondary text. |
| `--pri` | `#004b5a` | `#a6d8d9` | Headings, links, the step that works now. |
| `--onpri` | `#ffffff` | `#00292e` | Text on `--pri`. |
| `--soft` | `#d6ebeb` | `#00373d` | The ring around the step that works, hover, soft chips. |
| `--acc` | `#ffcc00` | `#ffcc00` | The main button, a step that waits for a person, the change that moves. |
| `--ok`, `--oktx`, `--okbg` | `#2b8469`, `#004743`, `#daf6e2` | `#93edae`, `#93edae`, `#00373d` | Passed: a gate, a check, a chip. |
| `--warn`, `--warntx`, `--warnbg` | `#ffa500`, `#b12e02`, `#fef5e5` | `#ffa500`, `#ffa500`, `#00373d` | Waits for a person. |
| `--bad`, `--badtx`, `--badbg` | `#d80909`, `#d80909`, `#ffebeb` | `#ff9396`, `#ff9396`, `#00373d` | Failed, stop now, reject. |
| `--dis` | `#999999` | `#067079` | A gate that was not reached. |

Shapes: panels have a radius of 16 px, steps 14 px, fields 10 px, and buttons, chips and the tabs of the header are pills. A button and a field are at least 44 px high. The console is always dark: `#001b1f` with text in `#d6ebeb`. The font stack is `'PostFinance Grotesk', Inter, 'Helvetica Neue', Arial, sans-serif` with tabular numbers. The file ships Inter. Motion stops when the person asks for reduced motion.

## Rules for a screen

- A screen with an artboard follows it: layout, spacing, type, colors, states and texts. Name each difference that stays, and say why.
- A screen without an artboard gets no invented design. Say so and ask.
- The artboards show one factory with ten steps. The web UI draws the factory of the workspace, whatever its steps are.
- The sample people, runs and numbers of the artboards are samples. The web UI shows what the web API gives.
