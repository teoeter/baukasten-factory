---
id: ADR-0071
title: The repository is on GitLab too, and a GitLab pipeline runs its checks
status: accepted
date: 2026-12-21
source: user
---
# ADR-0071 The repository is on GitLab too, and a GitLab pipeline runs its checks

## Context
The repository lives on GitHub, and the workflow `.github/workflows/ci.yml` runs its checks there. The package `gitlab-pipeline` (ADR-0016) runs a factory in GitLab CI. A repository includes the files of the package from a copy of the factory on its own instance (ADR-0030). No such copy was on GitLab.com, so the files had never run on a real GitLab. The user asked on 2026-12-21 to put the factory on GitLab.com, as the project `teo.eterovic/factory`, and to give the project its pipelines.

## Decision
The repository is pushed to GitLab.com as well as to GitHub. The file `.gitlab-ci.yml` at the root runs the checks of the repository there. It has one job per kind of package, each with the make target that a developer runs (ADR-0029), as the GitHub workflow has. The pipeline runs for a merge request and for the default branch. It needs no model and no secret.

The two files run the same checks. A test reads both and the target `check` of the Makefile, and fails when a file leaves out a check.

The file at the root is not the pipeline of a factory. It includes nothing of `gitlab-pipeline`. ADR-0073 changes this: the file includes the jobs, to run the factory `examples/todo`. A repository with a factory on GitLab.com includes the files of the package from the project with `include:project`, and sets the input `factory-repository` to it.

## Consequences
- A change goes to two hosts. Neither host copies the other: the person who merges pushes to both.
- A new check goes into the Makefile, into the GitHub workflow and into `.gitlab-ci.yml`. The test names the file that misses it.
- The jobs of `.gitlab-ci.yml` fetch from public sources: the images, the installer of APM, the Go modules and the npm packages. BR-0406 is a rule for the jobs of `gitlab-pipeline`, and not for this file.
- The project on GitLab.com is private. A project that includes the files from it must be allowed to use its job token: Settings, CI/CD, Job token permissions.
- The default of the input `factory-repository` stays the public repository on GitHub.
- The number of this ADR is 0071, because the numbers 0061 to 0070 belong to decisions that are written and not merged yet.

## Alternatives
- Move the repository to GitLab and leave GitHub. Not taken: the user did not ask for it, and the guides and the defaults of the inputs name the public repository on GitHub.
- Let GitLab pull from GitHub by itself. Not taken: a pull mirror needs a paid plan on GitLab.com.
- Run `make check` in one job. Not taken: the Go code and the web code need different images, and one job per kind of package shows at once which kind failed.

## Evidence
- `.gitlab-ci.yml`
- `.github/workflows/ci.yml`
- `Makefile`: the target `check`
- `docs/ci_test.go::TestBothPipelinesOfTheRepositoryRunEveryCheckOfMakeCheck`
