# Components of the packages

This view shows the packages under `packages/`, the components of each, and the steps they extend. It is level 3 of the C4 model: the components of the container "packages". It is for an operator who chooses which packages to install and for a package author who wants to see where a new component fits. The steps come from the factory definition `packages/go-factory/factory.yaml`. The components and the steps they extend come from the file `contract.yaml` of each package. A diagram with every component would be too big, so the diagram shows each package against the steps it extends, with the types of the components on the arrow, and the table [Components](#components) lists the components one by one.

```mermaid
flowchart LR
  GF["go-factory<br/>[Package: factory definition and runner settings]"]
  SAC["spec-as-code<br/>[Package]"]
  TDD["go-tdd<br/>[Package]"]
  ACC["go-acceptance<br/>[Package]"]
  TSK["tasks<br/>[Package]"]
  SEC["go-security<br/>[Package]"]
  CR["code-review<br/>[Package]"]
  SO["sign-off<br/>[Package]"]
  GR["git-release<br/>[Package, not installed in the root workspace]"]

  subgraph OUTER["Loop outer"]
    Sspecify["specify<br/>[Step]"]
    Splan["plan<br/>[Step]"]
    Sscenarios["scenarios<br/>[Step]"]
    Sbuild["build<br/>[Step: runs the loop inner]"]
    Sreview["review<br/>[Step]"]
    Srelease["release<br/>[Step]"]
    Sobserve["observe<br/>[Step]"]
  end
  subgraph INNER["Loop inner"]
    Simplement["implement<br/>[Step]"]
    Sverify["verify<br/>[Step]"]
    Srefine["refine<br/>[Step]"]
  end

  GF -->|defines the loops and steps| OUTER
  GF -->|defines the loops and steps| INNER
  Sbuild -.->|runs once, or once per task| INNER

  SAC -->|skill, 2 validators, judge| Sspecify
  SAC -->|2 validators| Sverify
  SAC -->|2 judges| Sreview
  TDD -->|instruction, validator| Splan
  TDD -->|instruction, action| Simplement
  TDD -->|instruction, action, 3 validators| Sverify
  TDD -->|instruction, action, 2 validators| Srefine
  TDD -->|4 validators| Sbuild
  TDD -->|action, 3 validators| Sreview
  ACC -->|instruction, 2 validators, judge| Sscenarios
  ACC -->|instruction| Simplement
  ACC -->|instruction| Sverify
  ACC -->|instruction| Srefine
  ACC -->|instruction| Sreview
  TSK -->|instruction, validator| Splan
  TSK -->|instruction| Simplement
  TSK -->|instruction, validator under warn| Sverify
  TSK -->|instruction, validator under warn| Srefine
  SEC -->|instruction| Simplement
  SEC -->|2 validators| Sverify
  SEC -->|2 validators| Sbuild
  SEC -->|2 validators, judge| Sreview
  CR -->|instruction, 2 judges| Sreview
  SO -->|approval| Srelease
  GR -->|action| Srelease
```

No package extends `outer/observe`. The step `outer/build` runs the loop inner, once for each task of a task file when the plan has one (`tasks: "plans/*.tasks.yaml"` in the factory definition). Two more packages have no contract and extend no step, so they are not in the diagram: `factory-authoring` ships a skill for the people who maintain a factory, and `gitlab-pipeline` ships the jobs of the pipeline, see [Components of the pipeline](c3-pipeline-components.md).

| Element | Kind | What it does |
|---|---|---|
| go-factory | Package | Ships the factory definition, its two loops and ten steps, and the runner settings `runner.yaml`. It has no contract. |
| spec-as-code | Package | Writes the specification as use cases, business rules and actors, and checks it. |
| go-tdd | Package | Plans the change, writes tests and code in `app/`, and runs the tests at the gates. |
| go-acceptance | Package | Writes the acceptance scenarios before the code, and tells the later steps to keep them. |
| tasks | Package | Splits the plan into a task file, and keeps the agents of the loop inner to one task. |
| go-security | Package | Keeps secrets and risky calls out of the code, and reviews how the changed code checks its input. |
| code-review | Package | Reviews the change as a whole against its specification and its request. |
| sign-off | Package | Holds the run at the release gate until a person approves. |
| git-release | Package | Commits the change on the branch `factory/<run id>` at the release step. |
| Loop outer | Loop | One change, from specification to production and back. The entry of the factory. |
| Loop inner | Loop | The work on the code, repeated until its gates pass. |
| specify | Step | Writes the specification of the change. Requires `spec-as-code`. |
| plan | Step | Plans how the code gets to what the specification says. Requires `go-tdd`. |
| scenarios | Step | Writes the acceptance scenarios of the change. Requires no package. |
| build | Step | Builds the change by running the loop inner. Requires `go-tdd`. |
| review | Step | Reviews the change as a whole. Requires `code-review`. |
| release | Step | Releases the change. Requires no package. |
| observe | Step | Watches the change in production. Requires no package. |
| implement | Step | Writes the tests and the code of the plan. Requires no package. |
| verify | Step | Checks the code against the specification and repairs it. Requires `go-tdd`. |
| refine | Step | Simplifies the code without changing what it does. Requires no package. |

## Components

From the contracts. A step marked `warn` runs the check under `on_fail: warn`. A step marked `skip` lets the check pass under `on_empty: skip` when no file matches. Every other entry blocks and fails on no files, the defaults.

| Package | Component | Type | Steps it extends |
|---|---|---|---|
| spec-as-code | `spec-as-code` | skill | outer/specify |
| spec-as-code | `use-case-template` | validator | outer/specify, inner/verify (skip) |
| spec-as-code | `rule-references` | validator | outer/specify, inner/verify (skip) |
| spec-as-code | `intent-coverage` | judge, changed files, reads the request | outer/specify |
| spec-as-code | `business-wording` | judge, changed files | outer/review |
| spec-as-code | `actor-consistency` | judge | outer/review |
| go-tdd | `go-tdd-plan` | instruction | outer/plan |
| go-tdd | `go-tdd-implement` | instruction | inner/implement |
| go-tdd | `go-tdd-verify` | instruction | inner/verify |
| go-tdd | `go-tdd-refine` | instruction | inner/refine |
| go-tdd | `plan-coverage` | validator | outer/plan |
| go-tdd | `go-test` | validator | inner/verify, inner/refine, outer/build, outer/review |
| go-tdd | `use-case-tests` | validator | inner/verify, outer/build, outer/review |
| go-tdd | `test-integrity` | validator | inner/verify, inner/refine, outer/build, outer/review |
| go-tdd | `mutation` | validator | outer/build |
| go-tdd | `gofmt-fix` | action | inner/implement, inner/verify, inner/refine, outer/review |
| go-acceptance | `acceptance-write` | instruction | outer/scenarios |
| go-acceptance | `acceptance-respect` | instruction | inner/implement, inner/verify, inner/refine, outer/review |
| go-acceptance | `scenario-form` | validator | outer/scenarios (skip) |
| go-acceptance | `scenario-coverage` | validator | outer/scenarios (skip) |
| go-acceptance | `scenario-fidelity` | judge | outer/scenarios (skip) |
| tasks | `task-split` | instruction | outer/plan |
| tasks | `task-focus` | instruction | inner/implement, inner/verify, inner/refine |
| tasks | `task-graph` | validator | outer/plan |
| tasks | `task-scope` | validator | inner/verify (warn, skip), inner/refine (warn, skip) |
| go-security | `secure-go` | instruction | inner/implement |
| go-security | `secret-scan` | validator | inner/verify (skip), outer/build, outer/review |
| go-security | `risky-calls` | validator | inner/verify (skip), outer/build, outer/review |
| go-security | `security-review` | judge, changed files, reads the diff | outer/review |
| code-review | `code-review` | instruction | outer/review |
| code-review | `code-quality` | judge, reads the diff | outer/review |
| code-review | `scope` | judge, changed files, reads the request and the diff | outer/review |
| sign-off | `release-sign-off` | approval | outer/release |
| git-release | `commit-change` | action | outer/release |

The contracts also name the packages they require: `go-tdd` requires `spec-as-code`, and `go-acceptance`, `tasks` and `code-review` require `spec-as-code` and `go-tdd`, and `go-security` requires `go-tdd`. The factory definition names the packages that a step requires, in the table of elements. `go-factory` also ships `runner.yaml`, the settings of the agents. `factory-authoring` ships the skill `factory-package-authoring`, outside any contract.

## Installed here, and what `factory plan` shows

The workspace at the root of the repository installs the packages that its `apm.yml` names. `examples/shop` installs the same packages except `factory-authoring`.

| Package | Installed in the root workspace | Contract |
|---|---|---|
| go-factory | yes | no |
| spec-as-code | yes | yes |
| go-tdd | yes | yes |
| go-acceptance | yes | yes |
| tasks | yes | yes |
| go-security | yes | yes |
| code-review | yes | yes |
| sign-off | yes | yes |
| factory-authoring | yes | no |
| git-release | no | yes |
| gitlab-pipeline | no | no |

`bin/factory plan`, run in the root of the repository, shows every component of the table above at the steps the contracts name, with the same type and the same `warn`, except `git-release/commit-change`: `outer/release` shows the approval `sign-off/release-sign-off` only, because `git-release` is not installed. The plan shows no `on_empty`. It shows `outer/build` with checks and no instruction or skill, and `inner/implement` and `outer/observe` with "no checks attached". A repository that runs the factory in a pipeline installs `git-release` and `gitlab-pipeline` and leaves out `sign-off`, as the guide [Run the factory in a pipeline](../../run-in-a-pipeline.md) says. Then `outer/release` runs the action and asks for no approval.

## Decisions

- ADR-0002: why a package declares the steps it extends and the factory owns the steps.
- ADR-0003: why the type of a component decides where it acts.
- ADR-0004: why the components of several packages at one step add up.
- ADR-0006: why the packages come from APM.
- ADR-0014: why `release-sign-off` is a check bound to the content.
- ADR-0019: why `go-acceptance` writes the scenarios before the code.
- ADR-0020: why `gofmt-fix` and `commit-change` are actions.
- ADR-0021: why `tasks` proposes a task file and the engine runs it.
- ADR-0026: why the factory definition ships in the package `go-factory`.
