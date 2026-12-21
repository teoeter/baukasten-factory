---
id: ADR-0057
title: The graph reads the steps of the factory from the log of the job
status: accepted
date: 2026-12-21
source: user
---
# ADR-0057 The graph reads the steps of the factory from the log of the job

## Context
The forge knows a run of the factory as three jobs in two pipelines: `factory-produce` on the default branch, then `factory-gates` and `factory-merge-request` on the branch of the run. The steps of the factory, such as `specify`, `plan` and `build`, run inside the first job, and the forge does not know them. The record of the run is an artifact of the job, and it is there only when the job ended. The user was asked on 2026-12-21 and chose a graph that shows the jobs and, inside the first, the steps of the factory.

## Decision
The extension reads the steps from the log of the job `factory-produce`. The job runs `factory produce --progress plain`, which prints one line for each event of the run (`core/report/lines.go`). The extension reads these lines: the id of the run, the start of an agent at a step, the result of a gate, the start and the end of a task, a pass of a loop, and the failure of the run.

The lines are an interface now. One set of test data holds them for both sides. A test of the engine runs a sample run and compares its lines with the files under `core/runner/testdata/`, and the test of the parser of the extension reads the same files. A change of a line fails the test of the engine until the files are written again, and then the test of the parser until the parser follows.

The extension learns the branch of the run from the id in the log, and finds the second pipeline and the merge request by that branch.

## Consequences
- The graph shows which step is at work while the job runs, with no change to the pipeline and no new output of the engine.
- A step shows when the log names it first. The graph does not know the steps that are still to come, so it grows as the run goes on.
- The words of the lines cannot change freely any more. The test says so when they do.
- A line that the parser does not know is skipped. The graph then lacks that detail and still shows the jobs.
- A log of a long run is read again in full every few seconds. It holds the lines of the events only, not the consoles of the agents, so it stays small.

## Alternatives
- Show the jobs only. Not taken: the user wants to see the step at work, and the first job runs for up to two hours.
- Have the job print the events as JSON for a program. Not taken now: it would change the pipeline and the log that people read. It is the way to go if the lines turn out too loose.
- Read the record of the run from the artifacts of the job. Not taken: the artifacts are there only after the job ended.

## Evidence
- `core/report/lines.go`, `core/runner/lines_test.go::TestTheLinesOfARunAreWhatTheExtensionReads`, `core/runner/testdata/lines.log`, `core/runner/testdata/lines-failed.log`
- `extension/src/gitlab/log.ts` (`parseLog`), `extension/src/gitlab/log.test.ts`
- `extension/src/workflow/gitlab.ts` (`fromGitLab`)
- `docs/requirements/use-cases/UC-0802-watch-the-run-of-a-ticket-as-a-graph.md`
