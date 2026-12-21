---
id: BR-0303
title: An agent cannot change the files its step protects
---
# BR-0303 An agent cannot change the files its step protects

## Statement
A path that the runner settings protect for a step is a protected path for the agent session and the actions of that step.

## Rationale
A step can protect paths to enforce a rule that an instruction gives, such as "do not change the specs". The acceptance scenarios are written before the code, and the agents that write and review the code cannot change them, so that no test is within the write access of the implementer.

## Enforced by
- `core/internal/runcfg/runcfg.go`: `protect` is set in the defaults or per step, and each path must stay inside the workspace. Tests: `core/internal/runcfg/runcfg_test.go::TestAStepCanProtectPathsOfTheWorkspace`, `core/internal/runcfg/runcfg_test.go::TestAProtectedPathMustBeInsideTheWorkspace`.
- `core/runner/runner.go` (`work`, `runAction`): adds the paths of the step to the protected paths of its session and its actions, and gives an action none of the files below them. Tests: `core/runner/runner_test.go::TestAStepThatProtectsAPathTellsItsAgentAndNoOtherAgent`, `core/runner/runner_test.go::TestAnAgentThatChangesAPathItsStepProtectsStopsTheRun`, `core/runner/runner_test.go::TestAnActionIsNotGivenTheFilesItsStepProtects`.
- `packages/go-factory/runner.yaml`: protects `specs/` and `plans/` at `outer/scenarios`, `specs/`, `plans/` and `app/acceptance/` in the inner loop, and `plans/` and `app/acceptance/` at `outer/review`.

## Applies to
- UC-0006
- UC-0301
- UC-0309
- UC-0603
