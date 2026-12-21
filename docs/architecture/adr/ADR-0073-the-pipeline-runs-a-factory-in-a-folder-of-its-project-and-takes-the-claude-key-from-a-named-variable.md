---
id: ADR-0073
title: The pipeline runs a factory in a folder of its project, and takes the key of the Claude Code CLI from a variable that an input names
status: accepted
date: 2026-12-22
source: user
---
# ADR-0073 The pipeline runs a factory in a folder of its project, and takes the key of the Claude Code CLI from a variable that an input names

## Context
The jobs of `gitlab-pipeline` ran the factory at the root of the project, and they left the key of the Claude Code CLI to the environment (ADR-0030). The user asked on 2026-12-22 to run a factory in the pipeline of `teo.eterovic/factory` itself, to build a todo app with Haiku. That project keeps the key in its CI/CD variable `TOKEN`. A variable of a project reaches only the jobs of that project, so the run has to be a job of the repository of the factory. The factory there is the example `examples/todo`, and not the root.

`TOKEN` is a name of the project, and not one that the Claude Code CLI reads. The CLI reads an API key from `ANTHROPIC_API_KEY` and a token of a subscription from `CLAUDE_CODE_OAUTH_TOKEN`.

## Decision
Every file of `gitlab-pipeline` that runs the engine takes the input `workspace`: the folder of the factory in the project, where its `apm.yml` is. The default is the root. `.factory-tools` builds the engine from `packages-path`, and then goes into the folder before it installs the packages. `factory-produce` reads the summary there and keeps the records of the folder.

`factory-produce` takes the input `claude-token-variable`: the name of a CI/CD variable that holds the key. When it is set, the job passes the value to the CLI as `CLAUDE_CODE_OAUTH_TOKEN` when it starts with `sk-ant-oat`, and as `ANTHROPIC_API_KEY` otherwise. It prints the value nowhere. Empty leaves the key to the environment, as before.

`factory-produce` keeps the branch of the run as the file `factory-run.bundle` in its artifacts, before it pushes. A push that fails then loses no work.

The file `.gitlab-ci.yml` at the root of the repository includes the jobs, with the factory `examples/todo`, the packages of the repository itself, Haiku for `inner/implement` and the key from `TOKEN`. Its checks do not run in a pipeline that has a request. This changes the sentence of ADR-0071 that the file includes nothing of `gitlab-pipeline`.

## Consequences
- A repository can hold its factory in a folder, as a monorepo does.
- A project names its own variable for the key. The input holds the name, never the key.
- A protected variable reaches only a job on a protected branch. `factory-produce` runs on the default branch, which GitLab protects by default.
- The repository of the factory runs its own factory in its pipeline. A pipeline started with `FACTORY_INTENT` runs only `factory-produce`.
- The artifacts hold the code that the run wrote, for members with the role Developer or higher, for 30 days.

## Alternatives
- Set `ANTHROPIC_API_KEY: $TOKEN` in the `.gitlab-ci.yml` of the project. Not taken: it cannot tell a key of the API from a token of a subscription, and every job gets the key.
- A second project with the factory. Not taken: `TOKEN` is a variable of this project.
- `cd` into the folder in a script of the project. Not taken: the setup of the jobs runs before the script of the project.

## Evidence
- `packages/gitlab-pipeline/ci/factory-tools.gitlab-ci.yml`
- `packages/gitlab-pipeline/ci/factory-produce.gitlab-ci.yml`
- `packages/gitlab-pipeline/pipelines_test.go::TestTheGitLabPipelineIsSound`
- `.gitlab-ci.yml`
- `docs/run-in-a-pipeline.md`
