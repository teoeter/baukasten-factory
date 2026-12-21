# Constitution

These are the principles that every change to the engine, the format and the packages must keep. None of them is new. Each article states what the project already keeps, taken from its decision records, its business rules and the house rules of the project. It names why it holds and what holds it. The articles are a map: the records and the rules say the rest. Where the code does not fully keep an article yet, the article says so in a line `Not yet held:`.

## Article 1: The factory defines the steps, and the packages add the content

Only the factory definition names the loops and the steps, and an installed package adds guidance, actions and checks to the steps that exist.

Why: ADR-0002, ADR-0003, ADR-0004, ADR-0026. One team owns the shape of the factory, and the other teams own its content.

Held by: BR-0001, BR-0002, BR-0003, BR-0009; `fgc/schemas/factory.schema.yaml`, `fgc/schemas/contract.schema.yaml`; `core/gate/resolve_test.go::TestUnknownAddressesReportsEntriesThisFactoryCannotApply`.

## Article 2: The engine has no features of its own

Every capability of a step comes from a package, and the engine grows only where a capability needs data that only the engine has.

Why: ADR-0002, every feature of the factory comes from an installed package. ADR-0027, the summary is in the engine because it reads only the record of a run.

Held by: BR-0005, BR-0101; `core/runner/runner_test.go::TestARunCompletesAndOnlyStepsWithGuidanceGetAnAgent`, `core/gate/run_test.go::TestRunAnEmptyPlanPasses`.

Not yet held: The rules and the rubric of an intent are part of the engine (`core/intent`), not of a package, and the review of an intent passes at a score that no package changes (BR-0604).

## Article 3: Every part of the factory is a file with an owner, a review and a version

The factory definition, the contracts, the runner settings and the list of packages are files under version control, and the package manager locks each package.

Why: ADR-0006, ADR-0012, ADR-0026. Packages come locked from the package manager, and the factory definition and the settings of the agents are files of their own.

Held by: BR-0003, BR-0009, BR-0210; `fgc/schemas/contract.schema.yaml`, `fgc/schemas/factory.schema.yaml`, `core/core/internal/runcfg/runner.schema.yaml`; `core/internal/apm/apm_test.go::TestDiscoverReturnsContractPackagesInLockfileOrder`.

## Article 4: A rule that can be code is a validator, and a judge is for the rest

A rule that a program can decide is a validator, and a judge scores only what no program can, after the validators passed.

Why: ADR-0007, ADR-0008, ADR-0009. A validator is a deterministic program, and a judge is a model behind an interface.

Held by: BR-0102, BR-0103; `core/gate/resolve_test.go::TestResolvePutsValidatorsBeforeJudgesAcrossPackages`, `core/gate/run_test.go::TestRunABlockingValidatorFailureFailsTheGateAndSkipsJudges`.

Not yet held: The engine keeps the order only. Nothing checks that a judge scores a rule that no validator could check: that is the choice of the package author.

## Article 5: A gate fails closed

A check that gives no verdict or has no file to read fails, and an approval is asked for only when no blocking check failed.

Why: ADR-0007, ADR-0014.

Held by: BR-0104, BR-0105, BR-0405, and BR-0004 for a gate that must not pass without checks; `core/check/validator_test.go::TestValidatorFailsClosed`, `core/check/judge_test.go::TestJudgeFailsClosed`, `core/gate/run_test.go::TestRunACheckWithNoArtifactsFailsWithoutRunning`.

Not yet held: The matching of artifacts follows symbolic links and enters `.git/`, `apm_modules/` and other directories whose names start with a dot, which the design of the contracts keeps out (BR-0107). A check can so be handed files that are not the work of its step, where an empty set would have failed it.

## Article 6: No agent changes what judges it

An agent cannot change the packages, the settings, the records or the protected tests that judge its work, and a change to a protected path ends the run without a retry.

Why: ADR-0011, deny rules plus a comparison of hashes. ADR-0019, the builder cannot change the acceptance scenarios. ADR-0028, each attempt is a fresh session that loads only its brief.

Held by: BR-0301, BR-0302, BR-0303, BR-0601; `core/runner/runner_test.go::TestAnAgentThatChangesAProtectedFileStopsTheRun`, `core/runner/runner_test.go::TestAnAgentThatChangesAPathItsStepProtectsStopsTheRun`.

Not yet held: The comparison of hashes records a symbolic link by its target and does not follow it, while a check follows links (BR-0107). A protected path that is or holds a symbolic link, to a file or a directory, leaves what is behind the link out of the snapshot, and the checks still read it. An agent cannot add such a link unseen, so the gap needs a link that is there before the session. The comparison leaves out two files that the host writes while a session runs: the console of the attempt, which the runner writes again from what it heard when the session ends (ADR-0038), and the request to stop the run, which an agent with a shell could write or remove (ADR-0039).

## Article 7: A check sits at the gate whose work can repair what it finds, and a finding says what to do

A failed gate sends its findings back to the work of its step as the next instruction, and a failed gate at a step with no work ends the run. Where the runner settings allow it, the findings go further back first: to an earlier step that the settings name for a check, or to the first step of the loop when the step cannot repair them.

Why: ADR-0010, one rule for both loops. ADR-0061, a loop can go back before a person is asked.

Held by: BR-0201, BR-0203, BR-0209, BR-0219, BR-0220, BR-0221; `core/runner/runner_test.go::TestAFailedGateSendsItsFindingsBackToTheAgent`, `core/internal/prompt/prompt_test.go::TestTaskCarriesReportsFindingsAndRework`, `core/runner/runner_test.go::TestAFailedGateAtAStepWithoutWorkFailsAtOnce`, `core/runner/back_test.go::TestAFailedCheckSendsTheRunBackToTheStepThatItsSettingsName`, `core/runner/back_test.go::TestAStepThatUsedUpItsAttemptsSendsItsLoopBackToItsFirstStep`.

Not yet held: Nothing warns when a package attaches a check to a step at which no agent works: the run finds it only when that gate fails (BR-0203). Nothing checks that a finding says what to do. Nothing checks that a step named under `back_to` can repair what the check finds, or that the check is at the gate (ADR-0061). A gate inside a loop does not send the loop of the step that runs it back.

## Article 8: A model proposes, and the engine records

A model writes the work, the task file and the drafts, the engine alone records the run and the status of each task, and only a person gives an approval.

Why: ADR-0013, ADR-0021, ADR-0014.

Held by: BR-0501, BR-0402; `fgc/schemas/tasks.schema.yaml`; `core/runner/task_context_test.go::TestAnAgentThatChangesTheTaskFileStopsTheRun`, `core/runner/runner_test.go::TestAnAgentThatApprovesItsOwnWorkStopsTheRun`.

Not yet held: Nothing checks who records an approval. The engine keeps the name it is given. An agent of a run is refused its edit and write tools for the records of the factory, and the comparison of hashes ends the run when the agent records an approval in another way (BR-0402).

## Article 9: The person owns the intent and the merge

No agent changes the intent of the person, and the factory ends with a commit on a branch, so that the person reviews and merges in the merge request.

Why: ADR-0024, ADR-0015, ADR-0016.

Held by: BR-0601, BR-0602, BR-0403, BR-0404; `core/ops/intent_test.go::TestSaveIntentWritesOnlyBelowTheFolderOfTheIntents`, `packages/git-release/actions/commit-change/main_test.go::TestTheChangeIsCommittedOnABranchOfTheRun`.

Not yet held: Nothing enforces that the factory does not push (BR-0404), and no test changes an intent during a run (BR-0601). With `git-release` and `sign-off` both installed, the release commit is made before the person is asked for the sign-off.

## Article 10: One agent writes at a time

The steps and the tasks of a run run one after another, and every agent of a run works in the one workspace of that run. A workspace holds one run at work, and several runs work at once only with a workspace each.

Why: ADR-0022, ADR-0021. ADR-0063, several runs at once need a workspace each.

Held by: BR-0502, BR-0222, BR-0223; `core/internal/ledger/ledger_test.go::TestTasksRunInTheOrderOfTheirNeedsAndThenOfTheFile`, `core/runner/tasks_test.go::TestEachTaskRunsTheInnerLoopOnceInTheOrderOfItsNeeds`, `core/ops/admit_test.go::TestASecondRunInTheSameWorkspaceIsRefused`, `core/ops/admit_test.go::TestTwoStartsAtTheSameMomentDoNotBothPassTheLimit`.

Not yet held: The lock that holds one run at work in a workspace needs a system whose file locks end with their program (ADR-0065). On Windows the engine lets every run through, and only the web API refuses a second run, beside a run of its own. Only a workspace under version control refuses a new run while it holds changes that are not committed (BR-0208).

## Article 11: The factory is the same at a terminal, in a pipeline and in a browser

The workbench, the commands and the web API share one layer of operations, and every command but the workbench runs without a terminal and reports with an exit code.

Why: ADR-0017, ADR-0025. ADR-0034 adds the web API as the third face: every action it offers on the factory or on a run is an operation that a command runs too.

Held by: BR-0207, BR-0701; `cli/internal/cli/cli_test.go::TestWithoutACommandAndWithoutATerminalTheHelpIsPrinted`, `cli/internal/cli/cli_test.go::TestTheWorkbenchNeedsATerminal`, `cli/internal/tui/run_test.go::TestTheCommandOfARunThatWaitsIsWhatAPipelineWouldRun`.

Not yet held: The interview that clarifies an intent has no command (UC-0204): the workbench and the web API offer it. The workbench refuses a run that is to stop at a step before the one it starts at, while the command line starts it and runs it to the end.

## Article 12: A format change leaves every existing contract valid

The format grows only by optional fields and values, under the one version `fgc/v1alpha1`.

Why: ADR-0018. The runner settings are outside the format, with a version of their own: ADR-0012.

Held by: BR-0006; `fgc/schemas/contract.schema.yaml`, `fgc/schemas/factory.schema.yaml`, `fgc/schemas/tasks.schema.yaml`, which fix `apiVersion` as a constant.

Not yet held: No test checks that a contract written for an earlier state of the format still validates. Only the constant version and the convention of optional fields hold it.

## Article 13: The test comes first, and every judge has samples that must pass and must fail

A test is written and seen to fail before the code, and every judge comes with a sample that it must pass and a sample that it must fail.

Why: the house rules of the project and its global constraints. The factory asks the same of its own agents: ADR-0019.

Held by: the samples under `evals/testdata/judges/`, which `evals/eval_test.go::TestJudges` gives to five judges.

Not yet held: The judges `business-wording` and `actor-consistency` of `spec-as-code`, and the review of an intent, have no samples, and no test checks that every judge has them. Nothing in the repository shows that a test came first.

## Article 14: One word per thing, in short plain sentences

Comments, findings and documents use one word for one thing, the words of the README, in short plain sentences without em dashes.

Why: the house rules of the project.

Held by: the review of each change. The templates under `docs/requirements/templates/` and `docs/architecture/templates/` fix the headings of the documents, and `docs/docs_test.go::TestEveryDocumentHasTheSectionsOfItsTemplateInOrder` checks the headings only.

Not yet held: No test checks the words or the length of a sentence. Only the review of each change holds it.

## Changing the constitution

An article changes only together with a decision record that says why, in the same merge request. Records follow ADR-0001: an old record is never deleted, and the new one supersedes it. A new article names the records and the rules that hold it, or says in `Not yet held:` what does not. When the code comes to keep an article in full, its line `Not yet held:` is removed in the same merge request as that code.
