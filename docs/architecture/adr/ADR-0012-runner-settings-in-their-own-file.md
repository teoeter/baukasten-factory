---
id: ADR-0012
title: The settings of the agents are a file of their own
status: accepted
date: 2026-12-16
source: design
---
# ADR-0012 The settings of the agents are a file of their own

## Context
When the runner started agents, it needed settings for them: the model, the tools, the attempts, the budgets and the time limits. The design of the runner, 2026-12-16, puts these into a separate file, `runner.yaml`, so that the factory definition and the format of the contracts do not change. The file belongs to the team that operates the factory. It is not part of the format: a host that does not start agents ignores it.

## Decision
`runner.yaml` holds the settings of the runner, under its own version `factory-runner/v1alpha1` and its own schema. It is optional. It has a cost limit for the run (`budget_usd`), what each task adds to that limit (`budget_usd_per_task`), the tools that no agent gets (`deny_tools`), `defaults` for every step, and `steps` keyed by `<loop>/<step>`. The settings of a step are the model, the tools, the attempt limit, a budget and a time limit for one session, and the paths it protects. A field of a step replaces the default, and a list replaces the whole list. Built-in defaults apply without the file: the model of the CLI, the tools `Read`, `Glob`, `Grep`, `Edit` and `Write`, 3 attempts and 30 minutes. The runner reads `runner.yaml` from the workspace, and else from the package that ships the factory (see ADR-0026). A key that names no step of the factory, or a protected path outside the workspace, is a configuration error before anything runs.

## Consequences
- An operator tunes the agents without touching the factory definition or a contract.
- A package can ask for the tools its guidance needs, and the operator can still deny a tool to every agent.
- A run fails with the reason `budget` once its sessions have spent its limit.
- A host other than this engine can read the factory and the contracts without knowing the runner settings.
- BR-0202, BR-0204, BR-0205 and BR-0303 follow from this decision.

## Alternatives
- Settings of the agents in `factory.yaml` or in the format of the contracts: not taken, so that neither changes for a host that does not start agents.

## Evidence
- `core/core/internal/runcfg/runner.schema.yaml`
- `core/internal/runcfg/runcfg.go`
- `packages/go-factory/runner.yaml`
- `core/internal/runcfg/runcfg_test.go::TestAMissingFileGivesTheBuiltInDefaults`
- `core/internal/runcfg/runcfg_test.go::TestAStepOverridesSingleFieldsAndInheritsTheRest`
- `core/internal/runcfg/runcfg_test.go::TestAnAgentGetsTheToolsItsGuidanceNeedsExceptTheDeniedOnes`
- `core/ops/ops_test.go::TestRunnerRejectsSettingsForAnUnknownStep`
- `cli/internal/cli/produce_test.go::TestTheRunnerSettingsComeFromTheFactoryPackageUnlessTheWorkspaceHasItsOwn`
