# Baukasten Factory

**Build your software factory from packages. One team defines the steps. Other teams add the components.**

![The workbench in a terminal. The home screen says that the factory is valid and has a menu: review and approve, new run, runs, factory. The run screen shows the steps of a run as a tree, and beside it the gate that waits for approval with the files that the approval covers](docs/diagrams/workbench.svg)

Baukasten Factory is a modular agentic software factory that is defined completely as code. It is the test of a pattern, [Federated Gate Contracts](https://github.com/teoeter/baukasten): each package declares where it takes part in the factory, so the team that runs the factory does not need to know the internal structure of each package. *Baukasten* is the German word for a construction kit.

> **Status:** an experiment. Early draft, format version `fgc/v1alpha1`. The format and the engine can change. If you think that the pattern goes in the wrong direction, [open an issue](https://github.com/teoeter/baukasten-factory/issues).

## The problem

In an enterprise, one team runs the agentic software factory. Many other teams own the knowledge that the factory must apply:

- security rules
- architecture standards
- the pipeline
- specification templates

Skills and hooks give a package its capabilities. But they do not give a portable contract at the level of the factory: a description of when these capabilities must take part in the factory lifecycle. Without that contract, the factory team must know each package and connect it to the factory. That approach does not scale in an enterprise.

## The idea: the package declares its integration points

A software factory sends a change request through fixed steps: specify, plan, build, review, release. At each step, an agent does the work and a gate checks the result. If the gate fails, the agent gets the findings and does the work again.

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
- **The packages add the components.** A package names the steps that it extends. It adds skills and instructions for the agent, and checks for the gate.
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

This repository contains the engine (the `factory` command) and an example factory for Go. The example factory is built from five packages:

| Package | Extends | With |
|---|---|---|
| [`go-factory`](packages/go-factory) | No step. It defines the steps | The factory definition |
| [`spec-as-code`](packages/spec-as-code) | `outer/specify`, `inner/verify`, `outer/review` | A skill to write specifications, and checks for their structure and wording |
| [`go-tdd`](packages/go-tdd) | `outer/plan`, `inner/implement`, `inner/verify`, `outer/build`, `outer/review` | Instructions to plan, implement and verify. Validators that run the tests |
| [`code-review`](packages/code-review) | `outer/review` | An instruction to review the change, and a judge that gives a score to the code |
| [`sign-off`](packages/sign-off) | `outer/release` | The approval of a person |

Each package is a unit that you can add or remove:

- To run without a person in the loop, do not install `sign-off`.
- To add security rules, install your own package with checks at `outer/review`. The factory and the engine do not change.
- If you remove a package that a step requires, the engine reports a configuration error.

## Quick start

You need Go and APM. Run these commands from the root of the repository:

```sh
apm install                                  # installs the packages
go build -o bin/factory ./cmd/factory        # builds the engine
bin/factory validate                         # checks the factory and the contracts
bin/factory plan                             # shows what each package adds to each step
bin/factory gate --loop outer --step specify # runs the gate of one step
```

```
gate outer/specify: PASS
  pass    spec-as-code/use-case-template (validator, block)
  pass    spec-as-code/rule-references (validator, block)
```

The gate checks the sample specifications in [`specs/`](specs).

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

### In a terminal: the workbench

`factory` without a command opens the workbench: the factory as a full-screen program with a menu. You write the request, watch the steps, read the findings of a gate, and approve or reject, without a command for each step.

```sh
cd examples/shop
../../bin/factory
```

Press `?` to see the keys of a screen, and `c` to see the command that a pipeline uses for the same task.

### In a pipeline: the commands

Each command works without a terminal, prints JSON with `--json`, and reports its result as an exit code: 0 passed or completed, 1 failed, 2 configuration error, 3 waiting for approval. In a pipe or a CI job, `factory` never opens the workbench.

```sh
bin/factory produce --request-file request.md --json > run.json
```

The guide [Run the factory with its packages](docs/run-the-factory.md) shows each command, the workbench, and the tested versions of the tools.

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

The plan shows the new package at each step that it extends. For the fields of a contract and the rules of a gate, see the [format reference](https://github.com/teoeter/baukasten/blob/main/docs/federated-gate-contracts.md).

> **Security:** validators and agents run commands on your machine. Install only packages that you trust. Use a container or a virtual machine for requests that you do not trust.

## Architecture

![The architecture of the factory: five packages define and extend the steps, the engine assembles the factory and runs it, and each step has an agent and a gate](docs/diagrams/software-factory-architecture.svg)

## License

[MIT](LICENSE)
