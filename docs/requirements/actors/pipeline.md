---
id: pipeline
title: Pipeline
kind: system
---
# Pipeline

## Description
The system that runs the factory without a terminal, runs its gates again and hands the change over as a merge request. Today: GitLab CI.

## Goals
- Run the factory alone from a request, with no person in the run.
- Hand a change over to the person who reviews it.

## Responsibilities
- Run the factory from a request and push the branch of the run with its one commit.
- Run the validators of every gate again on a clean machine, without a model.
- Open a merge request from the branch of the run after these gates passed.
- Keep the records of the run.
- Approve nothing and merge nothing.
