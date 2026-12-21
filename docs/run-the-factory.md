# Run the factory with its packages

This guide shows how to run the software factory of this repository. The factory is a set of packages: `go-factory` defines the loops and steps, and more packages add what the factory can do. You install the packages, look at what each one adds to each step, and run the gates.

The same commands work for each factory package and each package that ships a [Federated Gate Contract](https://github.com/teoeter/baukasten/blob/main/docs/federated-gate-contracts.md).

![The factory is built from five packages, assembled by the engine, and run step by step with claude -p](diagrams/software-factory-implementation.svg)

Steps 1 to 7 run the gates on work that you or your own harness did. To let the factory do the work with agents, go to [Let the factory do the work](#let-the-factory-do-the-work).

## What you need

| Tool | Used for | Tested version |
|---|---|---|
| Go | Builds the engine and runs the validators of the packages | 1.26 |
| [APM](https://github.com/microsoft/apm) | Installs the packages | 0.27.0 |
| Claude Code CLI (`claude`), logged in | Runs the judges, and the agents of `factory produce`. Not necessary for validators | 2.1 |

Steps 1 to 7 use the example workspace [`examples/orders`](../examples/orders), which installs every package below and holds the specs, the plan and the code of a small shop. Run its commands there. The engine is built at the root of the repository, so the program is `../../bin/factory`.

## 1. Install the packages

`examples/orders/apm.yml` names the packages of this factory:

| Package | Adds |
|---|---|
| `go-factory` | The factory definition: the loops and steps, and the packages that each step requires. The workspace has no `factory.yaml` of its own |
| `spec-as-code` | The skill to write specs at `outer/specify`, and the checks of the specs |
| `go-tdd` | Instructions to plan, implement and verify Go code in `app/`, the Go toolchain as their tools, and the checks of the plan and the code |
| `go-acceptance` | Instructions to write and to keep acceptance scenarios before the code, and checks of their form, coverage and fidelity |
| `tasks` | An instruction to split the plan into a task file at `outer/plan`, an instruction to keep to one task in the inner loop, a check of the task file and a warning about files outside the task |
| `go-security` | An instruction for safe code, validators for secrets and risky calls, and a judge of the changed code |
| `code-review` | An instruction to review the change at `outer/review`, and a judge that gives a score to the code |
| `sign-off` | An approval check at `outer/release`: a person must approve before the change is released |

```sh
cd examples/orders
apm install
```

APM does three things:

- It copies each package to `apm_modules/`. The engine reads the factory definition, the contracts and the checks from there.
- It writes `apm.lock.yaml`. The order of the packages in this file is the order in which the engine applies them.
- It copies the skills and instructions of the packages to `.claude/skills/` and `.claude/rules/`. The engine does not read these copies.

## 2. Build the engine

At the root of the repository:

```sh
make build    # the same as: cd cli && go build -o ../bin/factory ./cmd/factory
```

The engine is three Go modules, `fgc`, `core` and `cli` (ADR-0029). `cli` holds the program.

## 3. Validate the factory and the contracts

```sh
../../bin/factory validate
```

```
factory go-factory (package go-factory) and 7 contract(s) are valid
```

The first line shows where the factory comes from. The engine uses the `factory.yaml` of the workspace if there is one. If there is none, it uses the `factory.yaml` of the installed package that contains one.

The engine rejects a contract that has a wrong structure, that names a component it does not define, that requires its own package, or that sets `on_fail` or `on_empty` on an entry without a check. It also rejects a skill or an instruction that the package does not ship, the rubric of a judge that is missing or outside the package, a contract whose `package` is not the name in the `apm.yml` of the package, and an entry of `apm.lock.yaml` whose `repo_url` leaves `apm_modules/`. An `extends` entry that points to a step your factory does not have gives a warning, not an error.

The engine also rejects an installation that is not complete:

| Message | Cause |
|---|---|
| `package go-tdd requires package spec-as-code, which is not installed` | The contract of `go-tdd` names `spec-as-code` under `requires` |
| `step outer/review requires package code-review, which is not installed` | The step names `code-review` under `requires` in `factory.yaml` |
| `step outer/plan requires package go-tdd, which adds no blocking check to the gate of that step` | The package is installed, but all its checks at this gate have `on_fail: warn`, or it has none there |
| `no factory: the workspace has no factory.yaml and no installed package ships one` | No package with a `factory.yaml` is installed |

## 4. See what the packages add to each step

```sh
../../bin/factory plan
```

```
outer/specify
  loads skill spec-as-code/spec-as-code
  1. spec-as-code/use-case-template  validator  block  go run ./checks/use-case-template
  2. spec-as-code/rule-references  validator  block  go run ./checks/rule-references
  3. spec-as-code/intent-coverage  judge  block  rubric checks/intent-coverage/rubric.md  only changed files  reads the request
outer/plan
  loads instruction go-tdd/go-tdd-plan
  loads instruction tasks/task-split
  1. go-tdd/plan-coverage  validator  block  go run ./checks/plan-coverage
  2. tasks/task-graph  validator  block  go run ./checks/task-graph
outer/scenarios
  loads instruction go-acceptance/acceptance-write
  needs tools Bash(gofmt *)
  1. go-acceptance/scenario-form  validator  block  go run ./checks/scenario-form
  2. go-acceptance/scenario-coverage  validator  block  go run ./checks/scenario-coverage
  3. go-acceptance/scenario-fidelity  judge  block  rubric checks/scenario-fidelity/rubric.md
inner/implement
  loads instruction go-acceptance/acceptance-respect
  loads instruction go-security/secure-go
  loads instruction go-tdd/go-tdd-implement
  loads instruction tasks/task-focus
  needs tools Bash(go *), Bash(gofmt *)
  runs action go-tdd/gofmt-fix  go run ./actions/gofmt-fix
  no checks attached
```

The output goes on for the other steps, to `outer/observe`.

A step that has an action shows the line `runs action`, as `inner/implement` above. This is a step of a factory with `git-release` installed and without `sign-off`:

```
outer/release
  runs action git-release/commit-change  go run ./actions/commit-change
  no checks attached
```

The plan runs nothing. It shows each command that a gate will run on your machine, and each tool that a package asks for at a step. Read it before you run a gate with a package that you do not know.

## 5. Get the brief of a step

The brief is what the agent loads before it does the work of a step: the instructions and the skills that the packages give to this step.

```sh
../../bin/factory step --loop outer --step specify
```

```
step outer/specify: 0 instruction(s), 1 skill(s)

=== skill spec-as-code/spec-as-code (apm_modules/_local/spec-as-code/.apm/skills/spec-as-code)
---
name: spec-as-code
...
```

Add `--json` to get the brief as data. Each skill and instruction has the package, the name, the path and the content. The data also lists the actions of the step, with the package, the name and the command. The text does not show the actions, and a step that has actions and no skill or instruction prints `no skills or instructions`.

A brief also names the tools that the agent needs, if a skill or an instruction of the step declares them:

```sh
../../bin/factory step --loop inner --step implement
```

```
step inner/implement: 4 instruction(s), 0 skill(s)
tools the agent needs: Bash(go *), Bash(gofmt *)

=== instruction go-acceptance/acceptance-respect (apm_modules/_local/go-acceptance/.apm/instructions/acceptance-respect.instructions.md)
...
```

The `step` command does not start the agent. The harness that starts the agent gives it the content of the brief. The agent then writes the artifacts of the step. For `outer/specify`, the artifacts are the files in `specs/`. The command `factory produce` is such a harness: see [Let the factory do the work](#let-the-factory-do-the-work).

## 6. Run the gate of a step

```sh
../../bin/factory gate --loop outer --step specify
```

```
gate outer/specify: PASS
  pass    spec-as-code/use-case-template (validator, block)
  pass    spec-as-code/rule-references (validator, block)
  skipped spec-as-code/intent-coverage (judge, block)
          this check reads the change request, and this gate has none: give one with --request-file
```

If a use case does not have the "Postconditions" section and cites a business rule that does not exist, the same gate fails:

```
gate outer/specify: FAIL
  fail    spec-as-code/use-case-template (validator, block)
          specs/use-cases/UC-001-place-order.md [missing-section] Section "Postconditions" is missing.
  fail    spec-as-code/rule-references (validator, block)
          specs/use-cases/UC-001-place-order.md:34 [unknown-rule] BR-009 is cited here but no business rule file defines it.
```

Each finding shows the package, the check, the file and the rule. Give the findings to the agent, let it correct the files, and run the gate again.

### What a check can read of the change

A check sees the files its `artifacts` patterns select. A contract can narrow that set to the files the change touched, and can hand the check the change request and the diff:

```yaml
components:
  format:
    type: validator
    artifacts: ["**/*.go"]
    only: changed
    context: [request, diff]
    run: checks/format
```

`only: changed` keeps, of the selected files, those that differ from a base commit, and new files not yet committed (untracked, not ignored). `factory gate` and `factory run` take the current commit of the workspace as the base. `--base <commit>` on either command picks another one. A workspace without git, or without a commit, has no base: every file then counts as changed.

`context: [request, diff]` hands the check the text of the change request and the diff of its files against that commit. A validator gets them as the JSON keys `request`, `base` and `changed`. Inside a run, a validator also gets the key `run` with the id and the directory of the run. `factory gate` and `factory run` send no `run`: they check a change, not one step of a run. A check that holds a step to its own part of the work, such as `scenario-form` of `go-acceptance`, does so only when `run` is set. `run` also holds `rework: true` when the step runs again after its loop went back (see [When a gate keeps failing](#when-a-gate-keeps-failing)). The workspace then holds the work of the later steps of the earlier pass, so such a check leaves that rule out. A judge gets the sections `# Change request` and `# Diff` in its prompt. `factory gate` and `factory run` take the request with `--request-file <file>`, or `-` for stdin. A check that asks for the request is skipped when there is none. The gate looks at `only` and `on_empty` first, and skips for the missing request only after that.

Inside a task (see [Work through the plan task by task](#work-through-the-plan-task-by-task)), a validator and an action also get the key `task`: `id`, `title`, `covers`, `files`, `needs`, `index` and `total` of the task, `base`, the snapshot of the workspace when the task started, `changed`, the files of the check's artifacts that differ from that snapshot, and `due` and `pending`, the use cases whose tests must pass now and those that later tasks cover. Without git, `base` and `changed` are empty. The keys `base` and `changed` at the top keep their meaning: the whole change. A judge gets nothing of the task.

`on_empty: skip` now takes effect. When no file is left, also after `only: changed`, the check is skipped when the contract says `on_empty: skip` and fails when it says `fail`.

## 7. Run all gates

```sh
../../bin/factory run
```

The engine runs each gate in the order of the plan and stops after the first gate that fails. It also stops at the first gate that waits for an approval, with exit code 3. In a workspace that has specs and no plan, this is the gate `outer/plan`: its check finds no plan. The gate `outer/review` has five judges. Each judge is one call of `claude -p`, so the judges use your Claude account.

A judge gives a score from 0 to 1. The check passes when the score is not less than the threshold in the contract. The score of a judge can change between two runs on the same files.

A judge runs on the model that its contract names with `judge.model`. The judges of the packages of this repository name `opus`. A judge that names no model runs on the default model of your Claude CLI.

## Let the factory do the work

`factory produce` sends one change request through the factory. For each step, it starts an agent with `claude -p`, gives the agent the brief of the step, and runs the gate of the step. If the gate fails, the agent gets the findings and does the work again. If that does not repair it, the run goes back to an earlier step before it asks you: see [When a gate keeps failing](#when-a-gate-keeps-failing).

The example workspace `examples/shop/` is a project that uses the factory. It contains one file that you write, `apm.yml`, which names the eight packages. The factory definition and the settings of the runner come from the `go-factory` package.

### Start a run

```sh
make build
cd examples/shop
apm install
../../bin/factory plan
../../bin/factory produce "A library lends books to its members. A member can borrow a book that is available. A member can have at most three books on loan at the same time. A member returns a book, and it is available again."
```

A run uses your Claude account. The `runner.yaml` of the `go-factory` package sets an upper limit for the cost of one run.

### Write the intent

The request can be a sentence, as above. For a change that needs more than a sentence, write an intent: a file that says what changes and why, before a person or an agent decides how. The format is the `intent.md` of Anthropic's [AI-native SDLC playbook](https://academy.claude.com/courses/ai-native-sdlc-playbook/capture-intent). The playbook describes the sections and gives no rules for them. The rules below are the rules of this engine.

```markdown
# Intent: Cancel an order
Author: ana. Status: draft.

## Problem
Customers cannot cancel an order. They call the service desk, which cancels it by hand.

## Proposed outcome
A customer cancels an order in the shop, and the service desk gets no such calls.

## Affected users and systems
Customers, the service desk and the shop.

## Constraints
An order can be cancelled until it is dispatched.

## Open questions
None.
```

| Section | Contains |
|---|---|
| Problem | What is wrong or missing today, and for whom. The problem, not a solution |
| Proposed outcome | What is different when the work is done, written so that a person can observe it |
| Affected users and systems | Who uses it, who else is affected, and which systems or data it touches |
| Constraints | What must hold: rules, deadlines, and what must not change. `None.` if there are none |
| Open questions | What is not decided, and who can decide it. `None.` if there are none |

Three commands work with an intent:

```sh
../../bin/factory intent new "Cancel an order"             # writes the template below intents/ and prints its file
../../bin/factory intent lint intents/<folder>/intent.md   # checks the intent against the rules
../../bin/factory intent draft ticket.txt                  # asks Claude to write an intent from a ticket
../../bin/factory produce --request-file intents/<folder>/intent.md
```

`factory intent new` and `factory intent draft` open the workspace first. Without a factory that loads, they exit with code 2 and write nothing. `factory intent lint` reads only the file.

`factory intent lint` checks these rules. It does not call a model.

| Rule | The intent must |
|---|---|
| `title` | Start with the heading `# Intent: <title>` |
| `author` | Name the author in a line that starts with `Author:`, below the title and before the first section, as `Author: <name>. Status: draft.` The status is optional. A text without the title gets no `author` finding |
| `section-missing` | Have each of the five sections as a second-level heading |
| `section-empty` | Have text in each section. A comment is not text |
| `placeholder` | Not use a word that only holds the place as the text of a section: `TBD`, `TODO`, `to do`, `to be defined`, `to be decided`, `n/a`, `na`, `?`, `-`, `...` or `xxx`, in small or capital letters. `None.` and `Nothing.` are an answer only for Constraints and Open questions |

The exit code is 0 if the intent meets the rules, 1 if it has findings, and 2 if the file cannot be read. With `--review`, Claude also gives the intent a score against a rubric: is the problem a problem and not a solution, can a person observe the outcome, are the constraints statements that can be true or false. A score below 0.8 gives exit code 1. The review is one call of Claude. It runs only for an intent that meets the rules.

`factory intent draft` reads a ticket from a file, or from stdin with `-`. Claude sorts the text into the five sections and leaves a section empty if the ticket says nothing for it. The command saves the intent, prints its file, and lists on stderr what the intent does not have. The exit code is 1 if the draft has such gaps.

A run can also start with `--intent`, which takes the request as one value. A file that exists in the workspace, or an absolute path of a file, is the request. A value that looks like a path (no white space, and a slash or the end `.md` or `.txt`) and has no file is refused with exit code 2, so that a mistyped path does not become the request. Any other value is the request as text. A pipeline uses it for its one variable.

```sh
../../bin/factory produce --intent intents/<folder>/intent.md
../../bin/factory produce --intent "Add a page that lists all tasks"
```

A run that starts with `--request-file` records the file, if the file is in the workspace. The agents get the full text of the intent as the change request. No agent can change a file below `intents/`: the factory compares these files after each agent session and stops the run if one changed. The intent of a run is not a change that stops `factory produce`, also when it is not committed.

A run starts from a commit. If the workspace is in a git repository and has changes that are not committed, `factory produce` does not start: the run could not tell its own changes from yours. Commit the changes, or add `--allow-dirty`. The example workspace of this repository has specs and code that are committed, so a run there starts without the flag. A workspace that is not in a git repository has no such check.

In a terminal, the run is shown as a live view: see [Watch a run](#watch-a-run). In a pipe, in a CI job and with `--progress plain`, the output is one line per event. This is that output for a run with this request. The findings of the judges are left out here:

```
run 20261217-062641-c8c1
step outer/specify: agent started, attempt 1 of 3
step outer/specify: agent finished: 12 turn(s), $0.23, 22s
gate outer/specify: PASS
  pass    spec-as-code/use-case-template (validator, block)
  pass    spec-as-code/rule-references (validator, block)
step outer/plan: agent started, attempt 1 of 3
step outer/plan: agent finished: 6 turn(s), $0.08, 19s
gate outer/plan: PASS
  pass    go-tdd/plan-coverage (validator, block)
step inner/implement: agent started, attempt 1 of 3
step inner/implement: agent finished: 11 turn(s), $0.14, 2m27s
gate inner/implement: PASS
  no checks attached
step inner/verify: agent started, attempt 1 of 3
step inner/verify: agent finished: 5 turn(s), $0.05, 8s
gate inner/verify: PASS
  pass    go-tdd/go-test (validator, block)
  pass    go-tdd/use-case-tests (validator, block)
  pass    go-tdd/test-integrity (validator, block)
  pass    spec-as-code/use-case-template (validator, block)
  pass    spec-as-code/rule-references (validator, block)
step inner/refine: no guidance installed, no agent started
gate inner/refine: PASS
  no checks attached
gate outer/build: PASS
  pass    go-tdd/go-test (validator, block)
  pass    go-tdd/use-case-tests (validator, block)
  pass    go-tdd/test-integrity (validator, block)
  pass    go-tdd/mutation (validator, block)
step outer/review: agent started, attempt 1 of 3
step outer/review: agent finished: 5 turn(s), $0.08, 11s
gate outer/review: PASS
  pass    go-tdd/go-test (validator, block)
  pass    go-tdd/use-case-tests (validator, block)
  pass    go-tdd/test-integrity (validator, block)
  pass    code-review/code-quality (judge, block) score 0.95
  pass    spec-as-code/business-wording (judge, block) score 0.95
  pass    spec-as-code/actor-consistency (judge, block) score 1.00
step outer/release: no guidance installed, no agent started
gate outer/release: PENDING
  pending sign-off/release-sign-off (approval, block)
          waiting for a person to approve 9 file(s)

run 20261217-062641-c8c1: awaiting-approval
  request: A library lends books to its members. ...
  cost:    $0.58 in 5 agent session(s)
  note:    gate outer/release waits for approval: run `factory approve`, then `factory produce --resume 20261217-062641-c8c1`
```

The run wrote two use cases, three business rules and one actor to `specs/`, one plan to `plans/`, and a Go module with tests to `app/`. It stops at `outer/release` with exit code 3, because the `sign-off` package asks for a person there.

The agent of `outer/specify` had no shell. The agents of `inner/implement`, `inner/verify` and `outer/review` had `Bash(go *)` and `Bash(gofmt *)`, because their instructions declare these tools. No tool call was refused in this run.

The cost and the time are from one run with the model `sonnet`. A different request, a different model or a gate that fails gives different numbers.

### Watch a run

In a terminal, `factory produce` shows the factory as a tree. Each step has a row. The row of the step that works shows what its agent does now, or which check of its gate runs.

```
  factory · go-factory                                run 20261217-064647-e1ad
  Build a web application for a to-do list. It is an HTTP server with a main…

  ✓ specify        2 checks ✓                        14 turns   $0.16      31s
  ✓ plan           1 check ✓                          6 turns   $0.07      24s
  ◐ build          inner loop
  │ ✓ implement    no checks                         12 turns   $0.15      43s
  │ ⠹ verify       agent                              3 turns              12s
  │   ⎿ Bash  go -C app test ./...
  │ ○ refine
  ○ review
  ○ release
  ○ observe

  ━━━━━━━━╸───────────────  3 of 9 steps · $0.38 of $10.00 · 1m 50s
```

| Sign | Meaning |
|---|---|
| `○` | The step has not started |
| A spinner | An agent or a check works now |
| `◐` | The loop of this step runs |
| `✓` | The gate passed |
| `✗` | The run failed here |
| `⏸` | The gate waits for a person |
| `■` | The run stopped here before its end |
| `–` | The step was left out with `--from` |

The turns, the cost and the time of a row are the sums of all attempts of the step. The footer shows the steps that are done, the cost of the run with its limit from `runner.yaml`, and the time.

Some events stay on the screen above the view: a gate that failed, an agent session that failed, tool calls that were refused, and a loop that a gate sent back. A failed gate is shown in short, with the failed checks first and one line for each finding:

```
  ✗ gate outer/review failed · attempt 1 of 3 · findings go back to the agent

    ✗ spec-as-code/business-wording  judge · 0.52, needs 0.80 · 8 findings
        specs/use-cases/UC-003-see-all-tasks.md
          Main flow step 2: "The shop shows all tasks on one page" uses "page…
          "The shop shows all tasks" / "the shop tells the user that the list…
        specs/actors/user.md
          "`kind` is one of `person`, `organisation` or `system`." is a note…
        specs/use-cases/UC-002-mark-task-done.md
          Main flow step 1: "The user chooses an open task and says it is don…
          "The shop marks the task as done" / "the shop tells the user" / "th…
        specs/use-cases/UC-001-add-task.md
          Main flow step 2: "checks that the description is acceptable" is va…
        … 2 more in 1 file
    ✓ code-review/code-quality       judge · 0.88, needs 0.75 · 8 notes
    ✓ 3 more checks passed

    all findings in full: factory status --findings
```

When the run ends, the tree stays on the screen with a block that says how the run ended and which command comes next. A run that failed at a gate also prints the findings of that gate in full.

| To do this | Do this |
|---|---|
| Stop the run | Press Ctrl-C. The run is recorded as stopped, and you can continue it with `--resume` |
| Get one line for each event in a terminal | Add `--progress plain` |
| Get the live view where the command does not choose it, for example in a CI job with a terminal | Add `--progress live` |
| Turn the colours off | Set the environment variable `NO_COLOR` |
| Read all findings of a gate | Run `factory status --findings`. `--gate <loop/step>` names the gate |

The command chooses the live view when its output is a terminal, `--json` is not set, `TERM` is set and is not `dumb`, `CI` is not set, and the locale is UTF-8.

### What the runner does at each step

1. **It resolves the brief.** If no package gives a skill or an instruction to the step, the runner starts no agent. The factory has no features of its own.
2. **It decides the tools of the agent.** The agent gets the tools that `runner.yaml` gives to the step, and the tools that the skills and instructions of the step need. It does not get a tool that `deny_tools` names.
3. **It starts the agent.** Each attempt is a new session. The agent sees the brief of this step, the checks of the gate, the change request, the reports of the earlier steps, and the findings of the last failed gate. It does not see `CLAUDE.md` or the skills and rules that APM copied to `.claude/`.
4. **It compares the protected paths.** An agent must not change what judges its work. If one of these paths is different after the session, the run fails and does not try again: `apm_modules/`, `apm.lock.yaml`, `apm.yml`, `factory.yaml`, `runner.yaml`, `.factory/`, `.claude/`, `intents/`. A step can protect more paths with `protect` in `runner.yaml`. In this factory, the agents that write code cannot change `specs/` and `plans/`.
5. **It runs the actions of the step.** An action is a program of a package, such as `git-release/commit-change`. The actions run after the agent and the comparison of the protected paths, and before the gate, in the order of the contract. A failed action goes back to the agent like a failed gate: the agent gets its findings and does the work again. At a step without an agent, a failed action fails the run. An action is not given the files that the step protects, so `go-tdd/gofmt-fix` does not format the scenarios in `app/acceptance/` in a step that writes code. The guard compares the protected paths after an action, as it does after an agent.
6. **It runs the gate.** A gate that passes lets the run go to the next step.
7. **A gate that fails sends its findings back to the work.** The work is done again, up to `max_attempts`. For a step that runs a loop, the work is the loop: if `outer/build` fails, the inner loop runs again and its agents get the findings of `outer/build`.
8. **A gate that its step cannot repair sends the run back.** See the next section.

### When a gate keeps failing

Sometimes the agent of a step cannot repair what its gate finds, because the cause is in the work of an earlier step. The code cannot pass the review when the plan left a part out. A judge of the specs fails at the review, and the agent of the review must not change the specs. Without help, such a run fails after `max_attempts` and waits for you.

With `max_returns` in `runner.yaml`, the run repairs itself first. A loop goes back to an earlier step in two cases:

- **A check names the step that repairs it.** `back_to` in the settings of a step names an earlier step of the same loop for single checks of its gate. When such a check fails, the run goes back to that step at once. No attempt is spent at a step whose agent cannot repair the finding. In this factory, the two judges of the specs at `outer/review` send the run back to `outer/specify`.
- **The step cannot repair its findings.** The gate still fails after the last attempt, or it fails at a step without an agent. The loop then runs again from its first step: `outer/specify` for the outer loop, `inner/implement` for the inner loop.

The steps from the earlier step up to the failed gate start over, each with a new count of attempts. The files stay as they are. Each agent gets the findings of the gate that failed, and does the part of the repair that belongs to its step. An agent with no part in it changes nothing and says so. `outer/build` does not work through the tasks again: it runs the inner loop once without a task, with the findings.

So a review that finds a fault in the specs runs like this:

```text
gate outer/review: FAIL
  fail    spec-as-code/business-wording (judge, block) score 0.52
loop outer: goes back to step outer/specify, sent back by gate outer/review
step outer/specify: agent started, attempt 1 of 3
```

A loop goes back at most `max_returns` times in one run, and in each task for the inner loop. The cost limit of the run holds as before. When no return is left, the run fails at the gate, and the message says how often the loop went back. Then it waits for you: see [Stop, continue and look at a run](#stop-continue-and-look-at-a-run). `run.json` keeps each return under `returns`: the step it left, the step it went back to, and why.

A return does not help when no step may repair the finding. A judge that reads files that the change did not touch can find faults in them, and no agent of this change should repair those. Give such a check `only: changed` in its contract, or the run uses up its returns.

At `outer/scenarios`, a separate agent writes the acceptance scenarios from the specs and the plan, before any code of the change exists. A scenario is a Go test in `app/acceptance/`, named `TestUC<nnn>_Main` or `TestUC<nnn>_Alt<id>` for a flow of a use case. In the steps that write code, `app/acceptance/` is protected, so the agents that write and review the code cannot change the scenarios. The check `go-tdd/go-test` runs them at every gate from `inner/verify` on. When a scenario is wrong, the code cannot pass it. The run then fails with the reason `gate` after the attempts and the returns of the inner loop are used up. The person repairs the scenario by hand and runs `factory produce --resume latest`.

At `outer/build`, the check `go-tdd/mutation` tests the tests. It makes mutants of the code: copies of a file with one small wrong change, such as `<` that becomes `<=`, a negated condition, or a removed statement. It runs the build and the tests on each mutant in a copy of `app/`, so the files of the workspace never change. Before the first mutant, the tests must pass in the copy, so they must read nothing outside `app/`. A mutant is killed when the tests fail or time out, and survives when they pass. The check reads only the Go files that the change touched, and not the tests, the scenarios in `app/acceptance/` or the body of `func main`. It tries at most 40 mutants, gives each 30 seconds, and starts no new one after 10 minutes. When at least 5 mutants were tried and fewer than 70 percent of them are killed, the gate fails. With fewer than 5 tried mutants the check passes, because one survivor of three would already be a score of 0.67. Each surviving mutant is then reported with its file, its line and the change, and the agents of the inner loop get these findings: a test is missing that fails for that code.

If a gate fails at a step that has no agent, nothing can repair the result, and the run fails immediately. Thus attach a check to the gate of a step whose agent can repair what the check finds.

This is a gate that sends a loop back to work, from a run with a different request. A person changed the code by hand so that the tests fail. The agent of `inner/implement` gets the findings of `outer/build` and repairs the code:

```
gate outer/build: FAIL
  fail    go-tdd/go-test (validator, block)
          app [go-test] `go test ./...` failed in app/: exit status 1
--- FAIL: TestPointsFor (0.00s)
    points_test.go:9: PointsFor(99)=9 want 0
...
loop inner: pass 2 of 3, sent back by gate outer/build
step inner/implement: agent started, attempt 1 of 3
step inner/implement: agent finished: 8 turn(s), $0.06, 14s
...
gate outer/build: PASS
  pass    go-tdd/go-test (validator, block)
  pass    go-tdd/use-case-tests (validator, block)
  pass    go-tdd/test-integrity (validator, block)
  pass    go-tdd/mutation (validator, block)
```

### Work through the plan task by task

A big change does not fit in one agent session. The step `outer/build` can run its inner loop once for each task of the plan, one task after the other. The package `tasks` adds this:

1. **The plan step writes a task file.** Beside `plans/PLAN-<nnn>-<slug>.md`, the agent of `outer/plan` writes `plans/PLAN-<nnn>-<slug>.tasks.yaml`, as the instruction `tasks/task-split` says. The check `tasks/task-graph` at the gate of `outer/plan` makes sure that the file is valid, that it covers every use case the change touched, that it names only use cases that exist, and that no task lists more than 5 files that are not tests. It also reports each plan that the change touched and that has no task file, whatever else the change touched.
2. **The engine owns the list.** When `outer/build` starts, the engine looks for a task file that matches `tasks` of the step in `factory.yaml` and that the change touched. It copies the file to the record of the run and reads only that copy afterwards. No agent marks a task as done.
3. **One pass of the inner loop per task.** The tasks run in the order of `needs`, and else in the order of the file. Each task starts the loop from the beginning, with new attempts at each step. A task passes when the gates of its loop pass. `--from` a step of the inner loop has no effect on a task that has not started: the task runs its loop from the beginning.
4. **Each session is told its task.** The prompt of an agent of the inner loop has a section `# Your task`: the id, the title, the place in the list, the use cases it covers, its files, and which use cases are due and which are pending. A use case is due when every task that covers it has passed or is this task. The section `# Handoffs of the tasks this one needs` holds what those tasks left: the files they changed and the reports of their steps. The engine writes the handoffs, not an agent.
5. **The checks are told the task too.** `go-tdd/go-test` does not run the acceptance scenarios of pending use cases. When the whole module passes `go vet`, it keeps every file and skips each test that the scenario files of the pending use cases declare. When it does not, because a scenario of a later task calls code that does not exist yet, it runs vet and the tests in a copy of `app/` without the files `app/acceptance/uc<nnn>_*` of the pending use cases. This works because each scenario file declares its own helpers, types, variables and constants, so it compiles alone with the product: the rule `shared-helper` of `go-acceptance/scenario-form` checks it. `go-tdd/use-case-tests` does not ask for the tests of pending use cases. `tasks/task-scope` warns about a changed file that the task does not name.
6. **Then the whole change.** When the last task passed, the gate of `outer/build` checks the whole change, as before, with the mutation tests among others. If it fails, the inner loop runs once more without a task, with the findings, up to `max_attempts`.

The task file is protected while a task runs. The engine keeps a snapshot of the workspace at the start and at the end of each task, as a commit under `refs/factory/<run id>/<task id>/`: `base` and `head`. The snapshots do not change the index, `HEAD` or a branch, and the release is still one commit. Without git there are no snapshots.

A failed task fails the run, and the message names the task. `factory produce --resume latest` continues at that task: the tasks that passed do not run again, and the line of the task says `continues` in place of `started`. `factory status` and `summary.md` list the tasks with their status, and the live view shows the current task in the row of `outer/build`:

```
task T1 (1 of 3): started: Add a task to the list
step inner/implement: agent started, attempt 1 of 3
...
task T1 (1 of 3): passed
task T2 (2 of 3): started: Mark a task as done
```

Without a task file, `outer/build` runs its loop once, as before. If the change touched more than one task file, the run fails and names them. If the run did not start from a git commit, the engine takes the last task file in the order of the names.

The example in `examples/shop` has a task file beside its plan: `plans/PLAN-001-todo-web-app.tasks.yaml`.

### Approve or reject

An approval check holds its gate until a person decides. The gate is then `pending`: it did not pass and it did not fail.

```sh
../../bin/factory status
../../bin/factory approve --by ana
../../bin/factory produce --resume latest
```

```
approved sign-off/release-sign-off at gate outer/release for ana: 9 file(s)
continue with: factory produce --resume 20261217-062641-c8c1
```

```
run 20261217-062641-c8c1
gate outer/release: PASS
  pass    sign-off/release-sign-off (approval, block)
step outer/observe: no guidance installed, no agent started
gate outer/observe: PASS
  no checks attached

run 20261217-062641-c8c1: completed
  request: A library lends books to its members. ...
  cost:    $0.58 in 5 agent session(s)

  passed            outer/specify  (1 agent session(s), $0.16)
  passed            outer/plan  (1 agent session(s), $0.07)
  passed            inner/implement  (1 agent session(s), $0.21)
  passed            inner/verify  (1 agent session(s), $0.05)
  passed            inner/refine
  passed            outer/build
  passed            outer/review  (1 agent session(s), $0.09)
  passed            outer/release
  passed            outer/observe
```

- `factory approve` without `--loop` and `--step` decides the gate that the latest run waits at. `--by` names the person. The default is your user name.
- An approval is for the files as they are now. If a file changes after the approval, the gate asks again.
- `factory approve --reject --reason "..."` records a rejection. The reason is a finding: it goes back to the agent of the step, if the step has one.
- The runner asks for an approval only after all blocking validators and judges of the gate passed.
- An agent cannot approve. Approvals are in `.factory/approvals/`, which is a protected path.
- `factory decisions` prints every decision, the newest first: who decided what, when, at which gate, for how many files and for which digest. A decision stays in this log when a later one is given at the same check. The log is the file `.factory/approvals/decisions.jsonl`.
- `factory changes --file <path>` prints what the run changed in one file, against the commit it started from. `--whole` prints the file as it is now.

To run the factory without a person, remove `sign-off` from `apm.yml` and run `apm install`.

### Stop, continue and look at a run

| Command | Does |
|---|---|
| `factory produce "<request>"` | Starts a run. `--request-file <file>` reads the request from a file |
| `factory produce "<request>" --until outer/plan` | Stops after the gate of `outer/plan` passed |
| `factory produce "<request>" --from outer/plan` | Starts at `outer/plan`. The steps before it do not run |
| `factory produce "<request>" --allow-dirty` | Starts a run also when the workspace has changes that are not committed |
| `factory produce --resume <run-id>` | Continues a run that is not completed. `latest` is the newest run |
| `factory produce --resume <run-id> --work` | Continues a run that failed at a gate with the work of that step: the agent gets the findings of the last gate and a new count of attempts, and no check runs first |
| `factory waiting` | Lists the runs that wait for a person: for an approval, after a gate that still failed after the last attempt, or at their cost limit |
| `factory leave [run-id]` | Records that you leave a run as it is: failed at its gate, or stopped at its cost limit. Nothing starts. The run no longer shows in `factory waiting`, and you can still continue it later |
| `factory stop [run-id]` | Asks a run that is at work to stop when its current step has passed its gate. Nothing is lost: the run continues at the next step. Without an id it is the newest run |
| `factory stop --now` | Ends the session or the gate that runs at once, within a second. A run that continues does that step again |
| `factory console [run-id]` | Prints the console of the newest agent session of a run, also of one that still runs: one line for each tool call, and one for each prompt of a person and for the answer of the agent. `--attempt <n>` names another attempt, and `--output` adds what each tool gave back |
| `factory prompt <text>` | Tells the agent of the session that runs something: a question, or what matters now. The agent answers and goes on. `--run <run-id>` names another run than the newest, and `--by <name>` the person |
| `factory status [run-id]` | Shows each step of a run with its agent sessions and what they cost, and the cost of the run. Where `factory produce` would show the live view, it shows the tree of that view, if the factory definition loads. Else it prints lines |
| `factory costs` | Prints what all runs of the workspace spent, in how many agent sessions, and each run with its cost against its limit. `--json` prints it as JSON |
| `factory limits` | Prints the three cost limits of the runner settings in force: of one run, what each task adds, and of one agent session |
| `factory limits --run 15 --task 8 --session 2` | Writes the limits that you name to the `runner.yaml` of the workspace and keeps every other setting. `0` removes a limit. In a repository it commits that file alone, with you as the author: `--by <name>` names another person |
| `factory status --findings` | Prints all findings of the newest gate result that has findings. `--gate <loop/step>` prints the newest result of that gate |
| `factory stats` | Sums up all runs of the workspace: see [Measure the factory](#measure-the-factory) |

`factory stop` reaches a run whatever program runs it: another terminal, the web API or a job. It writes a request into the record of the run, and the program that runs the run reads it. The record keeps who started, stopped, continued and left a run: `--by <name>` of `factory produce`, `factory stop` and `factory leave` names the person, and the default is the user of the terminal.

A run that continues does not do the steps again that passed. The first step that did not pass starts with its gate if its work was done, because you can repair a file or give an approval between two runs. If its work did not finish, the step starts with its work again: after Ctrl-C during an agent session, after a run that failed for integrity or for the budget, and after a run that gave up on a failed action. If the gate fails, the agent starts with a new count of attempts. With `--work` a run that failed at a gate starts with the agent at once: use it when you repaired nothing and want new attempts, so that the judges of the gate are not paid for the same content twice.

Each run has a record in `.factory/runs/<run-id>/`:

| File | Content |
|---|---|
| `run.json` | The state of the run: each step, each attempt with its duration, session ids, model, cost, and each tool call that was refused. `origin` says what the run started from: the git commit, the hash of `apm.lock.yaml` and the version of the engine. When a step works through a task file, `ledger` names the step and the task file, with the hash of its content, and lists each task with its status and its snapshots `base` and `head`. An attempt inside a task has the key `task` with the id of the task |
| `<nnn>-<loop>-<step>/system.md` | The rules, the gate and the brief that the agent got |
| `<nnn>-<loop>-<step>/task.md` | The task of this attempt, with the findings of the last failed gate |
| `<nnn>-<loop>-<step>/report.md` | The last message of the agent |
| `<nnn>-<loop>-<step>/console.jsonl` | The console of the session: one line for each tool call that ended, with the time, the tool, what the agent asked for and the output. Output longer than 4000 bytes is cut. The output can hold what a tool printed, also a secret: keep the record as private as the workspace |
| `stop.json` | A request to stop the run, until the run acted on it |
| `<nnn>-<loop>-<step>/gate.json` | The result of the gate. The result of a judge names the model that gave the score |
| `tasks.yaml` | The copy of the task file that the run works through |
| `tasks/<task id>/handoff.md` | What a task that passed left to the tasks that need it: the files it changed and the reports of its steps |

To see what an agent did, run `factory console`, or open the run in the web UI. For all of it, use the session id from `run.json`: `claude --resume <session-id>`.

To tell an agent something while it works, run `factory prompt "<text>"`, or use `Prompt the agent` in the web UI. The prompt reaches the session whatever program runs it, within a second. A prompt that comes while the agent calls tools reaches the agent after those calls. The agent answers and goes on with its task. The console of the attempt keeps the prompt under your name and what the agent said first after it. A prompt lifts nothing: the session keeps the tools and the protected files of its step, its gate decides as after every session, and what the answer costs counts against the limits of the step. A session takes a prompt only while its agent works: when the agent has answered its task, the session ends. A prompt that came too late stays in the console as a line that says so. The next attempt at the step starts fresh, without the prompts of the one before.

### Several runs at once

A workspace holds one run at work. A second run in the same workspace is refused, and the message names the run at work. This also holds for two programs: `factory` in two terminals, or `factory` beside the web API. The runner holds a lock in `.factory/` while a run is at work, and the lock ends with the program.

To work on several requests at the same time, give each run a run workspace:

```sh
factory produce --intent intents/cancel-an-order/intent.md --run-workspace
factory produce "Customers can change an order." --run-workspace
```

A run workspace is a worktree of your repository at the commit that your workspace is on. The factory makes it in a folder beside the root of the repository, named after the repository with `-runs` at its end, and `--runs-folder <dir>` names another folder. The folder of a run workspace has the id of its run as its name. The factory copies the installed packages of your workspace into it, because git ignores them and a fresh worktree has none. Your workspace stays as it is: its branch, its files, and your changes that are not committed. The release commits the change of each run on the branch `factory/<run id>` of the same repository.

How many runs may be at work at once is `max_runs` in `runner.yaml`. It is 1 without the setting, so set it before you start a second run:

```yaml
max_runs: 3
```

A run over the limit is refused, and nothing waits in a queue. A run that waits for a person, that failed or that stopped is not at work and does not count.

| Command | Does |
|---|---|
| `factory produce "<request>" --run-workspace` | Starts a run in a run workspace of its own |
| `factory status --all` | Lists every run of the workspace and of its run workspaces, the newest first. It says which run is at work, and which was interrupted because its program ended |
| `factory status <run-id>`, `factory produce --resume <run-id>`, `factory approve --run <run-id>`, `factory stop <run-id>` | Work on a run of a run workspace from your workspace. Every command that names a run finds it |
| `factory waiting`, `factory costs`, `factory stats`, `factory decisions` | Count the runs of the run workspaces too |
| `factory workspaces` | Lists the run workspaces, each with its run and whether it holds changes that are not committed |
| `factory workspaces remove <run-id>` | Removes a run workspace. The record of the run moves to your workspace first, and the branch of the run stays |

What to know:

- The packages must be committed. When `apm.yml` or `apm.lock.yaml` of your workspace differs from the commit, the factory makes no run workspace and says so: commit the change of the packages first.
- Remove a run workspace with `factory workspaces remove`, not with `git worktree remove`. Git removes the record of the run with the folder, and `factory stats` and `factory costs` lose the run.
- A run workspace whose run did not release holds changes that no commit has. The factory keeps it. `--discard` removes it with these changes.
- A run whose run workspace was removed cannot be continued: its files are gone.
- Two runs that change the same files give two branches. The merge request of the second shows the conflict. The factory merges nothing.
- A run without `--run-workspace` works in the workspace it is started in, whatever `max_runs` says. A job of a pipeline runs one run in its checkout this way, and nothing changes for it.
- A worktree is not a sandbox. It gives a run its own files and keeps no agent inside them.
- On Windows the factory has no such lock, and lets every run through.

One web API can serve several workspaces: name each with `--workspace`, or name none and open them in the web UI. Every route is then also below `/api/v1/workspaces/<id>`, `GET /api/v1/workspaces` lists the ids, and a path without an id means the first workspace. A run starts in a run workspace when the request holds `"run_workspace": true`. In the web UI, the sheet that starts a run has the choice "Give the run a run workspace", and the choice is set when the sheet opens: a new run of the web UI works in a new folder unless you take the tick away. The web UI does not show the removal of a run workspace yet.

Without `--workspace` the web API names no workspace. The web UI then opens on the view of the workspaces, with a file view: move to the folder of a project and choose `Open this folder as a workspace`. The file view lists folders only, below one folder: your home folder on the local machine, or the folder that you name with `--browse`. On an address that other machines reach, the file view is off until you name that folder. The web API keeps the workspaces that people opened in `workspaces.json` of its data folder and serves them again at the next start. `Close` in the view takes a workspace out of the list and removes no file. A `factory-api` that was started without `--workspace` to serve the folder it starts in needs `--workspace .` now.

The file view also makes a folder: `New folder` makes one in the folder that it shows. A workspace that has no factory yet asks to be set up. The web UI lists each workspace that is served and names packages, and `Set up this workspace` gives the new workspace the same packages: the web API runs `git init` when the folder is in no repository, `apm init`, `apm install` with those packages, and commits the result. These are the steps of [Start a new factory](start-a-new-factory.md). A workspace whose `apm.yml` names packages that are not installed asks to install them. The first factory of a machine still starts at a terminal, because the set up takes its packages from a workspace that is served.

### See a run in a browser

The web UI shows the factory and a run as one map. You start a run, read each agent session down to one tool call, and stop or continue the run. The inbox lists every run that waits for a person, and you decide it there. The costs show what the runs spent, and you set the cost limits there. The design shows the packages on each step, and you add or remove a package and pack a skill there. The bell and a bar under the header tell you when a run waits for you. Build the web API and the web UI once, then start the web API in the workspace:

```sh
make build-api                     # in the repository of the engine, writes bin/factory-api
npm ci && npm run build            # in web/, writes web/dist
factory-api --workspace . --web <engine repository>/web/dist
factory-api --web <engine repository>/web/dist       # or: no workspace, and you open the folders in the web UI
```

It prints its address, `http://127.0.0.1:8321`. The page shows the newest run and follows it, also while `factory produce` works in the same workspace. `/runs/<run-id>` shows another run.

| In the web UI | Does |
|---|---|
| The name of the workspace in the header | Opens the view of the workspaces: every workspace that the web API serves, with its runs at work and what waits there, `Open`, `New run` and `Close`, and the file view that opens one more folder as a workspace. The address of the web UI names the workspace, as `/w/<id>/inbox` |
| `New run` | Opens the sheet to start a run: write an intent, draft it from a ticket, answer questions, or give one sentence. The sheet checks the intent against the rules while you write. As `factory produce` |
| A step on the map | Shows the step in the panel: where it stands, what it cost, the tool calls of its newest session and the checks of its gate |
| `The session` in the panel | Opens the sheet of that session: its console, what the agent was given, its report and the result of its gate |
| `Full screen` | Shows the console alone: every line with its output, by kind, with a search. The field at the bottom runs `status`, `findings`, `gate`, `stop` and `resume` on the run |
| `Prompt the agent` in the console in full screen | Sends what you type to the agent of the session that runs. The console shows your prompt under your name and what the agent said first after it. Only a session whose agent works takes a prompt. As `factory prompt` |
| `Stop after this step`, `Stop the run now` | Asks how to stop and then asks the run to stop. As `factory stop` |
| `Continue the run` | Continues a run that stopped or failed. As `factory produce --resume` |
| `Inbox` | Lists every run that waits for a person: an approval, a gate that failed after the last attempt, a run at its cost limit. The header counts them. As `factory waiting` |
| `Approve`, `Reject` at a run of the inbox | Asks to confirm, or for a reason, records the decision under your name and continues the run. `Read the files and the diff` shows each file that the approval covers. When a file changed after you read it, nothing is recorded. As `factory approve`, then `factory produce --resume` |
| `I repaired the files`, `Give the agent new attempts`, `Leave the run failed` | The three ways on for a run that failed its gate. `Read all` shows the findings attempt by attempt. As `factory produce --resume`, `factory produce --resume --work` and `factory leave` |
| `Raise to $15 and continue`, `Leave it stopped` | For a run at its cost limit: writes the new limit of a run to `runner.yaml`, commits that file and continues the run, or leaves the run as it is. As `factory limits --run 15`, then `factory produce --resume`, or `factory leave` |
| `Costs` | Shows the cost of each step of the newest run on the map, what all runs spent against their limits, and the three limits. `Save the budget` writes them. As `factory costs` and `factory limits` |
| `Design` | Shows the factory with the packages above each step. A step shows the components on it in the panel. A package above a step opens that package: its components, the steps it sits on, how its checks did in the runs, and `Remove it`. As `factory packages` |
| A skill below the map, then `Pack it and add it` | Shows the entry of the contract, then puts the skill onto the chosen step: it writes the package `team-skills/` of the workspace, has `apm` install it and commits the change. As `factory pack`, `apm install` and `factory packages commit` |
| `Browse the marketplace` | Lists the marketplaces that `apm` knows and their packages, connects a marketplace by its address, and adds the packages that you select. The web API starts `apm` for this, so `apm` must be installed on its machine. As `apm marketplace add` and `apm install <package>@<marketplace>`, then `factory packages commit` |
| `⌘K` or `Ctrl K`, or the field of the header | Opens the search over any view: what you can do now, and the runs, steps and packages that match what you type. The arrow keys move, the enter key opens |
| The bell | Opens the notifications: first what needs you, then what happened in the last day. `Decide` opens the decision of a run, `Later` puts its reminder aside for one hour. The run keeps waiting. A bar under the header asks the question of the run that waits longest |
| `Who is told, and how` | Shows one rule for each event: who is told, whether the chat channel gets a message, and what happens when nobody answers. `Save the rules` writes `notifications.json` and commits it alone. As `factory save notifications.json` |
| `The record of decisions` | Shows every decision with its person, its time, its run and the digest of its files. As `factory decisions` |

The web UI also fits a tablet and a phone. On a tablet the panel stands below the map, with the step on the left and its console on the right. On a phone the live view shows the steps as one line from top to bottom, and the step that you tap as a sheet at the bottom, with its console and its stop one tap away. A decision and the list of the notifications fill the page. The header of a phone has the inbox and the bell only: the design, the costs and the search are for a wider screen.

The web API runs a run that it started inside its own program. When you end `factory-api`, such a run is interrupted, and its record says so: continue it later. A tool call shows in the console when it ended.

A program starts a run with one request to the web API. Give `request`, the path of an intent file as `intent`, or the intent itself as `new_intent`. With `new_intent` the web API saves the intent below `intents/` and starts the run from that file. It saves nothing when the run cannot start. The answer is the id of the run.

```sh
curl -X POST http://127.0.0.1:8321/api/v1/runs -H 'Content-Type: application/json' -d '{
  "new_intent": {
    "title": "Cancel an order",
    "author": "ana",
    "sections": [
      {"name": "Problem", "text": "Customers cannot cancel an order."},
      {"name": "Proposed outcome", "text": "A customer cancels an order in the shop."},
      {"name": "Affected users and systems", "text": "Customers and the shop."},
      {"name": "Constraints", "text": "An order can be cancelled until it is dispatched."},
      {"name": "Open questions", "text": "None."}
    ]
  }
}'
```

| Flag | Does |
|---|---|
| `--workspace <folder>` | The workspace to serve. The default is the current folder |
| `--listen <address>` | The address to listen on. The default is `127.0.0.1:8321` |
| `--user-header <header>` | The header that your sign-in proxy sets to the name of the person. Without it the person is the user name of git, and the web API takes only an address of the local machine |
| `--web <folder>` | The folder of the built web UI. Without it the web API serves only `/api/v1` |

The web API has no sign-in. To let other people reach it, put your sign-in proxy in front of it and name its header. A request that changes something needs a person: without a header that is the user name of git, so set `user.name` for the workspace. The web API refuses a request that a page of another site sent. `api/openapi.yaml` lists the routes.

### Settings: runner.yaml

`runner.yaml` belongs to the team that operates the factory. It is not part of the FGC format. The runner reads the `runner.yaml` of the workspace. If the workspace has none and the factory comes from a package, the runner reads the `runner.yaml` of that package. Without the file, an agent can read and edit files and gets 3 attempts of 30 minutes each.

`factory limits` and the web UI write the three cost limits for you: `budget_usd`, `budget_usd_per_task` and `budget_usd` of `defaults`. They write the `runner.yaml` of the workspace. When the workspace has none, they start from the settings in force, so that no setting of the package is lost. In a repository the file is then committed alone, so that the next run starts from a workspace without changes. A `runner.yaml` that has changes of yours that are not committed is not written, and neither is one while a run is at work: the runner settings are a protected path.

These are the settings that the `go-factory` package ships:

```yaml
apiVersion: factory-runner/v1alpha1
kind: Runner

# Upper limit for all agent sessions of one run, in US dollars.
budget_usd: 10

# What each task of a plan adds to that limit, in US dollars.
budget_usd_per_task: 8

# How often one run of a loop may go back to an earlier step.
max_returns: 2

# No agent gets these, also when a package asks for them.
deny_tools:
  - "Bash(go install *)"
  - "Bash(go * install *)"
  - "Bash(go env -w *)"
  - "Bash(go * env -w *)"
  - "Bash(go env -u *)"
  - "Bash(go * env -u *)"

defaults:
  model: sonnet
  tools: [Read, Glob, Grep, Edit, Write]
  max_attempts: 3
  budget_usd: 2
  timeout_minutes: 20

steps:
  outer/scenarios:
    protect: [specs/, plans/]
  inner/implement:
    budget_usd: 3
    protect: [specs/, plans/, app/acceptance/]
  inner/verify:
    budget_usd: 3
    protect: [specs/, plans/, app/acceptance/]
  inner/refine:
    protect: [specs/, plans/, app/acceptance/]
  outer/review:
    protect: [specs/, plans/, app/acceptance/]
    back_to:
      specify: [spec-as-code/business-wording, spec-as-code/actor-consistency]
```

The agent of a step cannot install programs with `go install`, and it cannot change the Go settings of your user with `go env -w`. These settings are outside the workspace, and the checks of the gates run with them. The second form of each rule is for a flag before the command, as in `go -C app install`.

The gate of `outer/review` also has the two judges of the specs. The agent of the review cannot change the specs, so what these judges find goes back to `outer/specify`, whose agent writes them.

The file does not give a shell to a step. The agents of `inner/implement`, `inner/verify` and `outer/review` get `Bash(go *)` and `Bash(gofmt *)` because the instructions of `go-tdd` and `code-review` declare these tools in their contracts. If you add a package, you do not change `runner.yaml`.

| Field | Meaning |
|---|---|
| `budget_usd` at the top | Upper limit for one run. The run fails before it starts a session when the limit is reached |
| `budget_usd_per_task` | What each task of a plan adds to the limit of a run. With 3 tasks, `budget_usd: 10` and `budget_usd_per_task: 8`, the limit is $34 |
| `max_returns` | How often one run of a loop may go back to an earlier step, before the run fails at a gate and waits for a person. It counts anew for each task and for each continued run. Without it, a run never goes back |
| `deny_tools` | Permission rules that no agent gets. A rule here wins over a tool in `tools` and over a tool that a package asks for. It also wins over a wider rule: with `Bash(go *)` allowed and `Bash(go install *)` denied, the agent cannot run `go install`. The runner shows a message when it denies a tool that a package asks for |
| `defaults` | Settings for each step that does not set its own |
| `steps.<loop>/<step>` | Settings for one step. A field that is set replaces the default. A step that the factory does not have is an error |
| `tools` | The tools of the agent, as permission rules of Claude Code. The agent also gets the tools that the skills and instructions of its step need. The agent cannot ask a person, so each other tool call is refused |
| `max_attempts` | How many times the work of the step is done. For a step that runs a loop: how many times the loop runs |
| `budget_usd` in a step | Upper limit for one agent session |
| `timeout_minutes` | Time limit for one agent session |
| `protect` | Paths of the workspace that the agent of the step must not change. A `/` at the end is for a directory and all files in it. The agent gets no tool to edit these paths. If one of them is different after the session, the run fails, as for the protected paths of the factory. Use it for a rule that an instruction gives, for example "do not change the specs" |
| `back_to` | For one step, not for `defaults`. Each key is an earlier step of the same loop, and its value lists checks of the gate of this step as `<package>/<check>`. When such a check fails, the run goes back to that step at once. Use it for a check that sits at a later gate than the step that writes what it reads. Needs `max_returns` above 0 |

To see which tools a package asks for, run `factory plan` before you run `factory produce`.

> **Security:** an agent with a shell tool runs commands on your machine, and `go test` runs code that an agent wrote. A package that you install can give a shell tool to the agent of a step. The protected paths keep the gate safe, not the machine. Use a container or a virtual machine for requests that you do not trust.

## The workbench

The workbench is the factory as a full-screen program for a person at a terminal. It has a menu and one screen for each task. You do not type a command for each step.

```sh
cd examples/shop
../../bin/factory        # opens the workbench in a terminal
../../bin/factory ui     # the same, as an explicit command
```

`factory` without a command opens the workbench only for a person: both ends are a terminal, and the command is not a CI job. In a pipe and in a CI job, `factory` prints its help, and `factory ui` ends with exit code 2. A pipeline thus never gets a program that waits for keys.

| Screen | You can |
|---|---|
| Home | See if the factory is valid, how many packages are installed, and the budget of a run. A run that needs you is the first entry of the menu |
| New run | Choose how you say what the factory builds: see [Give the intent in the workbench](#give-the-intent-in-the-workbench). `Start at` and `Stop after` limit the run to a part of the factory, as `--from` and `--until` do |
| Run | Watch the steps while the run goes on. The detail of the selected step shows what its agent does, the newest result of its gate with all findings, and the report of the agent |
| Runs | See all runs of the workspace, the newest first. `/` filters them by id, status and request |
| Factory | See what each package adds to each step: the same as `factory plan`. `g` runs the gate of the selected step |

On the Run screen, you do what you do with three commands on the command line:

| Key | Does | The command for a pipeline |
|---|---|---|
| `s` | Stops the run. You can continue it later | Ctrl-C |
| `r` | Continues a run that stopped or failed | `factory produce --resume <run-id>` |
| `a` | Approves at the gate that the run waits at. The run then continues | `factory approve`, then `factory produce --resume <run-id>` |
| `x` | Rejects. The workbench asks for the reason, and the run continues with the reason as a finding | `factory approve --reject --reason "..."` |
| `o` | Lists the files that the approval covers. Enter shows a file | |
| `enter` | Shows the detail of the selected step on the full screen | `factory status --gate <loop/step>` |

These keys work on each screen:

| Key | Does |
|---|---|
| `↑` `↓`, or `j` `k` | Move the cursor |
| `enter` | Open |
| `esc` | Go back |
| `?` | Show all keys of the screen |
| `c` | Show the command that a pipeline uses for what the screen does |
| `q`, or Ctrl-C | Quit |

The footer always shows the keys that do something at this moment.

The workbench asks before it does something that costs money or that you cannot take back:

- before it stops a run, and before it quits while a run goes on
- before it approves
- before it starts a run in a workspace that has changes that are not committed
- before it runs a gate that has a judge
- before it drops a request or an intent that you wrote and did not save
- before it asks Claude: to sort a ticket, to ask the questions of an interview, and to review an intent
- before it starts a run from an intent that does not meet the rules

Only `y` confirms. Each other key keeps things as they are. One exception: when the workbench asks before it quits, a second Ctrl-C also confirms.

A run belongs to the workbench that started it. If you quit, the workbench stops the run first and writes its record. When the workbench closes, it prints how the run stands and the command that continues it.

The workbench and the commands use the same functions of the engine. Thus the workbench does nothing that a command cannot do, and the records in `.factory/` are the same.

### Give the intent in the workbench

`New run` asks how you want to say what the factory builds. Each way shows what it does and what it costs before you choose it.

| Way | What you do | Cost |
|---|---|---|
| Write or paste | You get the template with one line of guidance below each heading. Write below the headings. If you paste a complete intent, it replaces the template. `ctrl+o` opens your editor | None |
| From a ticket | Paste a Jira ticket as it is. Claude sorts it into the five sections and adds nothing. Thus the review shows what the ticket does not say | One call of Claude |
| Wizard | Six steps: the title and the five sections. Each step asks one question and shows an example. `tab` goes to the next step, `shift+tab` goes back | None |
| Grill me | You say in one sentence what you want. Claude then asks one question at a time and suggests an answer to each: `ctrl+y` takes the suggestion. `ctrl+d` stops the interview, and Claude writes the intent from the answers | One call for each question, 12 at most |
| Just a sentence | Write a short request. No intent is saved | None |

The workbench does not read a ticket from Jira. You paste the text of the ticket.

The first four ways end on the review screen. It shows a mark for the title and for each section, the findings of the rules, and the text of the intent.

| Key | Does | The command for a pipeline |
|---|---|---|
| `e` | Opens the intent in a text field. The cursor is at the first finding | |
| `r` | Asks Claude to review the intent. Claude gives a score and its findings | `factory intent lint <file> --review` |
| `s` | Saves the intent below `intents/` | |
| `enter` | Saves the intent and opens the screen that starts the run. If the rules have findings, the workbench asks first | `factory produce --request-file <file>` |

`r` works only when the intent meets the rules. You do not pay for a review of an intent that has an empty section.

## Measure the factory

If you change an instruction, a rubric, a check or a model, the factory can become better or worse. Measure it before and after the change.

### Sum up the runs of a workspace

```sh
../../bin/factory stats
```

```
2 run(s): 2 awaiting-approval
cost: $1.00 in 11 agent session(s)
escalated to a person: 0 of 2 run(s)

steps
  step             runs  sessions for each run  gate failed  first pass  cost for each run
  outer/specify    2     1.0                    0 of 2       2/2         $0.10
  outer/plan       2     1.0                    0 of 2       2/2         $0.06
  inner/implement  2     1.0                    0 of 2       2/2         $0.11
  inner/verify     2     1.0                    0 of 2       2/2         $0.05
  outer/review     2     1.5                    1 of 3       1/2         $0.18
  ...

checks, the ones that failed most often first
  check                           type       failed
  spec-as-code/business-wording   judge      1 of 3  mean score 0.79
  code-review/code-quality        judge      0 of 3  mean score 0.92
  go-tdd/go-test                  validator  0 of 7
  ...

most frequent findings
  2x  spec-as-code/business-wording  A person can read it
  1x  go-tdd/go-test  gofmt
```

| Number | Meaning |
|---|---|
| `for each completed run` | The cost of all runs, divided by the number of runs that completed. A run that failed is in the cost |
| `sessions for each run` | More than 1.0: the gate sent the work back to the agent |
| `gate failed` | How many times the gate of the step failed, of the times it ran |
| `failed` of a check | How many times the check did not pass, of the times it gave a result. A check that often fails shows a weak instruction, or a check that is too strict |
| `escalated to a person` | Runs that failed because a gate still failed after the last attempt, or because an action failed that no agent could repair. A person had to take them over |
| `first pass` | In how many runs the first gate of the step did not fail: the work was right at once |
| `most frequent findings` | The rules and criteria that failed most often, as check and rule or criterion |
| `tool call(s) were refused` | What agents tried outside the tools of their step |

- A low first-pass share at a step points at the guidance of that step, or at a check that could run one step earlier.
- An escalation is a run that a person had to take over. Read its last gate with `factory status <run> --findings`.
- A finding that comes back often is a candidate for a line in an instruction or for a validator. See the skill `factory-package-authoring`.

The cost is the cost of the agent sessions. The calls of the judges are not in it. Add `--json` to get the numbers as data.

### Run the evals

The evals in [`evals/`](../evals) run the agents and the judges of the factory in this repository. They use your Claude account and need `apm`, `claude`, `git` and `go` on the PATH.

```sh
go test -tags eval ./evals -run TestJudges -v
go test -tags eval ./evals -run TestRequests -v -timeout 60m
```

| Eval | Does |
|---|---|
| `TestJudges` | Gives ten samples to the gates of `outer/specify`, `outer/scenarios` and `outer/review`, two for each of five judges: `code-quality`, `scope`, `security-review`, `intent-coverage` and `scenario-fidelity`. One sample of each pair is good, and the other is bad, for example code that lets a customer cancel an order that was dispatched and tests that check nothing. Some samples give the gate a request file. All validators pass for each sample. The eval fails if a judge passes a bad sample or fails a good one |
| `TestRequests` | Sends each change request in `evals/testdata/requests/` through the factory, without `sign-off`. The eval fails if a run does not complete. It writes the numbers of `factory stats` for these runs to `evals/results/<time>/summary.txt` and `summary.json` |

The workspace of each eval stays in `evals/results/<time>/`. To look at a run, use `factory status --workspace <directory>`. Git ignores `evals/results/`.

To add a request, put a Markdown file into `evals/testdata/requests/`. To add a sample for a judge, put its tree, for example `app/` and `plans/`, into `evals/testdata/judges/<name>/` and add it to the list in `evals/eval_test.go`. A sample can also name a request in `evals/testdata/judges/requests/` instead of a tree.

## Exit codes and flags

| Exit code | Meaning |
|---|---|
| `0` | The gate passed, or the run completed or stopped as asked, after `--until` or Ctrl-C. Warnings are possible |
| `1` | A gate failed, or a run failed |
| `2` | The configuration is wrong, for example a contract that is not valid |
| `3` | A gate waits for the approval of a person |

| Flag | Meaning | Default |
|---|---|---|
| `--workspace` | The root of the project, with `apm.lock.yaml` | Current directory |
| `--factory` | The factory definition, relative to the workspace | `factory.yaml` of the workspace. If there is none, the one of the installed package that contains one |
| `--json` | Machine-readable output | Off |
| `--judge-timeout` | Time limit for one judge call | `3m` |
| `--runner` | The settings of `factory produce`, relative to the workspace. The file is optional | `runner.yaml` of the workspace. If there is none, the one of the package that contains the factory |
| `--checks` | Of `factory gate` and `factory run`: `all`, or `validators` to leave out the judges and approvals. A blocking approval is then skipped, so its gate passes and does not wait. A job without a model uses `validators` | `all` |
| `--model` | Of `factory produce`: the model of the agent of one step in this run, as `inner/implement=haiku`. Give it again, or separate several with commas. It wins over the model of the runner settings, and every other setting stays. A step that the factory does not have is a configuration error | The models of the runner settings |
| `--progress` | How `factory produce` shows a run: `auto`, `live` or `plain` | `auto`: the live view in a terminal, lines everywhere else |

The command `factory summary [run]` prints one Markdown page about a run: the request, what changed, the checks, the findings that are still open, the report of the last agent and the cost. `run` is an id or `latest`. The `git-release` package puts this page into the commit message, and a merge request shows it as its description.

`factory ui` uses `--workspace`, `--factory`, `--runner` and `--judge-timeout`. It prints no JSON.

To run the factory in a GitLab pipeline, see [Run the factory in a pipeline](run-in-a-pipeline.md). In a CI pipeline, run `bin/factory gate` or `bin/factory run` and use the exit code. Each command works without a terminal. Only [the workbench](#the-workbench) needs one. Use `--json` to keep the report. The workflow [`.github/workflows/ci.yml`](../.github/workflows/ci.yml) of this repository runs the tests and the gates that have validators only, so it needs no Claude account. The file [`.gitlab-ci.yml`](../.gitlab-ci.yml) runs the same checks on GitLab (ADR-0071).

### Be told what needs a person

The web API tells people when a run waits: in the web UI, and with one message in a chat channel. A message only tells. It ends with a link that opens the decision in the web UI, and no reply to it records anything.

```sh
factory-api --workspace . --web <engine repository>/web/dist \
  --chat-webhook https://hooks.example/your-channel \
  --url https://factory.example \
  --data /var/lib/factory-api
```

| Flag | Does |
|---|---|
| `--chat-webhook <address>` | The address of a chat channel that takes a message as JSON with one text, as the incoming webhooks of the common chat products do. It is a secret: you can give it in the environment variable `FACTORY_CHAT_WEBHOOK` too. Without it nothing is posted |
| `--url <address>` | Where people reach the web UI: what a link in a message starts with. The default is the address the web API listens on |
| `--data <folder>` | The data folder: what each person read and put aside, and what was posted. It is outside the workspace. The default is a folder below your configuration folder, one for each workspace. Losing it loses no run and no decision |

The rules are the file `notifications.json` at the root of the workspace. Every key is optional, and a workspace without the file has the rules that the factory starts with:

```json
{
  "groups": { "approvers": ["ana", "ben"], "operators": ["teo"] },
  "quiet_hours": { "from": "19:00", "to": "07:00" },
  "warn_at_percent": 80,
  "rules": {
    "gate-waits": { "chat": true, "again_after_min": 30, "operators_after_min": 120 },
    "run-escalated": { "chat": true }
  }
}
```

- `groups` names the approvers and the factory operators, by the name that the sign-in proxy or git gives a person. A group without names is everyone. The requester of a run is the person who started it.
- The events are `gate-waits`, `run-escalated`, `run-at-limit`, `protected-file`, `cost-warning`, `gate-failed`, `tool-refused`, `run-completed` and `factory-not-valid`. The first three need a person. Who is told is fixed by the event: the sheet `Who is told, and how` shows it.
- `again_after_min` tells the same people again when nobody decided, and `operators_after_min` then tells the factory operators. Both are for an event that needs a person.
- In the quiet hours nothing is posted to the chat channel. A run that still waits when they end is posted then. The web UI shows everything at all times.

The web UI changes the chat channel of a rule, the quiet hours and the share to warn at, and commits the file. Edit the groups and the times in the file, then keep it as one commit of its own:

```sh
bin/factory save notifications.json                 # commits the file as you edited it, alone
bin/factory save notifications.json --from new.json # writes the content of another file first
```

`factory save` keeps any settings file at the root of the workspace this way. It does not save `factory.yaml`, `runner.yaml`, `apm.yml` or `apm.lock.yaml`, which have their own commands.

## After you change a package

The engine reads packages from `apm_modules/` only. If you change files in `packages/`, for example the steps in `packages/go-factory/factory.yaml`, install again:

```sh
apm install
bin/factory validate
```

## Add or remove a package

1. Add the package to `dependencies` in `apm.yml`, or remove it.
2. Run `apm install`.
3. Run `bin/factory validate`, then `bin/factory plan`.

The plan shows a new package at each step that it extends, with the tools that it asks for. You do not change the factory or the engine. If you remove a package that a step or a different package requires, `factory validate` names it.

These commands show the packages and keep a change of them as one commit:

| Command | Does |
|---|---|
| `factory packages` | Prints every installed package: its components, each with its type and the steps it sits on, and what requires it. It also prints the packages of a factory that is not valid, without the steps. `--json` prints it as JSON |
| `factory packages <name>` | Prints one package, and how its checks did in the recorded runs: how often each failed, the mean score of a judge against its threshold, and the findings that came back |
| `factory packages commit [folder...]` | After `apm install` or `apm uninstall`: makes one commit of `apm.yml`, `apm.lock.yaml` and the files that the lock file names as put into the workspace. Name the folder of a package of the workspace to take it into the commit. Other changes stay as they are. `--by <name>` names the author. It commits also when the factory is not valid, says so, and ends with exit code 1 |

## Put a skill onto a step

A skill of the workspace is a folder with a `SKILL.md` below `.claude/skills` that no installed package put there. `factory pack` puts such a skill onto a step, so that the agent of the step loads it. You write no contract by hand.

```sh
bin/factory pack                                         # lists the skills that can be packed
bin/factory pack house-rules --step outer/review --preview   # prints the entry of the contract, writes nothing
bin/factory pack house-rules --step outer/review         # writes the package team-skills/ and adds it to apm.yml
apm install
bin/factory packages commit team-skills
```

The command copies the skill into the package `team-skills/` of the workspace, adds it to the contract of that package as a component of the type `skill` that extends the step, and adds the package to `apm.yml`. `--package <folder>` names another folder. It writes no judge: a judge needs a rubric and a sample that must pass and one that must fail. It writes nothing when a file that it writes has changes that are not committed, or while a run is at work.

## Use a different factory

A factory is a package with a `factory.yaml`. To use a different one, install that package in place of `go-factory`. To change the factory for one project only, put a `factory.yaml` into the project: the engine then uses this file, and `factory validate` shows a warning for the factory package that is not used.

## Related documents

- [Pattern and format reference](https://github.com/teoeter/baukasten/blob/main/docs/federated-gate-contracts.md)
- [Run the factory in a pipeline](run-in-a-pipeline.md)
- [Contract schema](../schemas/contract.schema.yaml)
- [Factory schema](../schemas/factory.schema.yaml)
- [Runner settings schema](../core/core/internal/runcfg/runner.schema.yaml)
- [Federated Gate Contracts: the pattern and the format](https://github.com/teoeter/baukasten)
