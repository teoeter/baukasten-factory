---
name: factory-package-authoring
description: Use when a finding keeps coming back in `factory stats`, when a reviewer keeps asking for the same change in merge requests, or when asked to add an instruction, a validator, a judge or an action to a package of the software factory.
---
# Turn a finding into a part of the factory

An agent that keeps making the same mistake does not need to be told to try harder. Something is missing: a line of guidance, a check, or a program that does the work for it. This skill says how to add it.

## 1. Find what is missing

Run `factory stats` in the workspace. Read "most frequent findings", the `first pass` column of each step, and the line `escalated to a person`. For a single run, read `factory status <run> --findings`.

Ask one question about the finding: at which step could the agent have known?

| The finding is | Add |
|---|---|
| a fact about this codebase the agent could not know | one line in the instruction of the step that does the work |
| a rule that code can check | a validator at the gate of the step that can repair it |
| a rule that needs judgment | one criterion in an existing rubric, or a new judge |
| work that is the same every time | an action |

Prefer the first row that fits. A validator is cheaper and steadier than a judge. A judge is the last resort.

## 2. Add it to the package that owns the subject

A package is a directory under `packages/` with `apm.yml` and `contract.yaml`. The contract has two parts:

- `components`: what the package brings. The type decides what a component is: `skill`, `instruction`, `validator`, `judge`, `approval`, `action`. Do not add an approval to catch a recurring finding: a person reviews in the merge request, outside the factory.
- `extends`: at which step (`loop`, `step`) the components apply (`with`). A package cannot add, remove or reorder steps. Only the factory definition does that.

The file `fgc/schemas/contract.schema.yaml` is the reference for every field.

### An instruction

Edit `.apm/instructions/<id>.instructions.md`. Write the rule as one plain sentence, where the agent will read it while it works. When the same rule is already there and the agent still breaks it, do not make it louder: write a validator.

### A validator

A Go program in `checks/<id>/main.go` that uses the standard library only. Each package keeps its own copy of the protocol in `internal/protocol` and its own `go.mod`; import it from there, as the other checks of the package do.

    func main() { protocol.Main(check) }
    func check(req protocol.Request) ([]protocol.Finding, error)

- The request names the workspace, the artifacts, and what changed (`Base`, `Changed`).
- Return one finding per problem, with artifact, line and rule.
- Write the message for the agent that will read it next: what is wrong, and what to do. "The file is not formatted. Run gofmt -w on it."
- Test it in `checks/<id>/main_test.go` with `fixture.Request` from the `internal/fixture` of the package: one test per rule with a file that breaks it, and one with a file that the rule must leave alone.
- In the contract, give it `artifacts` and `run.exec: [go, run, ./checks/<id>]`.

Attach it to the gate of a step whose agent can repair the finding. A check at a step without an agent can only fail the run.

### A judge

A rubric in `checks/<id>/rubric.md`:

- Say in the first paragraph what the judge is given and what it must not judge.
- Three or four criteria with weights that add up to 1.
- For each criterion, say what 1.0, 0.5 and 0.0 look like.
- End with what a finding must name.

In the contract, give it `artifacts`, `judge.rubric` and `judge.threshold`. Use `only: changed` when the judge should read the change and not the whole product. Use `context: [request]` or `[diff]` when it needs them.

Then prove that it can tell good from bad. Add two rows to the table of `TestJudges` in `evals/eval_test.go`, with a sample that must pass and a sample that must fail. A row has the fields `name, step, judge, dir, request, pass, why`. Run them:

    go test -tags eval ./evals -run 'TestJudges/<name>' -v

This calls a model and costs money. When a sample gets the wrong verdict, change the wording of the rubric. Do not change the threshold to make a sample pass.

### An action

A Go program in `actions/<id>/main.go`, built the same way as a validator:

    func main() { protocol.ActionMain(act) }
    func act(req protocol.Request) ([]protocol.Finding, error)

Use it for work that is the same every time: formatting, generating, committing. It runs after the agent of the step and before the gate. Make it safe to run twice. What it returns as findings is what it could not do.

## 3. Install and check

    apm install
    bin/factory validate
    bin/factory plan

`factory plan` must show the new component at the step you meant. Run the tests of the package (`go vet ./... && go test ./...` in its directory). Then run `apm install` in every workspace that uses the package.

## 4. Look again later

After some runs, read `factory stats` again. The finding should be rarer, and the `first pass` of the step should not be lower. A check that fails most runs at a late gate belongs at an earlier one.

When a newer model no longer makes the mistake, remove the line or the check. Every part of the factory stands for something a model could not do alone, and that changes.
