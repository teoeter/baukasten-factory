# Containers

This view opens the box of the [system context](c1-system-context.md) and shows the parts that make up the factory: the program, the packages, the files and the stores, and the outside programs that they start. It is level 2 of the C4 model, the containers. It is for an operator who sets up a workspace or a pipeline, and for a developer who changes the engine. A container here is a program or a place where data lives. Every path is relative to the root of the workspace.

```mermaid
flowchart TB
    operator["Factory operator<br/>[Person]"]
    requester["Requester<br/>[Person]"]
    approver["Approver<br/>[Person]"]
    reviewer["Reviewer<br/>[Person]"]

    subgraph boundary["Baukasten Factory"]
        engine["factory<br/>[Container: Go, one binary, three modules]<br/>The commands, and the workbench at a terminal"]
        packages["Installed packages<br/>[Container: files under apm_modules]<br/>Factory definition, runner settings, contracts,<br/>skills, instructions, check and action programs"]
        deployed["Deployed copies<br/>[Container: files under .claude]<br/>Skills and rules that APM copies"]
        workspace["Workspace files<br/>[Container: files of the repository]<br/>apm.yml, apm.lock.yaml, intents, specs, plans, app"]
        runstore["Run store<br/>[Container: files under .factory]<br/>Run records and approvals"]
        repo["Git repository<br/>[Container: git]<br/>Base commit, task snapshots, branch of the run"]
        jobs["Pipeline jobs<br/>[Container: GitLab CI YAML]<br/>produce, gates, merge request"]
    end

    claude["Claude Code CLI<br/>[External system]<br/>Plays the coding agent, the judge model and the analyst model"]
    apm["Package manager<br/>[External system: APM CLI]"]
    gotool["Go toolchain<br/>[External system: go]"]
    pipeline["Pipeline<br/>[External system: GitLab CI]"]
    forge["Forge<br/>[External system: GitLab]"]

    operator -->|runs apm install| apm
    operator -->|validates the factory, reads the plan| engine
    requester -->|gives an intent, starts and watches a run| engine
    approver -->|approves or rejects at a gate| engine

    apm -->|reads apm.yml, writes apm.lock.yaml| workspace
    apm -->|copies each package with its contract| packages
    apm -->|copies skills and rules| deployed

    engine -->|reads the factory, the settings, the contracts, skills and instructions| packages
    engine -->|reads the lockfile and the artifacts, saves intents| workspace
    engine -->|writes the run record, reads and writes approvals| runstore
    engine -->|hashes it as a protected path, never loads it| deployed
    engine -->|reads the base commit and the diff, writes task snapshots| repo
    engine -->|starts claude -p for each attempt, judge and intent review| claude
    claude -->|the agent edits specs, plans and app| workspace
    engine -->|starts go run for each check and action, JSON on stdin| gotool
    gotool -->|builds and runs the check and action programs| packages
    packages -->|commit-change commits on the branch of the run| repo

    pipeline -->|runs the jobs| jobs
    jobs -->|runs apm install| apm
    jobs -->|runs validate, produce, the gates again and summary| engine
    jobs -->|uploads the run records as job artifacts| runstore
    jobs -->|pushes the branch, opens the merge request| forge
    reviewer -->|reviews and merges the merge request| forge
```

| Element | Kind | What it does |
|---|---|---|
| Baukasten Factory | System boundary | The boundary of the system. It groups the containers that belong to the factory. The people and the outside programs stay outside it. |
| Factory operator | Person | Installs the packages with APM, then validates the factory and reads what each package adds to each step. |
| Requester | Person | Gives a sentence or an intent, starts a run and watches it, in the workbench or with `factory produce`. |
| Approver | Person | Records a decision on an approval check, in the workbench or with `factory approve`. |
| Reviewer | Person | Reviews the merge request that the pipeline opens. |
| `factory` | Container: Go, one binary | The engine, built from `cli/cmd/factory` with the modules `fgc`, `core` and `cli` (ADR-0029). With a command it works without a terminal and reports with an exit code. Most commands print JSON with `--json`. `validate`, `approve`, `summary`, `intent new` and `intent draft` ignore the flag and print text, and `summary` prints Markdown by design: see F-11 of the [findings](../../requirements/findings.md). Without a command, at a terminal, it opens the workbench. Both faces call the same layer of operations. It assembles the factory, starts the agents and the checks, runs the gates and keeps the record of the run. |
| Installed packages | Container: files under `apm_modules/` | One directory per package: its `apm.yml`, its `contract.yaml`, its skills under `.apm/skills/` and instructions under `.apm/instructions/`, and the source of its check and action programs. The package `go-factory` ships `factory.yaml` and `runner.yaml`. Protected: no agent may change it. |
| Deployed copies | Container: files under `.claude/` | The skills and rules that `apm install` copies to `.claude/skills/` and `.claude/rules/`. The engine does not read them. The agent of a step runs in safe mode and does not load them. Protected. |
| Workspace files | Container: files of the repository | `apm.yml` and `apm.lock.yaml`, the intents under `intents/`, and what the agents write: `specs/`, `plans/` with the task files, and `app/`. A workspace may also have its own `factory.yaml` and `runner.yaml`, which replace those of the package. `apm.yml`, `apm.lock.yaml` and `intents/` are protected. |
| Run store | Container: files under `.factory/` | `.factory/runs/<run id>/`: `run.json`, `summary.md`, one directory per attempt, and in task mode the copy of the task file and the handoffs. `.factory/approvals/`: the decisions of the approvers. Protected, and left out of snapshots and of the release commit. |
| Git repository | Container: git | The commit a run starts from. The snapshots of each task as hidden refs `refs/factory/<run id>/<task id>/base` and `.../head`, which move no branch. The branch `factory/<run id>` with the one release commit. |
| Pipeline jobs | Container: GitLab CI YAML | The files under `ci/` of the package `gitlab-pipeline`. `factory-produce` runs the factory from `FACTORY_INTENT` and pushes the branch. `factory-gates` runs `factory run --checks validators` on a clean machine. `factory-merge-request` opens the merge request. `factory-tools` installs APM, the engine and the packages for all three. |
| Claude Code CLI | External system | The program `claude`. The engine starts `claude -p` once per attempt of a step, as the coding agent, and once per judge with no tools, as the judge model. The intent commands and the interview of the workbench start it too, as the analyst model. |
| Package manager | External system: APM CLI | `apm install` reads `apm.yml`, copies the packages and writes the lockfile. The engine never starts it. |
| Go toolchain | External system: `go` | The shipped packages start their programs with `go run`, from the directory of the package. The checks `go-test` and `mutation` of `go-tdd` call `go test` on the workspace. |
| Pipeline | External system: GitLab CI | Runs the jobs, by default in the image `golang:1.26-trixie`. |
| Forge | External system: GitLab | Receives the branch of the run and holds the merge request. |

The check and action programs speak JSON: the engine writes a request on stdin, the program prints a verdict or a reply on stdout. The field `exec` of the contract names the program. The engine compares the hashes of the protected paths before and after each session of an agent. A change ends the run without a retry.

## The web UI and the web API

The web UI and the web API are built as far as phase 7 of the roadmap, without email and push: they show the factory and the runs, the web API follows the record of a run for the browser, a person starts, stops and continues a run, reads the console of each session and prompts the agent of a session that runs, the inbox lists every run that waits for a person and records the decision, the costs show what the runs spent and save the cost limits, and the design shows the packages on each step, starts the package manager to add or remove a package, and packs a skill onto a step. The web API works out the notifications from the records, keeps what a person read and put aside in its data folder, and posts to a chat channel. The diagram shows the new containers and the containers above that they use.

```mermaid
flowchart TB
    person["Requester, approver,<br/>factory operator, package author<br/>[Person]"]
    proxy["Sign-in proxy<br/>[External system: of the operator]"]

    subgraph boundary["Baukasten Factory"]
        webui["Web UI<br/>[Container: React and TypeScript, runs in the browser]<br/>The map, the inbox, the design, the costs, the notifications"]
        webapi["Web API<br/>[Container: Go, program factory-api]<br/>Routes, the name of the person, events, notifications.<br/>Built with the modules core and fgc"]
        apidata["Data folder of the web API<br/>[Container: files outside the workspace]<br/>What a person read or put aside, what was sent"]
        rules["Rules file<br/>[Container: file of the workspace]<br/>Who is told about which event, quiet hours"]
        packages["Installed packages<br/>[Container: files under apm_modules]"]
        workspace["Workspace files<br/>[Container: files of the repository]"]
        runstore["Run store<br/>[Container: files under .factory]"]
        repo["Git repository<br/>[Container: git]"]
    end

    claude["Claude Code CLI<br/>[External system]"]
    apm["Package manager<br/>[External system: APM CLI]"]
    chat["Chat channel<br/>[External system]"]

    person -->|uses, in a browser| webui
    webui -->|requests with JSON, events of a run, through| proxy
    proxy -->|adds the name of the person| webapi
    webapi -->|serves the built files of the web UI from a folder| webui
    webapi -->|the operations of core/ops: reads the factory, the contracts and the briefs| packages
    webapi -->|the operations: reads the files and the diff, writes an intent, the limits and a packed skill| workspace
    webapi -->|the operations: starts, stops and continues a run, records a decision, reads the records| runstore
    webapi -->|the operations: reads the base commit and the changes of a file| repo
    webapi -->|a run it started starts the agents and the judges| claude
    webapi -->|starts apm to list, add and browse a marketplace and to add or remove a package| apm
    webapi -->|the operations: commits the files of the package manager and a packed skill| repo
    webapi -->|keeps its own state| apidata
    webapi -->|reads and writes| rules
    webapi -->|posts a notification| chat
```

| Element | Kind | What it does |
|---|---|---|
| Web UI | Container: React and TypeScript | The package `web/`. It runs in the browser of the person and talks only to the web API. It keeps one thing in the browser: the choice of the light or the dark theme. No Go module imports or builds it: ADR-0031. |
| Web API | Container: Go, program `factory-api` | The module `api/`, built with the modules `core` and `fgc`: ADR-0033. It serves the workspaces that the operator names, each below an id, and a path without an id means the first: ADR-0066. Every action on the factory or on a run is an operation of `core/ops` that a command runs too: ADR-0034. It writes nothing below `.factory/` by itself. A run that it starts runs inside its process, with the same runner as a run of `factory`. A person adds a workspace to its list in the web UI, below the folder that the operator lets it browse, and the list is kept in the data folder: ADR-0069. |
| Data folder of the web API | Container: files outside the workspace | Which notification a person read, what a person put aside and until when, and which notification went to which channel. Beside the folders of the workspaces it holds `workspaces.json`, the list of the workspaces that people opened in the web UI: ADR-0069. Losing it loses no run and no decision: ADR-0037. |
| Rules file | Container: file of the workspace | The rules of the notifications, under version control with the workspace. The operator lists it among the protected paths of the runner settings: ADR-0037, ADR-0044. |
| Sign-in proxy | External system | Sets the header that names the person. Without it the web API listens on the local machine only: ADR-0036. |
| Chat channel | External system | One address that takes a message as an HTTP request. The address is given to the program when it starts and is in no file of the workspace. |

The program `factory` and the web API are two programs with the same engine inside. They share nothing while they run but the files: the run store, the workspace and the repository. A run of one is seen by the other through its record, and a request to stop reaches a run of either through a file of its record: ADR-0039.

## The browser extension

The browser extension is a container of its own that runs in the browser of the requester. It reaches the factory only through what exists: a pipeline of the forge, or the web API. Its parts are in [the components of the extension](c3-extension-components.md).

```mermaid
flowchart TB
    requester["Requester<br/>[Person]"]

    subgraph browser["Browser of the requester"]
        panel["Panel<br/>[Container: content script on a page of the ticket system]<br/>The button, the graph, the overlay"]
        worker["Service worker<br/>[Container: script of the extension]<br/>Every call to the forge, the web API<br/>and the comments of the ticket system"]
        settings["Settings and runs<br/>[Container: local storage of the extension]<br/>Addresses, projects, and the run of each ticket"]
    end

    tickets["Ticket system<br/>[External system: Jira Data Center]"]
    forge["Forge<br/>[External system: GitLab]"]
    jobs["Pipeline jobs<br/>[Container: GitLab CI YAML]"]
    webapi["Web API<br/>[Container: Go, program factory-api]"]

    requester -->|presses the button, reads the graph| panel
    panel -->|reads the ticket, as a request of the page| tickets
    panel -->|asks to start, asks for the state| worker
    worker -->|reads and writes| settings
    worker -->|starts a pipeline, reads jobs, the log and the merge request, with the session of the browser| forge
    worker -->|writes the comment of a run, with the session of the browser| tickets
    worker -->|or starts a run and reads it| webapi
    forge -->|runs| jobs
```

| Element | Kind | What it does |
|---|---|---|
| Panel | Container: content script | Lives in a shadow root on the page of a ticket. Reads the ticket from inside the page, shows the button and the graph, and asks the service worker for everything else: ADR-0059. |
| Service worker | Container: script of the extension | Makes every request to the forge, to the web API and to the comments of the ticket system, with the cookies of the browser: ADR-0056. An alarm wakes it once a minute while a run is at work: ADR-0060. |
| Settings and runs | Container: local storage of the extension | The addresses, the projects and the choices of the person, and for each ticket its run with the last state. No secret: BR-0802. Losing it loses no run: the pipeline and the comment stay. |

## Several runs at once

The engine, the commands of `factory` and the web API have this part. The web UI, the workbench and the browser extension do not show it yet: the open items say what is left. A run works in one workspace, and a workspace holds one run at work. A second run at the same time works in a run workspace: a worktree of the same repository that the engine makes for that run. The workspace in which the run was asked for is its home workspace.

```mermaid
flowchart TB
    requester["Requester<br/>[Person]"]

    subgraph repository["One repository"]
        home["Home workspace<br/>[Folder: the checkout of the person]"]
        homestore[("Run store of the home workspace<br/>[.factory/]")]
        rw1["Run workspace of run A<br/>[Folder: a worktree at the commit of the home workspace]"]
        store1[("Run store of run A<br/>[.factory/ with the lock and the name of the home workspace]")]
        rw2["Run workspace of run B<br/>[Folder: a worktree]"]
        store2[("Run store of run B<br/>[.factory/]")]
        git[("Repository<br/>[one object store, the branches of the runs]")]
    end

    faces["factory, or the web API<br/>[Program]"]

    requester -->|starts a run and asks for a run workspace| faces
    faces -->|the operations: read the limit, count the locks| homestore
    faces -->|the operations: add a worktree, copy the installed packages| rw1
    faces -->|a runner works in, and holds the lock of| store1
    faces -->|a second runner works in, and holds the lock of| store2
    rw1 -->|the release commit on factory/run A| git
    rw2 -->|the release commit on factory/run B| git
    home -->|shares| git
    faces -->|when a run workspace is removed: moves the records to| homestore
```

| Element | Kind | What it does |
|---|---|---|
| Home workspace | Container: folder | The workspace in which a person asks for a run. Its runner settings hold `max_runs`, the limit of the runs at once, which is 1 without the value: ADR-0065. It can hold changes that are not committed while runs work in its run workspaces. |
| Run workspace | Container: folder, a worktree | A workspace in full that the engine makes for one run: the files of the commit of the home workspace, and a copy of what the package manager installed there. It is in a folder beside the root of the repository. Every operation works in it as in any workspace: ADR-0064. |
| Lock | Container: file of a run store | Held by the runner from the start of a run until it ends, stops or waits. The operating system frees it when the program dies. It says that a run is at work, and the engine counts the locks against the limit: ADR-0065. |
| Run store of a run workspace | Container: files | The record of the run while its run workspace exists, and the name of its home workspace. When the run workspace is removed, the engine moves the records and the decisions to the run store of the home workspace first: ADR-0067. |
| Web API | Container: Go, program `factory-api` | Serves each home workspace that the operator names, with its run workspaces, below an id of the workspace. A path without an id means the first: ADR-0066. |

A job of the pipeline has one checkout and starts one run in it. It asks for no run workspace, so nothing here changes how a pipeline runs: BR-0224.

## Decisions

- [ADR-0005](../adr/ADR-0005-the-engine-is-one-go-program.md): why the engine is one Go binary, and the programs of the packages are not part of it.
- [ADR-0029](../adr/ADR-0029-the-repository-is-a-monorepo-of-modules.md): why the engine is built from three Go modules.
- [ADR-0031](../adr/ADR-0031-the-web-ui-is-a-package-of-its-own.md): why the web UI is a package that no Go module imports or builds.
- [ADR-0033](../adr/ADR-0033-the-web-ui-reaches-the-engine-through-a-web-api-of-its-own.md): why the web API is a module and a program of its own.
- [ADR-0034](../adr/ADR-0034-the-web-api-is-a-third-face-of-the-one-layer-of-operations.md): why the web API reaches the stores only through the operations.
- [ADR-0037](../adr/ADR-0037-the-web-api-serves-one-workspace-and-keeps-its-own-state-outside-the-run-store.md): why the web API keeps its state outside the run store. ADR-0066 supersedes it and keeps that half.
- [ADR-0063](../adr/ADR-0063-several-runs-work-at-once-each-in-a-workspace-of-its-own.md): why several runs work at once only with a workspace each.
- [ADR-0064](../adr/ADR-0064-a-run-workspace-is-a-worktree-with-the-packages-of-its-home-workspace.md): why a run workspace is a worktree that holds a workspace in full.
- [ADR-0065](../adr/ADR-0065-a-lock-says-that-a-run-is-at-work-and-the-runner-settings-limit-the-runs-at-once.md): why a lock says that a run is at work.
- [ADR-0066](../adr/ADR-0066-the-web-api-serves-the-workspaces-that-the-operator-names.md): why one web API serves several workspaces.
- [ADR-0067](../adr/ADR-0067-the-records-of-a-run-workspace-move-to-its-home-workspace-when-it-is-removed.md): why the records move home when a run workspace is removed.
- [ADR-0006](../adr/ADR-0006-packages-come-from-apm.md): why APM fills `apm_modules/`, `.claude/` and the lockfile.
- [ADR-0008](../adr/ADR-0008-a-validator-speaks-json.md): why a check is a program that reads and prints JSON.
- [ADR-0009](../adr/ADR-0009-agents-and-judges-run-on-claude-code.md): why the engine starts the Claude Code CLI for agents and judges.
- [ADR-0011](../adr/ADR-0011-gate-integrity.md): why the engine hashes `apm_modules/`, `.claude/`, `.factory/` and the other protected paths.
- [ADR-0012](../adr/ADR-0012-runner-settings-in-their-own-file.md): why the runner settings are a file of their own.
- [ADR-0013](../adr/ADR-0013-the-run-record-is-files.md): why the run store is files under `.factory/runs/`.
- [ADR-0014](../adr/ADR-0014-an-approval-is-a-check-bound-to-content.md): why approvals are files under `.factory/approvals/`.
- [ADR-0016](../adr/ADR-0016-the-pipeline-is-a-package.md): why the pipeline jobs are a package and the engine names no forge.
- [ADR-0017](../adr/ADR-0017-one-layer-of-operations.md): why the commands and the workbench are two faces of one program.
- [ADR-0020](../adr/ADR-0020-deterministic-work-is-an-action.md): why a package can ship action programs.
- [ADR-0021](../adr/ADR-0021-the-engine-owns-the-task-ledger.md): why the task snapshots are hidden refs.
- [ADR-0026](../adr/ADR-0026-the-factory-definition-is-a-package.md): why the factory definition is in the installed packages.
- [ADR-0027](../adr/ADR-0027-the-summary-is-an-engine-command.md): why the summary goes into the release commit and the merge request.
- [ADR-0054](../adr/ADR-0054-an-attempt-is-a-fresh-session-that-may-get-prompts-of-a-person.md): why the agent of a step does not load `.claude/`, and what a person may add to its session.
- [ADR-0055](../adr/ADR-0055-a-browser-extension-starts-a-run-from-a-ticket.md): why the browser extension is a package of its own outside the factory.
- [ADR-0056](../adr/ADR-0056-the-extension-acts-with-the-sessions-of-the-browser.md): why the extension keeps no token.
- [ADR-0058](../adr/ADR-0058-the-extension-reaches-the-web-api-as-a-program-of-the-person.md): why the web API lets a request of the extension through.
