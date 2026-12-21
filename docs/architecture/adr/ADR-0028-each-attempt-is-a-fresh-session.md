---
id: ADR-0028
title: Each attempt is a fresh agent session that sees only its brief
status: superseded by ADR-0054
date: 2026-12-16
source: design
---
# ADR-0028 Each attempt is a fresh agent session that sees only its brief

## Context
The design of the contracts, 2026-12-16, names a risk: `apm install` deploys the skills of every package into the harness, so a skill is guaranteed at its step but not hidden from the other steps. Scoping it fully needs the harness to start each step with only its brief. The design of the runner, 2026-12-16, answers this in "Starting an agent". Each attempt is a fresh session, and state lives in the workspace and in the record of the run, never in a conversation, so that every attempt can be reproduced from its recorded prompt. The research report on context rot and big tasks later finds that fresh sessions per step and state in files are what the field converged on.

## Decision
The runner starts every attempt of every step as a new headless session of the Claude Code CLI. The session runs in safe mode with slash commands off, so it does not load `CLAUDE.md`, the skills and rules that APM deployed into `.claude/`, hooks, plugins or MCP servers. Permission prompts are off, so the allow-list of tools is the complete set of what the agent may do. The system prompt names the step and the rules of the factory, the checks of the gate, the actions that follow, and the brief of the step in full. The task on stdin holds the request, the step and the attempt, the reports of the steps before, and on a retry the findings of the failed gate. Both are written to the record of the attempt before the session starts.

## Consequences
- The agent of a step sees its own guidance and no other package's.
- An attempt can be read and reproduced from its `system.md` and `task.md`.
- Every attempt reads the workspace again, which costs more than a long session. The budgets limit the cost.
- What an agent learned in one attempt reaches the next only through the workspace, the findings and the reports.
- The findings of a failed gate reach the next attempt through its task on stdin (BR-0201).

## Alternatives
None recorded.

## Evidence
- `core/agent/claudecli/claudecli.go`
- `core/internal/prompt/prompt.go`
- `core/agent/claudecli/claudecli_test.go::TestRunStartsAnIsolatedHeadlessSession`
- `core/internal/prompt/prompt_test.go::TestSystemNamesTheStepTheRulesTheGateAndTheGuidance`
- `core/internal/prompt/prompt_test.go::TestTaskCarriesReportsFindingsAndRework`
- `core/runner/runner_test.go::TestEveryAttemptIsRecordedOnDisk`
