---
id: ADR-0009
title: Agents and judges run on the Claude Code CLI, behind an interface
status: accepted
date: 2026-12-16
source: design
---
# ADR-0009 Agents and judges run on the Claude Code CLI, behind an interface

## Context
A judge needs a model that scores files against a rubric, and the work of a step needs an agent that edits the workspace. The design of the contracts, 2026-12-16, sets the judge backend to the Claude Code CLI (`claude -p`), behind an interface, and says that tests never call the real CLI: they use a fake judge. The design of the runner, 2026-12-16, takes the same CLI for the agents, "as the judge already is". The shape of each call was confirmed with live calls on the installed CLI.

## Decision
The engine knows a judge through the interface `check.Judge` and an agent through the interface `agent.Agent`. The only backends shell out to the Claude Code CLI:

- The judge backend runs `claude -p` without tools and without a saved session, with a system prompt and a JSON schema for the verdict, and reads the structured output. A judge passes when its score reaches its threshold. A reply that is missing or does not match the schema is an error.
- The agent backend runs `claude -p` headless with `stream-json` output, an allow-list of tools, deny rules for the protected paths, and the step prompt appended to the system prompt. It reports each tool call while the session runs, and reads the last result line for the cost, the turns, the session id and the refused calls.

The model of a judge comes from its contract, and the model of an agent from the runner settings. Both are passed to the CLI when set. The help with intents asks the same CLI through a third small backend.

## Consequences
- Every test of the engine runs without a model, with a fake agent and a fake judge.
- A run needs the Claude Code CLI and a Claude account. Agents and judges cost money, and the budgets of the runner limit it.
- Another backend is one new implementation of an interface. The runner and the gate do not change.
- The stream format of the CLI may change between versions. The backend reads only the type of a line, the tool calls and the result, and ignores the rest.
- BR-0108 and BR-0205 follow from this decision.

## Alternatives
- A second judge backend, and a second agent backend: out of scope of the first versions. The designs give no reason.
- Several samples per judge, or another model family for judges: left out by the plan of the light factory, 2026-12-18. The evals show first whether a judge is unstable.

## Evidence
- `internal/check/judge.go`
- `internal/agent/agent.go`
- `internal/check/claudecli/claudecli_test.go::TestEvaluateCallsTheCLIInHeadlessStructuredMode`
- `internal/check/claudecli/claudecli_test.go::TestEvaluateFailsClosed`
- `internal/agent/claudecli/claudecli_test.go::TestRunStartsAnIsolatedHeadlessSession`
- `internal/check/judge_test.go::TestJudgePassesWhenTheScoreReachesTheThreshold`
- `internal/intent/claudecli/claudecli_test.go::TestTheCLIIsCalledHeadlessWithoutToolsAndWithASchema`
