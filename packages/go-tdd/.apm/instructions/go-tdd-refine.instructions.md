---
description: How to simplify the code of a change without changing what it does.
applyTo: "app/**"
---
# Refine the change

The code under `app/` passed its tests in the step before this one. You make the code of this change simpler to read and to change. You do not change what it does. When your prompt has a section `# Your task`, the instruction task-focus decides what you build and which commands must be clean.

## How to work

1. Read the reports of the earlier steps. They name the files that this change created or edited. Read those files and the rest of `app/`.
2. In the code of this change, look for:
   - the same logic written twice: keep one and call it;
   - a helper that repeats what `app/` or the standard library already has: use that;
   - a function that does several things;
   - a name that differs from the words of the specs;
   - code that nothing uses, commented-out code, debug output and `TODO` notes.
3. Repair one finding at a time, with the smallest change that settles it. After each repair, run these from the workspace root. All three must be clean:
   - `gofmt -l app`
   - `go -C app vet ./...`
   - `go -C app test ./...`
4. When there is nothing to simplify, change nothing and say so.

Run Go commands from the workspace root with `-C app`, as shown. Do not use `cd`.

## Report

End with a list of what you simplified, one line each. Say so when you changed nothing.

## Rules

- Do not change behaviour, and do not add features.
- Change a test only where a rename makes it necessary. Never delete, skip or weaken a test.
- Leave code alone that this change did not write, unless it is the copy that you remove.
- Do not change anything under `specs/` or `plans/`.
