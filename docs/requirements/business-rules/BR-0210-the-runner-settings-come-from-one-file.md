---
id: BR-0210
title: The runner settings of a run come from one file
---
# BR-0210 The runner settings of a run come from one file

## Statement
A run takes its runner settings from the named file when one is named, else from the workspace, else from the package from which the factory took its definition, with the built-in settings in place of a file that does not exist.

## Rationale
Not recorded.

## Enforced by
- `core/ops/ops.go` (`RunnerFile`): the named file, else the runner settings of the workspace, else those of the package that ships the factory definition. A factory definition that is named by its file counts as the one of the workspace, so the runner settings of a package are then not read. Test: `cli/internal/cli/produce_test.go::TestTheRunnerSettingsComeFromTheFactoryPackageUnlessTheWorkspaceHasItsOwn`.
- `core/internal/runcfg/runcfg.go` (`Load`, `Default`): a file that does not exist gives the built-in settings: read and edit tools, 3 attempts, 30 minutes for a session, no cost limit. Test: `core/internal/runcfg/runcfg_test.go::TestAMissingFileGivesTheBuiltInDefaults`.
- `core/ops/limits.go` (`SetLimits`): the factory writes the cost limits to the runner settings of the workspace. A workspace without them starts from the settings in force, so the settings of the package of the factory are kept and the workspace has its own from then on. Test: `cli/internal/cli/costs_test.go::TestLimitsStartFromTheSettingsOfTheFactoryPackage`.
- `core/core/internal/runcfg/runner.schema.yaml`: its header says where the host reads the runner settings.

## Applies to
- UC-0005
- UC-0006
- UC-0308
- UC-0504
