---
id: UC-006
title: Add a task to the todo list
primary_actor: professional
---
# UC-006 Add a task to the todo list

## Goal
The professional wants to add a task to the todo list, so that the professional knows which work is still open.

## Actors
- professional (primary)

## Preconditions
- The professional has work that is not yet written down.

## Main flow
1. The professional writes the description of a task.
2. The professional asks the todo application to add the task.
3. The todo application adds the task to the todo list as open.

## Alternative flows
- 2a. The task has no description: the todo application tells the professional that a task needs a description, and the use case ends without adding a task.

## Postconditions
- The task is in the todo list and is open.

## Business rules
- BR-006
