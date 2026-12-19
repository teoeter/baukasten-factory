# Requirements

This directory says what Baukasten Factory does, reverse engineered from its documents and its code. Each use case, business rule and actor is one file with a stable id.

## How to read

- A use case (`UC-`) is one goal of one actor: a main flow, the alternative flows that leave it, and one acceptance criterion for each flow.
- A business rule (`BR-`) is one statement that holds in every use case, with what enforces it.
- An actor is a role: a person or a system that the factory works with.
- Ids come in blocks of 100 by area. Use cases: 00xx set up a factory, 01xx inspect and check, 02xx intent, 03xx produce, 04xx approve and hand over, 05xx measure, 06xx extend. Business rules: 00xx shape of the factory, 01xx gates, 02xx runs, 03xx integrity, 04xx approval and release, 05xx tasks, 06xx intent.
- `status` of a use case: `implemented` when every flow works in the code, `partial` when a flow does not, `planned` when the documents promise it and the code does not have it.
- Where the documents and the code disagree, the files here follow the code. [Findings](findings.md) lists each difference.
- Work that is known and not done yet, such as decisions, follow-ups and checks that never ran, is in [the open items](../architecture/open-items.md). Each item names the use cases and business rules it touches.

## How to write

- Start from a template in [templates/](templates/). Keep the headings and their order.
- Take the next free id of the block. Never reuse or renumber an id.
- Main flows and alternative flows name no command, file or Go package. These go into `Traceability`.
- Every flow has its own Gherkin scenario, in its own `gherkin` block under a `###` heading that names the flow: one tagged `@main` for the main flow, and one tagged `@alt-2a` for every alternative flow `2a`. A block holds one scenario.
- Every criterion has one line `# Verified by:`. It names a test file and a test function that exist, as `<file>::<TestName>`, or says `nothing yet`.
- `go test ./docs` checks the sections and their order against the templates, the ids and the file names, and the values of `status`, `kind` and `source`. It checks that every flow has a criterion, that each `gherkin` block holds one scenario under a `###` heading, and that every test named as `<file>::<TestName>`, every cited id and every link exist. Only a review checks that the flows name no command, file or Go package.

## Actors

| Id | Name | Kind |
|---|---|---|
| [approver](actors/approver.md) | Approver | person |
| [factory-operator](actors/factory-operator.md) | Factory operator | person |
| [package-author](actors/package-author.md) | Package author | person |
| [requester](actors/requester.md) | Requester | person |
| [reviewer](actors/reviewer.md) | Reviewer | person |
| [analyst-model](actors/analyst-model.md) | Analyst model | system |
| [coding-agent](actors/coding-agent.md) | Coding agent | system |
| [forge](actors/forge.md) | Forge | system |
| [judge-model](actors/judge-model.md) | Judge model | system |
| [package-manager](actors/package-manager.md) | Package manager | system |
| [pipeline](actors/pipeline.md) | Pipeline | system |
| [version-control](actors/version-control.md) | Version control | system |

## Business rules

| Id | Rule | Use cases |
|---|---|---|
| [BR-0001](business-rules/BR-0001-only-the-factory-names-loops-and-steps.md) | Only the factory definition names loops and steps | 7 |
| [BR-0002](business-rules/BR-0002-a-step-gets-the-union.md) | A step gets the union of what the packages give it | 6 |
| [BR-0003](business-rules/BR-0003-only-installed-packages-extend-a-step.md) | Only an installed package can extend a step | 5 |
| [BR-0004](business-rules/BR-0004-a-required-package-gives-a-blocking-check.md) | A required package gives its step a blocking check | 5 |
| [BR-0005](business-rules/BR-0005-a-step-without-guidance-starts-no-agent.md) | A step without guidance starts no agent | 3 |
| [BR-0006](business-rules/BR-0006-a-format-change-keeps-contracts-valid.md) | A format change keeps every contract valid | 0 |
| [BR-0007](business-rules/BR-0007-a-package-gives-only-guidance-it-ships.md) | A package gives a step only the skills and instructions that it ships | 3 |
| [BR-0008](business-rules/BR-0008-a-required-package-must-be-installed.md) | A package that a contract requires must be installed | 4 |
| [BR-0009](business-rules/BR-0009-one-factory-definition-is-used.md) | One factory definition is used | 3 |
| [BR-0101](business-rules/BR-0101-a-gate-with-no-checks-passes.md) | A gate with no checks passes and says so | 3 |
| [BR-0102](business-rules/BR-0102-validators-then-judges-then-approvals.md) | Validators run before judges, and judges before approvals | 4 |
| [BR-0103](business-rules/BR-0103-judges-run-only-after-validators-pass.md) | Judges run only when no blocking validator failed | 3 |
| [BR-0104](business-rules/BR-0104-a-check-without-a-verdict-fails.md) | A check that cannot give a verdict fails | 5 |
| [BR-0105](business-rules/BR-0105-a-check-without-files-fails.md) | A check with no artifacts fails unless its entry says skip | 4 |
| [BR-0106](business-rules/BR-0106-the-stricter-setting-wins.md) | The stricter setting wins when a check is reached twice | 2 |
| [BR-0107](business-rules/BR-0107-a-check-gets-the-files-its-patterns-match.md) | A check is handed the files that its patterns match below the workspace root | 2 |
| [BR-0108](business-rules/BR-0108-a-judge-passes-at-its-threshold.md) | A judge passes when its score reaches its threshold | 3 |
| [BR-0109](business-rules/BR-0109-a-check-under-warn-never-fails-a-gate.md) | A check under warn never fails a gate | 3 |
| [BR-0110](business-rules/BR-0110-a-check-that-reads-the-request-needs-one.md) | A check that reads the request is skipped without one | 4 |
| [BR-0111](business-rules/BR-0111-a-rubric-is-a-file-of-its-package.md) | The rubric of a judge is a file of its package | 2 |
| [BR-0112](business-rules/BR-0112-running-all-gates-stops-at-the-first-gate-that-does-not-pass.md) | Running all gates stops at the first gate that does not pass | 2 |
| [BR-0201](business-rules/BR-0201-findings-go-back-to-the-work.md) | A failed gate sends its findings back to the work of its step | 4 |
| [BR-0202](business-rules/BR-0202-the-work-is-repeated-up-to-the-attempt-limit.md) | The work of a step is repeated up to its attempt limit | 5 |
| [BR-0203](business-rules/BR-0203-a-failed-gate-without-an-agent-ends-the-run.md) | A gate that fails at a step without an agent ends the run | 4 |
| [BR-0204](business-rules/BR-0204-a-run-stops-at-its-cost-limit.md) | A run stops when it reaches its cost limit | 3 |
| [BR-0205](business-rules/BR-0205-a-denied-tool-stays-denied.md) | A denied tool stays denied when a package asks for it | 3 |
| [BR-0206](business-rules/BR-0206-a-run-continues-at-the-first-step-not-passed.md) | A run continues at the first step that is not done | 4 |
| [BR-0207](business-rules/BR-0207-every-command-works-without-a-terminal.md) | Every command works without a terminal and reports with an exit code | 13 |
| [BR-0208](business-rules/BR-0208-a-run-starts-from-a-clean-workspace.md) | A run starts from a workspace without uncommitted changes | 1 |
| [BR-0209](business-rules/BR-0209-a-failed-action-is-a-failed-gate.md) | A failed action is treated as a failed gate | 2 |
| [BR-0210](business-rules/BR-0210-the-runner-settings-come-from-one-file.md) | The runner settings of a run come from one file | 2 |
| [BR-0211](business-rules/BR-0211-runner-settings-name-only-steps-of-the-factory.md) | The runner settings name only steps of the factory | 1 |
| [BR-0301](business-rules/BR-0301-no-agent-changes-what-judges-it.md) | No agent changes what judges it | 3 |
| [BR-0302](business-rules/BR-0302-a-change-to-a-protected-file-ends-the-run.md) | A change to a protected file ends the run without a retry | 4 |
| [BR-0303](business-rules/BR-0303-an-agent-cannot-change-what-its-step-protects.md) | An agent cannot change the files its step protects | 3 |
| [BR-0401](business-rules/BR-0401-an-approval-holds-for-its-content-only.md) | An approval holds only for the content it was given for | 2 |
| [BR-0402](business-rules/BR-0402-only-a-person-records-an-approval.md) | Only a person records an approval | 1 |
| [BR-0403](business-rules/BR-0403-a-release-commits-on-a-branch-of-the-run.md) | A release commits the change on a branch of the run | 2 |
| [BR-0404](business-rules/BR-0404-the-factory-does-not-push.md) | The factory does not push and opens no merge request | 3 |
| [BR-0405](business-rules/BR-0405-an-approval-is-asked-for-after-the-checks-pass.md) | An approval is asked for only when no blocking check failed | 4 |
| [BR-0406](business-rules/BR-0406-a-job-fetches-only-from-inputs.md) | A job of the pipeline fetches only from sources that an input names | 2 |
| [BR-0501](business-rules/BR-0501-only-the-engine-records-task-status.md) | Only the engine records the status of a task | 1 |
| [BR-0502](business-rules/BR-0502-tasks-run-one-after-another.md) | Tasks run one after another | 1 |
| [BR-0601](business-rules/BR-0601-no-agent-changes-an-intent.md) | No agent changes an intent | 1 |
| [BR-0602](business-rules/BR-0602-an-intent-is-saved-in-the-folder-of-the-intents.md) | An intent is saved only in the folder of the intents | 2 |
| [BR-0603](business-rules/BR-0603-a-model-reviews-only-an-intent-that-meets-the-rules.md) | A model reviews an intent only when it meets the rules | 1 |
| [BR-0604](business-rules/BR-0604-the-review-of-an-intent-passes-at-a-fixed-score.md) | The review of an intent passes at a fixed score | 1 |

## Use cases

`Criteria` counts the acceptance criteria, and `Verified` those that name a test.

| Id | Use case | Primary actor | Status | Rules | Criteria | Verified | Command |
|---|---|---|---|---|---|---|---|
| [UC-0001](use-cases/UC-0001-assemble-a-factory-from-packages.md) | Assemble a factory from packages | factory-operator | implemented | 6 | 5 | 5 | `apm init -y --target claude` |
| [UC-0002](use-cases/UC-0002-validate-the-factory-and-its-contracts.md) | Validate the factory and its contracts | factory-operator | implemented | 8 | 12 | 11 | `factory validate` |
| [UC-0003](use-cases/UC-0003-see-what-each-package-adds-to-each-step.md) | See what each package adds to each step | factory-operator | implemented | 6 | 6 | 6 | `factory plan` |
| [UC-0004](use-cases/UC-0004-add-or-remove-a-package.md) | Add or remove a package | factory-operator | implemented | 6 | 8 | 5 | `apm install` |
| [UC-0005](use-cases/UC-0005-use-a-different-factory-definition.md) | Use a different factory definition | factory-operator | implemented | 4 | 10 | 9 | `apm install` |
| [UC-0006](use-cases/UC-0006-set-the-limits-of-a-run.md) | Set the limits of a run | factory-operator | implemented | 8 | 12 | 11 | `factory produce --runner <file>` |
| [UC-0101](use-cases/UC-0101-get-the-brief-of-a-step.md) | Get the brief of a step | requester | implemented | 2 | 6 | 5 | `factory step --loop <loop> --step <step>` |
| [UC-0102](use-cases/UC-0102-run-the-gate-of-a-step.md) | Run the gate of a step | requester | implemented | 14 | 18 | 17 | `factory gate --loop <loop> --step <step>` |
| [UC-0103](use-cases/UC-0103-run-all-gates-in-order.md) | Run all gates in the order of the factory | requester | implemented | 10 | 8 | 5 | `factory run` |
| [UC-0104](use-cases/UC-0104-run-the-gates-without-a-model.md) | Run the gates without a model | pipeline | implemented | 5 | 8 | 7 | `factory run --checks validators --base <base> --request-file <file>` |
| [UC-0201](use-cases/UC-0201-write-an-intent.md) | Write an intent | requester | implemented | 1 | 11 | 11 | `factory ui` |
| [UC-0202](use-cases/UC-0202-check-an-intent.md) | Check an intent | requester | implemented | 3 | 13 | 10 | `factory intent lint <file>` |
| [UC-0203](use-cases/UC-0203-draft-an-intent-from-a-ticket.md) | Draft an intent from a ticket | requester | implemented | 2 | 10 | 8 | `factory intent draft <file\|->` |
| [UC-0204](use-cases/UC-0204-clarify-an-intent-by-interview.md) | Clarify an intent by interview | requester | implemented | 0 | 8 | 6 | `factory ui` |
| [UC-0301](use-cases/UC-0301-produce-a-change-from-a-request.md) | Produce a change from a request | requester | implemented | 14 | 26 | 26 | `factory produce "<request>"` |
| [UC-0302](use-cases/UC-0302-build-a-change-task-by-task.md) | Build a change task by task | requester | implemented | 8 | 13 | 11 | `factory produce "<request>"` |
| [UC-0303](use-cases/UC-0303-watch-a-run.md) | Watch a run | requester | implemented | 1 | 15 | 14 | `factory produce --progress auto\|live\|plain` |
| [UC-0304](use-cases/UC-0304-stop-and-continue-a-run.md) | Stop and continue a run | requester | implemented | 2 | 11 | 11 | `factory produce "<request>" --until <loop/step>` |
| [UC-0305](use-cases/UC-0305-see-where-a-run-stands.md) | See where a run stands | requester | implemented | 1 | 10 | 9 | `factory status` |
| [UC-0401](use-cases/UC-0401-approve-or-reject-a-change-at-a-gate.md) | Approve or reject a change at a gate | approver | implemented | 5 | 15 | 13 | `factory approve` |
| [UC-0402](use-cases/UC-0402-release-a-change-as-one-commit.md) | Release a change as one commit | requester | implemented | 4 | 9 | 5 | `factory produce` |
| [UC-0403](use-cases/UC-0403-produce-a-change-in-a-pipeline.md) | Produce a change in a pipeline | pipeline | implemented | 4 | 9 | 0 | `factory-produce` |
| [UC-0404](use-cases/UC-0404-hand-a-change-over-as-a-merge-request.md) | Hand a change over as a merge request | pipeline | implemented | 3 | 9 | 0 | `factory-gates` |
| [UC-0405](use-cases/UC-0405-read-the-summary-of-a-run.md) | Read the summary of a run | reviewer | implemented | 0 | 7 | 3 | `factory summary` |
| [UC-0501](use-cases/UC-0501-sum-up-the-runs-of-a-workspace.md) | Sum up the runs of a workspace | factory-operator | implemented | 1 | 4 | 3 | `factory stats` |
| [UC-0502](use-cases/UC-0502-evaluate-the-judges-of-a-factory.md) | Evaluate the judges of a factory | factory-operator | implemented | 2 | 6 | 1 | `go test -tags eval ./evals -run TestJudges -v` |
| [UC-0503](use-cases/UC-0503-measure-the-factory-on-sample-requests.md) | Measure the factory on sample requests | factory-operator | implemented | 0 | 5 | 1 | `go test -tags eval ./evals -run TestRequests -v -timeout 60m` |
| [UC-0601](use-cases/UC-0601-extend-a-step-with-instructions-and-skills.md) | Extend a step with instructions and skills | package-author | implemented | 5 | 6 | 6 | `apm install` |
| [UC-0602](use-cases/UC-0602-add-a-check-to-a-gate.md) | Add a check to a gate | package-author | implemented | 12 | 13 | 13 | `apm install` |
| [UC-0603](use-cases/UC-0603-add-deterministic-work-to-a-step.md) | Add deterministic work to a step | package-author | implemented | 7 | 10 | 10 | `apm install` |
| [UC-0604](use-cases/UC-0604-turn-a-recurring-finding-into-a-check.md) | Turn a finding that keeps coming back into a check | package-author | implemented | 2 | 5 | 2 | `factory stats` |
