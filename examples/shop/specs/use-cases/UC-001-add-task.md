---
id: UC-001
title: Add a task
primary_actor: user
---
# UC-001 Add a task

## Goal
The user wants to write down something they have to do, so that they do not forget it.

## Actors
- user (primary)

## Preconditions
- The user has a to-do list.

## Main flow
1. The user gives a description of a task.
2. The to-do list checks that the description contains at least one character other than blank space.
3. The to-do list adds the task as an open task.
4. The to-do list shows the user all tasks, including the new task.

## Alternative flows
- 2a. The description is empty or only blank space: the to-do list tells the user that a task needs a description, adds nothing, and the use case ends.

## Postconditions
- The to-do list contains the new task, and the task is open.

## Business rules
- BR-001
- BR-002
