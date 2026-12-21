---
id: BR-0803
title: A ticket is sent only when the person presses the button
---
# BR-0803 A ticket is sent only when the person presses the button

## Statement
The browser extension starts a run from a ticket only when the person presses the button on that ticket.

## Rationale
A run costs the calls of the models and up to two hours of a runner. To open a ticket must start nothing.

## Enforced by
- `extension/src/content/main.ts`: opening a ticket asks only for the state of a run that exists.
- `extension/src/content/panel.ts`: the request to start is sent by the click on the button, and by nothing else.
- `extension/src/content/panel.test.ts`, the tests "a ticket shows the button Start implementation" and "the button sends the ticket once"

## Applies to
- UC-0801
