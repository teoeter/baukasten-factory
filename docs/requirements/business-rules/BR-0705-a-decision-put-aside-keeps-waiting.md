---
id: BR-0705
title: A decision that a person puts aside keeps waiting
---
# BR-0705 A decision that a person puts aside keeps waiting

## Statement
A run whose decision a person puts aside keeps waiting, stays in the inbox, and is shown to that person again after one hour.

## Rationale
Putting a reminder aside must not look like a decision. The run stays where it is until a person decides.

## Enforced by
- `api/internal/notify/desk.go` (`Desk.Aside`): keeps for one person until when a notification is put aside, one hour, in the data folder. The record of the run does not change, so the run stays in the inbox.
- `web/src/notifications/Reminder.tsx`: shows no bar for a notification that is put aside, and shows it again when its time is over.
- `api/internal/notify/notify_test.go::TestADecisionThatIsPutAsideKeepsWaiting`, `web/src/notifications/Reminder.test.tsx::a run that is put aside, or whose decision is open, has no bar`

## Applies to
- UC-0703
