---
id: ADR-0016
title: The pipeline is a package, and the engine names no forge
status: accepted
date: 2026-12-18
source: user
---
# ADR-0016 The pipeline is a package, and the engine names no forge

## Context
The factory hands its change to a person through a merge request (see ADR-0015), so something must push the branch, run the gates again and open the merge request. The plan of the light factory, 2026-12-18, records as decision D7, said by the user on that day: "gitlab only but make it modular". The forge is GitLab only, the pipeline is a package of its own with one file per job, so that a repository includes the parts it wants, and the engine and the other packages name no forge. Another forge is then another package. Phase 4 of that plan adds the reason for a package of its own: the pipeline belongs to a forge, and the factory does not.

## Decision
The package `gitlab-pipeline` holds the GitLab CI files and nothing else. It has no contract, because it extends no step. Its directory `ci/` has one file per job: `factory-produce` runs the factory alone from `FACTORY_INTENT` and pushes the branch, `factory-gates` runs the validators of every gate again on a clean machine, and `factory-merge-request` opens the merge request. `factory-tools` holds the setup they share, and `factory.gitlab-ci.yml` includes all four. The engine, `go-factory` and `git-release` do not push and call no forge.

## Consequences
- A repository includes all jobs or some of them. A team whose developers run the factory on their machines leaves out `factory-produce`.
- A team on another forge writes a package like `gitlab-pipeline` with three commands of the engine, `factory produce --intent`, `factory run --checks validators` and `factory summary`, and changes nothing else.
- The pipeline needs one CI variable of the project: a key for the models. A token that may push and open merge requests is optional. Without it the jobs use the credentials of their environment.
- The engine must run without a terminal and report with exit codes (BR-0207).
- BR-0404 follows from this decision.

## Alternatives
None recorded.

## Evidence
- `packages/gitlab-pipeline/apm.yml`
- `packages/gitlab-pipeline/ci/factory.gitlab-ci.yml`
- `packages/gitlab-pipeline/ci/factory-produce.gitlab-ci.yml`
- `packages/gitlab-pipeline/ci/factory-gates.gitlab-ci.yml`
- `packages/gitlab-pipeline/ci/factory-merge-request.gitlab-ci.yml`
- `packages/gitlab-pipeline/pipelines_test.go::TestTheGitLabPipelineIsSound`
- `docs/run-in-a-pipeline.md`
