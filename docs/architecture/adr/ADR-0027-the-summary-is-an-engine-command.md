---
id: ADR-0027
title: The summary of a run is an engine command, written in Markdown
status: accepted
date: 2026-12-18
source: design
---
# ADR-0027 The summary of a run is an engine command, written in Markdown

## Context
The plan of the light factory, 2026-12-18, names gap G5: the person who reviews gets no account of the run, of what was asked, what the checks and judges said and where the agents struggled. Review capacity is the ceiling in every source of that plan. Its decision D5 makes the summary an engine command, `factory summary`, written in Markdown. The reason: the summary reads only the record of the run, which the engine owns, and it becomes the description of the merge request.

## Decision
`factory summary` prints one page in Markdown about a run, by default the latest one. It reads the record of the run and the change from its base commit, and has these sections: the request, what changed, the tasks, the checks, the findings that are still open, the report of the last agent, and how the run went, step by step. A section with nothing to say is left out, except "What changed". The runner also keeps the summary as `summary.md` in the record of the run. `git-release/commit-change` puts it into the body of the release commit, and the pipeline uses it as the text of the merge request.

## Consequences
- The person who reviews reads the account of the run in the merge request, without the record of the run.
- A package for another forge needs no code of its own to describe a run: it calls `factory summary`.
- The format of the summary changes with the engine, not with a package.
- The release commit carries the summary in its body (see ADR-0015).

## Alternatives
None recorded.

## Evidence
- `internal/report/summary.go`
- `internal/report/summary_test.go::TestTheSummaryOfARunHasEverySection`
- `internal/cli/produce_test.go::TestSummaryPrintsTheLatestRun`
- `internal/runner/runner_test.go::TestTheRunnerKeepsTheSummaryOfTheRunOnDisk`
- `packages/git-release/actions/commit-change/main_test.go::TestTheSummaryOfTheRunIsInTheBodyOfTheCommit`
