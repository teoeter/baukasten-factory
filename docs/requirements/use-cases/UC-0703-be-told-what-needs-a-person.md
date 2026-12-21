---
id: UC-0703
title: Be told what needs a person
primary_actor: approver
status: implemented
---
# UC-0703 Be told what needs a person

## Goal
A person wants to learn that a run waits for them without watching the factory, and wants to read later what happened in the runs.

## Actors
- [approver](../actors/approver.md) (primary)
- [requester](../actors/requester.md)
- [factory-operator](../actors/factory-operator.md)
- [chat-channel](../actors/chat-channel.md)

## Preconditions
- The person has opened the web UI, as UC-0701 describes.
- The rules of UC-0704 name who is told about which event.

## Main flow
1. A run comes to wait for a person: at an approval, after a gate failed in the last attempt, or at its cost limit.
2. The web API has a notification for the people that the rules name for that event: the approvers and the factory operators that the rules file lists, or the person who started the run (ADR-0051). It works the notification out from the record of the run (ADR-0052).
3. The web UI of such a person shows a mark at the bell, and a bar under the header with the question, the run and how long it waits.
4. The person chooses to decide. The web UI opens the decision, as UC-0406 describes.

## Alternative flows
- 2a. The rule names a chat channel: the web API posts a message with the question and a link that opens the decision in the web UI. The flow continues at step 3.
- 2b. The event happens in the quiet hours: the web API posts nothing to the chat channel. The notification is in the web UI. A run that still waits when the quiet hours end is posted then. The flow continues at step 3.
- 2c. The chat channel does not take the message: the notification stays in the web UI, and the web UI shows the failure to the factory operators. The flow continues at step 3.
- 3a. The person puts the bar aside: the bar goes, the run keeps waiting and stays in the inbox, and the bar comes back after one hour. The flow continues at step 3.
- 3b. The person opens the notifications: the web UI shows first what needs the person, then what happened in the last day in the runs and in the factory, such as a task that passed, a tool call that was refused, a run that completed, and a factory that is not valid. New ones are marked. The person can mark all as read. The use case ends.
- 3c. Nobody decides within the time of the rule: the web API tells the same people again, and after the second time of the rule it tells the factory operators. The flow continues at step 3.

## Postconditions
- Every person that the rules name was told once for the event.
- The run waits until a person decides in the web UI.

## Business rules
- BR-0402
- BR-0704
- BR-0705
- BR-0706

## Acceptance criteria

### Main flow
```gherkin
@AC-0703-01 @main @BR-0704
Scenario: A run that waits is shown to the person the rules name
  # Verified by: api/internal/server/notifications_test.go::TestARunThatWaitsIsShownToThePersonTheRulesName
  Given a rule that tells the approvers when a gate waits for a person
  When a run comes to wait for an approval
  Then the web UI of an approver shows a mark at the bell and a bar with the question of the gate
  When the approver chooses to decide
  Then the web UI opens the decision of that run
```

### 2a. A chat channel
```gherkin
@AC-0703-02 @alt-2a @BR-0704
Scenario: A message in a chat channel leads to the web UI and decides nothing
  # Verified by: api/internal/notify/notify_test.go::TestAMessageInTheChatChannelLeadsToTheWebUIAndDecidesNothing
  Given a rule that names a chat channel for a gate that waits
  When a run comes to wait for an approval
  Then the web API posts one message with the question and a link to the decision
  And the message holds nothing that records a decision
```

### 2b. Quiet hours
```gherkin
@AC-0703-03 @alt-2b @BR-0706
Scenario: In quiet hours nothing is posted and nothing is lost
  # Verified by: api/internal/notify/notify_test.go::TestInQuietHoursNothingIsPostedAndNothingIsLost
  Given quiet hours and a rule that names a chat channel
  When a run comes to wait for an approval in the quiet hours
  Then the web API posts no message
  And the web UI shows the notification
```

### 2c. The channel fails
```gherkin
@AC-0703-04 @alt-2c
Scenario: A channel that fails does not lose the notification
  # Verified by: api/internal/notify/notify_test.go::TestAChannelThatFailsDoesNotLoseTheNotification
  Given a rule that names a chat channel whose address does not answer
  When a run comes to wait for an approval
  Then the web UI shows the notification
  And it shows the factory operators that the channel failed
```

### 3a. Put aside
```gherkin
@AC-0703-05 @alt-3a @BR-0705
Scenario: A decision that is put aside keeps waiting
  # Verified by: api/internal/notify/notify_test.go::TestADecisionThatIsPutAsideKeepsWaiting
  Given a bar that asks for an approval
  When the person puts it aside
  Then the bar goes and the inbox still shows the run
  And the run still waits for the approval
```

### 3b. The list of notifications
```gherkin
@AC-0703-06 @alt-3b
Scenario: The list shows what needs the person before what happened
  # Verified by: web/src/notifications/Notes.test.tsx::the list shows what needs the person before what happened, and counts what is new
  Given a run that waits for the person, and a task of another run that passed
  When the person opens the notifications
  Then the web UI shows the run that waits first, and the task that passed under it
  When the person marks all as read
  Then no notification is marked as new
```

### 3c. Nobody answers
```gherkin
@AC-0703-07 @alt-3c
Scenario: A wait that nobody answers is told again and then to the operators
  # Verified by: api/internal/notify/notify_test.go::TestAWaitThatNobodyAnswersIsToldAgainAndThenToTheOperators
  Given a rule that tells again after a time and then tells the factory operators
  When a run waits for an approval longer than both times
  Then the approvers were told twice
  And the factory operators were told once
```

## Traceability
- Commands: none. A notification is a thing of the web API (ADR-0044): `factory waiting` lists at a terminal what waits. In the web UI: the bell, the address `/notifications`, and the bar under the header with `Decide` and `Later`. The web API takes the chat channel with `--chat-webhook`, the data folder with `--data`, and the address of the web UI for the links with `--url`.
- Code: `api/internal/notify` works out the notifications from the records (`Facts`, `For`), keeps what a person read and put aside (`Desk.Read`, `Desk.Aside`), and posts to the chat channel (`Desk.Tick`, `Webhook`, `Message`). `api/internal/store` is the data folder. `api/internal/server/notifications.go` has the routes `GET /notifications`, `POST /notifications/read` and `POST` and `DELETE /notifications/{id}/aside`. `web/src/notifications`: `Bell`, `Notes`, `Reminder`.
- Not as the artboards: the chat channel gets plain text with a link, not a card with buttons. The list holds what happened in the last day, without a task that passed and without a change of the packages, which no rule names. "Again the next working day" is not built: a rule has two times and no calendar. Push and email are not built (UC-0706).
- Documents: [UX specification](../../architecture/ux/README.md), artboards "Notifications: what needs you, then what happened", "A reminder arrives: a bar under the header", "The same notification as an email and in a chat channel", "Phone: notifications". ADR-0044 says why notifications are not part of the engine.
