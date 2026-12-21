---
id: BR-0223
title: The runs at work at once stay within the limit of the runner settings
---
# BR-0223 The runs at work at once stay within the limit of the runner settings

## Statement
No run starts or continues while as many runs are at work in its home workspace and the run workspaces of that home workspace as the limit of the runner settings allows, which is one without the setting.

## Rationale
Runs at work at once spend at once, and each starts sessions of a model on the same machine. The limit belongs to the operator, as the cost limit does (ADR-0065). With the limit at one, the factory works as it did before ADR-0063, which is how a job of the pipeline runs it.

## Enforced by
- `core/internal/runcfg/runner.schema.yaml` and `core/internal/runcfg/runcfg.go` (`MaxRuns`, `MaxRunsIn`): `max_runs`, an integer of at least 1, which is 1 without the setting. Tests: `core/internal/runcfg/runcfg_test.go::TestMaxRunsIsOneWithoutTheSetting`, `core/internal/runcfg/runcfg_test.go::TestMaxRunsBelowOneIsRefused`.
- `core/ops/admit.go` (`free`, `admit`, `countAtWork`): counts the locks that are held in the home workspace and its run workspaces, under a second lock of the home workspace, so that two programs do not both pass. The limit is the one of the home workspace on disk. Tests: `core/ops/admit_test.go::TestARunOverTheLimitOfTheRunsAtOnceIsRefused`, `core/ops/admit_test.go::TestTwoRunsWorkAtOnceEachInARunWorkspace`, `core/ops/admit_test.go::TestARunThatWaitsDoesNotCountAgainstTheLimit`, `core/ops/admit_test.go::TestTwoStartsAtTheSameMomentDoNotBothPassTheLimit`, `cli/internal/cli/runworkspace_test.go::TestProduceSaysWhenTheLimitIsReached`, `api/internal/server/workspaces_test.go::TestTheLimitOfTheRunsAtOnceIsAConflict`.

## Applies to
- UC-0006
- UC-0311
- UC-0707
