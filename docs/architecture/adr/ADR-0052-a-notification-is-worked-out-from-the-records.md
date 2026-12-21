---
id: ADR-0052
title: A notification is worked out from the records, and only what was read, put aside and sent is kept
status: accepted
date: 2026-12-21
source: design
---
# ADR-0052 A notification is worked out from the records, and only what was read, put aside and sent is kept

## Context
ADR-0044 says that the web API makes a notification from an event of a run or from a change of a record, and keeps it. The web API follows a run of any program through its record and not through events (ADR-0038). A list of notifications that the web API keeps beside the records would be a second truth: it could name a run that no longer waits, and a web API that was down would have missed what happened.

## Decision
A notification is not stored. The web API works out the notifications from the records of the runs each time they are asked for, and at a regular interval for the chat channel. Each notification has an id that is made from what it is about: the run, the event, and the attempt or the time it began. The same thing gives the same id each time.

- What needs a person comes from the runs that wait, as the inbox lists them: an approval, a gate that failed after the last attempt, a cost limit.
- What happened comes from the attempts and the acts of the runs: a gate that failed and sent findings back, a tool call that was refused, a task that passed, a run that completed, a protected file that was changed, a run that reached the share of its cost limit that the rules name. It also says when the factory or a contract is not valid. The list holds what happened in the last 24 hours.

The data folder of the web API keeps two things (ADR-0037): for each person which notification they read and which they put aside until when, and which notification was posted to the chat channel, when, and whether the channel took it.

Telling again is worked out from the time too. A notification that needs a person has rounds: the first when it began, the second after the time `again_after` of its rule, and the third, for the factory operators, after `operators_after`. A person who read a round sees the notification as new in the next round. The chat channel gets one message for each round.

In the quiet hours no message is posted. A notification that needs a person and still waits when the quiet hours end is posted then. What only happened in the quiet hours is not posted later. The web UI shows everything at all times (BR-0706).

A message to the chat channel is one HTTP request with JSON that holds one text: `{"text": "..."}`. The text says the event, the question, the run and its step, and ends with a link that opens the decision or the run in the web UI. It holds nothing that records a decision (BR-0704).

The rules file is JSON, `notifications.json`: the web API uses only the standard library of Go, which reads JSON and no YAML.

The web UI asks for the notifications every five seconds, as it does for the inbox. No stream of events is built for them. The web API reads the records for the chat channel every fifteen seconds, also while no browser is open.

## Consequences
- A notification is never out of step with the runs: a run that a person decided at a terminal leaves the list at the next request.
- A web API that was down tells what waits as soon as it runs again.
- Losing the data folder marks everything as new and posts what waits once more. It loses no run and no decision.
- Working out the list reads every record of the workspace. That is what the inbox does every five seconds already.
- The chat channel gets plain text with a link, not the cards with buttons of the artboard. A card needs the format of one chat product.
- "Again the next working day" and "one email a day" of the artboard are not built: a rule has two times, and no calendar.
- A change of the packages is no notification: the record of a run does not hold it.
- What only happened before the web API started, or while the rule of its event had no chat channel, is not posted later. A run that waits is posted as soon as it can be.
- A message that the chat channel did not take is not sent again. The factory operators see the failure in the web UI for a day.

## Alternatives
- Store each notification when it is made. Not taken: see the context.
- A sink of the runner that makes a notification at the moment of the event. Not taken: a run of a terminal or of a pipeline has no sink in the web API.
- Server-sent events for the bell. Not taken now: the inbox already asks every five seconds, and a notification is no faster than the record it comes from.

## Evidence
- `docs/requirements/use-cases/UC-0703-be-told-what-needs-a-person.md`
- `api/internal/notify/notify.go` (`Facts`, `For`), `api/internal/notify/desk.go` (`Desk`), `api/internal/notify/chat.go` (`Webhook`, `Message`), `api/internal/store/store.go`
- `api/internal/notify/notify_test.go::TestTheListShowsWhatNeedsThePersonBeforeWhatHappened`, `api/internal/notify/notify_test.go::TestAWaitThatNobodyAnswersIsToldAgainAndThenToTheOperators`, `api/internal/notify/notify_test.go::TestWhatHappenedBeforeTheWebAPIStartedIsNotPosted`, `api/internal/store/store_test.go::TestAPersonKeepsWhatTheyReadAndPutAside`
