---
id: judge-model
title: Judge model
kind: system
---
# Judge model

## Description
The system that scores artifacts against the rubric of a judge. A judge passes when the score reaches its threshold. Today: the Claude Code CLI.

## Goals
- Get the rubric and the artifacts that it scores.

## Responsibilities
- Give a score from 0 to 1.
- Give findings that name the artifact, the criterion and the message.
- Use no tools.
