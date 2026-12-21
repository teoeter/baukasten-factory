# Requirements

This directory says what Baukasten Factory does, reverse engineered from its documents and its code. Each use case, business rule and actor is one file with a stable id.

## How to read

- A use case (`UC-`) is one goal of one actor: a main flow, the alternative flows that leave it, and one acceptance criterion for each flow.
- A business rule (`BR-`) is one statement that holds in every use case, with what enforces it.
- An actor is a role: a person or a system that the factory works with.
- Ids come in blocks of 100 by area. Use cases: 00xx set up a factory, 01xx inspect and check, 02xx intent, 03xx produce, 04xx approve and hand over, 05xx measure, 06xx extend, 07xx work in the web UI and be told, 08xx work from a ticket. Business rules: 00xx shape of the factory, 01xx gates, 02xx runs, 03xx integrity, 04xx approval and release, 05xx tasks, 06xx intent, 07xx web UI and web API, 08xx browser extension.
- A use case names a goal, not a face. A goal that the terminal serves already, such as to watch a run or to approve at a gate, keeps its use case when the web UI serves it too, and gets a line of traceability when that is built. A use case that names the web UI in its flows is a goal that came with the web UI.
- `status` of a use case: `implemented` when every flow works in the code, `partial` when a flow does not, `planned` when the documents promise it and the code does not have it.
- Where the documents and the code disagree, the files here follow the code. [Findings](findings.md) lists each difference.
- Work that is known and not done yet, such as decisions, follow-ups and checks that never ran, is in [the open items](../architecture/open-items.md). Each item names the use cases and business rules it touches.

## How to write

- Start from a template in [templates/](templates/). Keep the headings and their order.
- Take the next free id of the block. Never reuse or renumber an id.
- Main flows and alternative flows name no command, file or Go package. These go into `Traceability`.
- Every flow has its own Gherkin scenario, in its own `gherkin` block under a `###` heading that names the flow: one tagged `@main` for the main flow, and one tagged `@alt-2a` for every alternative flow `2a`. A block holds one scenario.
- Every criterion has one line `# Verified by:`. It names a test file and a test function that exist, as `<file>::<TestName>`, or says `nothing yet`. A test of the web UI is named by its file and its title, as `<file>.test.tsx::<title>`.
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
| [chat-channel](actors/chat-channel.md) | Chat channel | system |
| [package-manager](actors/package-manager.md) | Package manager | system |
| [pipeline](actors/pipeline.md) | Pipeline | system |
| [sign-in-proxy](actors/sign-in-proxy.md) | Sign-in proxy | system |
| [ticket-system](actors/ticket-system.md) | Ticket system | system |
| [version-control](actors/version-control.md) | Version control | system |

## Business rules

| Id | Rule | Use cases |
|---|---|---|
| [BR-0001](business-rules/BR-0001-only-the-factory-names-loops-and-steps.md) | Only the factory definition names loops and steps | 9 |
| [BR-0002](business-rules/BR-0002-a-step-gets-the-union.md) | A step gets the union of what the packages give it | 7 |
| [BR-0003](business-rules/BR-0003-only-installed-packages-extend-a-step.md) | Only an installed package can extend a step | 8 |
| [BR-0004](business-rules/BR-0004-a-required-package-gives-a-blocking-check.md) | A required package gives its step a blocking check | 5 |
| [BR-0005](business-rules/BR-0005-a-step-without-guidance-starts-no-agent.md) | A step without guidance starts no agent | 6 |
| [BR-0006](business-rules/BR-0006-a-format-change-keeps-contracts-valid.md) | A format change keeps every contract valid | 0 |
| [BR-0007](business-rules/BR-0007-a-package-gives-only-guidance-it-ships.md) | A package gives a step only the skills and instructions that it ships | 4 |
| [BR-0008](business-rules/BR-0008-a-required-package-must-be-installed.md) | A package that a contract requires must be installed | 6 |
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
| [BR-0201](business-rules/BR-0201-findings-go-back-to-the-work.md) | A failed gate sends its findings back to the work of its step | 5 |
| [BR-0202](business-rules/BR-0202-the-work-is-repeated-up-to-the-attempt-limit.md) | The work of a step is repeated up to its attempt limit | 7 |
| [BR-0203](business-rules/BR-0203-a-failed-gate-without-an-agent-ends-the-run.md) | A gate that fails at a step without an agent ends the run | 5 |
| [BR-0204](business-rules/BR-0204-a-run-stops-at-its-cost-limit.md) | A run stops when it reaches its cost limit | 5 |
| [BR-0205](business-rules/BR-0205-a-denied-tool-stays-denied.md) | A denied tool stays denied when a package asks for it | 3 |
| [BR-0206](business-rules/BR-0206-a-run-continues-at-the-first-step-not-passed.md) | A run continues at the first step that is not done | 7 |
| [BR-0207](business-rules/BR-0207-every-command-works-without-a-terminal.md) | Every command works without a terminal and reports with an exit code | 16 |
| [BR-0208](business-rules/BR-0208-a-run-starts-from-a-clean-workspace.md) | A run starts from a workspace without uncommitted changes | 2 |
| [BR-0209](business-rules/BR-0209-a-failed-action-is-a-failed-gate.md) | A failed action is treated as a failed gate | 2 |
| [BR-0210](business-rules/BR-0210-the-runner-settings-come-from-one-file.md) | The runner settings of a run come from one file | 4 |
| [BR-0211](business-rules/BR-0211-runner-settings-name-only-steps-of-the-factory.md) | The runner settings name only steps of the factory | 1 |
| [BR-0212](business-rules/BR-0212-a-run-asked-to-stop-after-its-step-stops-when-the-step-passed.md) | A run that is asked to stop after its step stops when that step has passed its gate | 1 |
| [BR-0213](business-rules/BR-0213-the-record-of-a-run-names-the-person.md) | The record of a run names the person who started, stopped or continued it | 4 |
| [BR-0214](business-rules/BR-0214-the-record-of-an-attempt-keeps-the-console.md) | The record of an attempt keeps the console of its session | 1 |
| [BR-0215](business-rules/BR-0215-a-prompt-of-a-person-counts-against-the-limits.md) | A prompt of a person counts against the limits of its step | 1 |
| [BR-0216](business-rules/BR-0216-a-run-waits-for-a-person-until-a-person-decides-or-leaves-it.md) | A run waits for a person until a person decides it or leaves it | 3 |
| [BR-0217](business-rules/BR-0217-a-settings-file-that-the-factory-writes-is-committed-alone.md) | A settings file that the factory writes for a person is committed alone | 4 |
| [BR-0218](business-rules/BR-0218-a-change-of-the-packages-is-committed-as-one-commit.md) | A change of the packages that the factory commits is one commit of the files of the package manager | 3 |
| [BR-0219](business-rules/BR-0219-a-failed-check-sends-the-run-back-to-the-step-that-its-settings-name.md) | A failed check sends the run back to the step that its settings name | 2 |
| [BR-0220](business-rules/BR-0220-a-step-that-cannot-repair-its-findings-sends-its-loop-back.md) | A step that cannot repair its findings sends its loop back to its first step | 2 |
| [BR-0221](business-rules/BR-0221-a-loop-goes-back-at-most-as-often-as-its-settings-allow.md) | A loop goes back at most as often as the runner settings allow | 2 |
| [BR-0222](business-rules/BR-0222-a-workspace-holds-one-run-at-work.md) | A workspace holds one run at work | 5 |
| [BR-0223](business-rules/BR-0223-the-runs-at-work-stay-within-the-limit-of-the-runner-settings.md) | The runs at work at once stay within the limit of the runner settings | 3 |
| [BR-0224](business-rules/BR-0224-a-run-works-in-the-workspace-it-is-started-in-unless-a-run-workspace-is-asked-for.md) | A run works in the workspace it is started in unless a run workspace is asked for | 3 |
| [BR-0225](business-rules/BR-0225-a-run-workspace-has-the-commit-and-the-packages-of-its-home-workspace.md) | A run workspace has the commit and the packages of its home workspace | 1 |
| [BR-0226](business-rules/BR-0226-the-record-of-a-run-is-kept-when-its-run-workspace-is-removed.md) | The record of a run is kept when its run workspace is removed | 1 |
| [BR-0227](business-rules/BR-0227-a-check-is-told-when-its-step-runs-again-after-a-return.md) | A check is told when its step runs again after a return | 1 |
| [BR-0228](business-rules/BR-0228-a-model-that-a-run-is-started-with-wins-over-the-runner-settings-of-its-step.md) | A model that a run is started with wins over the runner settings of its step | 2 |
| [BR-0301](business-rules/BR-0301-no-agent-changes-what-judges-it.md) | No agent changes what judges it | 4 |
| [BR-0302](business-rules/BR-0302-a-change-to-a-protected-file-ends-the-run.md) | A change to a protected file ends the run without a retry | 4 |
| [BR-0303](business-rules/BR-0303-an-agent-cannot-change-what-its-step-protects.md) | An agent cannot change the files its step protects | 4 |
| [BR-0304](business-rules/BR-0304-a-prompt-of-a-person-lifts-no-protection.md) | A prompt of a person lifts no protection of its step | 1 |
| [BR-0401](business-rules/BR-0401-an-approval-holds-for-its-content-only.md) | An approval holds only for the content it was given for | 4 |
| [BR-0402](business-rules/BR-0402-only-a-person-records-an-approval.md) | Only a person records an approval | 4 |
| [BR-0403](business-rules/BR-0403-a-release-commits-on-a-branch-of-the-run.md) | A release commits the change on a branch of the run | 3 |
| [BR-0404](business-rules/BR-0404-the-factory-does-not-push.md) | The factory does not push and opens no merge request | 3 |
| [BR-0405](business-rules/BR-0405-an-approval-is-asked-for-after-the-checks-pass.md) | An approval is asked for only when no blocking check failed | 5 |
| [BR-0406](business-rules/BR-0406-a-job-fetches-only-from-inputs.md) | A job of the pipeline fetches only from sources that an input names | 2 |
| [BR-0407](business-rules/BR-0407-every-decision-of-a-person-is-kept.md) | Every decision of a person is kept | 3 |
| [BR-0501](business-rules/BR-0501-only-the-engine-records-task-status.md) | Only the engine records the status of a task | 1 |
| [BR-0502](business-rules/BR-0502-tasks-run-one-after-another.md) | Tasks run one after another | 1 |
| [BR-0601](business-rules/BR-0601-no-agent-changes-an-intent.md) | No agent changes an intent | 1 |
| [BR-0602](business-rules/BR-0602-an-intent-is-saved-in-the-folder-of-the-intents.md) | An intent is saved only in the folder of the intents | 2 |
| [BR-0603](business-rules/BR-0603-a-model-reviews-only-an-intent-that-meets-the-rules.md) | A model reviews an intent only when it meets the rules | 1 |
| [BR-0604](business-rules/BR-0604-the-review-of-an-intent-passes-at-a-fixed-score.md) | The review of an intent passes at a fixed score | 1 |
| [BR-0701](business-rules/BR-0701-the-web-api-offers-no-action-that-a-command-does-not-have.md) | The web API offers no action that a command does not have | 12 |
| [BR-0702](business-rules/BR-0702-the-web-api-acts-only-for-a-named-person.md) | The web API acts only for a person whom the environment of the operator names | 4 |
| [BR-0703](business-rules/BR-0703-the-web-api-listens-beyond-the-local-machine-only-with-a-sign-in-proxy.md) | The web API listens beyond the local machine only behind a sign-in proxy | 1 |
| [BR-0704](business-rules/BR-0704-a-notification-only-tells.md) | A notification only tells | 3 |
| [BR-0705](business-rules/BR-0705-a-decision-put-aside-keeps-waiting.md) | A decision that a person puts aside keeps waiting | 1 |
| [BR-0706](business-rules/BR-0706-quiet-hours-hold-back-push-and-chat.md) | Quiet hours hold back push and chat, and nothing is lost | 3 |
| [BR-0707](business-rules/BR-0707-a-change-of-the-packages-through-the-web-ui-is-validated.md) | A change of the packages through the web UI is validated before it is shown as done | 4 |
| [BR-0708](business-rules/BR-0708-the-web-api-refuses-a-request-of-another-site.md) | The web API refuses a request of another site | 1 |
| [BR-0709](business-rules/BR-0709-the-web-api-serves-only-the-workspaces-of-its-list.md) | The web API serves only the workspaces of its list | 2 |
| [BR-0710](business-rules/BR-0710-the-file-view-reaches-only-the-folders-below-the-root-of-the-operator.md) | The file view reaches only the folders below the root of the operator | 1 |
| [BR-0711](business-rules/BR-0711-closing-a-workspace-removes-no-file-and-ends-no-run.md) | Closing a workspace removes no file and ends no run | 1 |
| [BR-0712](business-rules/BR-0712-the-set-up-of-a-workspace-takes-its-packages-from-a-workspace-that-the-web-api-serves.md) | The set up of a workspace takes its packages from a workspace that the web API serves | 1 |
| [BR-0801](business-rules/BR-0801-the-extension-reaches-only-the-addresses-that-the-person-allowed.md) | The extension reaches only the addresses that the person named and allowed | 4 |
| [BR-0802](business-rules/BR-0802-the-extension-keeps-no-secret.md) | The extension keeps no secret | 2 |
| [BR-0803](business-rules/BR-0803-a-ticket-is-sent-only-when-the-person-presses-the-button.md) | A ticket is sent only when the person presses the button | 1 |
| [BR-0804](business-rules/BR-0804-a-ticket-with-a-run-at-work-starts-no-second-run.md) | A ticket with a run at work starts no second run | 2 |
| [BR-0805](business-rules/BR-0805-the-extension-writes-one-comment-for-each-run.md) | The extension writes one comment for each run to a ticket, and nothing else | 1 |

## Use cases

`Criteria` counts the acceptance criteria, and `Verified` those that name a test.

| Id | Use case | Primary actor | Status | Rules | Criteria | Verified | Command |
|---|---|---|---|---|---|---|---|
| [UC-0001](use-cases/UC-0001-assemble-a-factory-from-packages.md) | Assemble a factory from packages | factory-operator | implemented | 6 | 5 | 5 | `apm init -y --target claude` |
| [UC-0002](use-cases/UC-0002-validate-the-factory-and-its-contracts.md) | Validate the factory and its contracts | factory-operator | implemented | 8 | 12 | 11 | `factory validate` |
| [UC-0003](use-cases/UC-0003-see-what-each-package-adds-to-each-step.md) | See what each package adds to each step | factory-operator | implemented | 6 | 6 | 6 | `factory plan` |
| [UC-0004](use-cases/UC-0004-add-or-remove-a-package.md) | Add or remove a package | factory-operator | implemented | 6 | 8 | 5 | `apm install` |
| [UC-0005](use-cases/UC-0005-use-a-different-factory-definition.md) | Use a different factory definition | factory-operator | implemented | 4 | 10 | 9 | `apm install` |
| [UC-0006](use-cases/UC-0006-set-the-limits-of-a-run.md) | Set the limits of a run | factory-operator | implemented | 12 | 15 | 15 | `factory produce --runner <file>` |
| [UC-0101](use-cases/UC-0101-get-the-brief-of-a-step.md) | Get the brief of a step | requester | implemented | 2 | 6 | 5 | `factory step --loop <loop> --step <step>` |
| [UC-0102](use-cases/UC-0102-run-the-gate-of-a-step.md) | Run the gate of a step | requester | implemented | 14 | 18 | 17 | `factory gate --loop <loop> --step <step>` |
| [UC-0103](use-cases/UC-0103-run-all-gates-in-order.md) | Run all gates in the order of the factory | requester | implemented | 10 | 8 | 5 | `factory run` |
| [UC-0104](use-cases/UC-0104-run-the-gates-without-a-model.md) | Run the gates without a model | pipeline | implemented | 5 | 8 | 7 | `factory run --checks validators --base <base> --request-file <file>` |
| [UC-0201](use-cases/UC-0201-write-an-intent.md) | Write an intent | requester | implemented | 1 | 11 | 11 | `factory ui` |
| [UC-0202](use-cases/UC-0202-check-an-intent.md) | Check an intent | requester | implemented | 3 | 13 | 10 | `factory intent lint <file>` |
| [UC-0203](use-cases/UC-0203-draft-an-intent-from-a-ticket.md) | Draft an intent from a ticket | requester | implemented | 2 | 10 | 8 | `factory intent draft <file\|->` |
| [UC-0204](use-cases/UC-0204-clarify-an-intent-by-interview.md) | Clarify an intent by interview | requester | implemented | 0 | 8 | 6 | `factory ui` |
| [UC-0301](use-cases/UC-0301-produce-a-change-from-a-request.md) | Produce a change from a request | requester | implemented | 19 | 32 | 32 | `factory produce "<request>"` |
| [UC-0302](use-cases/UC-0302-build-a-change-task-by-task.md) | Build a change task by task | requester | implemented | 8 | 13 | 11 | `factory produce "<request>"` |
| [UC-0303](use-cases/UC-0303-watch-a-run.md) | Watch a run | requester | implemented | 1 | 15 | 14 | `factory produce --progress auto\|live\|plain` |
| [UC-0304](use-cases/UC-0304-stop-and-continue-a-run.md) | Stop and continue a run | requester | implemented | 2 | 11 | 11 | `factory produce "<request>" --until <loop/step>` |
| [UC-0305](use-cases/UC-0305-see-where-a-run-stands.md) | See where a run stands | requester | implemented | 1 | 10 | 9 | `factory status` |
| [UC-0306](use-cases/UC-0306-read-the-console-of-an-agent-session.md) | Read the console of an agent session | requester | implemented | 3 | 6 | 6 | `factory console` |
| [UC-0307](use-cases/UC-0307-take-over-a-run-that-failed-its-gate.md) | Take over a run that failed its gate | requester | implemented | 6 | 5 | 5 | `factory produce --resume <run-id> --work` |
| [UC-0308](use-cases/UC-0308-raise-the-cost-limit-of-a-run-that-stopped-at-it.md) | Raise the cost limit of a run that stopped at it | factory-operator | implemented | 7 | 3 | 3 | `factory limits --run <usd>` |
| [UC-0309](use-cases/UC-0309-prompt-a-running-agent.md) | Prompt a running agent | requester | implemented | 4 | 6 | 6 | `factory prompt` |
| [UC-0310](use-cases/UC-0310-stop-a-run-after-its-current-step.md) | Stop a run after its current step | requester | implemented | 5 | 4 | 4 | `factory stop` |
| [UC-0311](use-cases/UC-0311-produce-several-changes-at-once.md) | Produce several changes at once | requester | implemented | 6 | 8 | 8 | `factory produce --run-workspace` |
| [UC-0312](use-cases/UC-0312-see-and-steer-the-runs-of-every-run-workspace.md) | See and steer the runs of every run workspace from the home workspace | requester | implemented | 2 | 7 | 7 | `factory status --all` |
| [UC-0313](use-cases/UC-0313-remove-the-run-workspace-of-a-run.md) | Remove the run workspace of a run | requester | implemented | 4 | 6 | 6 | `factory workspaces remove <run-id>` |
| [UC-0401](use-cases/UC-0401-approve-or-reject-a-change-at-a-gate.md) | Approve or reject a change at a gate | approver | implemented | 5 | 15 | 13 | `factory approve` |
| [UC-0402](use-cases/UC-0402-release-a-change-as-one-commit.md) | Release a change as one commit | requester | implemented | 4 | 9 | 5 | `factory produce` |
| [UC-0403](use-cases/UC-0403-produce-a-change-in-a-pipeline.md) | Produce a change in a pipeline | pipeline | implemented | 5 | 9 | 0 | `factory-produce` |
| [UC-0404](use-cases/UC-0404-hand-a-change-over-as-a-merge-request.md) | Hand a change over as a merge request | pipeline | implemented | 3 | 9 | 0 | `factory-gates` |
| [UC-0405](use-cases/UC-0405-read-the-summary-of-a-run.md) | Read the summary of a run | reviewer | implemented | 0 | 7 | 3 | `factory summary` |
| [UC-0406](use-cases/UC-0406-see-everything-that-waits-for-a-person.md) | See everything that waits for a person | approver | implemented | 7 | 8 | 8 | `factory waiting` |
| [UC-0407](use-cases/UC-0407-read-the-record-of-decisions.md) | Read the record of decisions | approver | implemented | 2 | 3 | 3 | `factory decisions` |
| [UC-0501](use-cases/UC-0501-sum-up-the-runs-of-a-workspace.md) | Sum up the runs of a workspace | factory-operator | implemented | 1 | 4 | 3 | `factory stats` |
| [UC-0502](use-cases/UC-0502-evaluate-the-judges-of-a-factory.md) | Evaluate the judges of a factory | factory-operator | implemented | 2 | 6 | 1 | `go test -tags eval ./evals -run TestJudges -v` |
| [UC-0503](use-cases/UC-0503-measure-the-factory-on-sample-requests.md) | Measure the factory on sample requests | factory-operator | implemented | 0 | 5 | 1 | `go test -tags eval ./evals -run TestRequests -v -timeout 60m` |
| [UC-0504](use-cases/UC-0504-see-the-costs-of-a-run-and-of-all-runs.md) | See the costs of a run and of all runs | factory-operator | implemented | 4 | 7 | 7 | `factory costs` |
| [UC-0601](use-cases/UC-0601-extend-a-step-with-instructions-and-skills.md) | Extend a step with instructions and skills | package-author | implemented | 5 | 6 | 6 | `apm install` |
| [UC-0602](use-cases/UC-0602-add-a-check-to-a-gate.md) | Add a check to a gate | package-author | implemented | 12 | 13 | 13 | `apm install` |
| [UC-0603](use-cases/UC-0603-add-deterministic-work-to-a-step.md) | Add deterministic work to a step | package-author | implemented | 7 | 10 | 10 | `apm install` |
| [UC-0604](use-cases/UC-0604-turn-a-recurring-finding-into-a-check.md) | Turn a finding that keeps coming back into a check | package-author | implemented | 2 | 5 | 2 | `factory stats` |
| [UC-0605](use-cases/UC-0605-pack-a-skill-into-a-component-of-a-step.md) | Pack a skill into a component of a step | package-author | implemented | 8 | 7 | 7 | `factory pack` |
| [UC-0606](use-cases/UC-0606-add-a-package-from-a-marketplace.md) | Add a package from a marketplace | factory-operator | implemented | 4 | 7 | 7 | `apm install` |
| [UC-0607](use-cases/UC-0607-see-where-a-package-sits-and-what-it-did.md) | See where a package sits and what it did in the runs | factory-operator | implemented | 5 | 4 | 4 | `factory packages` |
| [UC-0701](use-cases/UC-0701-open-the-web-ui-as-a-named-person.md) | Open the web UI as a person the operator names | requester | implemented | 5 | 7 | 7 | `factory-api` |
| [UC-0702](use-cases/UC-0702-see-the-factory-and-a-run-as-one-map.md) | See the factory and a run as one map | requester | partial | 4 | 6 | 4 | `factory-api` |
| [UC-0703](use-cases/UC-0703-be-told-what-needs-a-person.md) | Be told what needs a person | approver | implemented | 4 | 7 | 7 | web UI only |
| [UC-0704](use-cases/UC-0704-set-who-is-told-and-how.md) | Set who is told, and how | factory-operator | implemented | 3 | 6 | 6 | `factory save` |
| [UC-0705](use-cases/UC-0705-find-a-run-a-step-or-a-package-or-start-an-action.md) | Find a run, a step or a package, or start an action | requester | implemented | 1 | 3 | 3 | web UI only |
| [UC-0706](use-cases/UC-0706-be-told-by-email-and-on-a-phone.md) | Be told by email and on a phone | approver | planned | 3 | 4 | 0 | none yet |
| [UC-0707](use-cases/UC-0707-work-with-several-workspaces-in-one-web-ui.md) | Work with several workspaces in one web UI | requester | partial | 4 | 6 | 6 | `factory-api --workspace <dir> --workspace <dir>` |
| [UC-0708](use-cases/UC-0708-switch-between-the-runs-at-work-by-name.md) | Switch between the runs at work by name | requester | implemented | 1 | 8 | 8 | web UI only |
| [UC-0709](use-cases/UC-0709-choose-the-workspace-of-a-run-in-a-file-view.md) | Choose the workspace of a run in a file view | requester | implemented | 5 | 18 | 18 | `factory-api --web <dir>`, `--browse <dir>` |
| [UC-0710](use-cases/UC-0710-set-up-the-factory-of-a-workspace-in-the-web-ui.md) | Set up the factory of a workspace in the web UI | factory-operator | implemented | 3 | 15 | 15 | `apm init`, `apm install` |
| [UC-0801](use-cases/UC-0801-start-a-run-from-a-ticket.md) | Start a run from a ticket | requester | implemented | 4 | 9 | 9 | browser extension |
| [UC-0802](use-cases/UC-0802-watch-the-run-of-a-ticket-as-a-graph.md) | Watch the run of a ticket as a graph | requester | implemented | 2 | 8 | 8 | browser extension |
| [UC-0803](use-cases/UC-0803-set-where-the-extension-sends-a-ticket.md) | Set where the extension sends a ticket | requester | implemented | 2 | 4 | 4 | browser extension |
| [UC-0804](use-cases/UC-0804-read-the-state-of-a-run-in-the-comments-of-the-ticket.md) | Read the state of a run in the comments of the ticket | requester | implemented | 2 | 5 | 5 | browser extension |
