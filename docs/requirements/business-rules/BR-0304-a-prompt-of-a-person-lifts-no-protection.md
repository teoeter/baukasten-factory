---
id: BR-0304
title: A prompt of a person lifts no protection of its step
---
# BR-0304 A prompt of a person lifts no protection of its step

## Statement
An agent that a person prompts is still refused every change that its step protects, and its gate still decides.

## Rationale
The person who prompts is not the operator who set the limits. A prompt is one more instruction to the agent. It is not a way around what judges the work.

## Enforced by
- `core/agent/claudecli`: a session that takes prompts starts with the same deny rules and the same tools as every session. A prompt changes neither (ADR-0045).
- `core/runner/runner.go`, `execution.session`: the comparison of the protected files runs after the session as for every attempt, and the gate of the step decides (BR-0302, BR-0303). Only the file of the requests itself is left out of the comparison.
- `core/runner/prompt_test.go::TestAPromptLiftsNoProtection`, `core/agent/claudecli/claudecli_test.go::TestASessionWithPromptsKeepsItsRulesAndItsLimits`

## Applies to
- UC-0309
