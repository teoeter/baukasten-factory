---
id: ADR-0011
title: Gate integrity is deny rules plus a comparison of hashes
status: accepted
date: 2026-12-16
source: design
---
# ADR-0011 Gate integrity is deny rules plus a comparison of hashes

## Context
An agent works in the same workspace as the checks that judge it, and the agent of a step knows every check of its gate. The design of the runner, 2026-12-16, states in "Gate integrity" that an agent must not be able to change what judges it. Deny rules in the session of the agent stop `Edit` and `Write`, but a shell command can get around a deny rule. So the design makes a comparison of hashes the enforcement.

## Decision
A run has a list of protected paths: `apm_modules/`, `apm.lock.yaml`, `apm.yml`, `factory.yaml`, `runner.yaml`, `.factory/`, `.claude/` and `intents/`. The factory definition and the runner settings in use are added when they are other files of the workspace. A step adds the paths of `protect` in the runner settings, and inside a task the task file is added. Two layers hold these paths:

1. **Deny rules.** The agent session gets `Edit` and `Write` on every protected path as refused tools.
2. **Hash comparison.** The runner hashes every file under the protected paths before an agent session or an action and again after it. A symbolic link is recorded by its target and not followed.

A difference fails the run with the reason `integrity`, names the changed files, and is not retried. An action is not given the files that its step protects.

## Consequences
- An agent cannot change a check, a contract, the factory, the runner settings, an approval or an intent and still pass.
- An agent that writes an approval stops the run, because approvals live under `.factory/` (see ADR-0014).
- A run that fails for integrity needs a person to restore the files, for example with `apm install`, before it can be trusted.
- The check protects the gate, not the machine (see ADR-0023).
- The agent can still read the validators and rubrics in `apm_modules/`. A package that needs hidden checks needs a host that hides them.
- BR-0301, BR-0302, BR-0303, BR-0402 and BR-0601 follow from this decision.

## Alternatives
- Deny rules alone: not enough, because a shell command can get around a deny rule.

## Evidence
- `internal/guard/guard.go`
- `internal/guard/guard_test.go::TestDiffReportsChangedAddedAndRemovedProtectedFiles`
- `internal/guard/guard_test.go::TestASymlinkIsRecordedByItsTargetAndNotFollowed`
- `internal/agent/claudecli/claudecli_test.go::TestDeniedToolsAreRefusedBesideTheProtectedPaths`
- `internal/runner/runner_test.go::TestAnAgentThatChangesAProtectedFileStopsTheRun`
- `internal/runner/runner_test.go::TestAnActionThatChangesAProtectedFileStopsTheRun`
- `internal/runner/task_context_test.go::TestTheTaskFileIsProtectedInsideATaskOnly`
- `internal/ops/ops.go`
