---
id: BR-0224
title: A run works in the workspace it is started in unless a run workspace is asked for
---
# BR-0224 A run works in the workspace it is started in unless a run workspace is asked for

## Statement
The factory makes a run workspace only for a run whose requester asked for one, whatever the limit of the runs at once is.

## Rationale
A job of the pipeline starts one run in its checkout and pushes the branch of the run from that checkout. A run that moved to another folder by itself would leave the job with nothing to push. The user asked on 2026-12-21 that the factory runs with only one in the pipeline too (ADR-0063).

## Enforced by
- `cli/internal/cli/produce.go` and `api/internal/runs/runs.go` (`Start`): a run workspace is made only for `--run-workspace`, or for `run_workspace` in the request. No setting makes it the default. Test: `cli/internal/cli/runworkspace_test.go::TestProduceWithoutTheFlagMakesNoWorktree`, with `max_runs` at three.
- `packages/gitlab-pipeline/ci/factory-produce.gitlab-ci.yml`: the job asks for none. Test: `packages/gitlab-pipeline/pipelines_test.go::TestTheJobThatProducesAsksForNoRunWorkspace`.

## Applies to
- UC-0311
- UC-0403
- UC-0709
