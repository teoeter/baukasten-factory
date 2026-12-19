---
id: BR-0211
title: The runner settings name only steps of the factory
---
# BR-0211 The runner settings name only steps of the factory

## Statement
Runner settings that name a step the factory definition does not have are a configuration error, and no run starts with them.

## Rationale
Not recorded.

## Enforced by
- `core/internal/runcfg/runcfg.go` (`Parse`): every key under `steps` must be a step of the factory. Test: `core/internal/runcfg/runcfg_test.go::TestInvalidSettingsAreRejected`.
- `core/ops/ops.go` (`Runner`, `Config`): the runner settings are read before a run starts and when the workbench opens. Tests: `core/ops/ops_test.go::TestRunnerRejectsSettingsForAnUnknownStep`, `cli/internal/cli/produce_test.go::TestProduceRejectsRunnerSettingsForAnUnknownStep`.

## Applies to
- UC-0006
