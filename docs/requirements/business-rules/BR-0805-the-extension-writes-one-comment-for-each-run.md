---
id: BR-0805
title: The extension writes one comment for each run to a ticket, and nothing else
---
# BR-0805 The extension writes one comment for each run to a ticket, and nothing else

## Statement
The browser extension writes to the ticket system only the one comment of a run, which it writes again in place when the state of the run changed.

## Rationale
The user asked on 2026-12-21 for the state of a run in the comments of the ticket (ADR-0060). A comment for each change would bury the ticket, and the fields and the workflow of a ticket belong to the team.

## Enforced by
- `extension/src/jira/comment.ts`, `writeComment`: the only request of the extension that changes something on the ticket system. It adds the comment when the run has none and writes that comment again otherwise.
- `extension/src/background/runs.ts`, `refresh`: writes the comment only when its text changed, and not at all when the settings turn it off.
- `extension/src/background/runs.test.ts`, the tests "the comment is written at the start and again only when the state changed" and "no comment is written when the settings turn it off"

## Applies to
- UC-0804
