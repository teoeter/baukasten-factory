---
id: ADR-0054
title: An attempt is a fresh agent session that starts from its brief and may get prompts of a person
status: accepted
date: 2026-12-21
source: design
---
# ADR-0054 An attempt is a fresh agent session that starts from its brief and may get prompts of a person

## Context
ADR-0028 said that each attempt is a fresh session that sees only its brief. The user accepted on 2026-12-21 that a person can prompt a running agent (ADR-0045). A session then sees more than its brief: it sees what a person typed while it ran. Everything else of ADR-0028 holds, and its reasons hold: a skill is hidden from the steps it does not belong to, and state lives in the workspace and in the record of the run, never in a conversation.

## Decision
The runner starts every attempt of every step as a new headless session of the Claude Code CLI. The session runs in safe mode with slash commands off, so it does not load `CLAUDE.md`, the skills and rules that APM deployed into `.claude/`, hooks, plugins or MCP servers. Permission prompts are off, so the allow-list of tools is the complete set of what the agent may do. The system prompt names the step and the rules of the factory, the checks of the gate, the actions that follow, and the brief of the step in full. The task holds the request, the step and the attempt, the reports of the steps before, and on a retry the findings of the failed gate. Both are written to the record of the attempt before the session starts.

The task is the first message on the input of the session, which stays open while the agent works. A person may add prompts to the session meanwhile (ADR-0045). Each prompt is written to the console of the attempt with the name of the person. Nothing else reaches a session: no session takes over the conversation of another, and the next attempt starts fresh again, without the prompts of the one before.

## Consequences
- The agent of a step sees its own guidance and no other package's.
- An attempt can be read from its `system.md`, its `task.md` and the prompts in its console. It can be reproduced from the first two only when nobody prompted it.
- Every attempt reads the workspace again, which costs more than a long session. The budgets limit the cost.
- What an agent learned in one attempt reaches the next only through the workspace, the findings and the reports. What a person told one attempt does not reach the next.
- The findings of a failed gate reach the next attempt through its task (BR-0201).

## Alternatives
- Keep ADR-0028 and never prompt a session. Not taken: see ADR-0045.
- Carry the prompts of a person over to the next attempt. Not taken: an attempt starts from the record, and a prompt was an answer to what that one session did.

## Evidence
- `core/agent/claudecli/claudecli.go`
- `core/internal/prompt/prompt.go`
- `core/agent/claudecli/claudecli_test.go::TestRunStartsAnIsolatedHeadlessSession`
- `core/agent/claudecli/claudecli_test.go::TestRunGivesAPromptToTheRunningSession`
- `core/internal/prompt/prompt_test.go::TestSystemNamesTheStepTheRulesTheGateAndTheGuidance`
- `core/internal/prompt/prompt_test.go::TestTaskCarriesReportsFindingsAndRework`
- `core/runner/runner_test.go::TestEveryAttemptIsRecordedOnDisk`
