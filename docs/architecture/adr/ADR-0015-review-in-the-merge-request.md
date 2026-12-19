---
id: ADR-0015
title: The person reviews in the merge request, and the factory ends with a commit
status: accepted
date: 2026-12-18
source: design
---
# ADR-0015 The person reviews in the merge request, and the factory ends with a commit

## Context
The plan of the light factory, 2026-12-18, records as decision D1, said by the user on that day: the person reviews in the merge request, not in the factory, and the handoff happens in the pipeline. The factory runs on a developer's machine with the workbench, and alone in a pipeline job. Decision D2 of the same plan, assumed and not confirmed by the user, says how the factory hands over: a run on a developer's machine leaves no record in the repository, so a commit is the only thing the pipeline can read, and a forge fills a merge request from the commit of a one-commit branch.

## Decision
The factory ends with one action at `outer/release`: `commit-change` of the package `git-release`. It commits the change of the run on the branch `factory/<run id>`, without the records under `.factory/`. The commit message carries the request, the summary of the run and trailers that say where the change came from. The action does not push. The pipeline, or the developer, pushes the branch, runs the validators of every gate again, and opens the merge request (see ADR-0016). The package `sign-off` stays as it is, so a workspace still chooses where the person is: in the merge request with `git-release`, on the machine with `sign-off`, or nowhere.

## Consequences
- The person who reviews gets one commit and a summary of the run as the description of the merge request (see ADR-0027).
- Who may approve and merge is a rule of the forge, not of the factory.
- `git-release` is installed in no workspace of this repository, because a run here would commit into this repository.
- The engine needs no credentials for a forge.
- BR-0403 and BR-0404 follow from this decision.

## Alternatives
- Approvals, sign-off rules and approval screens in the factory: left out, because the person reviews in the merge request.
- Risk tiers that say which changes need which reviewers: left out, because they are a rule of the forge, such as code owners and approval rules.
- Feeding the outcome of a merge request back into the stats: left out, because it needs an integration with the forge.

## Evidence
- `packages/git-release/contract.yaml`
- `packages/git-release/actions/commit-change/main.go`
- `packages/git-release/actions/commit-change/main_test.go::TestTheChangeIsCommittedOnABranchOfTheRun`
- `packages/git-release/actions/commit-change/main_test.go::TestTheSummaryOfTheRunIsInTheBodyOfTheCommit`
- `README.md`
