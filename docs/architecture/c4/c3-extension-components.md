# Components of the browser extension

This view shows the parts of the browser extension, the package `extension/`, and what each asks of the ticket system, the forge and the web API. It is level 3 of the C4 model: the components of one container of the [containers](c2-containers.md). It is for a person who changes the extension, or who moves it to another ticket system or another forge.

## Folders

Every folder is below `extension/src/`. A part that works out something is a pure function with its test next to it (`extension/AGENTS.md`).

```mermaid
flowchart TB
  CONTENT["content<br/>[Face]<br/>The panel on a ticket: button, graph, overlay"]
  OPTIONS["options<br/>[Face]<br/>The settings page"]
  BACKGROUND["background<br/>[Service worker]<br/>Start, refresh, report, access, the alarm"]
  JIRA["jira<br/>[Ticket system]<br/>Key of a page, read a ticket,<br/>request text, comment of a run"]
  GITLAB["gitlab<br/>[Forge]<br/>Session, pipeline, jobs, log, merge request,<br/>and the parser of the log"]
  FACTORY["factory<br/>[Web API]<br/>Start a run, read a run"]
  WORKFLOW["workflow<br/>[Model]<br/>Phases, steps and states of a run,<br/>built from the forge or the web API, drawn as SVG"]
  SETTINGS["settings<br/>[Model]<br/>Shape, check, addresses, project of a ticket, storage"]

  CONTENT -->|start, status| BACKGROUND
  OPTIONS -->|test an address| BACKGROUND
  CONTENT --> JIRA
  CONTENT --> WORKFLOW
  CONTENT --> SETTINGS
  OPTIONS --> SETTINGS
  BACKGROUND --> JIRA
  BACKGROUND --> GITLAB
  BACKGROUND --> FACTORY
  BACKGROUND --> WORKFLOW
  BACKGROUND --> SETTINGS
  JIRA --> WORKFLOW
  WORKFLOW --> GITLAB
```

| Folder | What it does | Calls |
|---|---|---|
| `content` | The panel in a shadow root on the page of a ticket. Finds the ticket of the page, shows the button, asks the service worker to start and for the state every few seconds, and draws the graph as a card, a folded mark or an overlay. | The ticket system, from inside its page, to read the ticket |
| `options` | The settings page: the addresses, the target, the projects, the comment. Saves only what the person allowed in the browser. | Nothing |
| `background` | The service worker. `runs.ts` joins the parts: it starts a run, reads its state, writes the comment and keeps the run with its ticket. `access.ts` registers the panel for the address of the ticket system and sets the rule for the header `Origin`. `main.ts` holds the listeners and the alarm. | Through the three folders below |
| `jira` | The key of the ticket of a page, the ticket as the REST API v2 of Jira gives it, the request text, and the comment of a run as wiki markup. | `GET /rest/api/2/issue/<key>`, `POST` and `PUT /rest/api/2/issue/<key>/comment`, `GET /rest/api/2/myself` |
| `gitlab` | The session of the person, the project, the start of a pipeline, its jobs, the log of a job, the pipeline of a branch and the merge request. `log.ts` reads the lines of a run into steps: ADR-0057. | `/api/v4/user`, `/api/v4/projects/...`, and one page of GitLab for the token against forged requests |
| `factory` | The start of a run and the read of a run. | `POST /api/v1/runs`, `GET /api/v1/runs/<id>`, `GET /api/v1/me` |
| `workflow` | The model of the graph: phases, steps, loops and states. `gitlab.ts` builds it from the data of the forge and the log, `factory.ts` from a run of the web API, and `graph.ts` draws it as one SVG. | Nothing |
| `settings` | The shape of the settings, their check, the addresses to ask the browser for, the project of a ticket, and the storage. | The local storage of the extension |

## How a run is read

```mermaid
sequenceDiagram
  participant P as Panel
  participant W as Service worker
  participant G as Forge
  participant T as Ticket system
  P->>W: status of the ticket
  W->>G: the pipeline and its jobs
  W->>G: the log of the job that produces the change
  W->>G: the pipeline of the branch of the run, the merge request
  W->>W: build the model, compare with the last comment
  W->>T: write the comment, when the state changed
  W-->>P: the model
  P->>P: draw the graph
```

The alarm of the service worker runs the same steps once a minute for every run at work, with no panel.

## Rules

- Only `background` calls the forge, the web API and the comments of the ticket system. `content` calls the ticket system only to read the ticket of its page.
- `workflow`, the parser of the log, the request text and the comment are pure: they take data and give data, and call nothing.
- The extension holds no rule of the factory. It shows what the forge, the log and the web API say (ADR-0055).
- The extension keeps no secret (BR-0802) and reaches only the addresses of the settings (BR-0801).
- No module of the repository imports the extension, and the extension imports none. The test of the parser reads the files under `core/runner/testdata/` as data (ADR-0057), and the test of `workflow/factory.ts` reads `api/testdata/run.json`.

## Decisions

- [ADR-0055](../adr/ADR-0055-a-browser-extension-starts-a-run-from-a-ticket.md): why the extension exists and where its boundary is.
- [ADR-0056](../adr/ADR-0056-the-extension-acts-with-the-sessions-of-the-browser.md): why only the service worker calls a site, and with which session.
- [ADR-0057](../adr/ADR-0057-the-graph-reads-the-steps-from-the-log-of-the-job.md): why `gitlab` has a parser of the log, and what keeps it true.
- [ADR-0058](../adr/ADR-0058-the-extension-reaches-the-web-api-as-a-program-of-the-person.md): why `factory` needs no token.
- [ADR-0059](../adr/ADR-0059-the-extension-is-plain-typescript-on-manifest-v3.md): why there is no framework, and why the panel is in a shadow root.
- [ADR-0060](../adr/ADR-0060-the-extension-reports-a-run-in-one-comment-of-the-ticket.md): why `jira` writes a comment, and when.
