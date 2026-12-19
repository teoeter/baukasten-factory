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
| Pipeline | External system: GitLab CI | Runs the jobs, by default in the image `golang:1.26-bookworm`. |
| Forge | External system: GitLab | Receives the branch of the run and holds the merge request. |

The check and action programs speak JSON: the engine writes a request on stdin, the program prints a verdict or a reply on stdout. The field `exec` of the contract names the program. The engine compares the hashes of the protected paths before and after each session of an agent. A change ends the run without a retry.

## Decisions

- [ADR-0005](../adr/ADR-0005-the-engine-is-one-go-program.md): why the engine is one Go binary, and the programs of the packages are not part of it.
- [ADR-0029](../adr/ADR-0029-the-repository-is-a-monorepo-of-modules.md): why the engine is built from three Go modules.
- [ADR-0031](../adr/ADR-0031-the-web-ui-is-a-package-of-its-own.md): why the web UI is not a container of the factory yet. It shows no data of a run.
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
- [ADR-0028](../adr/ADR-0028-each-attempt-is-a-fresh-session.md): why the agent of a step does not load `.claude/`.
