---
id: UC-0801
title: Start a run from a ticket
primary_actor: requester
status: implemented
---
# UC-0801 Start a run from a ticket

## Goal
The requester reads a ticket in the ticket system and wants the factory to implement it, with one click on the ticket and without copying its text.

## Actors
- [requester](../actors/requester.md) (primary)
- [ticket-system](../actors/ticket-system.md)
- [forge](../actors/forge.md)
- [pipeline](../actors/pipeline.md)

## Preconditions
- The browser of the requester has the browser extension, and its settings name the ticket system, the forge and a project (UC-0803).
- The requester is signed in to the ticket system and to the forge in this browser.
- The project on the forge includes the jobs of the factory, so that a pipeline with a request produces a change (UC-0403).

## Main flow
1. The requester opens a ticket in the ticket system.
2. The extension shows a panel on the ticket: the key and the title of the ticket, the project and the branch that the run starts on, and the button that starts the implementation.
3. The requester presses the button.
4. The extension reads the ticket from the ticket system, under the session of the requester.
5. The extension writes the request from the ticket: the key and the title as the first line, then the address of the ticket, its type, its priority and its labels, then its description.
6. The extension asks the forge to start a pipeline on the branch with the request, under the session of the requester.
7. The forge starts the pipeline, which produces the change as in UC-0403.
8. The extension keeps which pipeline belongs to the ticket, and the panel shows the run as a graph (UC-0802).

## Alternative flows
- 2a. The settings name no project for the project of the ticket: the panel says so and links to the settings, and shows no button. The use case ends.
- 2b. The ticket has a run at work that the extension started: the panel shows the graph of that run and no button. The use case ends.
- 4a. The ticket system does not give the ticket, because the requester is signed out or may not read it: the panel says why, and nothing is started. The use case ends.
- 5a. The text of the ticket holds a mark that makes the forge skip a pipeline: the extension leaves the mark out of the request. The flow continues at step 6.
- 6a. The requester is not signed in to the forge: the panel says so with a link to the sign-in page, and nothing is started. The use case ends.
- 6b. The forge refuses to start the pipeline: the panel shows what the forge answered, and the button is there again. The use case ends.
- 6c. The settings name the web API as the target: the extension sends the request to the web API, which starts the run as in UC-0301. The flow continues at step 8.
- 6d. The web API refuses to start the run, because nobody is named, a run is at work or the factory is not valid: the panel shows what the web API answered, and the button is there again. The use case ends.

## Postconditions
- A pipeline of the forge, or a run of the web API, works on the request of the ticket, under the name of the requester.
- The first line of the request names the key and the title of the ticket.
- The extension knows the run of the ticket, also after the page is loaded again.

## Business rules
- BR-0801
- BR-0802
- BR-0803
- BR-0804

## Acceptance criteria

### Main flow
```gherkin
@AC-0801-01 @main @BR-0803
Scenario: A click on the ticket starts a pipeline with the ticket as the request
  # Verified by: extension/src/background/runs.test.ts::a ticket starts a pipeline, and the run is kept with its ticket
  Given settings that name the forge and the project "shop/orders"
  And the requester is signed in to the forge
  When the requester presses the button on the ticket "SHOP-12"
  Then the forge is asked once for a pipeline on the default branch of "shop/orders"
  And the request starts with the key and the title of the ticket
  And the extension keeps the pipeline with the ticket "SHOP-12"
```

### 2a. No project for the ticket
```gherkin
@AC-0801-02 @alt-2a
Scenario: A ticket with no project in the settings starts nothing
  # Verified by: extension/src/background/runs.test.ts::a ticket with no project in the settings starts nothing
  Given settings with no default project and no rule for the project "OPS"
  When a run is asked for the ticket "OPS-3"
  Then the extension says that the settings name no project for "OPS"
  And the forge is not asked
```

### 2b. A run at work
```gherkin
@AC-0801-03 @alt-2b @BR-0804
Scenario: A ticket with a run at work starts no second run
  # Verified by: extension/src/background/runs.test.ts::a ticket with a run at work starts no second run
  Given the extension started a run from the ticket "SHOP-12" and the run is at work
  When a run is asked for the ticket "SHOP-12" again
  Then the extension refuses and says that a run is at work
  And the forge is not asked for a second pipeline
```

### 4a. The ticket cannot be read
```gherkin
@AC-0801-04 @alt-4a
Scenario: A ticket that the ticket system does not give says why
  # Verified by: extension/src/jira/ticket.test.ts::a ticket that Jira does not give says why
  Given the requester is signed out of the ticket system
  When the extension reads the ticket "SHOP-12"
  Then it reports that the requester must sign in to the ticket system
```

### 5a. A mark that skips the pipeline
```gherkin
@AC-0801-05 @alt-5a
Scenario: A mark that skips the pipeline is left out of the request
  # Verified by: extension/src/jira/ticket.test.ts::a mark that skips the pipeline is removed
  Given a ticket whose description holds "[skip ci]"
  When the extension writes the request from the ticket
  Then the request does not hold "[skip ci]"
```

### 6a. Not signed in to the forge
```gherkin
@AC-0801-06 @alt-6a @BR-0802
Scenario: A requester who is signed out of the forge is told to sign in
  # Verified by: extension/src/gitlab/api.test.ts::a person who is not signed in to GitLab is told to sign in
  Given the requester is signed out of the forge
  When the extension asks the forge for a pipeline
  Then it reports that the requester must sign in, with a link to the sign-in page
  And no pipeline is started
```

### 6b. The forge refuses
```gherkin
@AC-0801-07 @alt-6b
Scenario: What the forge answers to a refused start is shown
  # Verified by: extension/src/gitlab/api.test.ts::what GitLab answers to a refused start is shown
  Given the requester may not start a pipeline in the project
  When the extension asks the forge for a pipeline
  Then it reports what the forge answered
```

### 6c. The web API as the target
```gherkin
@AC-0801-08 @alt-6c
Scenario: A ticket goes to the web API when the settings name it
  # Verified by: extension/src/background/runs.test.ts::a ticket goes to the web API when the settings name it
  Given settings that name the web API as the target
  When the requester presses the button on the ticket "SHOP-12"
  Then the web API is asked once to start a run with the request of the ticket
  And the forge is not asked
  And the extension keeps the run with the ticket "SHOP-12"
```

### 6d. The web API refuses
```gherkin
@AC-0801-09 @alt-6d
Scenario: What the web API answers to a refused start is shown
  # Verified by: extension/src/factory/api.test.ts::what the web API answers to a refused start is shown
  Given a web API that has a run at work
  When the extension asks the web API to start a run
  Then it reports the message of the web API
```

## Traceability
- Commands: the button `Start implementation` of the panel. It ends in `POST /api/v4/projects/<id>/pipeline` of GitLab with the variable `FACTORY_INTENT` or the input `intent`, or in `POST /api/v1/runs` of the web API with `request`
- Code: `extension/src/content/panel.ts`, `extension/src/content/main.ts`, `extension/src/jira/key.ts`, `extension/src/jira/ticket.ts` (`readTicket`, `requestText`), `extension/src/background/runs.ts` (`start`), `extension/src/gitlab/api.ts` (`startPipeline`), `extension/src/factory/api.ts` (`startRun`), `extension/src/settings/settings.ts` (`targetOf`)
- Documents: [Start from a ticket](../../start-from-a-ticket.md)
