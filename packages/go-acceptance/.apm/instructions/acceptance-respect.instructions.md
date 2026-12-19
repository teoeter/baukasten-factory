---
description: How to work with the acceptance scenarios that were written before the code.
applyTo: "app/**"
---
# Keep to the acceptance scenarios

The tests under `app/acceptance/` were written from the use cases before you started. They call the types and functions that the plan names. They run with every `go test ./...`, and the gate runs them too. When your prompt has a section `# Your task`, the instruction task-focus decides what you build and which commands must be clean.

- Make them pass by writing the code that the use case describes. Use the exported names that the plan and the scenarios use.
- You cannot change them. The factory stops the run when a file under `app/acceptance/` is different after your session.
- Do not write code that only serves to make a scenario pass, such as a special case for the values a scenario uses.
- When a scenario contradicts its use case, do not work around it. Say so in your report, with the name of the scenario and the words of the use case. A person decides then.
