---
id: UC-002
title: Mark a task as done
primary_actor: user
---
# UC-002 Mark a task as done

## Goal
The user wants to record that a task has been done, so that the to-do list shows what is still left.

## Actors
- user (primary)

## Preconditions
- The to-do list contains at least one open task.

## Main flow
1. The user says which open task is done.
2. The to-do list marks the task as done.
3. The to-do list shows the user all tasks, with the task shown as done.

## Alternative flows
- 1a. The named task does not exist on the to-do list any more: the to-do list tells the user that the task was not found, changes nothing, and the use case ends.
- 1b. The named task is already done: the to-do list leaves it as done and continues at step 3.

## Postconditions
- The named task is done and is still on the to-do list.

## Business rules
- BR-002
- BR-003
