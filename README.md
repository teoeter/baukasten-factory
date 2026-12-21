# Baukasten Factory

**Build your software factory from packages. One team defines the steps. Other teams add the components.**

Baukasten Factory lets one team define the steps of an agentic software factory as code, and lets every other team add its knowledge to those steps as an installed package, without a change to the factory or the engine. See the [mission](MISSION.md).

It is the test of a pattern, [Federated Gate Contracts](https://github.com/teoeter/baukasten): each package declares where it takes part in the factory, so the team that runs the factory does not need to know the internal structure of each package. *Baukasten* is the German word for a construction kit.

> **Status:** an experiment. Early draft, format version `fgc/v1alpha1`. The format and the engine can change. If you think that the pattern goes in the wrong direction, [open an issue](https://github.com/teoeter/baukasten-factory/issues).

## The problem

In an enterprise, one team runs the agentic software factory. Many other teams own the knowledge that the factory must apply:

- security rules
- architecture standards
- the pipeline
- specification templates

Skills and hooks give a package its capabilities. But they do not give a portable contract at the level of the factory: a description of when these capabilities must take part in the factory lifecycle. Without that contract, the factory team must know each package and connect it to the factory. That approach does not scale in an enterprise.

## The idea: the package declares its integration points

A software factory sends a change request through fixed steps: specify, plan, scenarios, build, review, release. At each step, an agent does the work and a gate checks the result. If the gate fails, the agent gets the findings and does the work again.

With Federated Gate Contracts, the author of a package declares the steps that the package extends. This is a part of the contract of the [`spec-as-code`](packages/spec-as-code/contract.yaml) package:

```yaml
extends:
  - loop: outer
    step: specify
    with: [spec-as-code, use-case-template, rule-references]
    on_fail: block
```

The author of the factory writes only the steps, and the names of the packages that a step requires. This is a part of the [factory definition](packages/go-factory/factory.yaml):

```yaml
loops:
  outer:
    steps:
      - id: specify
        requires: [spec-as-code]
```

Thus the steps and their content have different owners:

- **The factory defines the steps.** One file, `factory.yaml`, contains the loops, the steps, and one gate after each step.
- **The packages add the components.** A package names the steps that it extends. It adds skills and instructions for the agent, and checks for the gate. It can also add actions, which are programs that do the part of a step's work that needs no model.
- **The engine has no features of its own.** It reads the files and runs the steps. A step without a package starts no agent.

A package cannot add, remove, or reorder steps. The team that operates the factory controls its shape, and the other teams control its content.

![The factory is built from five packages, assembled by the engine, and run step by step with claude -p](docs/diagrams/software-factory-implementation.svg)

## The factory as code

Each part of the factory is a file with an owner, a review and a version:

| File | Owner | Content |
|---|---|---|
| `factory.yaml` | The team that operates the factory | The loops, the steps, and the packages that each step requires |
| `contract.yaml` | The team that owns the package | The components of the package, and the steps that they extend |
| `apm.yml` | The project | The packages that the project installs |
| `apm.lock.yaml` | APM | The installed version of each package |

The packages are [APM](https://github.com/microsoft/apm) packages. APM is the open-source Agent Package Manager from Microsoft. Its lockfile makes sure that two installations of the same project give the same factory.

The contracts use the [Federated Gate Contracts (FGC)](https://github.com/teoeter/baukasten) format. That repository defines the pattern and the file format.

## The example: a factory for Go

This repository contains the engine (the `factory` command) and an example factory for Go. In a terminal, the engine is a full-screen program, the workbench. The first picture shows its home screen and a run that waits for approval. The second picture shows how you say what the factory builds, and the review of an intent. Both are from the example workspace [`examples/shop`](examples/shop).

![The workbench in a terminal. The home screen says that the factory is valid and has a menu: review and approve, new run, runs, factory. The run screen shows the steps of a run as a tree, and beside it the gate that waits for approval with the files that the approval covers](docs/diagrams/workbench.svg)

![The workbench asks how to say what the factory should build: write or paste an intent, from a ticket, a wizard, an interview with Claude, or just a sentence. The review screen says for each section of an intent whether it meets the rules, and shows the text of the intent](docs/diagrams/workbench-intent.svg)

The example workspace installs the first eight packages of the table below. It does not install `git-release` and `gitlab-pipeline`: they hand a change over as a merge request. The repository root also installs `factory-authoring`, which has no contract and extends no step. It gives the skill `factory-package-authoring` to the people who maintain the factory.

| Package | Extends | With |
|---|---|---|
| [`go-factory`](packages/go-factory) | No step. It defines the steps | The factory definition |
| [`spec-as-code`](packages/spec-as-code) | `outer/specify`, `inner/verify`, `outer/review` | A skill to write specifications, and checks for their structure and wording |
| [`go-tdd`](packages/go-tdd) | `outer/plan`, `inner/implement`, `inner/verify`, `outer/build`, `outer/review` | Instructions to plan, implement and verify. Validators that run the tests, and that the tests fail when the changed code is made wrong |
| [`go-acceptance`](packages/go-acceptance) | `outer/scenarios`, `inner/implement`, `inner/verify`, `inner/refine`, `outer/review` | Instructions to write and to keep acceptance scenarios, and checks of their form, coverage and fidelity |
| [`tasks`](packages/tasks) | `outer/plan`, `inner/implement`, `inner/verify`, `inner/refine` | An instruction to split the plan into tasks, which `outer/build` then works through one after another, an instruction to keep to one task, and checks of the task file and of the files a task changed |
| [`go-security`](packages/go-security) | `inner/implement`, `inner/verify`, `outer/build`, `outer/review` | An instruction for safe code, validators for secrets and risky calls, and a judge of the changed code |
| [`code-review`](packages/code-review) | `outer/review` | An instruction to review the change, and a judge that gives a score to the code |
| [`sign-off`](packages/sign-off) | `outer/release` | The approval of a person |
| [`git-release`](packages/git-release) | `outer/release` | An action that commits the change on the branch `factory/<run id>`, with the summary of the run. Not installed in the example |
| [`gitlab-pipeline`](packages/gitlab-pipeline) | No step | GitLab CI files: one job that runs the factory alone, and two jobs that run the gates again and open the merge request. Not installed in the example |

Each package is a unit that you can add or remove:

- To change where the person is, install other packages. See [Where the person is](#where-the-person-is).
- To add security rules, install your own package with checks at `outer/review`. The factory and the engine do not change.
- If you remove a package that a step requires, the engine reports a configuration error.

### Where the person is

| The person | Install | What happens at the end |
|---|---|---|
| Reviews the merge request | `git-release` and `gitlab-pipeline`, without `sign-off` | The factory commits the change on `factory/<run id>`. The pipeline runs the gates again and opens the merge request. The rules of the project decide who may approve and merge |
| Reviews on this machine | `sign-off` | The run waits at `outer/release` for `factory approve` |
| Nowhere | neither | The run ends after the agent review |

## Quick start

You need Go and APM. Build the engine at the root of the repository, and try it in the example workspace `examples/orders`:

```sh
make build                                         # builds the engine into bin/factory
cd examples/orders
apm install                                        # installs the packages
../../bin/factory validate                         # checks the factory and the contracts
../../bin/factory plan                             # shows what each package adds to each step
../../bin/factory gate --loop outer --step specify # runs the gate of one step
```

```
gate outer/specify: PASS
  pass    spec-as-code/use-case-template (validator, block)
  pass    spec-as-code/rule-references (validator, block)
  skipped spec-as-code/intent-coverage (judge, block)
          this check reads the change request, and this gate has none: give one with --request-file
```

The gate checks the sample specifications in [`examples/orders/specs/`](examples/orders/specs).

## Let the factory do the work

`factory produce` sends one change request through the factory. It starts an agent for each step, and then runs the gate of the step. A run needs the Claude Code CLI (`claude`) and uses your Claude account. The factory sets an upper limit for the cost of one run.

```sh
cd examples/shop
apm install
../../bin/factory produce "Build a web application for a to-do list. It is an HTTP server with a main program. A user can add a task, mark a task as done, and see all tasks on one HTML page."
```

The run stops at `outer/release`, because the `sign-off` package asks for a person there:

```sh
../../bin/factory approve --by ana
../../bin/factory produce --resume latest
```

### Say what to build: the intent

A sentence is enough for a small change. For other changes, write an intent: a file that says what changes and why, before a person or an agent decides how. The format is the `intent.md` of Anthropic's [AI-native SDLC playbook](https://academy.claude.com/courses/ai-native-sdlc-playbook/capture-intent):

```markdown
# Intent: Cancel an order
Author: ana. Status: draft.

## Problem
## Proposed outcome
## Affected users and systems
## Constraints
## Open questions
```

You own the intent. It is saved below `intents/`, no agent can change it, and the first step of the factory writes the specification from it.

```sh
../../bin/factory intent new "Cancel an order"             # writes the template and prints its file
../../bin/factory intent lint intents/<folder>/intent.md   # checks the rules: exit code 1 with findings
../../bin/factory produce --request-file intents/<folder>/intent.md
```

`factory intent lint --review` also asks Claude what rules cannot check, for example if the problem is a problem and not a solution. `factory intent draft <file>` asks Claude to write an intent from a ticket.

### In a terminal: the workbench

`factory` without a command opens the workbench: the factory as a full-screen program with a menu. You give the intent, watch the steps, read the findings of a gate, and approve or reject, without a command for each step.

`New run` offers five ways to say what the factory builds:

| Way | What you do | Cost |
|---|---|---|
| Write or paste | Fill in the template, or paste an intent that you have | None |
| From a ticket | Paste a Jira ticket. Claude sorts it into the sections, and the review shows what the ticket does not say | One call of Claude |
| Wizard | Answer one question for each section. Each question has an example | None |
| Grill me | Answer the questions of Claude, one at a time, until the intent is clear | One call for each question, 12 at most |
| Just a sentence | Write a short request without an intent | None |

The first four ways end on a review screen. It shows for each section if the intent meets the rules, and it starts the run.

```sh
cd examples/shop
../../bin/factory
```

Press `?` to see the keys of a screen, and `c` to see the command that a pipeline uses for the same task.

### In a pipeline: the commands

Each command works without a terminal, prints JSON with `--json`, and reports its result as an exit code: 0 passed, completed or stopped as asked, 1 failed, 2 configuration error, 3 waiting for approval. In a pipe or a CI job, `factory` never opens the workbench.

```sh
bin/factory produce --request-file request.md --json > run.json
```

The guide [Run the factory with its packages](docs/run-the-factory.md) shows each command, the workbench, and the tested versions of the tools.

## In a pipeline

The factory can run alone in a GitLab job, also on GitLab Self-Managed without internet access. A repository includes the jobs from a mirror of the factory, and every source the jobs fetch from is an input. You start a pipeline with the input `intent`, a path of an intent or a sentence. The job runs `factory produce --intent`, and pushes the branch `factory/<run id>` with one commit.

A second job runs the deterministic gates again on a clean machine, and a third opens the merge request. The person reviews the change there. The factory does not push and does not open the merge request itself.

See [Run the factory in a pipeline](docs/run-in-a-pipeline.md).

## The repository

The repository is a monorepo (ADR-0029). Each folder at the top is one package with its own `AGENTS.md`:

| Folder | What it is |
|---|---|
| [`fgc/`](fgc) | The format `fgc/v1alpha1`: the schemas, and the Go packages that load a contract and a factory definition |
| [`core/`](core) | The engine without a terminal: gates, runs, records, operations |
| [`cli/`](cli) | The program `factory`: the commands, the workbench and the live view |
| [`web/`](web) | The web UI, React. A scaffold for now (ADR-0031) |
| [`extension/`](extension) | The browser extension for Chrome: starts a run from a Jira ticket, shows it on the ticket and writes its state to a comment (ADR-0055) |
| [`packages/`](packages) | The APM packages: the factory definition, the steps' knowledge, and the GitLab jobs |
| [`examples/`](examples) | Workspaces that install the packages: `orders` and `shop` |
| [`evals/`](evals) | The checks of the factory with real models |
| [`docs/`](docs) | Requirements, architecture and guides |

`make check` runs every check of every package. [`AGENTS.md`](AGENTS.md) has the rules for people and agents who change the repository.

## Write your own package

A package is a directory with an `apm.yml` and a `contract.yaml`. The contract names the components of the package and the steps that they extend. This is the contract of the [`sign-off`](packages/sign-off/contract.yaml) package:

```yaml
apiVersion: fgc/v1alpha1
kind: Contract
package: sign-off

components:
  release-sign-off:
    type: approval
    description: A person confirms that this change may be released.
    artifacts: ["specs/**/*.md", "plans/*.md", "app/**/*.go"]

extends:
  - loop: outer
    step: release
    with: [release-sign-off]
```

To add a package to the factory:

1. Add the package to `dependencies` in `apm.yml`.
2. Run `apm install`.
3. Run `bin/factory validate`, then `bin/factory plan`.

The plan shows the new package at each step that it extends. For the fields of a contract and the rules of a gate, see the [format reference](https://github.com/teoeter/baukasten/blob/main/docs/federated-gate-contracts.md). The skill `factory-package-authoring`, from the package `factory-authoring`, takes you through it in a Claude Code session.

> **Security:** validators and agents run commands on your machine. Install only packages that you trust. Use a container or a virtual machine for requests that you do not trust.

## Architecture

![The architecture of the factory: five packages define and extend the steps, the engine assembles the factory and runs it, and each step has an agent and a gate](docs/diagrams/software-factory-architecture.svg)

The [architecture](docs/architecture/README.md) has the views of the factory and the decisions that explain them.

## Documentation

These documents say why the factory exists, what it does, how it is built and how to use it.

| Document | What it answers |
|---|---|
| [`MISSION.md`](MISSION.md) | Why the project exists, for whom, and what it does not do |
| [`CONSTITUTION.md`](CONSTITUTION.md) | The principles that every change must keep |
| [Requirements](docs/requirements/README.md) | What the factory does: use cases with acceptance criteria, business rules, actors, and what the reverse engineering found |
| [Architecture](docs/architecture/README.md) | How it is built: views at the four levels of the C4 model, and the decisions |
| Guides: [`docs/run-the-factory.md`](docs/run-the-factory.md), [`docs/run-in-a-pipeline.md`](docs/run-in-a-pipeline.md), [`docs/start-from-a-ticket.md`](docs/start-from-a-ticket.md), `docs/start-a-new-factory.md` | How to use it |

## License

[MIT](LICENSE)
