---
id: UC-nnnn
title: <verb and object, as the actor would say it>
primary_actor: <actor id>
status: <implemented | partial | planned>
---
# UC-nnnn <title>

## Goal
<One or two sentences: what the primary actor wants, and why.>

## Actors
- [<actor id>](../actors/<actor id>.md) (primary)
- [<actor id>](../actors/<actor id>.md)

## Preconditions
- <A state that is true before the first step.>

## Main flow
1. <One actor does one thing, or the factory responds. One sentence.>

## Alternative flows
- 2a. <What is different at step 2>: <what happens, and where the flow continues or that the use case ends>.

## Postconditions
- <A state that is true after the last step of the main flow.>

## Business rules
- BR-nnnn

## Acceptance criteria

### Main flow
```gherkin
@AC-nnnn-01 @main
Scenario: <the main flow in one line>
  # Verified by: <path from the repository root>::<TestName>
  Given <the preconditions>
  When <what the actor does>
  Then <the outcome the flow and the postconditions name>
```

### 2a. <the alternative flow in a few words>
```gherkin
@AC-nnnn-02 @alt-2a @BR-nnnn
Scenario: <the alternative flow in one line>
  # Verified by: nothing yet
  Given <...>
  When <...>
  Then <...>
```

## Traceability
- Commands: `<factory command and flags>`
- Code: `<internal/package>`
- Documents: <link to the section of a guide>
