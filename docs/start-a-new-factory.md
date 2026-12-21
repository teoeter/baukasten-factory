# Start a new factory

This guide starts a factory in an empty directory, at a terminal. When the web UI already serves a workspace with a factory, it can set up a new one with the same packages: see [Run the factory](run-the-factory.md). You get the engine, install the seven example packages with their contracts, check the factory, and start the first run. The whole guide takes about five minutes.

## What you need

| Tool | Used for |
|---|---|
| Go 1.25 | Builds the engine and runs the validators of the packages |
| [APM](https://github.com/microsoft/apm) 0.27 | Installs the packages |
| git | Records the state that a run starts from |
| Claude Code CLI (`claude`), logged in | Runs the agents and the judges. Not necessary for steps 1 to 4 |

## 1. Get the engine and the packages

The engine and the packages are in one repository. Clone it and build the engine:

```sh
git clone https://github.com/teoeter/baukasten-factory.git
cd baukasten-factory
go build -o bin/factory ./cli/cmd/factory
cd ..
```

The packages are the directories in `baukasten-factory/packages/`.

## 2. Make an empty factory

Make the directory beside the clone:

```sh
mkdir my-factory
cd my-factory
git init
apm init -y --target claude
```

`apm init` writes `apm.yml`, the list of the packages that this factory installs. The list is empty now.

## 3. Install the packages

```sh
apm install \
  ../baukasten-factory/packages/go-factory \
  ../baukasten-factory/packages/spec-as-code \
  ../baukasten-factory/packages/go-tdd \
  ../baukasten-factory/packages/go-acceptance \
  ../baukasten-factory/packages/go-security \
  ../baukasten-factory/packages/code-review \
  ../baukasten-factory/packages/sign-off
```

| Package | Adds |
|---|---|
| `go-factory` | The factory definition: the loops and steps. Your factory needs no `factory.yaml` of its own |
| `spec-as-code` | The skill to write specifications, and the checks of the specifications |
| `go-tdd` | Instructions to plan, implement and verify Go code, and the checks of the plan and the code |
| `go-acceptance` | Instructions to write and to keep acceptance scenarios, and checks of their form, coverage and fidelity |
| `go-security` | An instruction for safe code, validators for secrets and risky calls, and a judge of the changed code |
| `code-review` | An instruction to review the change, and a judge that gives a score to the code |
| `sign-off` | The approval of a person before release. Leave it out to run without a person |

APM does three things:

- It adds the seven packages to `apm.yml`.
- It copies each package, with its `contract.yaml`, to `apm_modules/`. The engine reads the factory definition and the contracts from there.
- It writes `apm.lock.yaml`, the installed version of each package.

You do not connect a contract to the factory. Each contract names the steps that its package extends, and the engine reads that.

> **Install from the clone, not from GitHub.** `apm install teoeter/baukasten-factory/packages/go-factory` does not work: APM 0.27 rejects `go-factory` and `sign-off` as remote packages because they have no `.apm/` directory. `apm.yml` records the paths as you typed them, so keep the clone beside the factory. A job of the GitLab pipeline clones the factory to the same place: see [Run in a pipeline](run-in-a-pipeline.md#3-set-up-the-repository-on-gitlab).

## 4. Check the factory

```sh
../baukasten-factory/bin/factory validate
../baukasten-factory/bin/factory plan
```

`validate` checks the factory definition and each contract:

```
factory go-factory (package go-factory) and 4 contract(s) are valid
```

`plan` shows what each package adds to each step, and each command that a gate will run on your machine. It runs nothing:

```
outer/specify
  loads skill spec-as-code/spec-as-code
  1. spec-as-code/use-case-template  validator  block  go run ./checks/use-case-template
  2. spec-as-code/rule-references  validator  block  go run ./checks/rule-references
outer/plan
  loads instruction go-tdd/go-tdd-plan
  1. go-tdd/plan-coverage  validator  block  go run ./checks/plan-coverage
...
```

The factory is now initialized. It has no specifications, no plan and no code. The first run writes them to `specs/`, `plans/` and `app/`.

## 5. Commit the factory

A run starts from a commit, so that it can tell its own changes from yours.

```sh
echo ".factory/" >> .gitignore
git add .
git commit -m "Start the factory"
```

`.factory/` contains the records of the runs and the approvals. APM added `apm_modules/` to `.gitignore` in step 3.

## 6. Start the first run

A run uses your Claude account. The `go-factory` package sets an upper limit of 10 US dollars for one run.

```sh
../baukasten-factory/bin/factory produce "A library lends books to its members. A member can borrow a book that is available, and returns it later."
```

The run stops at `outer/release`, because the `sign-off` package asks for a person there:

```sh
../baukasten-factory/bin/factory approve
../baukasten-factory/bin/factory produce --resume latest
```

To do the same in a full-screen program with a menu, run `../baukasten-factory/bin/factory` without a command.

## Where to go from here

| To do this | Read |
|---|---|
| Use each command, the workbench and the settings of a run | [Run the factory with its packages](run-the-factory.md) |
| Run the factory in a pipeline and review the change in a merge request | [Run the factory in a pipeline](run-in-a-pipeline.md) |
| Add or remove a package | [Add or remove a package](run-the-factory.md#add-or-remove-a-package) |
| Write a package of your own | [Write your own package](../README.md#write-your-own-package) |
