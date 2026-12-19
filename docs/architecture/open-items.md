# Open items

This file lists the work on the factory that is known and not done. That covers three things:

- decisions that a person still has to make;
- follow-ups of the light factory and of the task ledger;
- checks that never ran.

It is the state on 2026-12-19. Remove an item when it is done or decided. The column `See` names the use cases, business rules and decision records that an item touches. When an item is done, update them as well. Defects of the code that a reverse engineering found are in [the findings](../requirements/findings.md), not here.

## Decisions

| # | Item | Why it is open | See |
|---|---|---|---|
| O-02 | A first real run with models, on a small request, in task mode. | No run with real models has used a task file. Only a real run shows whether the instructions lead the plan agent to write a task file that passes the gate. It also shows whether the inner loop keeps to its task. It costs money, so a person decides when. | UC-0302, UC-0503 |
| O-03 | The interface between the web UI and the engine: a command that serves the records of the runs, files that the engine writes for the page, or something else. | The web UI is a scaffold and shows no data of a run until a use case and a decision name the interface. | ADR-0031, ADR-0017, ADR-0025 |

## Task ledger

| # | Item | Why it matters | See |
|---|---|---|---|
| O-10 | A snapshot of the workspace reads every file again. | The temporary index starts from `read-tree HEAD`, which has no stat data, so every gate and every action inside a task hashes the whole workspace. That is fine for `app/` and slow for a large repository in the pipeline. Starting from a copy of the index of the repository gives the same tree. | UC-0302, UC-0403 |
| O-11 | The table of tasks does not reach the merge request. | `## Tasks` comes before `## Checks` in `summary.md`, and `commit-change` keeps only the part from `## Checks` on. The body of the release commit, and with it the description of the merge request, has no task statuses. Only the task file itself is in the diff. | UC-0302, UC-0402, UC-0404, F-10 in [the findings](../requirements/findings.md) |
| O-12 | `outer/review` sees only the reports of the last task. | A new task puts the steps of the inner loop back to the start, which clears their reports. The handoffs of the tasks go to no step of the outer loop. The review could get the handoffs of all tasks. | UC-0302, ADR-0028 |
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

## Documents

| # | Item | Why it matters | See |
|---|---|---|---|
| O-30 | The diagrams in `docs/diagrams/` that the README shows are out of date. | They show five packages and no step `scenarios`. A new drawing, `docs/diagrams/factory-architecture.svg`, has every package, loop and step. It is not committed, it does not show tasks, and the README does not show it. | [c4/](c4/) |
| O-31 | The design and the plan of the task ledger exist only on one disk. | They are under `docs/superpowers/`, which git ignores. The views in [c4/](c4/) and [the run-the-factory guide](../run-the-factory.md) describe the result. | ADR-0021 |
| O-32 | `docs/start-a-new-factory.md` holds an edit that is not committed. | The file is not tracked. Its owner decides whether it goes into the repository. | UC-0001 |
