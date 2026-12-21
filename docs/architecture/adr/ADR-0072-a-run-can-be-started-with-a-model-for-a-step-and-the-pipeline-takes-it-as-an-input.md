---
id: ADR-0072
title: A run can be started with a model for a step, and the pipeline takes it as an input
status: accepted
date: 2026-12-22
source: user
---
# ADR-0072 A run can be started with a model for a step, and the pipeline takes it as an input

## Context
The runner settings give each step its model (ADR-0012). The package `go-factory` ships them with `sonnet` for every step. The user asked on 2026-12-22 to use Haiku for the implementation, and to set it in the pipeline.

The settings come from one file: `runner.yaml` of the workspace, else the one of the package. A file of the workspace replaces the one of the package as a whole. A pipeline that wants another model for one step would need a whole second file, with a copy of every other setting. A copy that forgets the protected paths or the denied tools gives an agent more than the package allows, and a copy does not get the changes of a new version of the package.

## Decision
`factory produce` takes the flag `--model <loop>/<step>=<model>`. The flag may be given more than once, and one value may hold several, separated by commas. The model replaces the model of that step in the runner settings for this run. Every other setting stays as the file says (BR-0228). A step that the factory does not have is a configuration error, and no run starts.

The job `factory-produce` of the package `gitlab-pipeline` takes the input `models`, as `inner/implement=haiku`, or several separated by commas. The input becomes the variable `FACTORY_MODELS`, and the job passes it to `--model` when it is not empty. Empty keeps the models of the runner settings.

The model is a name that the agent backend takes, such as `haiku`, `sonnet` or a full model id. The engine does not check the name: the Claude Code CLI does, when the step starts.

## Consequences
- A pipeline sets the model of a step in its include, without a file of runner settings.
- The model of a step can differ between the workbench and the pipeline of the same repository.
- The records of a run name the model of each session, as before. A model that the run was started with is seen there.
- A wrong model name fails the step when its agent starts, and not before the run.
- `--model` is not offered by the web API and the workbench. A person who wants another model there edits `runner.yaml`.

## Alternatives
- An input `runner` that names a second settings file for the pipeline. Not taken: the copy of every other setting, as above.
- Let a `runner.yaml` of the workspace lay its fields over the one of the package. Not taken now: it changes what every existing workspace file means.
- One model for all steps. Not taken: the user asked for the implementation only, and the judges and the review keep their model.

## Evidence
- `core/internal/runcfg/runcfg.go` (`SetModel`)
- `core/ops/ops.go` (`Models`)
- `cli/internal/cli/produce.go` (the flag `--model`)
- `packages/gitlab-pipeline/ci/factory-produce.gitlab-ci.yml`
- `core/internal/runcfg/runcfg_test.go::TestAModelForOneRunWinsOverTheSettingsOfItsStep`
- `cli/internal/cli/produce_test.go::TestProduceGivesAStepTheModelThatTheRunIsStartedWith`
- `packages/gitlab-pipeline/pipelines_test.go::TestTheGitLabPipelineIsSound`
- `docs/run-in-a-pipeline.md`
