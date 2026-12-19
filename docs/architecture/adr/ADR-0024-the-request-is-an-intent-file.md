---
id: ADR-0024
title: The request is an intent file that the person owns
status: accepted
date: 2026-12-18
source: design
---
# ADR-0024 The request is an intent file that the person owns

## Context
A sentence is enough for a small change. A bigger change needs the person to say what changes and why, before a person or an agent decides how. The README, in "Say what to build: the intent", takes the format of the `intent.md` of Anthropic's AI-native SDLC playbook for this. The commit that added the intent, on 2026-12-18, says that no agent can change a file below `intents/`. The code of the guard gives the reason: the intents are the word of a person, what to build and why.

## Decision
The request of a run is a text or an intent: a Markdown file with a title, an author and five sections (Problem, Proposed outcome, Affected users and systems, Constraints, Open questions). Intents are saved below `intents/`. `intents/` is a protected path, so no agent can change an intent. The first step of the factory writes the specification from it. The engine checks an intent against its own rules with `factory intent lint`, without a model, and can ask a model for a review against a rubric, or for a draft from a ticket, on request. A run started from an intent records the file, and the intent of a run is not a change that keeps the run from starting.

## Consequences
- The person owns what to build. An agent can read the intent and cannot rewrite it to fit its work.
- A judge can compare the change with the intent, such as `spec-as-code/intent-coverage` at `outer/specify`.
- The workbench offers four ways to write an intent and a fifth that is a sentence. Each of the four ends on a review of the rules.
- A pipeline passes an intent as a path or as a text with `factory produce --intent` (see ADR-0017).
- BR-0208 and BR-0601 follow from this decision.

## Alternatives
- The rules of an intent as a gate: not taken. A gate reads each file that matches its pattern, so each run would check all earlier intents again. The rules are a command.

## Evidence
- `internal/intent/intent.go`
- `internal/ops/intent.go`
- `internal/guard/guard.go`
- `internal/intent/intent_test.go::TestLintNamesWhatIsMissingAndWhere`
- `internal/ops/intent_test.go::TestTheFileOfTheRequestIsNoChangeThatStopsARun`
- `internal/ops/intent_test.go::TestSaveIntentWritesOnlyBelowTheFolderOfTheIntents`
- `internal/cli/intent_test.go::TestIntentLintFailsWithTheFindingsAndTheirLines`
