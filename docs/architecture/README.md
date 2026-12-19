# Architecture

This directory says how Baukasten Factory is built: views of the system at the four levels of the C4 model, and the decisions that explain them. Both are reverse engineered from the design documents and the code.

## Views

- [c1-system-context](c4/c1-system-context.md): the factory, the people who use it and the systems it works with.
- [c2-containers](c4/c2-containers.md): the program, the packages, the files and the stores that make up the factory.
- [c3-engine-components](c4/c3-engine-components.md): the Go packages of the engine and how they depend on each other.
- [c3-package-components](c4/c3-package-components.md): the components of each package and the steps they extend.
- [c3-pipeline-components](c4/c3-pipeline-components.md): the jobs of the pipeline and what each hands to the next.
- [c4-contract-model](c4/c4-contract-model.md): the types of the factory definition and of a contract.
- [c4-gate](c4/c4-gate.md): the types of a gate and the order of its checks.
- [c4-runner-and-ledger](c4/c4-runner-and-ledger.md): the types of a run, and how one step and one task go.
- [c4-run-record](c4/c4-run-record.md): the record of a run and how a run continues from it.

## Decisions

Each decision is one file in [adr/](adr/), written from the template in [templates/adr.md](templates/adr.md). A decision is never deleted. A new one supersedes it.

| Id | Decision | Status | Source |
|---|---|---|---|
| [ADR-0001](adr/ADR-0001-record-decisions-as-files.md) | Record architecture decisions as files | accepted | design |
| [ADR-0002](adr/ADR-0002-the-factory-owns-the-steps.md) | A package declares the steps it extends, and the factory owns the steps | accepted | design |
| [ADR-0003](adr/ADR-0003-the-type-decides-where-a-component-acts.md) | The type of a component decides where it acts | accepted | design |
| [ADR-0004](adr/ADR-0004-packages-combine-by-addition.md) | Packages combine by addition, without overrides | accepted | design |
| [ADR-0005](adr/ADR-0005-the-engine-is-one-go-program.md) | The engine is one Go program | superseded by ADR-0029 | inferred |
| [ADR-0006](adr/ADR-0006-packages-come-from-apm.md) | Packages are distributed and locked with APM | accepted | design |
| [ADR-0007](adr/ADR-0007-gates-fail-closed.md) | Gates fail closed, and validators run before judges | accepted | design |
| [ADR-0008](adr/ADR-0008-a-validator-speaks-json.md) | A validator is a program that speaks a JSON protocol | accepted | design |
| [ADR-0009](adr/ADR-0009-agents-and-judges-run-on-claude-code.md) | Agents and judges run on the Claude Code CLI, behind an interface | accepted | design |
| [ADR-0010](adr/ADR-0010-findings-go-back-to-the-work.md) | In both loops a failed gate sends its findings back to the work of its step | accepted | design |
| [ADR-0011](adr/ADR-0011-gate-integrity.md) | Gate integrity is deny rules plus a comparison of hashes | accepted | design |
| [ADR-0012](adr/ADR-0012-runner-settings-in-their-own-file.md) | The settings of the agents are a file of their own | accepted | design |
| [ADR-0013](adr/ADR-0013-the-run-record-is-files.md) | The record of a run is files in the workspace | accepted | design |
| [ADR-0014](adr/ADR-0014-an-approval-is-a-check-bound-to-content.md) | An approval is a check that is bound to the content | accepted | design |
| [ADR-0015](adr/ADR-0015-review-in-the-merge-request.md) | The person reviews in the merge request, and the factory ends with a commit | accepted | design |
| [ADR-0016](adr/ADR-0016-the-pipeline-is-a-package.md) | The pipeline is a package, and the engine names no forge | accepted | user |
| [ADR-0017](adr/ADR-0017-one-layer-of-operations.md) | The workbench at a terminal and the commands in a pipeline share one layer of operations | accepted | inferred |
| [ADR-0018](adr/ADR-0018-the-format-grows-by-optional-fields.md) | The format grows by optional fields, without a new version | accepted | design |
| [ADR-0019](adr/ADR-0019-acceptance-scenarios-before-the-code.md) | Acceptance scenarios are written before the code, and the builder cannot change them | accepted | design |
| [ADR-0020](adr/ADR-0020-deterministic-work-is-an-action.md) | Deterministic work of a step is a component of type action | accepted | design |
| [ADR-0021](adr/ADR-0021-the-engine-owns-the-task-ledger.md) | A model proposes the tasks, and the engine owns the ledger | accepted | design |
| [ADR-0022](adr/ADR-0022-one-agent-writes-at-a-time.md) | One agent writes at a time | accepted | design |
| [ADR-0023](adr/ADR-0023-containment-belongs-to-the-operator.md) | Containment belongs to the environment of the operator | accepted | user |
| [ADR-0024](adr/ADR-0024-the-request-is-an-intent-file.md) | The request is an intent file that the person owns | accepted | design |
| [ADR-0025](adr/ADR-0025-the-runner-reports-through-events.md) | The runner reports through events, and the views only read them | accepted | design |
| [ADR-0026](adr/ADR-0026-the-factory-definition-is-a-package.md) | The factory definition ships in a package, and a workspace can replace it | accepted | inferred |
| [ADR-0027](adr/ADR-0027-the-summary-is-an-engine-command.md) | The summary of a run is an engine command, written in Markdown | accepted | design |
| [ADR-0028](adr/ADR-0028-each-attempt-is-a-fresh-session.md) | Each attempt is a fresh agent session that sees only its brief | accepted | design |
| [ADR-0029](adr/ADR-0029-the-repository-is-a-monorepo-of-modules.md) | The repository is a monorepo of packages, and the engine is three Go modules | accepted | user |
| [ADR-0030](adr/ADR-0030-the-pipeline-takes-inputs-and-fetches-nothing-fixed.md) | The pipeline takes inputs, and every source it fetches from is an input | accepted | user |
| [ADR-0031](adr/ADR-0031-the-web-ui-is-a-package-of-its-own.md) | The web UI is a package of its own that no Go module depends on | accepted | user |

## Open items

[open-items.md](open-items.md) lists the decisions, follow-ups and checks that are known and not done yet. Defects of the code are in [the findings](../requirements/findings.md).
