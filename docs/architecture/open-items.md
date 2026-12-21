# Open items

This file lists the work on the factory that is known and not done. That covers three things:

- decisions that a person still has to make, also about the web UI and the web API, of which everything is built but email and push;
- follow-ups of the light factory and of the task ledger;
- checks that never ran.

It is the state on 2026-12-21. Remove an item when it is done or decided. The column `See` names the use cases, business rules and decision records that an item touches. When an item is done, update them as well. Defects of the code that a reverse engineering found are in [the findings](../requirements/findings.md), not here.

## Decisions

| # | Item | Why it is open | See |
|---|---|---|---|
| O-02 | A first real run with models, on a small request, in task mode. | No run with real models has used a task file. Only a real run shows whether the instructions lead the plan agent to write a task file that passes the gate. It also shows whether the inner loop keeps to its task. It costs money, so a person decides when. | UC-0302, UC-0503 |
| O-44 | The answer to a prompt can take the place of the report of the step. | A first session with a real model took a prompt on 2026-12-21: the agent got it after the tool call that ran, answered it and the session ended, for $0.01. The answer was the last message of the turn, so it became the report of the step, which the steps after it are told. The agent had written that its report would follow, and the turn ended before it. Here the answer said what the step did. An answer to another question would say less. A way out is to ask a session that took a prompt for its report in one more turn, which costs a turn. A person decides. | UC-0309, ADR-0045, ADR-0054 |
| O-45 | Email and push to a phone are not built. | The user decided on 2026-12-21 with the words "Neither for now". The rules of the notifications have a place for both, and the columns `Push` and `Email` of the sheet of the rules are drawn and disabled. Building them needs a mail server and a push service that the operator names. | UC-0706, ADR-0044 |

## Task ledger

| # | Item | Why it matters | See |
|---|---|---|---|
| O-10 | A snapshot of the workspace reads every file again. | The temporary index starts from `read-tree HEAD`, which has no stat data, so every gate and every action inside a task hashes the whole workspace. That is fine for `app/` and slow for a large repository in the pipeline. Starting from a copy of the index of the repository gives the same tree. | UC-0302, UC-0403 |
| O-11 | The table of tasks does not reach the merge request. | `## Tasks` comes before `## Checks` in `summary.md`, and `commit-change` keeps only the part from `## Checks` on. The body of the release commit, and with it the description of the merge request, has no task statuses. Only the task file itself is in the diff. | UC-0302, UC-0402, UC-0404, F-10 in [the findings](../requirements/findings.md) |
| O-12 | `outer/review` sees only the reports of the last task. | A new task puts the steps of the inner loop back to the start, which clears their reports. The handoffs of the tasks go to no step of the outer loop. The review could get the handoffs of all tasks. | UC-0302, ADR-0054 |
| O-13 | No lasting test keeps the two readers of a task file in step. | The engine reads a task file with `core/internal/ledger` and the JSON Schema. The package `tasks` reads it with its own reader, which must never accept more. Two reviews compared the two readers on more than 180 cases and found no drift, but that comparison is not kept as a test. A shared list of cases that both modules run would keep them in step. | UC-0302, ADR-0021 |
| O-14 | The last fix of the task ledger had no review. | Commit `45da886` changed the message of `no-task-file` and the instruction `task-split` after the final review. It has a test, and the baseline and both end-to-end tests pass, but no reviewer read it. | UC-0302 |
| O-15 | A new use case added to an older plan runs without tasks when the change does not touch that plan's task file. | `task-graph` checks coverage only for the task files the change touched, and the engine then runs the loop once without a task. That is fine for a small change. A big change that edits an older plan loses the split. | UC-0302, BR-0502 |
| O-16 | `task-scope` counts only `_test.go` files as tests. | Files under `testdata/` and `app/go.sum` give warnings. It only warns. | UC-0302, BR-0109 |
| O-17 | Inside a task, `go-test` passes `-skip` to every package. | A test in another package that has the same name as a test of a pending scenario is skipped too. A `TestMain` in a pending file still runs. The gate of `outer/build` runs every test without a task, so nothing is left unchecked at the end. | UC-0302, ADR-0019 |

## Light factory

| # | Item | Why it matters | See |
|---|---|---|---|
| O-20 | The format repository `teoeter/baukasten` does not have the changes of the format yet. | `only`, `context`, the type `action`, `on_empty: skip`, `tasks` on a step and the file kind `Tasks` exist in this repository only. The specification of the format lives in its own repository. | BR-0006, ADR-0018, ADR-0020 |
| O-21 | The GitLab jobs have never run on GitLab. | Only a test of their structure checks the files of `packages/gitlab-pipeline`. The inputs, the include from a mirror, the clone with the job token and the build of the engine from the clone are new and untested on GitLab too. The input `factory-version` must name the version the packages were installed from. A clone that is there already is never refreshed. | UC-0403, UC-0404, ADR-0016 |
| O-22 | The judge `intent-coverage` passed its good sample by a small margin. | It scored 0.85 against a threshold of 0.8 in the only eval run. A second run could stop a run whose specs are fine. A few more runs would show whether the rubric is too strict. They cost money. | UC-0502, BR-0108 |
| O-23 | The pipeline blocks a test that a change removes on purpose. | `test-integrity` fails on a removed test, on branches `factory/*` too. A person cannot accept the removal in the pipeline. | UC-0104, UC-0404, ADR-0015 |
| O-24 | An empty change says that the run did not start from a commit. | See F-08 in [the findings](../requirements/findings.md). | UC-0405 |
| O-46 | The browser extension has never run against a real Jira or a real GitLab. | It starts a pipeline with the session of the browser: the cookie, the token of a GitLab page and the header `Origin`. None of this is a documented interface of GitLab. The tests and a check in Chromium against stand-ins pass. The guide lists eight points to check on the first run, and the fallback is a token in the settings, which is not built. | UC-0801, UC-0802, UC-0804, ADR-0056, [the guide](../start-from-a-ticket.md#before-the-first-run) |
| O-47 | The web UI does not show the removal of a run workspace. | The web UI names the workspace in its address and in its header, lists the workspaces and opens one in the file view (UC-0709, ADR-0069), and the sheet that starts a run asks for a run workspace. A row above the map lists the runs at work and moves between them (UC-0708). It still has no way to remove a run workspace, and it does not use `interrupted` of a run. Phase 5 of the plan. | UC-0707, UC-0311, UC-0313, ADR-0066 |
| O-53 | The view of the workspaces was built without an artboard, and no run with a real model started from it. | The user asked for the file view on 2026-12-21 and it was built in the same turn, from the tokens and the parts of the artboards. The sketch is in the UX specification, and the user has not seen it before the code. The header of a phone has no way to the view. The tests use stand-ins for the agent, so a run in a run workspace of a workspace that a person opened has not worked with a real model: see O-52. | UC-0709, ADR-0069, ADR-0046 |
| O-55 | The set up of a workspace was built without an artboard, and the first factory of a machine still starts at a terminal. | The user asked on 2026-12-21 to be asked to set up a workspace, and it was built in the same turn. The sketch is in the UX specification, and the user has not seen it before the code. The set up takes the packages of a workspace that is served, so a machine with no factory has nothing to take: a flag that names a folder of packages, with a choice of packages in the web UI, is the alternative of ADR-0070 that was left out. No set up has fetched a package from a network. | UC-0710, ADR-0070, BR-0712 |
| O-48 | The workbench lists only the runs of the workspace it was opened in. | Its screens read the run store of one workspace, and it still guesses that a run which says `running` was interrupted, where the lock now tells. A run with a run workspace is started and steered with the commands. Phase 6 of the plan. | UC-0312, ADR-0065 |
| O-49 | The browser extension sends a ticket to the first workspace, without a run workspace. | It has no setting for the workspace of the web API and none for a run workspace, so two tickets still wait for each other at the web API. Phase 7 of the plan, with a flow of UC-0801 and UC-0803 first. | UC-0801, UC-0803, ADR-0058 |
| O-50 | A message to the chat channel does not name its workspace. | One web API can serve several workspaces now, with one chat channel for all. Each workspace has its own loop that posts, and its messages look the same. | UC-0703, ADR-0044, ADR-0066 |
| O-52 | No run with a real model has worked in a run workspace. | The tests use the stand-ins for the agent. The lock, the worktree, the copy of the packages and the release on the branch of the run are tested each alone. A first real run shows whether the Claude Code CLI works in a worktree as it does in a checkout, and it costs money. | UC-0311, ADR-0009, ADR-0064 |

## Documents

| # | Item | Why it matters | See |
|---|---|---|---|
| O-30 | The diagrams in `docs/diagrams/` that the README shows are out of date. | They show five packages and no step `scenarios`. A new drawing, `docs/diagrams/factory-architecture.svg`, has every package, loop and step. It is not committed, it does not show tasks, and the README does not show it. | [c4/](c4/) |
| O-31 | The design and the plan of the task ledger exist only on one disk. | They are under `docs/superpowers/`, which git ignores. The views in [c4/](c4/) and [the run-the-factory guide](../run-the-factory.md) describe the result. | ADR-0021 |
| O-32 | `docs/start-a-new-factory.md` holds an edit that is not committed. | The file is not tracked. Its owner decides whether it goes into the repository. | UC-0001 |
