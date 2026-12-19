---
id: BR-0406
title: A job of the pipeline fetches only from sources that an input names
---
# BR-0406 A job of the pipeline fetches only from sources that an input names

## Statement
No script of a job of the pipeline names a host to fetch from: every source comes from an input or a variable.

## Rationale
A GitLab Self-Managed instance of an enterprise often cannot reach the public internet. The user asked on 2026-12-19 for jobs that make no public fetch, so that an operator points each source at a mirror of the instance (ADR-0030).

## Enforced by
- `packages/gitlab-pipeline/pipelines_test.go::TestNoScriptNamesAHost`: no line of a script of the pipeline files names a host.
- `packages/gitlab-pipeline/ci/factory-tools.gitlab-ci.yml`: the inputs of the sources, and the setup that installs no tool that is on the `PATH` already.

## Applies to
- UC-0403
- UC-0404
