# Components of the web API

This view shows the Go packages of the web API, the program `factory-api`, and what each uses of the engine. It is level 3 of the C4 model: the components of one container of the [containers](c2-containers.md). It is for a person who builds or changes the web API. The module `api/` exists since phase 1 of the roadmap. Phase 2 added `internal/runs` and `internal/intents`: a person starts, stops and continues a run and reads every session down to its console. Phase 3 added the inbox: `internal/view` lists what waits and builds a decision, and `internal/runs` records a decision and leaves a run. Phase 4 added the costs: `internal/view` sums what the runs spent and reads the cost limits, and `internal/runs` has the engine write them. Phase 5 added the design: `internal/packages` starts the package manager and has the engine pack a skill and commit a change, and `internal/view` lists the installed packages. Phase 6 added the notifications: `internal/notify` works them out from the records, keeps the rules and posts to the chat channel, and `internal/store` is the data folder. The column `Built` says which is which. An arrow between two built packages is an import that `go list` shows.

## Module

| Module | Folder | Imports | What it holds |
|---|---|---|---|
| `.../api` | `api/` | `core`, `fgc` | The program `factory-api`. Everything but the entry is under `api/internal/`. Nothing imports this module: ADR-0033. |

The module uses the standard library of Go only, as `core/` does. It cannot import `core/internal/`: Go refuses it. So it reaches the engine through the packages that `core/` makes public, and first of all through `core/ops`: ADR-0034.

## Packages

```mermaid
flowchart TB
  ENTRY["api/cmd/factory-api<br/>[Entry]<br/>Flags, the check of the address, the start"]
  SERVER["api/internal/server<br/>[Routes]<br/>HTTP, JSON, errors, the files of the web UI"]
  PERSON["api/internal/person<br/>[Name of the person]<br/>From the header, or from version control"]
  VIEW["api/internal/view<br/>[Shapes of the interface]<br/>Map, step, session, costs, what waits"]
  RUNS["api/internal/runs<br/>[Runs of this process]<br/>Start, stop, continue, leave"]
  LIVE["api/internal/live<br/>[Events]<br/>A watch of the records"]
  INTENTS["api/internal/intents<br/>[Intents]<br/>Check, review, draft, interview, save"]
  PACKAGES["api/internal/packages<br/>[Package manager]<br/>Marketplaces, install, remove, pack"]
  NOTIFY["api/internal/notify<br/>[Notifications]<br/>Rules, who is told, quiet hours, the chat channel"]
  STORE["api/internal/store<br/>[Data folder]<br/>Read, put aside, sent"]
  PLACES["api/internal/places<br/>[File view]<br/>Folders below the root, the kept list of workspaces"]

  OPS["core/ops<br/>[Engine: the layer of operations]"]
  TYPES["core/journal, core/progress, core/gate, core/step,<br/>core/check, core/report, core/stats, core/intent<br/>fgc/factory, fgc/contract<br/>[Engine: public types]"]

  ENTRY --> SERVER
  SERVER --> PERSON
  SERVER --> VIEW
  SERVER --> RUNS
  SERVER --> LIVE
  SERVER --> INTENTS
  SERVER --> PACKAGES
  SERVER --> NOTIFY
  SERVER --> PLACES
  ENTRY --> PLACES
  RUNS --> OPS
  RUNS --> TYPES
  INTENTS --> OPS
  INTENTS --> TYPES
  VIEW --> OPS
  VIEW --> TYPES
  LIVE --> TYPES
  PACKAGES --> OPS
  PACKAGES --> TYPES
  NOTIFY --> VIEW
  NOTIFY --> STORE
  NOTIFY --> OPS
  NOTIFY --> TYPES
```

| Package | What it does | Uses of the engine | Built |
|---|---|---|---|
| `api/cmd/factory-api` | Reads the flags: the workspace, the address, the header of the person, the folder of the built web UI, the data folder, the address of a chat channel, and the address of the web UI for the links of a message. Starts the loop that posts to the chat channel. Refuses an address that other machines can reach when no header is named (BR-0703). When the program is stopped it interrupts the runs it started, so that each record says so. Without a workspace it names none, and serves the workspaces that people opened before. It builds what serves one workspace also while it runs, when a person opens a folder, and names the root of the file view: the flag `--browse`, or on the local machine the home folder of the user (ADR-0069). | None. | Phase 1 and 2. Phase 6: the flags of the data folder, of the chat channel and of the address of the web UI. After phase 7: the list of the workspaces and the root of the file view. |
| `api/internal/server` | The routes below `/api/v1`, as `api/openapi.yaml` names them. Turns a request into one call of another package and the answer into JSON. Refuses a request that changes something without a person (BR-0702), and a request that another site sent (BR-0708, ADR-0047). Serves the files of the web UI. Holds no rule of the factory. | None. | Phase 1: the routes that read. Phase 2: the routes of a run, of a session and of an intent, and the two refusals. Phase 3: the routes of what waits, of an approval with its files, of the findings and of the log of decisions. Phase 4: the routes of the costs and of the cost limits. |
| `api/internal/person` | Gives the name of the person of a request: from the header that the operator named, or on the local machine from the user name of version control. | None. | Phase 1. |
| `api/internal/view` | Builds what the web UI shows from what the engine gives: the map with the state of each step, the panel of a step, a session with its brief, report, gate and console, the costs by step, the list of what waits, a decision with its files. Reads only. | `core/ops` (`Open`, `Plan`, `LoadRun`, `Waits`, `FailedGate`, `Pending`, `Decided`, `Decisions`, `FileChange`, `Costs`, `Limits`, `Packages`, `NumbersOf`, `Skills`), `core/journal`, `core/gate`, `core/check`, `core/step`, `core/stats`, `fgc/factory`. | Phase 1: the factory, a run, the list of runs. Phase 2: an attempt with its session, its console, and what a person needs to know before a run starts. Phase 3: the list of what waits, the approvals of a run with their files, one file with its changes, the findings attempt by attempt, and the log of decisions. Phase 4: what every run spent against its limit, and the three cost limits. Phase 5: the installed packages, one package with the numbers of its checks, and the skills of the workspace. Phase 7: the search, from the lists it already builds. |
| `api/internal/runs` | Starts a run and continues it inside this process, each run in a goroutine of its own, and one run at a time. Saves an intent that comes with the start, after it checked that the run can start (ADR-0049). Asks a run to stop, whatever program runs it. Runs a factory command on a run and gives what it prints. Leaves a failed run, records a decision, has the engine write the cost limits. Keeps a run from starting while the packages change (`Idle`). Passes the name of the person to each operation (BR-0213). | `core/ops` (`Open`, `Start`, `StartIntent`, `SaveIntent`, `Origin`, `Runner`, `Stop`, `LoadRun`, `GateResult`, `Approve`, `Leave`, `SetLimits`), `core/runner`, `core/journal`, `core/report`. | Phase 2: start, stop, continue and the factory commands. Phase 3: to continue with the work, to leave a run, and to record a decision and continue the run. Phase 4: to save the cost limits, which the engine writes and commits (ADR-0048). |
| `api/internal/live` | Loads what a browser follows again and again and sends each value that changed: the state of a run from its record, and the number of lines of the console of the session at work. It does so for every run, whatever program runs it. | None. | Phase 1 and 2. It is no sink of the runner: see below. |
| `api/internal/intents` | Checks an intent against the rules, has the analyst model review it, draft it from a ticket or ask for it in an interview, and saves it in the folder of the intents (UC-0201 to UC-0204). | `core/ops` (`Open`, `SaveIntent`, `Engine.Review`, `Engine.Draft`, `Engine.Interview`), `core/intent`. | Phase 2. |
| `api/internal/packages` | Starts `apm` to list and add a marketplace, to browse it, and to install or remove a package, and reads the tables that `apm` prints (ADR-0042). Has the engine pack a skill into the package of the workspace, then starts `apm install` (ADR-0043). Before a change it has the engine check that the change can be committed alone. After it, it opens the workspace again, gives every error (BR-0707), and has the engine commit what was written (ADR-0050). It writes no file itself. `Desk.SetUp` sets up a workspace without a factory: it has the engine prepare the folder, starts `apm init` when `apm.yml` is not there and `apm install`, and settles the change the same way. `Like` names the packages of one workspace as another workspace names them (ADR-0070, BR-0712). | `core/ops` (`Open`, `Packages`, `PackagesFree`, `CommitPackages`, `SetupOf`, `Prepare`, `Session.Pack`), `fgc/factory`. | Phase 5. The set up after phase 7. |
| `api/internal/notify` | Works out the notifications from the records each time: what needs a person, from the runs that wait, and what happened in the last day (ADR-0052). Says for each person which the rules tell them, which are new and which are put aside. Reads the rules file and has the engine write it. Posts to the chat channel at a regular interval, tells again after the times of a rule, and posts nothing in the quiet hours (BR-0706). | `core/ops` (`SaveFile`), `core/journal`. Through `api/internal/view`: what waits, the costs, the factory. | Phase 6. |
| `api/internal/store` | Reads and writes the data folder, which is outside the workspace: one file for each person with what was read and put aside, and one file of what was posted to the chat channel (ADR-0037). | None. | Phase 6. |
| `api/internal/places` | The file view and the list of the workspaces that people opened. Lists the folders of a folder below the root of the operator, by name, and says which holds a repository and which holds `apm.yml`. Checks a folder before it is opened: every link of the file system is followed, and the folder must be the root or below it (BR-0710). Makes one folder in a folder below the root (ADR-0070). Reads and writes `workspaces.json` in the data folder (ADR-0069). | None. | After phase 7. |

The package `api/internal/fixture` builds the workspace of the tests and of the examples under `api/testdata/`. No other package imports it outside a test.

## One source for a run of any program

The roadmap planned a sink of the runner in `api/internal/live` for a run that the web API starts, beside the watch of the record for a run of another program. Phase 2 did not build the sink. The engine now writes what a browser follows into the record: the attempt whose session runs, and each tool call when it ended (ADR-0038). So a run that a terminal or a job started shows in the web UI exactly as a run that the web API started, and the web UI has one way to follow a run. What the record cannot give is a tool call that still runs, and the progress of a gate check by check. A sink can add them when a screen needs them.

## What the engine must give

The web API can be built only as far as `core/ops` gives the operation. Each line is a change of `core/` with a command of `factory`, made before the route that needs it.

| Need | Operation today | Change | Decision |
|---|---|---|---|
| The console of a session | `ops.Console`, `ops.AttemptOf` | Done in phase 2 | ADR-0038 |
| Stop a run that is at work | `ops.Stop` | Done in phase 2 | ADR-0039 |
| The name of the person at a start, a stop and a continuation | `runner.Options.By`, `ops.Stop` | Done in phase 2 | ADR-0036 |
| The changes of one file | `Session.FileChange` | Done in phase 3 | None needed: it reads only |
| Continue with the work, leave a run | `runner.Options.Work`, `ops.Leave` | Done in phase 3 | ADR-0040 |
| Every decision | `ops.Decisions` | Done in phase 3 | ADR-0041 |
| The costs by step | `ops.CostOf`, `ops.Costs` | Done in phase 4 | None needed: it reads only |
| Write the limits | `Session.SetLimits` | Done in phase 4 | ADR-0048 |
| The installed packages and their numbers | `ops.Packages`, `Session.PackageList`, `ops.NumbersOf` | Done in phase 5 | None needed: it reads only |
| Pack a skill | `ops.Skills`, `Session.Pack` | Done in phase 5 | ADR-0043 |
| Commit a change of the packages | `ops.PackagesFree`, `ops.CommitPackages` | Done in phase 5 | ADR-0050 |
| Set up a workspace without a factory | `ops.SetupOf`, `ops.Prepare`, then `ops.CommitPackages` | Done after phase 7 | ADR-0070 |
| Write a settings file of a face | `ops.SaveFile` | Done in phase 6 | ADR-0053 |
| Prompt a session | `ops.Prompt` | Done in phase 7 | ADR-0045 |

## Decisions

- [ADR-0033](../adr/ADR-0033-the-web-ui-reaches-the-engine-through-a-web-api-of-its-own.md): why the web API is a module of its own.
- [ADR-0034](../adr/ADR-0034-the-web-api-is-a-third-face-of-the-one-layer-of-operations.md): why the routes hold no rule of the factory.
- [ADR-0035](../adr/ADR-0035-the-interface-is-http-with-json-and-events-in-one-openapi-file.md): why the interface is one OpenAPI file with examples.
- [ADR-0036](../adr/ADR-0036-the-environment-of-the-operator-signs-the-person-in.md): why `person` reads a header and keeps no login.
- [ADR-0037](../adr/ADR-0037-the-web-api-serves-one-workspace-and-keeps-its-own-state-outside-the-run-store.md): why `store` writes outside the workspace.
- [ADR-0038](../adr/ADR-0038-the-record-of-an-attempt-keeps-the-console-of-its-session.md): why the console of a running session is read from the record.
- [ADR-0039](../adr/ADR-0039-a-run-is-stopped-through-a-request-in-its-record.md): why `runs` stops a run of any program.
- [ADR-0042](../adr/ADR-0042-the-web-api-starts-the-package-manager-and-the-engine-does-not.md): why `packages` starts `apm`.
- [ADR-0043](../adr/ADR-0043-packing-a-skill-writes-a-package-of-the-workspace.md): why the engine packs a skill, and `packages` only starts the install.
- [ADR-0050](../adr/ADR-0050-the-factory-commits-what-a-change-of-the-packages-wrote.md): why the engine commits a change of the packages.
- [ADR-0044](../adr/ADR-0044-notifications-belong-to-the-web-api-and-only-tell.md): why `notify` is here and not in the engine.
- [ADR-0052](../adr/ADR-0052-a-notification-is-worked-out-from-the-records.md): why `notify` stores no notification, and what `store` keeps.
- [ADR-0053](../adr/ADR-0053-the-engine-writes-a-settings-file-that-a-face-hands-it.md): why `notify` has the engine write the rules file.
- [ADR-0047](../adr/ADR-0047-the-web-api-answers-only-its-own-page.md): why `server` checks where a request comes from.
- [ADR-0049](../adr/ADR-0049-the-web-api-saves-an-intent-and-starts-its-run-in-one-request.md): why `runs` saves an intent that comes with the start.
