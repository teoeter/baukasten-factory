---
id: UC-004
title: Plan the tasks of the day
primary_actor: professional
---
# UC-004 Plan the tasks of the day

## Goal
The professional wants to list the tasks for a day in the notes web application and mark them as done, so that the workday stays organised.

## Actors
- professional (primary)

## Preconditions
- The professional has opened the tasks of a day in the notes web application in a web browser.

## Main flow
1. The professional writes the description of a task.
2. The professional asks the notes application to add the task to the day.
3. The notes application adds the task to the list of that day as open.
4. The professional marks the task as done when the work is finished.
5. The notes application shows the task as done and keeps it in the list of that day.

## Alternative flows
- 3a. The task has no description: the notes application tells the professional that a task needs a description, and the use case ends without adding a task.

## Postconditions
- The task is in the list of exactly one day.
- The task is shown as done if the professional finished it.

## Business rules
- BR-005
