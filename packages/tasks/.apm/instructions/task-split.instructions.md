---
description: How to split the plan into a task file that the factory works through one task after the other.
applyTo: "plans/**"
---
# Split the plan into tasks

The factory builds a change one task at a time. For each task it runs the steps that write, check and simplify the code once, and it checks the result before the next task starts. You write the list of tasks. The factory takes the order from it and keeps track of what passed. No agent marks a task as done.

## What to write

One file beside your plan, with the same name and the ending `.tasks.yaml`: `plans/PLAN-<nnn>-<slug>.tasks.yaml` for `plans/PLAN-<nnn>-<slug>.md`. A change has one task file. When you repair a plan that this change wrote before, edit its task file in place and write no second one. Write it in exactly this form:

```yaml
apiVersion: fgc/v1alpha1
kind: Tasks
tasks:
  - id: T1
    title: Add a task to the list
    covers: [UC-001]
    files: [app/go.mod, app/list.go, app/list_test.go]
    needs: []
  - id: T2
    title: Mark a task as done
    covers: [UC-002]
    files: [app/list.go, app/list_test.go]
    needs: [T1]
```

- `id`: `T1`, `T2` and so on, in the order of the `## Tasks` section of the plan.
- `title`: what the task adds, in a few words.
- `covers`: the ids of the use cases whose flows the task makes work. More than one task can cover a use case. Its acceptance scenarios must pass once the last of these tasks passed.
- `files`: every file the task creates or edits, tests included.
- `needs`: the tasks that must pass before this one starts. The factory runs the tasks in the order of `needs`, and else in the order of the file.

## Rules

- One task is one coherent slice of the change: code and its tests that can pass on their own, once the tasks it needs passed.
- A task lists at most 5 files that are not tests (`_test.go`). Split a bigger task.
- Every use case that the change adds or edits under `specs/use-cases/` is covered by a task.
- `covers` names use case ids only, such as `UC-001`.
- Keep the `## Tasks` section of the plan: it is the summary that a person reads. The task file is what the factory runs. Keep the two in step.
- Write one key and its value on one line. Put a title in double quotes when it holds `: `, ends in `:`, starts with a digit or a sign that is not a letter, or is `true`, `false` or `null`.
- Do not change an earlier plan or its task file. A change has one plan and one task file: put everything the change adds in the plan of this change.
