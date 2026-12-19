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
- `internal/runcfg/runcfg.go` (`Parse`): every key under `steps` must be a step of the factory. Test: `internal/runcfg/runcfg_test.go::TestInvalidSettingsAreRejected`.
- `internal/ops/ops.go` (`Runner`, `Config`): the runner settings are read before a run starts and when the workbench opens. Tests: `internal/ops/ops_test.go::TestRunnerRejectsSettingsForAnUnknownStep`, `internal/cli/produce_test.go::TestProduceRejectsRunnerSettingsForAnUnknownStep`.

## Applies to
- UC-0006
