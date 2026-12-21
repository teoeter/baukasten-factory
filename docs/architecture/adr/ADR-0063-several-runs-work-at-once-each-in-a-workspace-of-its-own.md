---
id: ADR-0063
title: Several runs work at once, each in a workspace of its own
status: accepted
date: 2026-12-21
source: user
---
# ADR-0063 Several runs work at once, each in a workspace of its own

## Context
A person has several requests and wants the factory to work on them at the same time. Until now the factory had one run at work: ADR-0022 lets one agent write at a time, the web API refuses a second run beside a run of its own, and the mission says that the factory uses no worktrees. Nothing keeps two programs from starting two runs in one workspace, and such runs would write the same files and release each other's changes (Article 10, `Not yet held`).

The user asked on 2026-12-21 for several factories that run for several requests, in several repositories or worktrees. The user added that the same factory must run with only one in the pipeline.

## Decision
A run works in one workspace, and a workspace holds one run at work. Several runs work at once when each has a workspace of its own. A workspace of its own is one of three things: another repository, a worktree that a person made, or a run workspace, which is a worktree that the factory makes for one run (ADR-0064).

How many runs work at once is a parameter, and it is one unless the operator raises it (ADR-0065). A run that is started without an ask for a run workspace works in the workspace it is started in. A job of the pipeline starts one run in its checkout this way, and needs no worktree and no new setting.

Inside a run nothing changes: ADR-0022 holds, and one agent writes at a time in the workspace of its run.

A worktree is not containment. It gives a run its own files, and it keeps no agent inside them. Containment stays with the environment of the operator: ADR-0023.

## Consequences
- The workspace in which a person works can hold changes that are not committed while a run works in a run workspace.
- Each run still ends with a commit on a branch of the run. Two runs that change the same files give two branches, and the merge request of the second shows the conflict. The factory merges nothing.
- Runs at work at once spend at once. The limit of the runs at once is the brake, beside the cost limit of each run.
- The mission no longer says that the factory uses no worktrees. Article 10 says that a workspace holds one run at work.
- The web API serves several workspaces: ADR-0066.

## Alternatives
- Several runs in one workspace, on one set of files. Not taken: a run could not tell its changes from those of another run, and a release would commit both.
- Parallel agents inside one run. Not taken: ADR-0022 stands.
- Leave it to the person to make each worktree and to install its packages. Not taken as the only way: the web UI and the browser extension start a run without a terminal. It stays possible, because a worktree that a person made is a workspace like any other.

## Evidence
- The request of the user on 2026-12-21.
- The use cases UC-0311, UC-0312 and UC-0313 are built. UC-0707 is built at the web API and not in the web UI.
- `MISSION.md`, section "What this project does not do".
- `CONSTITUTION.md`, Article 10.
- `core/ops/admit_test.go::TestTwoRunsWorkAtOnceEachInARunWorkspace`
- `cli/internal/cli/runworkspace_test.go::TestProduceWithoutTheFlagMakesNoWorktree`
- `packages/gitlab-pipeline/pipelines_test.go::TestTheJobThatProducesAsksForNoRunWorkspace`
