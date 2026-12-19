---
id: ADR-0007
title: Gates fail closed, and validators run before judges
status: accepted
date: 2026-12-16
source: design
---
# ADR-0007 Gates fail closed, and validators run before judges

## Context
A gate decides whether a change may go on. The design of the contracts, 2026-12-16, sets out in "Gate resolution and execution" and "Fail-closed rules" how it runs. Its reasons: the result is deterministic given the same lockfile, contracts and validator outputs, while judge verdicts are not, so the report labels them and records the score. All validators run, so that the report lists every deterministic finding at once. An invalid contract is a configuration error for the whole factory, because a gate that ran without the checks of one package would not be the gate the installation defines.

## Decision
A gate collects its checks from the installed contracts and orders them stably: validators first, then judges, then approvals. It resolves the files of each check from its patterns. A check with no file fails with "no artifacts matched", unless its entry says `on_empty: skip`. All validators run. The judges run only when no validator under `on_fail: block` failed or errored, and are reported as `skipped` otherwise. The gate fails when any check under `block` failed or errored. A check under `warn` is reported and never fails the gate. A check that gives no verdict, such as a validator that exits non-zero, times out or prints invalid JSON, or a judge whose reply does not match the verdict schema, is a failed check with the status `error`. A gate with no checks passes and says that it ran none. A contract that breaks the schema or a rule of the engine stops every command with exit code 2.

## Consequences
- A deterministic finding is never hidden behind the cost of a judge. A judge runs only on work that passed the validators.
- A broken check blocks the gate instead of letting work through.
- A gate that no package extends passes. A step that must not pass that way names its packages under `requires` (see ADR-0002).
- A pipeline can run the gates with `--checks validators`, which leaves out the judges and the approvals and needs no model.
- BR-0101, BR-0102, BR-0103, BR-0104, BR-0105, BR-0107 and BR-0109 follow from this decision.

## Alternatives
- Checks that run before a step, parallel execution of checks, and cached judge verdicts: out of scope of the first version. The design gives no reason.

## Evidence
- `internal/gate/run.go`
- `internal/gate/resolve_test.go::TestResolvePutsValidatorsBeforeJudgesAcrossPackages`
- `internal/gate/run_test.go::TestRunABlockingValidatorFailureFailsTheGateAndSkipsJudges`
- `internal/gate/run_test.go::TestRunACheckThatErrorsFailsTheGate`
- `internal/gate/run_test.go::TestRunACheckWithNoArtifactsFailsWithoutRunning`
- `internal/gate/run_test.go::TestRunAFailureUnderWarnIsReportedButDoesNotFailTheGateOrSkipJudges`
- `internal/gate/run_test.go::TestRunAnEmptyPlanPasses`
- `internal/check/validator_test.go::TestValidatorFailsClosed`
- `internal/check/judge_test.go::TestJudgeFailsClosed`
