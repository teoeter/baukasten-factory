# Architecture

This directory says how Baukasten Factory is built: views of the system at the four levels of the C4 model, and the decisions that explain them. The views and decisions of the engine are reverse engineered from the design documents and the code. Those of the web UI and the web API are written before their code, and say so.

## Views

- [c1-system-context](c4/c1-system-context.md): the factory, the people who use it and the systems it works with.
- [c2-containers](c4/c2-containers.md): the program, the packages, the files and the stores that make up the factory.
- [c3-engine-components](c4/c3-engine-components.md): the Go packages of the engine and how they depend on each other.
- [c3-package-components](c4/c3-package-components.md): the components of each package and the steps they extend.
- [c3-pipeline-components](c4/c3-pipeline-components.md): the jobs of the pipeline and what each hands to the next.
- [c3-web-api-components](c4/c3-web-api-components.md): the Go packages of the web API and what each uses of the engine. Phases 1 to 6 are built.
- [c3-web-ui-components](c4/c3-web-ui-components.md): the parts of the web UI and how they depend on each other. Phases 1 to 6 are built.
- [c3-extension-components](c4/c3-extension-components.md): the parts of the browser extension, and what each asks of the ticket system, the forge and the web API.
- [c4-contract-model](c4/c4-contract-model.md): the types of the factory definition and of a contract.
- [c4-gate](c4/c4-gate.md): the types of a gate and the order of its checks.
- [c4-runner-and-ledger](c4/c4-runner-and-ledger.md): the types of a run, and how one step and one task go.
- [c4-run-record](c4/c4-run-record.md): the record of a run and how a run continues from it.
- [c4-web-api-resources](c4/c4-web-api-resources.md): the resources, the events and the errors of the web API. Phases 1 to 6 are built.

## UX specification

[ux/](ux/README.md) holds the artboards of the web UI, with the use case and the route of each, the words they use and their tokens.

## Decisions

Each decision is one file in [adr/](adr/), written from the template in [templates/adr.md](templates/adr.md). A decision is never deleted. A new one supersedes it. A decision with the status `proposed` is written down and not taken yet: no code may rest on it until it is `accepted`.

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
| [ADR-0028](adr/ADR-0028-each-attempt-is-a-fresh-session.md) | Each attempt is a fresh agent session that sees only its brief | superseded by ADR-0054 | design |
| [ADR-0029](adr/ADR-0029-the-repository-is-a-monorepo-of-modules.md) | The repository is a monorepo of packages, and the engine is three Go modules | accepted | user |
| [ADR-0030](adr/ADR-0030-the-pipeline-takes-inputs-and-fetches-nothing-fixed.md) | The pipeline takes inputs, and every source it fetches from is an input | accepted | user |
| [ADR-0031](adr/ADR-0031-the-web-ui-is-a-package-of-its-own.md) | The web UI is a package of its own that no Go module depends on | accepted | user |
| [ADR-0032](adr/ADR-0032-the-web-ui-is-checked-in-a-browser-with-playwright-cli.md) | The web UI is checked in a browser with the Playwright CLI while it is built | accepted | user |
| [ADR-0033](adr/ADR-0033-the-web-ui-reaches-the-engine-through-a-web-api-of-its-own.md) | The web UI reaches the engine through a web API that is a module of its own | accepted | user |
| [ADR-0034](adr/ADR-0034-the-web-api-is-a-third-face-of-the-one-layer-of-operations.md) | The web API is a third face of the one layer of operations | accepted | user |
| [ADR-0035](adr/ADR-0035-the-interface-is-http-with-json-and-events-in-one-openapi-file.md) | The interface of the web API is HTTP with JSON and server-sent events, written down in one OpenAPI file | accepted | design |
| [ADR-0036](adr/ADR-0036-the-environment-of-the-operator-signs-the-person-in.md) | The environment of the operator signs the person in | accepted | user |
| [ADR-0037](adr/ADR-0037-the-web-api-serves-one-workspace-and-keeps-its-own-state-outside-the-run-store.md) | The web API serves one workspace and keeps its own state outside the run store | superseded by ADR-0066 | design |
| [ADR-0038](adr/ADR-0038-the-record-of-an-attempt-keeps-the-console-of-its-session.md) | The record of an attempt keeps the console of its session | accepted | design |
| [ADR-0039](adr/ADR-0039-a-run-is-stopped-through-a-request-in-its-record.md) | A run is stopped through a request in its record | accepted | design |
| [ADR-0040](adr/ADR-0040-a-failed-run-continues-with-its-gate-or-with-its-work-or-is-left.md) | A failed run continues with its gate or with its work, or is left, as a person chooses | accepted | design |
| [ADR-0041](adr/ADR-0041-every-decision-of-a-person-is-added-to-a-log.md) | Every decision of a person is added to a log | accepted | design |
| [ADR-0042](adr/ADR-0042-the-web-api-starts-the-package-manager-and-the-engine-does-not.md) | The web API starts the package manager, and the engine still does not | accepted | design |
| [ADR-0043](adr/ADR-0043-packing-a-skill-writes-a-package-of-the-workspace.md) | Packing a skill writes a package of the workspace | accepted | design |
| [ADR-0044](adr/ADR-0044-notifications-belong-to-the-web-api-and-only-tell.md) | Notifications belong to the web API, and a notification only tells | accepted | user |
| [ADR-0045](adr/ADR-0045-a-person-can-prompt-a-running-agent.md) | A person can prompt a running agent | accepted | design |
| [ADR-0046](adr/ADR-0046-the-web-ui-is-built-from-the-tokens-of-the-ux-specification.md) | The web UI is built from the tokens of the UX specification, without a component library | accepted | design |
| [ADR-0047](adr/ADR-0047-the-web-api-answers-only-its-own-page.md) | The web API answers only its own page | accepted | design |
| [ADR-0048](adr/ADR-0048-the-factory-commits-a-settings-file-that-a-person-saved-through-it.md) | The factory commits a settings file that a person saved through it | accepted | design |
| [ADR-0049](adr/ADR-0049-the-web-api-saves-an-intent-and-starts-its-run-in-one-request.md) | The web API saves an intent and starts its run in one request | accepted | user |
| [ADR-0050](adr/ADR-0050-the-factory-commits-what-a-change-of-the-packages-wrote.md) | The factory commits what a change of the packages wrote | accepted | design |
| [ADR-0051](adr/ADR-0051-the-rules-file-names-the-people-of-each-group.md) | The rules file of the notifications names the people of each group | accepted | user |
| [ADR-0052](adr/ADR-0052-a-notification-is-worked-out-from-the-records.md) | A notification is worked out from the records, and only what was read, put aside and sent is kept | accepted | design |
| [ADR-0053](adr/ADR-0053-the-engine-writes-a-settings-file-that-a-face-hands-it.md) | The engine writes a settings file that a face hands it | accepted | design |
| [ADR-0054](adr/ADR-0054-an-attempt-is-a-fresh-session-that-may-get-prompts-of-a-person.md) | An attempt is a fresh agent session that starts from its brief and may get prompts of a person | accepted | design |
| [ADR-0055](adr/ADR-0055-a-browser-extension-starts-a-run-from-a-ticket.md) | A browser extension starts a run from a ticket, as a package of its own | accepted | user |
| [ADR-0056](adr/ADR-0056-the-extension-acts-with-the-sessions-of-the-browser.md) | The extension acts with the sessions of the browser and keeps no token | accepted | user |
| [ADR-0057](adr/ADR-0057-the-graph-reads-the-steps-from-the-log-of-the-job.md) | The graph reads the steps of the factory from the log of the job | accepted | user |
| [ADR-0058](adr/ADR-0058-the-extension-reaches-the-web-api-as-a-program-of-the-person.md) | The extension reaches the web API as a program of the person | accepted | design |
| [ADR-0059](adr/ADR-0059-the-extension-is-plain-typescript-on-manifest-v3.md) | The extension is plain TypeScript on Manifest V3, with the tokens of the UX specification | accepted | design |
| [ADR-0060](adr/ADR-0060-the-extension-reports-a-run-in-one-comment-of-the-ticket.md) | The extension reports the state of a run in one comment of the ticket | accepted | user |
| [ADR-0061](adr/ADR-0061-a-failed-gate-can-send-its-loop-back-to-an-earlier-step.md) | A failed gate can send its loop back to an earlier step, before a person is asked | accepted | design |
| [ADR-0062](adr/ADR-0062-the-judges-of-the-review-score-the-change-and-not-the-workspace.md) | The judges of the review score the change, and not the workspace | accepted | design |
| [ADR-0063](adr/ADR-0063-several-runs-work-at-once-each-in-a-workspace-of-its-own.md) | Several runs work at once, each in a workspace of its own | accepted | user |
| [ADR-0064](adr/ADR-0064-a-run-workspace-is-a-worktree-with-the-packages-of-its-home-workspace.md) | A run workspace is a worktree that the engine makes, with the packages of its home workspace | accepted | design |
| [ADR-0065](adr/ADR-0065-a-lock-says-that-a-run-is-at-work-and-the-runner-settings-limit-the-runs-at-once.md) | A lock in the workspace says that a run is at work, and the runner settings limit the runs at once | accepted | design |
| [ADR-0066](adr/ADR-0066-the-web-api-serves-the-workspaces-that-the-operator-names.md) | The web API serves the workspaces that the operator names | accepted | design |
| [ADR-0067](adr/ADR-0067-the-records-of-a-run-workspace-move-to-its-home-workspace-when-it-is-removed.md) | The records of a run workspace move to its home workspace when it is removed | accepted | design |
| [ADR-0068](adr/ADR-0068-the-live-view-switches-between-the-runs-at-work-with-a-row-of-tabs.md) | The live view switches between the runs at work with a row of tabs | accepted | user |
| [ADR-0069](adr/ADR-0069-a-person-opens-a-workspace-in-the-web-ui-below-the-folder-that-the-operator-lets-it-browse.md) | A person opens a workspace in the web UI, below the folder that the operator lets it browse | accepted | user |
| [ADR-0070](adr/ADR-0070-a-person-sets-up-the-factory-of-a-workspace-in-the-web-ui-and-makes-a-folder-in-the-file-view.md) | A person sets up the factory of a workspace in the web UI, and makes a folder in the file view | accepted | user |
| [ADR-0071](adr/ADR-0071-the-repository-is-on-gitlab-too-and-a-gitlab-pipeline-runs-its-checks.md) | The repository is on GitLab too, and a GitLab pipeline runs its checks | accepted | user |
| [ADR-0072](adr/ADR-0072-a-run-can-be-started-with-a-model-for-a-step-and-the-pipeline-takes-it-as-an-input.md) | A run can be started with a model for a step, and the pipeline takes it as an input | accepted | user |
| [ADR-0073](adr/ADR-0073-the-pipeline-runs-a-factory-in-a-folder-of-its-project-and-takes-the-claude-key-from-a-named-variable.md) | The pipeline runs a factory in a folder of its project, and takes the key of the Claude Code CLI from a variable that an input names | accepted | user |

## Open items

[open-items.md](open-items.md) lists the decisions, follow-ups and checks that are known and not done yet. Defects of the code are in [the findings](../requirements/findings.md).
