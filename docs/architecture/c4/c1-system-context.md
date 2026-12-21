# System context

This view shows Baukasten Factory as one box, the people who use it and the systems it works with. It is level 1 of the C4 model, the system context. It is for anyone who meets the factory for the first time: an operator who sets it up, a team that writes a package, a person who asks for a change or reviews it. The names of the people and the systems are the actors of the [requirements](../../requirements/actors/). The coding agent, the judge model and the analyst model are three roles, and today one product plays all three: the Claude Code CLI.

```mermaid
flowchart TB
    operator["Factory operator<br/>[Person]"]
    author["Package author<br/>[Person]"]
    requester["Requester<br/>[Person]"]
    approver["Approver<br/>[Person]"]
    reviewer["Reviewer<br/>[Person]"]

    factory["Baukasten Factory<br/>[Software system]<br/>Sends a change through steps.<br/>An agent works, a gate checks."]

    agent["Coding agent<br/>[External system: Claude Code CLI]"]
    judge["Judge model<br/>[External system: Claude Code CLI]"]
    analyst["Analyst model<br/>[External system: Claude Code CLI]"]
    apm["Package manager<br/>[External system: APM]"]
    git["Version control<br/>[External system: git]"]
    pipeline["Pipeline<br/>[External system: GitLab CI]"]
    forge["Forge<br/>[External system: GitLab]"]

    operator -->|writes the steps and the limits, validates the factory| factory
    operator -->|installs the packages| apm
    author -->|provides a package with its contract| apm
    apm -->|installs and locks the packages| factory
    requester -->|gives an intent, starts and watches a run| factory
    approver -->|approves or rejects at a gate| factory
    factory -->|starts a session with the brief of a step| agent
    agent -->|edits the workspace, returns a report| factory
    factory -->|sends a rubric and artifacts, gets a score and findings| judge
    factory -->|sends a ticket or the turns of an interview, gets an intent or a question| analyst
    factory -->|reads the base commit, keeps task snapshots, commits the release| git
    forge -->|starts a pipeline for a request or a branch of a run| pipeline
    pipeline -->|runs the factory and its gates without a terminal| factory
    pipeline -->|pushes the branch of the run, opens the merge request| forge
    forge -->|hosts the repository| git
    reviewer -->|reviews, approves and merges the merge request| forge
```

| Element | Kind | What it does |
|---|---|---|
| Factory operator | Person | Writes the factory definition and the runner settings: the loops, the steps, the tools and the limits of cost. Installs the packages and validates the factory. |
| Package author | Person | Writes a package and its contract: the components and the steps they extend. Cannot add, remove or reorder steps. |
| Requester | Person | Says what to build, as a sentence or an intent. Starts a run, watches it and continues it after it stopped. |
| Approver | Person | Approves or rejects the approval checks of a gate, on this machine. Only installed with the package `sign-off`. |
| Reviewer | Person | Reviews the merge request, with the summary of the run in its description. Not part of the factory. |
| Baukasten Factory | Software system | Assembles the factory from the installed packages and sends a change through its steps. At each step an agent works and a gate checks. A failed gate sends its findings back to the work. |
| Coding agent | External system | Does the work of a step in a fresh headless session. Today: the Claude Code CLI. |
| Judge model | External system | Scores artifacts against the rubric of a judge, with no tools. Today: the Claude Code CLI. |
| Analyst model | External system | Drafts an intent from a ticket and asks the questions of an interview. Today: the Claude Code CLI. |
| Package manager | External system | Installs the packages under `apm_modules/` and writes `apm.lock.yaml`. Today: APM. The factory reads what it installed and never starts it. |
| Version control | External system | Holds the workspace and its history: the commit a run starts from, the snapshots of the tasks and the release commit on the branch `factory/<run id>`. Today: git. |
| Pipeline | External system | Runs the factory without a terminal, runs the validators of every gate again on a clean machine, and opens the merge request. Approves and merges nothing. Today: GitLab CI, with the jobs of the package `gitlab-pipeline`. |
| Forge | External system | Hosts the repository, starts the pipelines and holds the merge request and the rules of who may approve and merge. Today: GitLab. |

The factory itself does not push and opens no merge request. The pipeline does both. Without the packages `git-release` and `gitlab-pipeline`, the run ends on the machine of the requester, and the pipeline, the forge and the reviewer take no part.

## With the web UI

The web UI and the web API are built as far as phase 7 of the roadmap, without email and push: a person sees the factory and a run in a browser, also on a tablet and on a phone, starts, stops and continues a run, prompts the agent of a session that runs, decides what waits for a person, sees the costs and sets the cost limits, sees the packages on each step, adds or removes a package and packs a skill onto a step, and is told what needs a person, in the web UI and in a chat channel. Email and push are planned. With the web UI the system got two more neighbours, and the people reach the factory through a browser as well. The diagram shows only what is new.

```mermaid
flowchart TB
    people["Requester, approver,<br/>factory operator, package author<br/>[Person]"]

    proxy["Sign-in proxy<br/>[External system: of the operator]"]
    factory["Baukasten Factory<br/>[Software system]<br/>Now with a web UI and a web API"]
    apm["Package manager<br/>[External system: APM]"]
    chat["Chat channel<br/>[External system]"]

    people -->|open the web UI in a browser| proxy
    proxy -->|signs the person in, names the person with every request| factory
    factory -->|lists marketplaces, installs and removes a package| apm
    factory -->|posts what waits for a person, with a link to the web UI| chat
    chat -->|shows the message to a team| people
```

| Element | Kind | What it does |
|---|---|---|
| Sign-in proxy | External system | Signs a person in by the rules of the operator and names the person to the web API. The factory has no login: ADR-0036. On the local machine there is none, and the name comes from the settings of version control. |
| Chat channel | External system | Takes a message at an address that the operator gives. A message only tells: ADR-0044. |
| Package manager | External system | The web API starts it to list a marketplace and to add or remove a package: ADR-0042. The engine still never starts it. |

## With the browser extension

The browser extension lets a requester start a run from a ticket and watch it there (UC-0801 to UC-0804). It is a client outside the factory: it does what a person does by hand on the ticket system and on the forge. With it the system got one more neighbour, the ticket system. The diagram shows only what is new.

```mermaid
flowchart TB
    requester["Requester<br/>[Person]"]

    ext["Browser extension<br/>[Part of the repository, runs in the browser of the requester]"]
    tickets["Ticket system<br/>[External system: Jira Data Center]"]
    forge["Forge<br/>[External system: GitLab]"]
    pipeline["Pipeline<br/>[External system: GitLab CI]"]
    factory["Baukasten Factory<br/>[Software system]"]

    requester -->|reads a ticket, presses the button| tickets
    ext -->|shows its panel on the ticket, reads the ticket, writes the comment of a run| tickets
    ext -->|starts a pipeline with the request, reads its jobs, their log and the merge request| forge
    ext -->|or sends the request to the web API and reads the run| factory
    forge -->|starts the pipeline| pipeline
    pipeline -->|runs the factory without a terminal| factory
```

| Element | Kind | What it does |
|---|---|---|
| Browser extension | Part of the repository | The package `extension/`. Shows a panel on a ticket, starts a run from the ticket, draws the run as a graph and writes its state to one comment of the ticket. It acts under the sessions of the requester in the browser and keeps no token: ADR-0055, ADR-0056. |
| Ticket system | External system | Holds the tickets and their comments. Today: Jira Data Center. Nothing of the factory but the extension names it. |

## Decisions

- [ADR-0002](../adr/ADR-0002-the-factory-owns-the-steps.md): why the operator owns the steps and the package author only extends them.
- [ADR-0006](../adr/ADR-0006-packages-come-from-apm.md): why the packages come from APM, and what its lockfile gives.
- [ADR-0009](../adr/ADR-0009-agents-and-judges-run-on-claude-code.md): why the coding agent and the judge model are the Claude Code CLI.
- [ADR-0014](../adr/ADR-0014-an-approval-is-a-check-bound-to-content.md): why the approver decides at a gate, for the content of its files.
- [ADR-0015](../adr/ADR-0015-review-in-the-merge-request.md): why the reviewer is in the merge request and the factory ends with a commit.
- [ADR-0016](../adr/ADR-0016-the-pipeline-is-a-package.md): why the pipeline and not the factory talks to the forge.
- [ADR-0021](../adr/ADR-0021-the-engine-owns-the-task-ledger.md): why the factory keeps snapshots of the tasks in version control.
- [ADR-0024](../adr/ADR-0024-the-request-is-an-intent-file.md): why the requester gives an intent.
- [ADR-0033](../adr/ADR-0033-the-web-ui-reaches-the-engine-through-a-web-api-of-its-own.md): why the web UI reaches the engine through a web API.
- [ADR-0036](../adr/ADR-0036-the-environment-of-the-operator-signs-the-person-in.md): why a proxy of the operator signs the person in.
- [ADR-0044](../adr/ADR-0044-notifications-belong-to-the-web-api-and-only-tell.md): why a message in a chat channel decides nothing.
- [ADR-0055](../adr/ADR-0055-a-browser-extension-starts-a-run-from-a-ticket.md): why a browser extension starts a run from a ticket, and why it is outside the factory.
- [ADR-0060](../adr/ADR-0060-the-extension-reports-a-run-in-one-comment-of-the-ticket.md): why the state of a run is one comment of the ticket.
