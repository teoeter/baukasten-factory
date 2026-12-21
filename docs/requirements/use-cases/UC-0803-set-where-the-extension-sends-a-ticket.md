---
id: UC-0803
title: Set where the extension sends a ticket
primary_actor: requester
status: implemented
---
# UC-0803 Set where the extension sends a ticket

## Goal
The requester tells the extension where the ticket system, the forge and the web API are, and which project of the forge implements the tickets of which project of the ticket system. The extension then works on these addresses and on no others.

## Actors
- [requester](../actors/requester.md) (primary)
- [ticket-system](../actors/ticket-system.md)
- [forge](../actors/forge.md)

## Preconditions
- The browser of the requester has the browser extension.

## Main flow
1. The requester opens the settings of the extension.
2. The requester gives the address of the ticket system, the target of a ticket, the address of the forge with the default project and its branch, a project of the forge for each project of the ticket system that needs another, and the address of the web API.
3. The requester saves the settings.
4. The browser asks the requester to allow the extension each address.
5. The requester allows them.
6. The extension keeps the settings, and from then on shows its panel on the tickets of that ticket system.

## Alternative flows
- 3a. An address that the target needs is missing or is no address: the extension says which, and saves nothing. The flow continues at step 2.
- 5a. The requester does not allow an address: the extension saves nothing and says that it cannot work without the access. The flow continues at step 2.
- 6a. The requester asks the extension to test an address: the extension says whether the requester is signed in there. The use case ends.

## Postconditions
- The settings are kept in this browser, and they hold no secret.
- The extension has access to the addresses of the settings and to no other site.

## Business rules
- BR-0801
- BR-0802

## Acceptance criteria

### Main flow
```gherkin
@AC-0803-01 @main @BR-0801
Scenario: The settings are saved when the requester allowed every address
  # Verified by: extension/src/options/options.test.ts::the settings are saved when the person allowed every address
  Given the settings page with the address of the ticket system, of the forge and a default project
  When the requester saves and allows the addresses
  Then the browser was asked for the two addresses and no others
  And the settings are kept
```

### 3a. An address is missing
```gherkin
@AC-0803-02 @alt-3a
Scenario: Settings without an address say what is missing
  # Verified by: extension/src/settings/settings.test.ts::settings without an address say what is missing
  Given settings with the forge as the target and no address of the forge
  When the extension checks the settings
  Then it says that the address of the forge is missing
```

### 5a. The requester does not allow an address
```gherkin
@AC-0803-03 @alt-5a @BR-0801
Scenario: Nothing is saved when the requester does not allow an address
  # Verified by: extension/src/options/options.test.ts::nothing is saved when the person does not allow an address
  Given the settings page with valid settings
  When the requester saves and does not allow the addresses
  Then nothing is kept
  And the page says that the extension cannot work without the access
```

### 6a. Test an address
```gherkin
@AC-0803-04 @alt-6a
Scenario: A test of an address says whether the requester is signed in
  # Verified by: extension/src/background/runs.test.ts::a test of an address says whether the person is signed in
  Given the requester is signed in to the forge as "ana"
  When the requester tests the address of the forge
  Then the extension says that "ana" is signed in
```

## Traceability
- Commands: the settings page of the extension, which the icon of the extension opens
- Code: `extension/src/options/options.ts`, `extension/src/settings/settings.ts` (`check`, `origins`), `extension/src/settings/store.ts`, `extension/src/background/access.ts`, `extension/src/background/runs.ts` (`test`)
- Documents: [Set up the extension](../../start-from-a-ticket.md#2-set-up-the-extension)
