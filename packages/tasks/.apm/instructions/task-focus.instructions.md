---
description: How to work on the one task of the plan that the step is told about.
applyTo: "app/**"
---
# Work on your task

When the plan of a change has a task file, the factory runs this step once for each task. Your prompt then has a section `# Your task`: the id and title of the task, the use cases it covers, the files it names, and which use cases are due and which are pending.

- Work on that task only. Do not start the work of a later task, even when you see how.
- Change the files the task names, and the tests beside them. If the task needs another file, change it and say why in your report. The gate warns about every other file you change.
- Due use cases: their tests and acceptance scenarios must pass when this task ends.
- Pending use cases: later tasks cover them. Their acceptance scenarios in `app/acceptance/` do not run yet, and they may not compile until the code of those tasks exists. They are not yours: do not write code for them.
- Run Go commands from the workspace root with `-C app`. Do not use `cd`. These must be clean when your task ends:
  - `gofmt -l app`
  - `go -C app vet` and `go -C app test` for each package of the product other than `./acceptance`, such as `go -C app vet .` and `go -C app test .`: the unit tests.
  - `go -C app test -run '^TestUC001_' ./acceptance` for each due use case, with its number in place of 001: the tests of the due use cases.
- `go -C app vet ./...` and `go -C app test ./...` may fail on the scenarios of pending use cases, because those may call code that does not exist yet. That is not yours to fix. While a pending scenario does not compile, the command for the due scenarios fails to build too. The gate then runs the due scenarios in a copy of `app/` without the files of the pending use cases, so repair only a failure that names a file of a due use case or the code of your task.
- Read the section `# Handoffs of the tasks this one needs`. It says which files those tasks changed and what their agents reported.
- Without a section `# Your task`, the step works on the whole change, as the other instructions say.
