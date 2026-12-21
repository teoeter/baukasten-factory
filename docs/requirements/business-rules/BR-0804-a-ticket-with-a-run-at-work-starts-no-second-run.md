---
id: BR-0804
title: A ticket with a run at work starts no second run
---
# BR-0804 A ticket with a run at work starts no second run

## Statement
The browser extension starts no run from a ticket while the run that it started from that ticket is at work.

## Rationale
Two runs of one ticket would produce the same change twice, on two branches, with two merge requests. The pipeline runs one run of a project at a time, so the second would also wait for the first.

## Enforced by
- `extension/src/background/runs.ts`, `start`: reads the state of the run that is kept for the ticket, and refuses when it has not ended.
- `extension/src/content/panel.ts`: a ticket with a run at work shows the graph and no button.
- `extension/src/background/runs.test.ts`, the test "a ticket with a run at work starts no second run"

## Applies to
- UC-0801
- UC-0802
