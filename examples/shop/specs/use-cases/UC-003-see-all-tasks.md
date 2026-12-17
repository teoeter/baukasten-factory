---
id: UC-003
title: See all tasks
primary_actor: user
---
# UC-003 See all tasks

## Goal
The user wants to see every task in one place, so that they know what is open and what is done.

## Actors
- user (primary)

## Preconditions
- The user has a to-do list.

## Main flow
1. The user asks to see the to-do list.
2. The to-do list shows all tasks together, in the order they were added.
3. The to-do list shows for each task its description and whether it is open or done.

## Alternative flows
- 2a. The to-do list has no tasks: the to-do list tells the user that it is empty, and the use case ends.

## Postconditions
- The user has seen every task on the to-do list and its state.
- The to-do list is unchanged.

## Business rules
- BR-003
- BR-004
