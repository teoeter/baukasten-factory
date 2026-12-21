---
id: ADR-0045
title: A person can prompt a running agent
status: accepted
date: 2026-12-19
source: design
---
# ADR-0045 A person can prompt a running agent

## Context
Each attempt was a fresh agent session that saw only its brief (ADR-0028), started as one headless call of the Claude Code CLI (ADR-0009). The UX specification shows a prompt in the console of a running session: the person writes, the agent answers and goes on. The user decided on 2026-12-19 that this comes last, because it changes ADR-0028. The run of a session may belong to the web API, to a terminal or to a job of a pipeline, as with a stop (ADR-0039).

## Decision
A session takes prompts of a person while it runs.

- A prompt is a request in the record of the attempt: one line of the file `prompts.jsonl` in the directory of the attempt, with the name of the person, the time and the text. An operation of `core/ops` adds the line, and the command `factory prompt` and the web API call that operation. The operation refuses a run that is not at work and an attempt whose session does not run.
- The runner reads the file once a second while the session runs and hands each new prompt to the agent. The interface to the agent gets a channel of prompts, and two callbacks: one hears a prompt when the session took it, and one hears what the agent said first after it.
- The adapter of the Claude Code CLI starts the session with streamed input, `--input-format stream-json`. It writes the task as the first message and each prompt as one more message. The session ends as before, when the agent has answered its task: the adapter then closes the input, and a prompt that the CLI already read still gets its turn.
- The console keeps the prompt as a line with the name of the person, and the first thing the agent says after it as a line of its own (ADR-0038). A prompt that came too late is kept as a line that says the session did not take it.
- The session keeps its deny rules, its protected paths and its limits. The limit of cost and the time limit are those of the one process, so a prompt spends from them (BR-0215). The comparison of the protected files and the gate of the step run after the session as for every attempt (BR-0304).

ADR-0054 supersedes ADR-0028 with what an attempt is now.

The user accepted this decision on 2026-12-21 with the words "Accept it".

## Consequences
- A person can steer a session without waiting for its gate to fail.
- A session is no longer a function of its brief alone. Two runs of the same request can differ by what a person typed, and the evals do not cover that. The console says what was typed and by whom.
- A prompt reaches a session whatever program runs it, also across two processes. It is seen within a second, not at once.
- A session can be prompted only while its agent works. A person cannot keep a session open to talk to it: when the agent has answered its task and no prompt waits, the session ends and its gate runs.
- A prompt that comes while the agent calls tools reaches the agent after those calls. The first thing the agent says after the prompt is kept as its answer. When the agent was in the middle of a sentence, that line can be about its task and not about the prompt.
- The report of a session is what the agent said at the end of each of its turns, in order. A prompt that starts a turn of its own adds its answer to the report. A prompt that the agent answers at the end of its one turn makes that answer the report: a session with a real model did so on 2026-12-21. Open item O-44 holds what to do about it.
- A backend that cannot take input while it runs never reads the prompts. Each is then kept as not taken (ADR-0009).
- The file of the requests is below `.factory/`, a protected path, and a person may write it while a session runs. The check of the protected paths leaves this one file out, as it does for a request to stop. An agent with a shell could add a line under any name. It would prompt itself, which lifts no protection, but the console would then name a person who did not write.
- A prompt that is written in the instant in which the session ends can stay in the file and never reach the console.
- The form of a message on the input of the Claude Code CLI is not in its documentation. The adapter writes what the Agent SDK documents. It was tried on 2026-12-21 with version 2.1.330 of the CLI and a local program in place of the model: the CLI read the task and a prompt, gave the prompt to the model after the tool call that ran, started a turn for a prompt that came after the answer also when the input was closed right after it, and held its cost limit across both turns. A session with a real model took a prompt the same day, sent from the web UI: the agent answered after the tool call that ran, and the console kept both lines. Only the adapter knows that form (ADR-0009).
- The CLI prints one result for each turn. The cost of a result is that of the session so far, and its turns are those of its own turn. The adapter takes the highest cost and adds the turns.

## Alternatives
- Stop the session and start a new attempt with the prompt as a finding. Not taken as the answer to the UX: it loses the session. It works without this decision, by a repair and a continuation.
- Never prompt a session. Not taken: the user asked for every screen of the UX to be specified.
- Hand the prompt over inside the process of the web API. Not taken: it would not reach a run of a terminal, and no command could use it (ADR-0034).
- Keep the session open after its task until a person ends it. Not taken: a run would wait for a person at every step, and the factory runs without one.

## Evidence
- `docs/requirements/use-cases/UC-0309-prompt-a-running-agent.md`
- `docs/requirements/business-rules/BR-0215-a-prompt-of-a-person-counts-against-the-limits.md`
- `docs/requirements/business-rules/BR-0304-a-prompt-of-a-person-lifts-no-protection.md`
- `core/journal/prompt.go`, `core/agent/agent.go`, `core/agent/claudecli/claudecli.go`, `core/runner/runner.go` (`execution.session`, `execution.hand`), `core/ops/prompt.go`, `cli/internal/cli/control.go`
- `core/agent/claudecli/claudecli_test.go::TestRunGivesAPromptToTheRunningSession`
- `core/runner/prompt_test.go::TestAPromptGoesIntoTheSessionAndIntoTheConsole`
- `core/ops/prompt_test.go::TestPromptRefusesASessionThatIsNotAtWork`
