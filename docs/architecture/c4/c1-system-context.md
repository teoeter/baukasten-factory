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

## Decisions

- [ADR-0002](../adr/ADR-0002-the-factory-owns-the-steps.md): why the operator owns the steps and the package author only extends them.
- [ADR-0006](../adr/ADR-0006-packages-come-from-apm.md): why the packages come from APM, and what its lockfile gives.
- [ADR-0009](../adr/ADR-0009-agents-and-judges-run-on-claude-code.md): why the coding agent and the judge model are the Claude Code CLI.
- [ADR-0014](../adr/ADR-0014-an-approval-is-a-check-bound-to-content.md): why the approver decides at a gate, for the content of its files.
- [ADR-0015](../adr/ADR-0015-review-in-the-merge-request.md): why the reviewer is in the merge request and the factory ends with a commit.
- [ADR-0016](../adr/ADR-0016-the-pipeline-is-a-package.md): why the pipeline and not the factory talks to the forge.
- [ADR-0021](../adr/ADR-0021-the-engine-owns-the-task-ledger.md): why the factory keeps snapshots of the tasks in version control.
- [ADR-0024](../adr/ADR-0024-the-request-is-an-intent-file.md): why the requester gives an intent.
