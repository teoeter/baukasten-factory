# Baukasten Factory

**A software factory for Go that is built from federated packages. The factory defines the steps. Five installed packages add all that it does.**

This repository is a working factory. It contains an engine, five packages and an example project. The packages are plug-ins: each one names the steps of the factory that it extends, and the engine applies it there. No package is wired into the engine, and the factory itself is one of the packages.

The packages use [Federated Gate Contracts (FGC)](https://github.com/teoeter/baukasten) to tell the factory which steps they extend. The pattern and the file format are in the [Baukasten](https://github.com/teoeter/baukasten) repository. This repository shows them at work.

> **Status:** early draft, format version `fgc/v1alpha1`. The format and the engine can change.

![The factory is built from five packages, assembled by the engine, and run step by step with claude -p](docs/diagrams/software-factory-implementation.svg)

## What the factory does

You give the factory one change request. The factory sends the request through its steps: specify, plan, build, review, release. At each step, an agent does the work, and a gate checks the result. If the gate fails, the agent gets the findings and does the work again.

The engine has no features of its own. A step without a package starts no agent, and a gate without a package has no checks. Each skill, instruction, validator, judge and approval comes from an installed package.

## The packages

| Package | Extends | With |
|---|---|---|
| [`go-factory`](packages/go-factory) | No step. It defines the steps | The factory definition and the settings of the runner |
| [`spec-as-code`](packages/spec-as-code) | `outer/specify`, `inner/verify`, `outer/review` | A skill to write specifications, validators for their structure, judges for their wording |
| [`go-tdd`](packages/go-tdd) | `outer/plan`, `inner/implement`, `inner/verify`, `outer/build`, `outer/review` | Instructions to plan, implement and verify, with the Go toolchain as their tools. Validators that run the tests |
| [`code-review`](packages/code-review) | `outer/review` | An instruction to review the change and a judge that gives a score to the code |
| [`sign-off`](packages/sign-off) | `outer/release` | The approval of a person |

A project installs the factory and the packages with [APM](https://github.com/microsoft/apm), the Agent Package Manager. The project has no `factory.yaml` of its own:

```yaml
# apm.yml
dependencies:
  apm:
  - ./packages/go-factory     # the loops and steps
  - ./packages/spec-as-code   # writes the specifications and checks them
  - ./packages/go-tdd         # plans, implements and verifies the code
  - ./packages/code-review    # reviews the change as a whole
  - ./packages/sign-off       # asks a person before release
```

Each package is a unit that you can add or remove:

- A team that wants no person in the loop does not install `sign-off`. The release gate then has no approval, and the factory runs to the end.
- A team with security rules adds its own package, for example with checks at `outer/review`. The factory and the engine do not change.
- The factory names the packages that it cannot work without. If you remove `go-tdd`, the engine reports a configuration error, because three steps require it.

## Quick start

| Tool | Used for | Tested version |
|---|---|---|
| Go | Builds the engine and runs the validators of the packages | 1.25 |
| [APM](https://github.com/microsoft/apm) | Installs the packages | 0.27.0 |
| Claude Code CLI (`claude`), logged in | Runs the judges, and the agents of `factory produce`. Not necessary for validators | 2.1 |

Run these commands from the root of the repository:

```sh
apm install                                  # copies the packages to apm_modules/
go build -o bin/factory ./cmd/factory        # builds the engine
bin/factory validate                         # checks the factory and the contracts
bin/factory plan                             # shows what each package adds to each step
bin/factory gate --loop outer --step specify # runs the gate of one step
```

```
factory go-factory (package go-factory) and 4 contract(s) are valid
```

```
gate outer/specify: PASS
  pass    spec-as-code/use-case-template (validator, block)
  pass    spec-as-code/rule-references (validator, block)
```

The gate checks the sample specifications in [`specs/`](specs). These commands use no model: the validators are Go programs from the packages.

## Let the factory do the work

`factory produce` sends one change request through the factory. For each step, it starts an agent with `claude -p`, gives the agent the brief of the step, and runs the gate of the step. A run uses your Claude account. The `runner.yaml` of the `go-factory` package sets an upper limit for the cost of one run.

The example workspace [`examples/shop/`](examples/shop) is a project that uses the factory. You write one file there, `apm.yml`, which names the five packages. The specifications, the plan and the Go code in that directory are the result of a run with the request below.

```sh
cd examples/shop
apm install
../../bin/factory produce "Build a web application for a to-do list. It is an HTTP server with a main program. A user can add a task, mark a task as done, and see all tasks on one HTML page."
```

In a terminal, the run is shown as a live view:

```
  factory · go-factory                                run 20261217-064647-e1ad
  Build a web application for a to-do list. It is an HTTP server with a main…

  ✓ specify        2 checks ✓                        14 turns   $0.16      31s
  ✓ plan           1 check ✓                          6 turns   $0.07      24s
  ◐ build          inner loop
  │ ✓ implement    no checks                         12 turns   $0.15      43s
  │ ⠹ verify       agent                              3 turns              12s
  │   ⎿ Bash  go -C app test ./...
  │ ○ refine
  ○ review
  ○ release
  ○ observe

  ━━━━━━━━╸───────────────  3 of 9 steps · $0.38 of $10.00 · 1m 50s
```

The run stops at `outer/release`, because the `sign-off` package asks for a person there:

```sh
../../bin/factory approve --by ana
../../bin/factory produce --resume latest
```

The full guide is [Run the factory with its packages](docs/run-the-factory.md). It shows each command, the record of a run, and the settings of the runner.

## The engine

The engine is the `factory` command. It reads the factory definition and the contracts of the installed packages from `apm_modules/`, in the order of `apm.lock.yaml`.

| Command | Does |
|---|---|
| `factory validate` | Checks `factory.yaml` and each installed contract |
| `factory plan` | Shows what each step loads and which checks run at its gate. It runs nothing |
| `factory step` | Prints the brief of one step: the instructions and skills, with their content |
| `factory gate` | Runs the checks of one gate |
| `factory run` | Runs each gate in the order of the factory. It stops after the first gate that fails |
| `factory produce` | Sends a change request through the factory, with an agent for each step |
| `factory approve` | Records the approval or the rejection of a person for one gate |
| `factory status` | Shows where a run stands |

In a CI pipeline, run `bin/factory gate` or `bin/factory run` and use the exit code: `0` passed, `1` failed, `2` wrong configuration, `3` waits for the approval of a person.

## What is in this repository

| Path | Content |
|---|---|
| [`cmd/`](cmd), [`internal/`](internal) | The engine, written in Go |
| [`packages/`](packages) | The five packages. Each one has an `apm.yml`, and a `contract.yaml` or a `factory.yaml` |
| [`apm.yml`](apm.yml), [`apm.lock.yaml`](apm.lock.yaml) | The packages that this workspace installs, and their order |
| [`specs/`](specs) | Sample specifications in the templates of `spec-as-code` |
| [`examples/shop/`](examples/shop) | An example project that uses the factory |
| [`schemas/`](schemas) | The schemas that the engine checks the files against |
| [`.claude/`](.claude) | The skills and rules that APM copied from the packages. The engine does not read these copies |
| [`docs/`](docs) | The guide to run the factory |

The schemas of `contract.yaml` and `factory.yaml` are copies. Their source is the [Baukasten](https://github.com/teoeter/baukasten/tree/main/schemas) repository, which defines the format. The schema of `runner.yaml` belongs to this engine and is not part of the format.

## Write your own package

A package is a directory with an `apm.yml` and a `contract.yaml`. The contract names the components of the package and the steps that they extend:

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

This is the contract of the [`sign-off`](packages/sign-off/contract.yaml) package. To add a package to the factory:

1. Add the package to `dependencies` in `apm.yml`.
2. Run `apm install`.
3. Run `bin/factory validate`, then `bin/factory plan`.

The plan shows the new package at each step that it extends. For the fields of a contract and the rules of a gate, see the [format reference](https://github.com/teoeter/baukasten/blob/main/docs/federated-gate-contracts.md).

> **Security:** a validator is a command from an installed package, and it runs on your machine. An agent with a shell tool also runs commands on your machine, and `go test` runs code that an agent wrote. Install only packages that you trust, and use a container or a virtual machine for requests that you do not trust.

## Learn more

- [Run the factory with its packages](docs/run-the-factory.md)
- [Baukasten: the pattern and the format](https://github.com/teoeter/baukasten)
- [Format reference](https://github.com/teoeter/baukasten/blob/main/docs/federated-gate-contracts.md)

## License

[MIT](LICENSE)
