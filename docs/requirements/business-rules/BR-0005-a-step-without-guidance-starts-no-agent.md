---
id: BR-0005
title: A step without guidance starts no agent
---
# BR-0005 A step without guidance starts no agent

## Statement
A plain step whose brief holds no instruction and no skill starts no agent.

## Rationale
The factory has no features of its own. Every feature comes from a package, so a step that no package gives guidance to runs only its actions, if it has any, and its gate.

## Enforced by
- `core/runner/runner.go` (`work`): without an instruction or a skill, no agent session starts. Tests: `core/runner/runner_test.go::TestARunCompletesAndOnlyStepsWithGuidanceGetAnAgent`, `core/runner/runner_test.go::TestAStepWithActionsOnlyStartsNoAgentAndIsRecorded`.

## Applies to
- UC-0301
- UC-0306
- UC-0402
- UC-0603
- UC-0605
- UC-0702
