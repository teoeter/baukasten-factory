---
id: UC-0704
title: Set who is told, and how
primary_actor: factory-operator
status: implemented
---
# UC-0704 Set who is told, and how

## Goal
The factory operator wants to decide for each kind of event who is told, by which channel, and what happens when nobody answers.

## Actors
- [factory-operator](../actors/factory-operator.md) (primary)
- [chat-channel](../actors/chat-channel.md)

## Preconditions
- The person has opened the web UI, as UC-0701 describes.

## Main flow
1. The operator opens the rules of the notifications.
2. The web UI shows one rule for each event: a gate waits for a person, a run failed its gate after the last attempt, a run stopped at its cost limit, a protected file was changed, a run reached a share of its cost limit, a gate failed and sent findings back, a tool call was refused, a run completed, and the factory or a contract is not valid. Each rule names who is told, by which channels, and what happens when nobody answers. The web UI also shows the people of each group, as the rules file lists them (ADR-0051).
3. The operator turns the chat channel of a rule on or off, and saves.
4. The factory writes the rules to the rules file of the workspace, `notifications.json`, and commits that file alone, with the operator as author (ADR-0053, BR-0217).

## Alternative flows
- 3a. The operator gives the address of a chat channel and asks for a test: the web API posts a test message and the web UI says whether the channel took it. The flow continues at step 3.
- 3b. The operator sets the quiet hours: the web UI says that no push and no chat message is sent in that time, and that nothing is lost. The flow continues at step 3.
- 3c. The operator tries to turn off the web UI as a channel: the web UI does not offer it, because every notification is kept there. The flow continues at step 3.
- 3d. The operator wants to change who is in a group, or the times of a rule: the operator edits the rules file and saves it with `factory save notifications.json`, or commits it by hand. The web UI shows what the file says. The use case ends.
- 4a. A rule names a channel that has no address: the web UI says which, and the web API writes nothing. The flow continues at step 3.

## Postconditions
- The rules file of the workspace holds the rules, under version control.
- The next event is told as the rules say.

## Business rules
- BR-0217
- BR-0704
- BR-0706

## Acceptance criteria

### Main flow
```gherkin
@AC-0704-01 @main
Scenario: A changed rule is written to the workspace and holds for the next event
  # Verified by: api/internal/notify/notify_test.go::TestAChangedRuleIsWrittenToTheWorkspaceAndHoldsForTheNextEvent
  Given the rules of the notifications
  When the operator turns on the chat channel for a run that completed, and saves
  Then the rules file of the workspace holds that rule
  When a run completes
  Then the chat channel gets a message
```

### 3a. A chat channel and a test
```gherkin
@AC-0704-02 @alt-3a
Scenario: A test message shows whether the channel works
  # Verified by: api/internal/notify/notify_test.go::TestATestMessageShowsWhetherTheChannelWorks
  Given the address of a chat channel that takes messages
  When the operator asks for a test
  Then the channel gets one test message
  And the web UI says that the channel took it
```

### 3b. Quiet hours
```gherkin
@AC-0704-03 @alt-3b @BR-0706
Scenario: Quiet hours are part of the rules
  # Verified by: api/internal/server/notifications_test.go::TestTheRulesAreSavedToTheRulesFileAndCommittedAlone
  Given the rules of the notifications
  When the operator sets the quiet hours and saves
  Then the rules file of the workspace holds the quiet hours
```

### 3c. The web UI as a channel
```gherkin
@AC-0704-04 @alt-3c @BR-0706
Scenario: The web UI cannot be turned off as a channel
  # Verified by: web/src/notifications/RulesSheet.test.tsx::the web UI is on for every rule and cannot be turned off, and push and email are not built yet
  Given the rules of the notifications
  When the operator looks at the channels of a rule
  Then the web UI is on for every rule and cannot be turned off
```

### 4a. A rule that is not valid
```gherkin
@AC-0704-05 @alt-4a
Scenario: A rule that is not valid is not written
  # Verified by: api/internal/server/notifications_test.go::TestARuleCannotUseAChatChannelThatHasNoAddress
  Given no address for a chat channel
  When the operator turns on the chat channel for a rule and saves
  Then the web UI says that the chat channel has no address
  And the rules file does not change
```

### 3d. At a terminal
```gherkin
@AC-0704-06 @alt-3d @BR-0217
Scenario: A command saves a settings file and commits it alone
  # Verified by: cli/internal/cli/save_test.go::TestSaveCommitsASettingsFileAloneAsThePersonEditedIt
  Given a rules file that the operator wrote
  When the operator saves it with the command
  Then the workspace holds the file
  And one commit holds that file alone, with the operator as author
```

## Traceability
- Commands: `factory save notifications.json [--by <name>]` commits the rules file alone, as a person edited it. In the web UI: the address `/notifications/rules`, `Save the rules` and `Send a test to the chat channel`. The field `Warn the requester at, %` of the budget saves the share of the cost limit to warn at.
- Code: `api/internal/notify/rules.go` (`Default`, `Parse`, `Text`, `Tells`, `QuietAt`), `api/internal/notify/desk.go` (`Rules`, `SetRules`, `Test`). `core/ops/save.go` (`SaveFile`) writes the file and commits it, `cli/internal/cli/save.go` is the command. `api/internal/server/notifications.go` has the routes `GET` and `PUT /notification-rules` and `POST /notification-rules/test`. `web/src/notifications/RulesSheet.tsx`, `web/src/costs/BudgetForm.tsx`.
- Not as the artboard: the sheet has a button `Save the rules`. The web UI changes the chat channel of a rule, the quiet hours and the share to warn at. It shows the people of a group and the times of a rule, which are set in the file. The columns `Push` and `Email` are drawn and disabled, and `Send a test` goes to the chat channel alone.
- Documents: [UX specification](../../architecture/ux/README.md), artboards "Sheet: notification rules". ADR-0044 says where the rules are kept. ADR-0048 says who commits a file that the factory wrote for a person.
