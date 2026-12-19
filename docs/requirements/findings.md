# Findings

This file lists what a reverse engineering of the requirements and the architecture of the factory found: places where the code does something other than it should, where a document and the code disagree, and flows that no test shows. The requirements and the views follow the code. A finding is a statement about the state of the repository on 2026-12-19. Remove it when it is fixed.

## Defects of the code

Behaviour that contradicts what the code itself, its help text or its documents intend, or that is unsafe.

| # | Where | What happens | What was expected | See |
|---|---|---|---|---|
| F-01 | `expand` in `internal/gate/run.go` | The patterns of a check go to `doublestar.Glob` on the workspace with `WithFilesOnly` and without `WithNoFollow`. The pattern `**/*.md` matched files in `.claude/`, `.git/` and `apm_modules/`, and a file reached through a symbolic link to a directory outside the workspace. | Only regular files match. Symbolic links are not followed. `apm_modules/` and `.git/` never match, and a directory whose name starts with a dot is entered only when the pattern names it. | BR-0107, UC-0102, UC-0103 |
| F-02 | `act` in `packages/git-release/actions/commit-change/main.go`; `step` in `internal/runner/runner.go` | The runner runs the actions of a step before its gate. With `git-release` and `sign-off` installed, the release commit exists on `factory/<run id>` before the person decides. A rejection fails the run and leaves the commit on the branch. | The release gate holds the run until the sign-off is there, so the commit follows the decision. | UC-0402, UC-0401, BR-0401, BR-0405, ADR-0014 |
| F-03 | `session` in `internal/runner/runner.go`; `RunnerFile` in `internal/ops/ops.go`; `locate` in `internal/assembly/assembly.go` | When `--factory` names the `factory.yaml` of an installed package, `locate` leaves the package of the factory empty. The runner then reads only the `runner.yaml` of the workspace, not the one of the package, and `factory validate` names the path as the origin. The run has the built-in settings, without the limits of the package. | Without a `runner.yaml` in the workspace, the runner reads the one of the package that contains the factory. | UC-0005, UC-0006, BR-0009, BR-0210 |
| F-04 | `Load` in `internal/runcfg/runcfg.go` | A path that does not exist gives the built-in settings, also when `--runner` names it. A wrong name gives a run without a cost limit and without denied tools, and no message says so. | The help of `--runner` and "Exit codes and flags" of `docs/run-the-factory.md` say that the file is optional, also when the flag names it, so the code does what they say. That is unsafe: a typing error in the name drops the limits of the run without a word. A named file that is missing should be an error, or at least a warning. | UC-0006, BR-0204, BR-0205, BR-0210 |
| F-05 | `step` in `internal/runner/runner.go`; `produceCmd` in `internal/cli/produce.go` | `--until` with a step that comes before the step of `--from` is not refused on the command line, and the run does not stop there. A skipped step returns before it is compared with the step to stop at, so the run goes on to its end. | The run is refused, as the workbench refuses it, or it stops after the gate of the named step. | UC-0304, UC-0301, BR-0206 |
| F-06 | `step` in `internal/runner/runner.go` | When the last allowed agent session ends with an error, the next turn finds that the attempts are used up, sets the work as done and fails the run with the reason `gate`. A continued run then starts that step with its gate, although no session of it finished. | A step whose last session did not finish starts with its work again when the run is continued. | UC-0304, BR-0206, BR-0202 |
| F-07 | `Summary` in `internal/report/summary.go`; `gateResult` in `internal/cli/produce.go` | The summary lists a pending approval and the messages of skipped checks as open findings. For example, `factory summary latest` in `examples/shop` prints "waiting for a person to approve 14 file(s)" under the open ones. `status --findings` does not select a gate for them. | What an approval says while it waits is not a finding. | UC-0405, UC-0305, UC-0401 |
| F-08 | `Summary` in `internal/report/summary.go`; `Change.Stat` in `internal/gate/change.go` | For a run that started from a commit and changed nothing, the diff is empty and "What changed" says "Not known: the run did not start from a commit.", while the last line of the same page says "from commit `<commit>`". | The page says that nothing changed. | UC-0405 |
| F-09 | `summaryCmd` in `internal/cli/produce.go` | When the change cannot be read, for example when the commit of the run is not in the repository, `factory summary` prints no page and exits 2. The summary that the runner keeps says "Not known: the change could not be read" in that case. | The command prints the page with the same words. | UC-0405 |
| F-10 | `summarise` in `internal/runner/runner.go`; `commit-change` in `packages/git-release` | The runner writes `summary.md` when a step passes its gate, and the action reads it before the gate of `outer/release` runs. The body of the release commit holds no result of the release gate or of a later step, while `factory summary` after the run does. | The body holds the summary of the run, the same page as `factory summary`. | UC-0402, UC-0404, UC-0405 |
| F-11 | The help of the root command and `validateCmd` in `internal/cli/cli.go`; `approveCmd` and `summaryCmd` in `internal/cli/produce.go`; `intentNewCmd` and `intentDraftCmd` in `internal/cli/intent.go` | The help of the root command says that every command prints JSON with `--json`. `factory validate`, `factory approve`, `factory summary`, `factory intent new` and `factory intent draft` never read the flag and print their text with it. The help of `summary` says that it prints one Markdown page, so that command prints Markdown by design. | Every command prints JSON with `--json`, as the help of the root command says, or the help names the commands that do not. | UC-0002, UC-0201, UC-0203, UC-0401, UC-0405, BR-0207 |
| F-12 | `validateCmd` and `planCmd` in `internal/cli/cli.go`; `Runner` and `Config` in `internal/ops/ops.go` | A `runner.yaml` that names a step the factory does not have is an error only when `factory produce` or the workbench reads it. `factory validate` exits 0 with a `runner.yaml` that names `inner/deploy`, and `factory plan` does not read it. | `factory validate` reports the error before the first run. | UC-0002, UC-0006, BR-0211 |
| F-13 | `ValidatorRunner` in `internal/check/validator.go`; `runOne` in `internal/gate/run.go` | The schema allows `diff` for a validator, the factory computes it, and the validator never receives it. The request on stdin has no `diff` key. Only `JudgeRunner` passes it on. | A validator that asks for `diff` receives it. | UC-0602 |
| F-14 | `internal/tui/grill.go`; `Interview` in `internal/intent/claudecli/claudecli.go` | The interview has no limit of 12 questions in the engine. From 12 turns the code only writes into the prompt that the interview is over. A further question that the model returns is shown as "Question 13 of at most 12". | At most 12 questions, as the README and the guide say. | UC-0204 |

## Principles that the code does not fully keep

[CONSTITUTION.md](../../CONSTITUTION.md) marks these in its lines `Not yet held:`. Each such line is covered in this file:

- Article 5: F-01.
- Article 9: F-02 for the release commit made before the sign-off, and "Rules that nothing enforces" for BR-0404. BR-0601 says that no test changes an intent during a run.
- Article 11: F-05 for the second half, the step to stop at that comes before the step to start at. The table below has the first half.
- Article 12: "Rules that nothing enforces", for BR-0006.
- Articles 4 and 14, the second half of article 7 (a finding says what to do) and the second half of article 13 (a test comes first): only the review of each change holds them.
- The table below has articles 2, 6, 7, 8, 10, 11 and 13.

| Article | Where | What the code does |
|---|---|---|
| 2: the engine has no features of its own | `internal/intent` | The rules of an intent and the rubric of its review are part of the engine, and the review passes at a fixed score (BR-0604). No package can change or replace them. |
| 6: no agent changes what judges it | `Take` in `internal/guard/guard.go`; `expand` in `internal/gate/run.go` | The comparison of hashes records a symbolic link by its target and does not follow it, while a check follows links (F-01). The file or the files behind a link inside a protected path, to a file or a directory, are in no snapshot. Tried: with a link in `apm_modules/` to a package directory, a change behind the link leaves the comparison empty. |
| 7: a check sits at the gate whose work can repair what it finds | `Warnings` in `internal/step/step.go` and in `internal/ops/ops.go` | `factory validate` does not warn about a check at a step where no agent works. The check is found only when its gate fails and the run ends (BR-0203). |
| 8: a model proposes, and the engine records | `Approve` in `internal/ops/approve.go` | The engine records an approval with the name it is given and checks no one (BR-0402). An agent of a run is refused its edit and write tools for `.factory/`, and the comparison of hashes ends the run when an approval appears there in another way. |
| 10: one agent writes at a time | `start` in `internal/ops/ops.go` | No lock keeps two runs, or two continuations of one run, from working in the same workspace at once. Only a workspace under version control refuses a new run while it holds changes that are not committed (BR-0208). |
| 11: the factory is the same at a terminal and in a pipeline | `internal/tui/grill.go` | The interview that clarifies an intent is only in the workbench. No command starts it (UC-0204). |
| 13: every judge has samples that must pass and must fail | `TestJudges` in `evals/eval_test.go` | Five of the seven judges of the shipped contracts have samples. `spec-as-code/business-wording`, `spec-as-code/actor-consistency` and the review of an intent have none, and no test checks that every judge has them. |

## Documents that are out of date

### `README.md`

| Where | The document says | The code does |
|---|---|---|
| The pictures `docs/diagrams/software-factory-implementation.svg`, under "The idea" and at the top of `docs/run-the-factory.md`, and `docs/diagrams/software-factory-architecture.svg`, under "Architecture" | The factory is built from five packages: `go-factory`, `spec-as-code`, `go-tdd`, `code-review` and `sign-off`. The outer loop has no step `scenarios`. The first picture says "2 loops · 9 steps". | `examples/shop/apm.yml` installs eight packages, also `go-acceptance`, `tasks` and `go-security`. `packages/go-factory/factory.yaml` has the step `outer/scenarios`, so 10 steps. |

### `docs/start-a-new-factory.md`

| Where | The document says | The code does |
|---|---|---|
| "4. Check the factory" | `factory validate` prints "4 contract(s)". | The seven packages of the guide give 6, because `go-factory` ships no contract. |
| "What you need" | Go 1.25. | `go.mod` says `go 1.26.0`, because Bubble Tea v2.4 and Lip Gloss v2.1 need it. |

### Other

| Where | The document says | The code does |
|---|---|---|
| Doc comment of `gate.Resolve` in `internal/gate/resolve.go`; package comment of `internal/check` | `Resolve` collects the validators and judges. The package runs a validator or a judge. | `Resolve` also collects approvals and sorts them last. The package also holds `ApprovalRunner`. |
| `schemas/contract.schema.yaml`, `run.exec` | The host writes a JSON request to stdin and reads a JSON verdict from stdout. | For an action, `Exec` reads a reply with `ok` and `findings`, not a verdict with `pass`. The description of the type `action` does not name the reply. |
| `.claude/skills/factory-package-authoring/SKILL.md`, "A validator" | Test a validator with `fixture.Request` from the `internal/fixture` of the package. | `packages/spec-as-code` and `packages/git-release` have no `internal/fixture`. |
| `packages/gitlab-pipeline/ci/factory-tools.gitlab-ci.yml`, header | The file holds the tools that every job of the factory needs. | `factory-merge-request` does not extend `.factory-tools`. It uses only the variable `FACTORY_IMAGE` and the script `.factory-change`, and installs neither APM, nor the engine, nor the packages. |
| `.github/workflows/ci.yml`, with "Exit codes and flags" of `docs/run-the-factory.md` | A job without a model uses `--checks validators`. | The workflow runs `factory gate --loop outer --step specify` without it. It relies on the judge `intent-coverage` being skipped because no request is given, as its comment says. |

## Design documents that the code has moved on from

The design documents and the plan of the light factory are working notes that are not published. The decision records in `docs/architecture/adr/` state what holds today.

### The design of the contracts, 2026-12-16

| Where | The document says | The code does |
|---|---|---|
| "Decisions already made" (Scope), "Walk order", "Out of scope" | The engine resolves what a step loads and runs its gate. It does not run the work of a step or iterate a loop. | `internal/runner` starts an agent for each step with guidance, runs the actions, sends the failed gate back to the work and runs a loop again. |
| "What the harness does", "Known risks" | The harness that starts the agent is not part of the repository. A skill is used "only if it chooses to". The engine does not launch the agent. | The runner is the harness. Every session starts with `--safe-mode` and `--disable-slash-commands`, and the text of each skill and instruction goes into the system prompt. |
| "Decisions already made" (Contract shape) | A component has one of four types. | The schema has six: also `approval` and `action`. |
| "Project layout", "factory.yaml", "Package discovery" | `factory.yaml` is at the root of the project. The Go module is `software-factory-components`. A package without a contract is ignored. | The repository and `examples/shop` have no `factory.yaml`: `go-factory` ships it. The module is `github.com/teoeter/baukasten-factory`. A package without a contract is ignored by the gates only. |
| "Rules the schema cannot express" | The engine checks five rules beyond the schema. | The header of the schema lists six. |
| "Required packages" | `requires` is not yet in the schema, in a `factory.yaml` or in the engine. | It is in the schema and in `packages/go-factory/factory.yaml`, and `requiredAtSteps` enforces it. |
| Status line | The engine does not implement `on_empty`. | `RunObserved` skips a check with no file when its entry says `on_empty: skip`. |
| "Validator protocol" | The request holds `check`, `package`, `loop`, `step`, `workspace` and `artifacts`. | It also holds `request`, `base`, `changed`, `run` and `task`. |

### The design of the runner, 2026-12-16

| Where | The document says | The code does |
|---|---|---|
| "runner.yaml", `budget_usd` | The run fails before it starts a session that the remaining budget cannot cover. | `session` fails the run only when nothing of the limit is left, and else starts the session with what is left as its budget. |
| "Gate integrity" | The protected paths are `apm_modules/`, `apm.lock.yaml`, `apm.yml`, `factory.yaml`, `runner.yaml`, `.factory/` and `.claude/`. | `guard.Protected` also holds `intents/`, and `protected` in `internal/ops/ops.go` adds the factory definition and the runner settings in use when they are other files. |
| "Out of scope" | Running the steps of a loop for several tasks is out of scope. | A step with `tasks` runs its loop once per task of a task file. Running them in parallel is not done. |
| "Example packages" | `examples/shop/` has a `runner.yaml`. | It has none. The runner reads the one of the package `go-factory`. |
| "Components" | `internal/prompt` depends on `step` and `gate`. `internal/journal` depends on `gate`. `internal/runcfg` depends on `factory` and `schema`. | `internal/prompt` also imports `contract` and `factory`. `internal/journal` also imports `check` and `factory`. `internal/runcfg` also imports `schemas`. |

### The design of the live view, 2026-12-17

| Where | The document says | The code does |
|---|---|---|
| "Decisions" (Kind of view, Keyboard), "Out of scope" | The view is inline. The only key is Ctrl-C. A full-screen dashboard is out of scope. | The view of `factory produce` is still inline. The workbench in `internal/tui` is a full-screen program operated with keys. |
| "Known risks" | Bubble Tea and Lip Gloss are used in `internal/ui` only. | `internal/tui` uses them too. |

### The plan of the light factory, 2026-12-18

| Where | The document says | The code does |
|---|---|---|
| "Tech stack" | Go 1.25. | `go.mod` says `go 1.26.0`. |
| Gap G2 | The engine does not implement `on_empty`. | `RunObserved` and `Resolve` carry and apply `on_empty: skip`. |

## Rules that nothing enforces

| Rule | Why nothing enforces it |
|---|---|
| BR-0404: the factory does not push | No code of the engine and no action pushes or calls a forge, and nothing checks that. The pipeline job pushes, outside the factory. |
| BR-0006: a format change keeps contracts valid | Only the constant `apiVersion` and the optional fields in the schemas stand for it. No test checks that a contract written for an earlier state of the format still validates. |

## Flows that no test shows

A flow is listed here when its acceptance criterion says `# Verified by: nothing yet`.

| Use case | Flows without a test | Note |
|---|---|---|
| UC-0002 | 1a | The pipeline job runs `factory validate` before every job. |
| UC-0004 | main, 1a, 2a | No test installs a second package, or one that the lock does not name, and runs `validate` and `plan`. |
| UC-0005 | 1c | No test names a factory definition inside a package. |
| UC-0006 | 3c | No test passes `--runner`. |
| UC-0101 | 2a | The test of a missing package covers `validate`, `plan`, `run` and `produce`, not `step`. |
| UC-0102 | 2a | No test covers `gate` with a missing package. |
| UC-0103 | 1a, 1b, 6a | Only `gate` is tested with a request, and `--base` shows no file of a check. |
| UC-0104 | 2b | No validator of the shipped packages reads the request. |
| UC-0202 | 2a, 3e, 3i | Errors and cancel of the review. |
| UC-0203 | main, 3a | The only test of the command shows a draft with a gap. |
| UC-0204 | 5a, 6b | Declining the cost question and cancelling in the workbench. |
| UC-0302 | 7d, 7e | No test interrupts a run inside a task or puts an approval inside one. |
| UC-0303 | 7e | The view that stops while the run goes on. |
| UC-0305 | 3a | The tree of `factory status` in a terminal. |
| UC-0401 | 1d, 3b | Only the refusal of an unknown check is tested. |
| UC-0402 | 3d, 4a, 4b, 7a | No test runs an action and an approval check at the same step. |
| UC-0403 | main, 1a, 3a, 6a, 7a, 7b, 8a, 9a, 9b | The pipeline jobs have never run on GitLab. A test checks only their YAML. |
| UC-0404 | main, 3a, 3b, 4a, 6a, 7a, 7b, 8a, 8b | The pipeline jobs have never run on GitLab, and the merge request calls are not checked. |
| UC-0405 | 1a, 2a, 3b, 3c | The merge request description and the `factory summary` command are not tested. |
| UC-0501 | 2b | A record of a run that is not valid JSON. |
| UC-0502 | 2a, 6a, 7a, 7b, 9a | The evals call a model and have no tests of their own. |
| UC-0503 | 2a, 3a, 5a, 8a | The evals call a model and have no tests of their own. |
| UC-0604 | 3a, 3b, 3c | Choices of the package author, not branches of the code. |
