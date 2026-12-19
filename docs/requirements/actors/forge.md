---
id: forge
title: Forge
kind: system
---
# Forge

## Description
The system that hosts the repository, holds the merge request and keeps the rules of the project about who may approve and merge. Today: GitLab.

## Goals
- Hold the review of a change outside the factory.

## Responsibilities
- Receive the branch of a run when it is pushed.
- Start a pipeline for a request, and for the branch of a run.
- Hold the merge request that the pipeline opens.
- Keep the rules of the project that decide who may approve and merge: approval rules, code owners and protected branches.
