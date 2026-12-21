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

## Parts without an artboard

A part that a use case asks for and that no artboard draws is sketched here from the tokens, before it is built. A person sees the sketch first. It invents no color, no shape and no type: it names the parts of the artboards that it is made of.

| Part | Use case | Decision | Route | State |
|---|---|---|---|---|
| The row of the runs at work | UC-0708 | ADR-0068 | `/`, `/runs/:id` | built |
| The view of the workspaces, and the name of the workspace in the header | UC-0709, UC-0707 | ADR-0069 | `/workspaces`, and `/w/:workspace` in front of every route | built on 2026-12-21, before a person saw the sketch: O-53 |
| The set up of a workspace, and the new folder of the file view | UC-0710, UC-0709 | ADR-0070 | `/` of a workspace whose factory is not valid, and `/workspaces` | built on 2026-12-21, before a person saw the sketch: O-55 |

### The row of the runs at work

The row stands in the live view, at the top of the stage, above the words "Live run" and the name of the run. Artboard 1 with one run at work stays as it is: the row is there only when it leads to another run.

```
+-----------------------------------------------------------------------------+
| RUNS AT WORK   ( 1 Cancel an order  2 of 5 )  [ 2 Refund an order  1 of 5 ] |
|                ( 3 Export the orders  4 of 5 )                              |
|                                                                             |
| LIVE RUN                                                                    |
| Refund an order                                                             |
| ( Works now ) ( 1 of 5 steps passed ) ( $0.20 of $34.00 ) ( 2 min 4 s )     |
|                                                                             |
|   the map                                                                   |
+-----------------------------------------------------------------------------+
```

- The label "Runs at work" is the small label above the name of a run: 13 px, bold, upper case, `--mu`.
- The tabs are the tabs of the header, with a text of 14 px in `--pri`. They stand in a shape of `--card` with a border of `--line`, as the tabs of the short header do on a phone, because the page behind the row is `--bg`. The shape has a radius of 24 px, so that it holds more than one line of tabs. A tab under the pointer has `--soft` behind it. The tab of the run on the map is the tab of the open view in the header: `--pri` behind it and `--onpri` as its text.
- A tab holds the name of the run, cut after 40 characters with a mark, and behind it how many steps passed, as "2 of 5", in `--mu` and with tabular numbers. On the marked tab the count has the color of its text.
- Two runs with the same name: the time at which each started stands between the name and the count, as "Cancel an order · 12:30".
- The tabs stand in the order in which their runs started. When the row is full, the tabs go onto the next line.
- A tab names itself to a screen reader as "Cancel an order, 2 of 5 steps passed", and the marked tab says that it is the current one.
- Each of the first nine tabs starts with its number, drawn as the key `⌘K` in the field of the header: 12 px, with a border of `--line` and a radius of 6 px. The key with that number shows the run of the tab. The title of the row says so.
- On a tablet and on a phone the label stands above the tabs when the row is full. On a phone each tab is 44 px high, and a name that is wider than the screen is cut with a mark.

### The view of the workspaces

The view fills the stage, on the grid of dots, as the inbox does. It has two panels, one below the other. The header gets one part more: the name of the workspace.

```
+----------------------------------------------------------------------------+
| [logo] Baukasten Factory  ( orders )  Live  Inbox  Design  Costs   ...     |
+----------------------------------------------------------------------------+
| WORKSPACES                                                                 |
| Choose where the factory works                                             |
|                                                                            |
| +- Served ---------------------------------------------------------------+ |
| | orders   /home/ana/work/orders   ( 1 run at work ) ( 2 wait )          | |
| |                                   Open   [ New run ]   [ Close ]       | |
| | shop     /home/ana/work/shop     ( Named at the start )                | |
| |                                   Open   [ New run ]                   | |
| +------------------------------------------------------------------------+ |
| +- Open a folder --------------------------------------------------------+ |
| | /home/ana / work                         [ Open this folder ]          | |
| | Up to /home/ana                                                        | |
| | notes                                                                  | |
| | orders    ( Repository ) ( Packages ) ( Served )                       | |
| | shop      ( Repository ) ( Packages )                                  | |
| +------------------------------------------------------------------------+ |
+----------------------------------------------------------------------------+
```

- The label "Workspaces" and the title are the small label and the title of the live view: 13 px, bold, upper case, `--mu`, and 36 px, bold.
- Both panels are the panel of the artboards: `--card`, a border of `--line`, a radius of 16 px, with a heading of 18 px.
- A row is the row of a panel: a line of `--line` below it, the name in bold, the folder in `--mu`. The counts and the marks are chips: "run at work" is the soft chip, "wait" the chip of what waits, "Repository", "Packages" and "Named at the start" the soft chip, "Served" the chip of what passed.
- "New run" and "Open this folder" are the main button, in `--acc`. "Close" is the second button, with a border of `--pri`. "Open" and the name of a folder are links in `--pri`.
- The path above the folders is a row of links, one for each folder from the root down. A click moves the file view there.
- The file view lists folders only, by name. A folder whose name starts with a dot is left out.
- A folder without `apm.yml` can be opened. The line under the button says that the web UI then asks to set its factory up.
- With no workspace the first panel says "No workspace is served yet. Open a folder below." and the header has the logo, the theme and the person only.
- With the file view off, the second panel says so, with the sentence of the web API that names `--browse`.
- The name of the workspace in the header is a tab of the header, before the four views, with a border of `--line`. It leads to this view, and a screen reader hears "Workspace orders. Choose another".
- On a phone the rows wrap: the buttons stand below the name, each 44 px high. The short header of a phone does not name the workspace.

### The set up of a workspace

A workspace whose factory is not valid shows one panel on the stage of the live view, where the map would be. It is the notice of the artboards, and it has one main button at most. A question is the plain notice. A factory that is installed and not valid keeps the red notice.

```
+- This workspace has no factory yet --------------------------------------+
| A factory comes from packages. The set up makes a repository here,        |
| writes apm.yml, installs the packages and commits them.                   |
|                                                                           |
| Take the packages of                                                      |
| (o) orders   /home/ana/work/orders                                        |
|     go-factory, spec-as-code, go-tdd, code-review, sign-off               |
| ( ) shop     /home/ana/work/shop                                          |
|     go-factory, spec-as-code, go-tdd                                      |
|                                                                           |
| [ Set up this workspace ]                                                 |
+---------------------------------------------------------------------------+
```

- The choice is a group of radio buttons, one for each served workspace that names packages: the name in bold, the folder in `--mu`, and its packages in one line below. The first is chosen.
- The main button is in `--acc`. While the package manager works, the button says "Setting up the workspace" and the panel says that this can take a minute.
- With packages that are named and not installed the title is "The packages of this workspace are not installed", the panel names them, and the button is "Install the packages".
- With no workspace to take packages of there is no button: the panel leads to the view of the workspaces and to the marketplace of the design view.
- With packages that are installed and a factory that is not valid the panel lists every error, as it did before, and leads to the design view.
- The design view of a workspace without packages says so in its red notice, and leads to the live view and to the marketplace.
- What the web API refuses stands under the button as a problem, in `--bad`.

The file view gets one second button beside its main button: "New folder". It opens one line with a field for the name, "Make the folder" and "Cancel". The new folder is made in the folder that the file view shows, and the file view moves into it.

## Rules for a screen

- A screen with an artboard follows it: layout, spacing, type, colors, states and texts. Name each difference that stays, and say why.
- A screen without an artboard gets no invented design. Say so and ask.
- The artboards show one factory with ten steps. The web UI draws the factory of the workspace, whatever its steps are.
- The sample people, runs and numbers of the artboards are samples. The web UI shows what the web API gives.
