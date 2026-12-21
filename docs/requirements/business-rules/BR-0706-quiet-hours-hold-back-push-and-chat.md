---
id: BR-0706
title: Quiet hours hold back push and chat, and nothing is lost
---
# BR-0706 Quiet hours hold back push and chat, and nothing is lost

## Statement
In the quiet hours of the rules the web API sends no push and no message to a chat channel, and every notification of that time is in the web UI.

## Rationale
A person who is not at work should not be woken, and must still find what arrived when the day starts.

## Enforced by
- `api/internal/notify/desk.go` (`Desk.Tick`) and `api/internal/notify/rules.go` (`QuietAt`): in the quiet hours nothing is posted to the chat channel. A run that still waits when they end is posted then. The web UI works out its list from the records at all times (ADR-0052).
- `api/internal/notify/notify_test.go::TestInQuietHoursNothingIsPostedAndNothingIsLost`, `api/internal/notify/rules_test.go::TestQuietHoursCanGoOverMidnight`

## Applies to
- UC-0703
- UC-0704
- UC-0706
