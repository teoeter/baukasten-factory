---
description: How to write acceptance scenarios from the use cases, before the code of the change exists.
applyTo: "app/acceptance/**"
---
# Write the acceptance scenarios

The specs under `specs/` say what the system must do. The plan under `plans/` names, in its `## Design` section, the types and functions that the product will export. The code of this change is not written yet. You write the tests that the finished code must pass, and nothing else.

The agents that write the code after you cannot change your tests. A scenario that is wrong stops the whole run, so write what the use case says and no more.

## What to write

Go test files in `app/acceptance/`, one per use case: `uc<nnn>_<slug>_test.go`. Each file is in package `acceptance_test`.

- One test function for the main flow of a use case: `TestUC001_Main`.
- One test function for each alternative flow: `TestUC001_Alt2a` for flow `2a`.
- Above each function, one comment line that names the flow in the words of the use case.

A scenario sets up what the preconditions say, does what the actor does, and checks the outcome that the flow and the postconditions name. Where a flow cites a business rule, check the rule at its limit: the last value that is allowed and the first that is not.

## How to work

1. Read every use case and business rule under `specs/`. Do not change them.
2. Read the newest plan under `plans/`. Take the names of the types and functions from its `## Design` section. Do not change the plan.
3. Read the scenarios that `app/acceptance/` already has. Keep them, but when scenario-form reports shared-helper, copy the helper into each file that uses it, under a name that starts with that file's use case. Write scenarios for the use cases that this change adds or edits.
4. Write the files. Import the product by the module path in `app/go.mod`. When that file does not exist yet, use the path the plan names, or `app` when it names none.
5. Run `gofmt -l app/acceptance`. It must print nothing.

The scenarios cannot compile yet, because the code does not exist. That is expected. Do not run `go test`.

## Rules

- Call only what the plan's Design section exports. Do not reach into fields or functions that it does not name.
- Import the product and the standard library only.
- Each scenario file declares every helper, type, variable and constant it uses, and uses nothing declared in another file of `app/acceptance/`. The code may be built one use case after the other, and the scenarios of a use case must compile while those of a later one do not. Start the name of a helper with the file's use case, such as `uc001Page`, so that two files never declare the same name.
- Check outcomes that a use case or a business rule states. Do not check the wording of a message, the order of fields or anything else the specs leave open.
- Do not write code outside `app/acceptance/`. Do not create `app/go.mod`.
- Never skip a scenario and never leave one empty.

## Report

End with the list of the scenarios you wrote, one line each: the function and the flow it shows. Name every place where the plan's Design did not give you what a flow needs.
