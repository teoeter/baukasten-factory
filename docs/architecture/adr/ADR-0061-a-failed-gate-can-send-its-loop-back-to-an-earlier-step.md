---
id: ADR-0061
title: A failed gate can send its loop back to an earlier step, before a person is asked
status: accepted
date: 2026-12-21
source: design
---
# ADR-0061 A failed gate can send its loop back to an earlier step, before a person is asked

## Context
A failed gate sends its findings back to the work of its own step (ADR-0010). That repairs nothing when the cause is in the work of an earlier step. Two runs of the example `orders` showed it on 2026-12-19 and 2026-12-21. Both failed at `outer/review` after three attempts, with the same kind of findings each time. The gate of the review has the judges of `spec-as-code` for the wording of the specs. The agent of the review is told not to change the specs, so it reported the findings and repaired none of them. The run then waited for a person (BR-0216).

The user asked on 2026-12-21 that the factory repairs such a run itself: it goes from the review back to the plan or to the specification, and asks a person only when that did not help. How the factory does that is the design of this record.

One way to find the step to go back to is the file that a finding names. The validators of the packages show that this does not hold: `go-tdd/use-case-tests`, `go-tdd/plan-coverage` and `go-acceptance/scenario-coverage` name the use case when a test, a plan or a scenario for it is missing. The file is right, and the step that wrote it has nothing to repair.

## Decision
A loop can go back. When the gate of a step fails, the run can start again at an earlier step of the same loop, in two cases.

- **A check names the step that repairs it.** The runner settings of a step can name, with `back_to`, an earlier step of the same loop for single checks of its gate. When such a check fails and blocks, the run goes back to that step at once. No attempt of the step is spent on findings that its own agent cannot repair.
- **The step cannot repair what its gate finds.** The gate still fails after the last attempt of the step, or it fails at a step with no agent. The loop then runs again from its first step.

In both cases the steps from the earlier step up to the step whose gate failed start over, each with a new count of attempts, and the loops that they run start over with them. The files of the first pass stay in the workspace. Each agent of these steps gets the findings of the gate that failed, as the agents of a loop do today when the gate after their loop fails, and is told to do the part of the repair that belongs to its step. A step that was skipped stays skipped, and the run does not go back to one. A step that works through a task file does not work through it again: its loop runs once without a task, as it does when the gate of that step fails.

The top-level setting `max_returns` says how often one run of a loop may go back. It counts anew for each task and for each continued run, as the attempts do. Without the setting it is 0: a run goes back only when the runner settings allow it, so a workspace without runner settings behaves as before. The cost limit of the run holds as before (BR-0204). When no return is left, the run fails at the gate as before, and only then waits for a person.

A check is told when its step runs again after a return. The request of a check holds this for the steps from the one the loop went back to up to the one before the gate that sent it, and a validator reads it as `run.rework`. The workspace then holds the work of the later steps of the earlier pass, and a check that holds a step to its own part of the work must not count that work as a change of the step.

A run that stopped after its entry loop went back, and is continued, gives the steps that have yet to run again the findings of that return. A run that failed starts with its gate, as before (ADR-0040).

The record of the run keeps each return: the step it left, the step it went back to, the attempt whose gate failed, and whether a check or the used up attempts sent it. The gate reports the return as an event, so every face shows it.

Both settings are in `runner.yaml` and not in the format `fgc/v1alpha1`. To go back is a way in which the runner repeats work, as `max_attempts` is (ADR-0012). A host that only runs gates ignores it. The shipped factory `go-factory` sets `max_returns: 2` and sends the two judges of the specs at `outer/review` back to `outer/specify`. Its review protects `specs/` again, as the instruction of `code-review` says.

## Consequences
- A run whose review finds a fault of the specs repairs it at the step that writes the specs, and the plan, the scenarios and the code follow in the same pass.
- A run that fails a gate three times is no longer the end. It costs more before it stops: up to `max_returns` more passes of the loop, inside the cost limit of the run.
- An author of runner settings names a step under `back_to` only for a check whose findings that step can repair. A wrong name sends the run back for nothing, and costs a return.
- A check that is not at the gate has no effect under `back_to`. The engine does not know the installed checks when it reads the settings, so it does not report such a name.
- Article 7 of the constitution now names the two ways in which findings reach the work that can repair them.
- An agent that runs again finds its earlier files in the workspace. A run with a real model on 2026-12-21 went back to the plan step, and its agent wrote a second plan beside the first, which the check of the task file refused. The task of a session after a return now says to repair the files of the earlier pass in place, and the instructions for the plan say the same.
- A check that holds a step to its own part of the work cannot do so on a pass after a return. The same run went back to the specification, and `scenario-form` of `go-acceptance` then told the scenarios step three times to undo the code of the first pass. The check now leaves its rule `outside-acceptance` out when `run.rework` is set. What the step changed in this pass alone is not checked: the engine keeps no snapshot per step.
- A return to the first step does not help when no agent can repair the finding, such as a file that must be removed. It costs a pass of the loop, and `max_returns` bounds it.
- A gate inside a loop does not send the loop of the step that runs it back. When a step of the inner loop fails for good, the run fails there.
- A return to a step before the one that works through tasks does not plan new tasks. When the plan changes its task file, the repair pass works from the findings and the plan, without the ledger.

## Alternatives
- Send a finding back to the step that writes the file it names. Not taken: several validators name a file that is right when what follows from it is missing, so the run would go back to a step with nothing to repair.
- Let a model read the findings and choose the step. Not taken: it costs a session for each failed gate, and the same findings could send two runs to two steps. A setting is read the same way each time (Article 8).
- Name the step in the contract of the package, on the entry of `extends`. Not taken for now: it changes the format for what only a host that starts agents can do. It can follow as an optional field (ADR-0018) when authors of packages need it.
- Give the review one attempt, so that every failed review runs the loop again. Not taken: the agent of the review repairs most findings on the code in one session, which is far cheaper than a pass of the loop.
- Stop early when the findings after a return name the same checks as before. Not taken: the score of a judge moves between two runs on the same files, so the same check can fail for a new reason. `max_returns` and the cost limit bound the run.

## Evidence
- `core/core/internal/runcfg/runner.schema.yaml`: `max_returns` and `back_to`. `core/internal/runcfg/runcfg.go` (`Parse`, `Settings.BackTo`, `Config.MaxReturns`).
- `core/runner/back.go` (`backFrom`, `goBack`, `reworkOf`), `core/runner/runner.go` (`loop`, `step`), `core/journal/journal.go` (`Return`), `core/progress/progress.go` (`NextBack`).
- `core/runner/back.go` (`reworked`), `core/check/check.go` (`RunInfo.Rework`), `core/check/validator.go` (`wireRun`), `packages/go-acceptance/checks/scenario-form/main.go`.
- `core/runner/back_test.go::TestAGateIsToldThatItsStepRunsAgainAfterAReturn`
- `packages/go-acceptance/checks/scenario-form/main_test.go::TestCodeOfAnEarlierPassIsNoChangeOfTheScenariosStep`
- `core/runner/back_test.go::TestAFailedCheckSendsTheRunBackToTheStepThatItsSettingsName`
- `core/runner/back_test.go::TestAStepThatUsedUpItsAttemptsSendsItsLoopBackToItsFirstStep`
- `core/runner/back_test.go::TestAStepWithoutAnAgentSendsItsLoopBack`
- `core/runner/back_test.go::TestALoopGoesBackAtMostAsOftenAsTheSettingsAllow`
- `core/runner/back_test.go::TestWithoutTheSettingARunDoesNotGoBack`
- `core/runner/back_test.go::TestARunDoesNotGoBackToAStepThatWasSkipped`
- `core/runner/back_test.go::TestAStepThatWorkedThroughTasksRepairsTheChangeWithoutATaskAfterAReturn`
- `core/runner/back_test.go::TestTheReturnsOfALoopCountAnewForEachTask`
- `core/runner/back_test.go::TestAContinuedRunKeepsTheFindingsOfItsLastReturn`
- `core/runner/back_test.go::TestAGateThatSendsTheRunBackSaysSo`
- `core/internal/runcfg/runcfg_test.go::TestBackToNamesAnEarlierStepOfTheSameLoop`
- `packages/go-factory/runner.yaml`
