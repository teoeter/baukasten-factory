---
id: BR-0228
title: A model that a run is started with wins over the runner settings of its step
---
# BR-0228 A model that a run is started with wins over the runner settings of its step

## Statement
When a run is started with a model for a step, the agent of that step works with that model in this run, whatever model the runner settings give the step.

## Rationale
The user asked on 2026-12-22 to use Haiku for the implementation in the pipeline. The runner settings of a workspace replace those of the package as a whole, so a second settings file for the pipeline would have to copy every other setting, also the protected paths and the denied tools. A model for one run changes the model and nothing else (ADR-0072).

## Enforced by
- `core/internal/runcfg/runcfg_test.go::TestAModelForOneRunWinsOverTheSettingsOfItsStep`: the model replaces the one of the step, and every other setting of the step stays.
- `cli/internal/cli/produce_test.go::TestProduceGivesAStepTheModelThatTheRunIsStartedWith`: `factory produce --model <loop>/<step>=<model>` starts the agent of that step with the model.
- `cli/internal/cli/produce_test.go::TestProduceRefusesAModelForAStepThatTheFactoryDoesNotHave`: a model for a step that is not a step of the factory is a configuration error, and no run starts.

## Applies to
- UC-0301
- UC-0403
