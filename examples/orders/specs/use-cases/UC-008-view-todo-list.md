---
id: UC-008
title: View the todo list
primary_actor: professional
---
# UC-008 View the todo list

## Goal
The professional wants to see all tasks of the todo list with their state, so that the professional knows which work is still open and which is finished.

## Actors
- professional (primary)

## Preconditions
- The todo list exists.

## Main flow
1. The professional asks to see the todo list.
2. The todo application presents every task of the todo list with its description.
3. The todo application marks each task as open or done.

## Alternative flows
- 2a. The todo list has no tasks: the todo application tells the professional that the todo list is empty.

## Postconditions
- The todo list is unchanged.

## Business rules
- BR-008
