---
id: ADR-0030
title: The pipeline takes inputs, and every source it fetches from is an input
status: accepted
date: 2026-12-19
source: user
---
# ADR-0030 The pipeline takes inputs, and every source it fetches from is an input

## Context
The jobs of `gitlab-pipeline` (ADR-0016) were copied into a repository, and they fetched from fixed public sources: the engine with `go install` from GitHub, the installer of APM from `aka.ms`, and the Claude Code CLI from the public npm registry. A GitLab Self-Managed instance of an enterprise often reaches none of them. The user asked on 2026-12-19 for a module that runs the factory alone on such an instance and starts with the intent as a parameter, and chose: no public fetches, and inputs with an input `intent`.

## Decision
Every file of `gitlab-pipeline` declares `spec:inputs`. A repository includes the files from a mirror of the factory on its own instance with `include:project` and `inputs:`, and does not copy them. The input `intent` of `factory.gitlab-ci.yml` starts a run. The variable `FACTORY_INTENT` keeps working, and wins when both are set.

Every source that a job fetches from is an input: the repository of the factory, the installer of APM, the registry of npm, the proxy of Go, the image and the tags of the runner. A job installs no tool that is on the `PATH` already, so an image that holds `go`, `apm`, `claude` and `factory` makes the jobs fetch nothing but the repository of the factory. A clone of a repository on the same instance uses the token of the job. The engine is built from that clone, at the version that the input `factory-version` names.

## Consequences
- An operator sets the inputs to the mirrors of the instance and runs the factory without the internet, apart from the model.
- The files need GitLab 17.0 or later, for `include` with `inputs`. The input `intent` in the form of a new pipeline needs GitLab 17.11 or later. An older instance sets `FACTORY_INTENT`.
- A default of an input may still name a public source, so that the files run on GitLab.com as before. A script names no host. BR-0406 holds this.
- The repository of the factory builds no image (ADR-0023). The operator makes one if they want one.
- A text with quotes or line breaks is safer in `FACTORY_INTENT` or in an intent file than in an input, because the documents of GitLab do not say how interpolation treats them.

## Alternatives
- Copy the files and edit the variables, as before. Not taken: a copy does not get the fixes of a new version.
- Start a run from an issue of GitLab. Not taken now: the user did not choose it.
- Ship the files as a component of the CI/CD catalog. Not taken now: a component lives in a project of its own with a fixed layout, and `include:project` from the mirror needs neither.

## Evidence
- `packages/gitlab-pipeline/ci/factory.gitlab-ci.yml`
- `packages/gitlab-pipeline/ci/factory-tools.gitlab-ci.yml`
- `packages/gitlab-pipeline/pipelines_test.go::TestTheGitLabPipelineIsSound`
- `packages/gitlab-pipeline/pipelines_test.go::TestNoScriptNamesAHost`
- `docs/run-in-a-pipeline.md`
