# Components of the engine

This view shows the Go packages of the engine, the program `factory`, and how they depend on each other. It is level 3 of the C4 model: the components of one container. It is for a person who changes the engine and wants to know which package to read first and what a change can reach. Every arrow between packages is an import that `go list` shows, run on the branch of this view:

```sh
go list -f '{{.ImportPath}}: {{join .Imports " "}}' ./cmd/... ./internal/... ./schemas \
  | tr ' ' '\n' | grep -E 'baukasten-factory|:$' | sed 's|github.com/teoeter/baukasten-factory/||'
```

The command lists the imports of the code, not of the tests. The packages fall into nine groups. The first diagram shows the groups, with an arrow from one group to another where a package of the first imports a package of the second. The label says how many such imports there are. The table [Imports](#imports) lists every one.

```mermaid
flowchart TB
  ENTRY["Entry<br/>[Group: cmd/factory]"]
  FACES["Faces<br/>[Group: internal/cli, internal/tui, internal/ui]"]
  OPS["Operations<br/>[Group: internal/ops]"]
  RUN["Run<br/>[Group: internal/runner, internal/prompt, internal/runcfg,<br/>internal/action, internal/agent, internal/agent/claudecli,<br/>internal/guard, internal/ledger, internal/journal, internal/progress]"]
  GATE["Gate<br/>[Group: internal/gate, internal/check,<br/>internal/check/claudecli, internal/step, internal/assembly]"]
  MODEL["Model<br/>[Group: internal/factory, internal/contract,<br/>internal/apm, internal/schema, schemas]"]
  REPORTS["Reports<br/>[Group: internal/report, internal/stats]"]
  INTENT["Intent<br/>[Group: internal/intent, internal/intent/claudecli]"]
  TEST["Test support<br/>[Group: internal/factorytest]"]

  ENTRY -->|1 import| FACES
  FACES -->|2 imports| OPS
  FACES -->|9 imports| RUN
  FACES -->|7 imports| GATE
  FACES -->|5 imports| MODEL
  FACES -->|2 imports| REPORTS
  FACES -->|2 imports| INTENT
  OPS -->|8 imports| RUN
  OPS -->|5 imports| GATE
  OPS -->|3 imports| MODEL
  OPS -->|1 import| REPORTS
  OPS -->|2 imports| INTENT
  RUN -->|10 imports| GATE
  RUN -->|11 imports| MODEL
  RUN -->|1 import| REPORTS
  REPORTS -->|3 imports| RUN
  REPORTS -->|5 imports| GATE
  REPORTS -->|1 import| MODEL
  GATE -->|10 imports| MODEL
  TEST -->|1 import| RUN
  TEST -->|1 import| GATE
  TEST -->|1 import| INTENT
```

No package of the groups gate and model imports a package of the groups run, operations, faces or reports. Run and reports import each other, but no two packages do: `internal/runner` imports `internal/report`, and `internal/report` imports `internal/journal` and `internal/progress`, and `internal/stats` imports `internal/journal`.

The second diagram shows the packages of the entry, the faces, the operations, the reports, the intent and the test support, with every import between the packages it shows.

```mermaid
flowchart TB
  subgraph GENTRY["Entry"]
    CMD["cmd/factory<br/>[Component: Go package main]"]
  end
  subgraph GFACES["Faces"]
    CLI["internal/cli<br/>[Component: Go package, Cobra]"]
    TUI["internal/tui<br/>[Component: Go package, Bubble Tea]"]
    UI["internal/ui<br/>[Component: Go package, Bubble Tea]"]
  end
  subgraph GOPS["Operations"]
    OPS2["internal/ops<br/>[Component: Go package]"]
  end
  subgraph GREPORTS["Reports"]
    REPORT["internal/report<br/>[Component: Go package]"]
    STATS["internal/stats<br/>[Component: Go package]"]
  end
  subgraph GINTENT["Intent"]
    INT["internal/intent<br/>[Component: Go package]"]
    INTCLI["internal/intent/claudecli<br/>[Component: Go package]"]
  end
  subgraph GTEST["Test support"]
    FT["internal/factorytest<br/>[Component: Go package]"]
  end

  CMD -->|imports| CLI
  CLI -->|imports| TUI
  CLI -->|imports| UI
  CLI -->|imports| OPS2
  CLI -->|imports| INT
  CLI -->|imports| REPORT
  CLI -->|imports| STATS
  TUI -->|imports| UI
  TUI -->|imports| OPS2
  TUI -->|imports| INT
  OPS2 -->|imports| INT
  OPS2 -->|imports| INTCLI
  OPS2 -->|imports| REPORT
  INTCLI -->|imports| INT
  FT -->|imports| INT
```

The third diagram shows the packages of the groups run, gate and model. It draws the imports inside each group. The imports from one of these groups to another are the three arrows between the groups. The table [Imports](#imports) names them.

```mermaid
flowchart TB
  subgraph GRUN["Run"]
    RUNNER["internal/runner<br/>[Component: Go package]"]
    PROMPT["internal/prompt<br/>[Component: Go package]"]
    RUNCFG["internal/runcfg<br/>[Component: Go package]"]
    ACTION["internal/action<br/>[Component: Go package]"]
    AGENT["internal/agent<br/>[Component: Go package]"]
    AGENTCLI["internal/agent/claudecli<br/>[Component: Go package]"]
    GUARD["internal/guard<br/>[Component: Go package]"]
    LEDGER["internal/ledger<br/>[Component: Go package]"]
    JOURNAL["internal/journal<br/>[Component: Go package]"]
    PROGRESS["internal/progress<br/>[Component: Go package]"]
  end
  subgraph GGATE["Gate"]
    GATE2["internal/gate<br/>[Component: Go package]"]
    CHECK["internal/check<br/>[Component: Go package]"]
    CHECKCLI["internal/check/claudecli<br/>[Component: Go package]"]
    STEP["internal/step<br/>[Component: Go package]"]
    ASSEMBLY["internal/assembly<br/>[Component: Go package]"]
  end
  subgraph GMODEL["Model"]
    FACTORY["internal/factory<br/>[Component: Go package]"]
    CONTRACT["internal/contract<br/>[Component: Go package]"]
    APM["internal/apm<br/>[Component: Go package]"]
    SCHEMA["internal/schema<br/>[Component: Go package]"]
    SCHEMAS["schemas<br/>[Component: Go package, embedded YAML]"]
  end

  RUNNER -->|imports| PROMPT
  RUNNER -->|imports| RUNCFG
  RUNNER -->|imports| ACTION
  RUNNER -->|imports| AGENT
  RUNNER -->|imports| GUARD
  RUNNER -->|imports| LEDGER
  RUNNER -->|imports| JOURNAL
  RUNNER -->|imports| PROGRESS
  AGENTCLI -->|imports| AGENT
  PROGRESS -->|imports| JOURNAL
  ASSEMBLY -->|imports| GATE2
  GATE2 -->|imports| CHECK
  CHECKCLI -->|imports| CHECK
  APM -->|imports| CONTRACT
  CONTRACT -->|imports| SCHEMA
  CONTRACT -->|imports| SCHEMAS
  FACTORY -->|imports| SCHEMA
  FACTORY -->|imports| SCHEMAS
  GRUN -->|10 imports| GGATE
  GRUN -->|11 imports| GMODEL
  GGATE -->|10 imports| GMODEL
```

The fourth diagram shows where the engine leaves the program. Three packages named `claudecli` are the adapters to the Claude Code CLI. Each one implements an interface of the engine, and only `internal/ops` creates them. The other packages start programs too: the checks and the actions of the packages, and git.

```mermaid
flowchart LR
  OPS3["internal/ops<br/>[Component: Go package]"]
  AGENT3["internal/agent<br/>[Component: Go package]"]
  AGENTCLI3["internal/agent/claudecli<br/>[Component: Go package]"]
  CHECK3["internal/check<br/>[Component: Go package]"]
  CHECKCLI3["internal/check/claudecli<br/>[Component: Go package]"]
  INT3["internal/intent<br/>[Component: Go package]"]
  INTCLI3["internal/intent/claudecli<br/>[Component: Go package]"]
  ACTION3["internal/action<br/>[Component: Go package]"]
  GATE3["internal/gate<br/>[Component: Go package]"]
  CA["Coding agent<br/>[System: Claude Code CLI]"]
  JM["Judge model<br/>[System: Claude Code CLI]"]
  AM["Analyst model<br/>[System: Claude Code CLI]"]
  VC["Version control<br/>[System: git]"]
  PROG["Validators and actions of the packages<br/>[Program: started with exec]"]

  OPS3 -->|creates the agent of a run| AGENTCLI3
  OPS3 -->|creates the judge| CHECKCLI3
  OPS3 -->|creates the analyst| INTCLI3
  AGENTCLI3 -->|implements Agent| AGENT3
  CHECKCLI3 -->|implements Judge| CHECK3
  INTCLI3 -->|implements Analyst| INT3
  AGENTCLI3 -->|task and system prompt, one headless session| CA
  CHECKCLI3 -->|rubric and artifacts, asks for a verdict| JM
  INTCLI3 -->|ticket or interview, asks for an intent| AM
  CHECK3 -->|artifacts as JSON on stdin| PROG
  ACTION3 -->|the same protocol, replies ok| PROG
  OPS3 -->|reads the start commit and the uncommitted files| VC
  GATE3 -->|reads the diff against the base| VC
```

| Element | Kind | What it does |
|---|---|---|
| Entry | Group | The `main` package of the program. |
| Faces | Group | What a person or a pipeline sees: the commands, the workbench and the live view. |
| Operations | Group | What a person or a pipeline can ask the factory to do, shared by the faces. |
| Run | Group | Runs a change through the factory: agents, actions, prompts, settings, integrity, tasks, record and events. |
| Gate | Group | Resolves what a step loads and which checks its gate runs, and runs them. |
| Model | Group | Loads and validates the factory definition, the contracts and the installed packages. |
| Reports | Group | Prints plans, briefs, gate results and runs, and sums up the runs of a workspace. |
| Intent | Group | The change request as a file, and the model that helps to write it. |
| Test support | Group | A small factory for the tests of the packages that drive the engine. |
| `cmd/factory` | Go package | The entry point. It hands the arguments to `internal/cli` and exits with its code. |
| `internal/cli` | Go package | Implements the command `factory` and its subcommands, with Cobra. |
| `internal/tui` | Go package | The workbench: the factory as a full-screen program for a person at a terminal. It calls `internal/ops`. |
| `internal/ui` | Go package | The live view of a run: a tree that fills in from the events of the run. |
| `internal/ops` | Go package | Opens a workspace, starts and continues a run, decides an approval, works with intents, shows the plan. It prints nothing and reads no flags. It creates the three `claudecli` adapters. |
| `internal/runner` | Go package | For every step it starts an agent with the brief, runs the actions and the gate, and sends the findings of a failed gate back to the work. |
| `internal/prompt` | Go package | Writes what the agent of a step is told: the system prompt and the task. |
| `internal/runcfg` | Go package | Loads `runner.yaml`: how the runner starts the agent of each step. |
| `internal/action` | Go package | Runs an action, the deterministic work a package gives to a step. |
| `internal/agent` | Go package | Defines the interface `Agent`: one session that gets a task, changes files and ends with a report. |
| `internal/agent/claudecli` | Go package | The adapter that implements `Agent` with one headless session of the Claude Code CLI per task. |
| `internal/guard` | Go package | Detects changes to the files an agent must not touch. |
| `internal/ledger` | Go package | Reads a task file, checks it and puts its tasks in the order the engine runs them. |
| `internal/journal` | Go package | Records a run on disk under `.factory/runs/<id>/`, so that it can be read and continued. |
| `internal/progress` | Go package | Defines the events of a run and the sink that receives them. |
| `internal/gate` | Go package | Decides which checks run at a gate and computes its verdict. It reads the diff of the change with git. |
| `internal/check` | Go package | Runs one check: a validator, a judge or an approval. It defines the interface `Judge`. |
| `internal/check/claudecli` | Go package | The adapter that implements `Judge` with a structured call of the Claude Code CLI. |
| `internal/step` | Go package | Resolves the skills and instructions of a step: the brief. |
| `internal/assembly` | Go package | Puts the factory of a workspace together and checks that every package a contract or a step requires is installed. |
| `internal/factory` | Go package | Loads a factory definition: its loops and steps. |
| `internal/contract` | Go package | Loads the `contract.yaml` of an installed package. |
| `internal/apm` | Go package | Finds the APM packages installed in a workspace and loads their contracts. |
| `internal/schema` | Go package | Validates YAML documents against JSON Schemas written in YAML. |
| `schemas` | Go package | Embeds the schemas of the format. |
| `internal/report` | Go package | Prints plans, step briefs, gate results and runs for people and for machines. |
| `internal/stats` | Go package | Sums up the recorded runs of a workspace. |
| `internal/intent` | Go package | The intent: its template, its rules and the interface `Analyst`. |
| `internal/intent/claudecli` | Go package | The adapter that implements `Analyst` with a call of the Claude Code CLI. |
| `internal/factorytest` | Go package | Builds a factory in a temporary workspace, with stand-ins for the agent and the judge. Only tests import it: those of `internal/cli`, `internal/gate`, `internal/ops`, `internal/runner` and `internal/tui`. |
| Coding agent | System | Does the work of a step. Today: the Claude Code CLI. |
| Judge model | System | Scores artifacts against a rubric. Today: the Claude Code CLI. |
| Analyst model | System | Drafts an intent from a ticket and asks the questions of an interview. Today: the Claude Code CLI. |
| Version control | System | Holds the workspace and its history. Today: git. |
| Validators and actions of the packages | Program | The programs that the contracts name under `run.exec`. They read JSON on stdin and reply with JSON. |

## Imports

Every import of a package of the engine, from the output of the command at the top. The group of each package is in the table of elements.

| Package | Imports |
|---|---|
| `cmd/factory` | `internal/cli` |
| `internal/action` | `internal/check`, `internal/step` |
| `internal/agent` | None. |
| `internal/agent/claudecli` | `internal/agent` |
| `internal/apm` | `internal/contract` |
| `internal/assembly` | `internal/apm`, `internal/contract`, `internal/factory`, `internal/gate` |
| `internal/check` | `internal/contract` |
| `internal/check/claudecli` | `internal/check` |
| `internal/cli` | `internal/agent`, `internal/check`, `internal/factory`, `internal/gate`, `internal/intent`, `internal/journal`, `internal/ops`, `internal/progress`, `internal/report`, `internal/runner`, `internal/stats`, `internal/step`, `internal/tui`, `internal/ui` |
| `internal/contract` | `internal/schema`, `schemas` |
| `internal/factory` | `internal/schema`, `schemas` |
| `internal/factorytest` | `internal/agent`, `internal/check`, `internal/intent` |
| `internal/gate` | `internal/apm`, `internal/check`, `internal/contract`, `internal/factory` |
| `internal/guard` | None. |
| `internal/intent` | None. |
| `internal/intent/claudecli` | `internal/intent` |
| `internal/journal` | `internal/check`, `internal/factory`, `internal/gate` |
| `internal/ledger` | `internal/schema`, `schemas` |
| `internal/ops` | `internal/action`, `internal/agent`, `internal/agent/claudecli`, `internal/apm`, `internal/assembly`, `internal/check`, `internal/check/claudecli`, `internal/contract`, `internal/factory`, `internal/gate`, `internal/guard`, `internal/intent`, `internal/intent/claudecli`, `internal/journal`, `internal/progress`, `internal/report`, `internal/runcfg`, `internal/runner`, `internal/step` |
| `internal/progress` | `internal/factory`, `internal/gate`, `internal/journal` |
| `internal/prompt` | `internal/contract`, `internal/factory`, `internal/gate`, `internal/step` |
| `internal/report` | `internal/check`, `internal/contract`, `internal/gate`, `internal/journal`, `internal/progress`, `internal/step` |
| `internal/runcfg` | `internal/factory`, `internal/schema`, `schemas` |
| `internal/runner` | `internal/action`, `internal/agent`, `internal/apm`, `internal/check`, `internal/factory`, `internal/gate`, `internal/guard`, `internal/journal`, `internal/ledger`, `internal/progress`, `internal/prompt`, `internal/report`, `internal/runcfg`, `internal/step` |
| `internal/schema` | None. |
| `internal/stats` | `internal/check`, `internal/gate`, `internal/journal` |
| `internal/step` | `internal/apm`, `internal/contract`, `internal/factory` |
| `internal/tui` | `internal/check`, `internal/contract`, `internal/factory`, `internal/gate`, `internal/intent`, `internal/journal`, `internal/ops`, `internal/progress`, `internal/runner`, `internal/ui` |
| `internal/ui` | `internal/check`, `internal/contract`, `internal/factory`, `internal/gate`, `internal/journal`, `internal/progress` |
| `schemas` | None. |

The faces do not reach the run through `internal/ops` alone. `internal/cli` and `internal/tui` also import `internal/runner`, for its type `Options`, and the packages of the record and the events, to show a run.

## Decisions

- ADR-0005: why the engine is one Go program, with every part a package under `internal/`.
- ADR-0008: how `internal/check` and `internal/action` talk to the programs of the packages.
- ADR-0009: why the agent, the judge and the analyst are interfaces with an adapter to the Claude Code CLI.
- ADR-0011: what `internal/guard` compares.
- ADR-0012: why `internal/runcfg` loads a file of its own.
- ADR-0013: why `internal/journal` writes the record of a run as files.
- ADR-0017: why `internal/cli` and `internal/tui` both call `internal/ops`.
- ADR-0020: why `internal/action` runs deterministic work with the protocol of a validator.
- ADR-0021: why `internal/ledger` reads the task file and the engine owns the status of a task.
- ADR-0024: why `internal/intent` treats the request as a file.
- ADR-0025: why the runner emits events through `internal/progress` and the views only read them.
