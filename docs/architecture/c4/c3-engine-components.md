# Components of the engine

This view shows the Go packages of the engine, the program `factory`, and how they depend on each other. It is level 3 of the C4 model: the components of one container. It is for a person who changes the engine and wants to know which package to read first and what a change can reach. Every arrow between packages is an import that `go list` shows, run on the branch of this view:

```sh
for module in fgc core cli; do
  (cd "$module" && go list -f '{{.ImportPath}}: {{join .Imports " "}}' ./...)
done | tr ' ' '\n' | grep -E 'baukasten-factory|:$' | sed 's|github.com/teoeter/baukasten-factory/||'
```

## Modules

The packages live in three Go modules (ADR-0029). A module imports only the modules above it in this table, and the `go.mod` of each holds it:

| Module | Folder | Imports | What it holds |
|---|---|---|---|
| `.../fgc` | `fgc/` | No module of the repository | The format `fgc/v1alpha1`: the schemas, and the packages that load a contract and a factory definition. |
| `.../core` | `core/` | `fgc` | The engine without a terminal. A package that `cli` or `evals` imports is public. Every other one is under `core/internal/`. |
| `.../cli` | `cli/` | `core`, `fgc` | The program `factory`: the entry, and under `cli/internal/` the commands, the workbench and the live view. |

Bubble Tea, Lip Gloss and Cobra are in `cli/go.mod` only.

## Packages

The command lists the imports of the code, not of the tests. The packages fall into nine groups. The first diagram shows the groups, with an arrow from one group to another where a package of the first imports a package of the second. The label says how many such imports there are. The table [Imports](#imports) lists every one.

```mermaid
flowchart TB
  ENTRY["Entry<br/>[Group: cli/cmd/factory]"]
  FACES["Faces<br/>[Group: cli/internal/cli, cli/internal/tui, cli/internal/ui]"]
  OPS["Operations<br/>[Group: core/ops]"]
  RUN["Run<br/>[Group: core/runner, core/internal/prompt, core/internal/runcfg,<br/>core/internal/action, core/agent, core/agent/claudecli,<br/>core/internal/guard, core/internal/ledger, core/journal, core/progress]"]
  GATE["Gate<br/>[Group: core/gate, core/check,<br/>core/check/claudecli, core/step, core/internal/assembly]"]
  MODEL["Model<br/>[Group: fgc/factory, fgc/contract,<br/>core/internal/apm, fgc/schema, schemas]"]
  REPORTS["Reports<br/>[Group: core/report, core/stats]"]
  INTENT["Intent<br/>[Group: core/intent, core/intent/claudecli]"]
  TEST["Test support<br/>[Group: core/factorytest]"]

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

No package of the groups gate and model imports a package of the groups run, operations, faces or reports. Run and reports import each other, but no two packages do: `core/runner` imports `core/report`, and `core/report` imports `core/journal` and `core/progress`, and `core/stats` imports `core/journal`.

The second diagram shows the packages of the entry, the faces, the operations, the reports, the intent and the test support, with every import between the packages it shows.

```mermaid
flowchart TB
  subgraph GENTRY["Entry"]
    CMD["cli/cmd/factory<br/>[Component: Go package main]"]
  end
  subgraph GFACES["Faces"]
    CLI["cli/internal/cli<br/>[Component: Go package, Cobra]"]
    TUI["cli/internal/tui<br/>[Component: Go package, Bubble Tea]"]
    UI["cli/internal/ui<br/>[Component: Go package, Bubble Tea]"]
  end
  subgraph GOPS["Operations"]
    OPS2["core/ops<br/>[Component: Go package]"]
  end
  subgraph GREPORTS["Reports"]
    REPORT["core/report<br/>[Component: Go package]"]
    STATS["core/stats<br/>[Component: Go package]"]
  end
  subgraph GINTENT["Intent"]
    INT["core/intent<br/>[Component: Go package]"]
    INTCLI["core/intent/claudecli<br/>[Component: Go package]"]
  end
  subgraph GTEST["Test support"]
    FT["core/factorytest<br/>[Component: Go package]"]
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
    RUNNER["core/runner<br/>[Component: Go package]"]
    PROMPT["core/internal/prompt<br/>[Component: Go package]"]
    RUNCFG["core/internal/runcfg<br/>[Component: Go package]"]
    ACTION["core/internal/action<br/>[Component: Go package]"]
    AGENT["core/agent<br/>[Component: Go package]"]
    AGENTCLI["core/agent/claudecli<br/>[Component: Go package]"]
    GUARD["core/internal/guard<br/>[Component: Go package]"]
    LEDGER["core/internal/ledger<br/>[Component: Go package]"]
    JOURNAL["core/journal<br/>[Component: Go package]"]
    PROGRESS["core/progress<br/>[Component: Go package]"]
  end
  subgraph GGATE["Gate"]
    GATE2["core/gate<br/>[Component: Go package]"]
    CHECK["core/check<br/>[Component: Go package]"]
    CHECKCLI["core/check/claudecli<br/>[Component: Go package]"]
    STEP["core/step<br/>[Component: Go package]"]
    ASSEMBLY["core/internal/assembly<br/>[Component: Go package]"]
  end
  subgraph GMODEL["Model"]
    FACTORY["fgc/factory<br/>[Component: Go package]"]
    CONTRACT["fgc/contract<br/>[Component: Go package]"]
    APM["core/internal/apm<br/>[Component: Go package]"]
    SCHEMA["fgc/schema<br/>[Component: Go package]"]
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

The fourth diagram shows where the engine leaves the program. Three packages named `claudecli` are the adapters to the Claude Code CLI. Each one implements an interface of the engine, and only `core/ops` creates them. The other packages start programs too: the checks and the actions of the packages, and git.

```mermaid
flowchart LR
  OPS3["core/ops<br/>[Component: Go package]"]
  AGENT3["core/agent<br/>[Component: Go package]"]
  AGENTCLI3["core/agent/claudecli<br/>[Component: Go package]"]
  CHECK3["core/check<br/>[Component: Go package]"]
  CHECKCLI3["core/check/claudecli<br/>[Component: Go package]"]
  INT3["core/intent<br/>[Component: Go package]"]
  INTCLI3["core/intent/claudecli<br/>[Component: Go package]"]
  ACTION3["core/internal/action<br/>[Component: Go package]"]
  GATE3["core/gate<br/>[Component: Go package]"]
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
| `cli/cmd/factory` | Go package | The entry point. It hands the arguments to `cli/internal/cli` and exits with its code. |
| `cli/internal/cli` | Go package | Implements the command `factory` and its subcommands, with Cobra. |
| `cli/internal/tui` | Go package | The workbench: the factory as a full-screen program for a person at a terminal. It calls `core/ops`. |
| `cli/internal/ui` | Go package | The live view of a run: a tree that fills in from the events of the run. |
| `core/ops` | Go package | Opens a workspace, starts and continues a run, decides an approval, works with intents, shows the plan. It prints nothing and reads no flags. It creates the three `claudecli` adapters. |
| `core/runner` | Go package | For every step it starts an agent with the brief, runs the actions and the gate, and sends the findings of a failed gate back to the work. |
| `core/internal/prompt` | Go package | Writes what the agent of a step is told: the system prompt and the task. |
| `core/internal/runcfg` | Go package | Loads `runner.yaml`: how the runner starts the agent of each step. |
| `core/internal/action` | Go package | Runs an action, the deterministic work a package gives to a step. |
| `core/agent` | Go package | Defines the interface `Agent`: one session that gets a task, changes files and ends with a report. |
| `core/agent/claudecli` | Go package | The adapter that implements `Agent` with one headless session of the Claude Code CLI per task. |
| `core/internal/guard` | Go package | Detects changes to the files an agent must not touch. |
| `core/internal/ledger` | Go package | Reads a task file, checks it and puts its tasks in the order the engine runs them. |
| `core/journal` | Go package | Records a run on disk under `.factory/runs/<id>/`, so that it can be read and continued. |
| `core/progress` | Go package | Defines the events of a run and the sink that receives them. |
| `core/gate` | Go package | Decides which checks run at a gate and computes its verdict. It reads the diff of the change with git. |
| `core/check` | Go package | Runs one check: a validator, a judge or an approval. It defines the interface `Judge`. |
| `core/check/claudecli` | Go package | The adapter that implements `Judge` with a structured call of the Claude Code CLI. |
| `core/step` | Go package | Resolves the skills and instructions of a step: the brief. |
| `core/internal/assembly` | Go package | Puts the factory of a workspace together and checks that every package a contract or a step requires is installed. |
| `fgc/factory` | Go package | Loads a factory definition: its loops and steps. |
| `fgc/contract` | Go package | Loads the `contract.yaml` of an installed package. |
| `core/internal/apm` | Go package | Finds the APM packages installed in a workspace and loads their contracts. |
| `fgc/schema` | Go package | Validates YAML documents against JSON Schemas written in YAML. |
| `fgc/schemas` | Go package | Embeds the schemas of the format. |
| `core/report` | Go package | Prints plans, step briefs, gate results and runs for people and for machines. |
| `core/stats` | Go package | Sums up the recorded runs of a workspace. |
| `core/intent` | Go package | The intent: its template, its rules and the interface `Analyst`. |
| `core/intent/claudecli` | Go package | The adapter that implements `Analyst` with a call of the Claude Code CLI. |
| `core/factorytest` | Go package | Builds a factory in a temporary workspace, with stand-ins for the agent and the judge. Only tests import it: those of `cli/internal/cli`, `core/gate`, `core/ops`, `core/runner` and `cli/internal/tui`. |
| Coding agent | System | Does the work of a step. Today: the Claude Code CLI. |
| Judge model | System | Scores artifacts against a rubric. Today: the Claude Code CLI. |
| Analyst model | System | Drafts an intent from a ticket and asks the questions of an interview. Today: the Claude Code CLI. |
| Version control | System | Holds the workspace and its history. Today: git. |
| Validators and actions of the packages | Program | The programs that the contracts name under `run.exec`. They read JSON on stdin and reply with JSON. |

## Imports

Every import of a package of the engine, from the output of the command at the top. The group of each package is in the table of elements.

| Package | Imports |
|---|---|
| `cli/cmd/factory` | `cli/internal/cli` |
| `core/internal/action` | `core/check`, `core/step` |
| `core/agent` | None. |
| `core/agent/claudecli` | `core/agent` |
| `core/internal/apm` | `fgc/contract` |
| `core/internal/assembly` | `core/internal/apm`, `fgc/contract`, `fgc/factory`, `core/gate` |
| `core/check` | `fgc/contract` |
| `core/check/claudecli` | `core/check` |
| `cli/internal/cli` | `core/agent`, `core/check`, `fgc/factory`, `core/gate`, `core/intent`, `core/journal`, `core/ops`, `core/progress`, `core/report`, `core/runner`, `core/stats`, `core/step`, `cli/internal/tui`, `cli/internal/ui` |
| `fgc/contract` | `fgc/schema`, `fgc/schemas` |
| `fgc/factory` | `fgc/schema`, `fgc/schemas` |
| `core/factorytest` | `core/agent`, `core/check`, `core/intent` |
| `core/gate` | `core/internal/apm`, `core/check`, `fgc/contract`, `fgc/factory` |
| `core/internal/guard` | None. |
| `core/intent` | None. |
| `core/intent/claudecli` | `core/intent` |
| `core/journal` | `core/check`, `fgc/factory`, `core/gate` |
| `core/internal/ledger` | `fgc/schema`, `fgc/schemas` |
| `core/ops` | `core/internal/action`, `core/agent`, `core/agent/claudecli`, `core/internal/apm`, `core/internal/assembly`, `core/check`, `core/check/claudecli`, `fgc/contract`, `fgc/factory`, `core/gate`, `core/internal/guard`, `core/intent`, `core/intent/claudecli`, `core/journal`, `core/progress`, `core/report`, `core/internal/runcfg`, `core/runner`, `core/step` |
| `core/progress` | `fgc/factory`, `core/gate`, `core/journal` |
| `core/internal/prompt` | `fgc/contract`, `fgc/factory`, `core/gate`, `core/step` |
| `core/report` | `core/check`, `fgc/contract`, `core/gate`, `core/journal`, `core/progress`, `core/step` |
| `core/internal/runcfg` | `fgc/factory`, `fgc/schema`, `fgc/schemas` |
| `core/runner` | `core/internal/action`, `core/agent`, `core/internal/apm`, `core/check`, `fgc/factory`, `core/gate`, `core/internal/guard`, `core/journal`, `core/internal/ledger`, `core/progress`, `core/internal/prompt`, `core/report`, `core/internal/runcfg`, `core/step` |
| `fgc/schema` | None. |
| `core/stats` | `core/check`, `core/gate`, `core/journal` |
| `core/step` | `core/internal/apm`, `fgc/contract`, `fgc/factory` |
| `cli/internal/tui` | `core/check`, `fgc/contract`, `fgc/factory`, `core/gate`, `core/intent`, `core/journal`, `core/ops`, `core/progress`, `core/runner`, `cli/internal/ui` |
| `cli/internal/ui` | `core/check`, `fgc/contract`, `fgc/factory`, `core/gate`, `core/journal`, `core/progress` |
| `fgc/schemas` | None. |

The faces do not reach the run through `core/ops` alone. `cli/internal/cli` and `cli/internal/tui` also import `core/runner`, for its type `Options`, and the packages of the record and the events, to show a run.

## Decisions

- ADR-0005: why the engine is one Go program. ADR-0029 supersedes it.
- ADR-0029: why the packages live in three modules, and which ones are under `internal/`.
- ADR-0008: how `core/check` and `core/internal/action` talk to the programs of the packages.
- ADR-0009: why the agent, the judge and the analyst are interfaces with an adapter to the Claude Code CLI.
- ADR-0011: what `core/internal/guard` compares.
- ADR-0012: why `core/internal/runcfg` loads a file of its own.
- ADR-0013: why `core/journal` writes the record of a run as files.
- ADR-0017: why `cli/internal/cli` and `cli/internal/tui` both call `core/ops`.
- ADR-0020: why `core/internal/action` runs deterministic work with the protocol of a validator.
- ADR-0021: why `core/internal/ledger` reads the task file and the engine owns the status of a task.
- ADR-0024: why `core/intent` treats the request as a file.
- ADR-0025: why the runner emits events through `core/progress` and the views only read them.
