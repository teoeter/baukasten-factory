---
id: UC-0706
title: Be told by email and on a phone
primary_actor: approver
status: planned
---
# UC-0706 Be told by email and on a phone

## Goal
A person who is not at the web UI wants to learn by email, or on the lock screen of a phone, that a run waits for them.

## Actors
- [approver](../actors/approver.md) (primary)
- [requester](../actors/requester.md)
- [factory-operator](../actors/factory-operator.md)
- [sign-in-proxy](../actors/sign-in-proxy.md)

## Preconditions
- The rules of UC-0704 name email or push for an event.
- The operator gave the web API what it needs to send email and push.

## Main flow
1. An event happens whose rule names email.
2. The web API sends an email to each person of the rule: the question, the run, the gate, what an approval covers, the checks that passed, the cost, and a link to the decision.
3. The person opens the link.
4. The sign-in proxy signs the person in, and the web UI opens the decision, as UC-0406 describes.

## Alternative flows
- 2a. The rule names push: the phone of the person shows the question on its lock screen, with a way to decide and a way to put it aside. To decide opens the web UI after the person unlocked the phone and is signed in. The flow continues at step 4.
- 2b. The event happens in the quiet hours: the web API sends no push. The email is sent, and the notification is in the web UI. The flow continues at step 3.
- 3a. The person replies to the email: nothing is recorded, as the email itself says. The use case ends.

## Postconditions
- The person was told outside the web UI.
- A decision was recorded only by a signed-in person in the web UI.

## Business rules
- BR-0402
- BR-0704
- BR-0706

## Acceptance criteria

### Main flow
```gherkin
@AC-0706-01 @main @BR-0704
Scenario: An email about a gate that waits leads to the decision
  # Verified by: nothing yet
  Given a rule that names email for a gate that waits for a person
  When a run comes to wait for an approval
  Then each approver gets one email with the question, the run, the gate and a link
  When an approver opens the link and is signed in
  Then the web UI opens the decision of that run
```

### 2a. Push to a phone
```gherkin
@AC-0706-02 @alt-2a @BR-0704
Scenario: A push opens the web UI and decides nothing
  # Verified by: nothing yet
  Given a rule that names push for a gate that waits, and a phone of the approver
  When a run comes to wait for an approval
  Then the phone shows the question
  And choosing to decide opens the decision in the web UI and records nothing by itself
```

### 2b. Quiet hours
```gherkin
@AC-0706-03 @alt-2b @BR-0706
Scenario: In quiet hours no push is sent
  # Verified by: nothing yet
  Given quiet hours and a rule that names push and email
  When a run comes to wait for an approval in the quiet hours
  Then no push is sent
  And the email is sent
```

### 3a. A reply to the email
```gherkin
@AC-0706-04 @alt-3a @BR-0704
Scenario: A reply to the email records nothing
  # Verified by: nothing yet
  Given an email about a gate that waits
  When the person replies to it with the word approve
  Then the record of decisions holds no new decision
  And the run keeps waiting
```

## Traceability
- Commands: none yet. The use case is planned.
- Code: none yet.
- Documents: [UX specification](../../architecture/ux/README.md), artboards "The same notification as an email and in a chat channel", "Phone: the notification on the lock screen". ADR-0044 says that these channels come last.
