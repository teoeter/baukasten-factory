---
id: version-control
title: Version control
kind: system
---
# Version control

## Description
The system that holds the files of the workspace and their history. Today: git.

## Goals
- Let a run tell its own changes from the changes that were there before it.

## Responsibilities
- Record the commit that a run starts from.
- Name the files of the workspace that differ from a base commit.
- Keep a snapshot of the workspace at the start and at the end of each task of a run.
- Hold the release commit on the branch of the run.
- Give a run workspace: a worktree of the repository at a commit, and take it away again.
