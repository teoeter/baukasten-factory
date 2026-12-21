---
id: UC-0310
title: Stop a run after its current step
primary_actor: requester
status: implemented
---
# UC-0310 Stop a run after its current step

## Goal
The requester wants to stop a run that is at work without losing the work of the session that runs. UC-0304 covers a stop that is named before the run starts, and an interrupt.

## Actors
- [requester](../actors/requester.md) (primary)
- [coding-agent](../actors/coding-agent.md)

## Preconditions
- The person has opened the web UI, as UC-0701 describes.
- A run is at work at a step.

## Main flow
1. The requester asks to stop the run.
2. The web UI says what each way to stop does: after the step the agent finishes and the gate runs, and the web UI names the step at which the run continues later.
3. The requester chooses to stop after the step and confirms.
4. The factory records the request with the name of the requester.
5. The step passes its gate, and the factory records the run as stopped after that step.
6. Later, the requester continues the run, as UC-0304 describes.

## Alternative flows
- 3a. The requester chooses to stop now: the factory ends the session or the gate that runs at once, starts no retry and records the run as stopped at that step, with the name of the requester. The cost of the session is spent, and a run that continues starts that step with its work again. The use case ends.
- 3b. The requester keeps the run running: the factory records nothing. The use case ends.
- 5a. The step still fails its gate after its last attempt: the run fails, and the request to stop has no effect. The use case ends.

## Postconditions
- The record of the run says stopped after the step, and names the requester.
- The work of the step is kept: a run that continues does not do it again.

## Business rules
- BR-0202
- BR-0206
- BR-0212
- BR-0213
- BR-0701

## Acceptance criteria

### Main flow
```gherkin
@AC-0310-01 @main @BR-0212 @BR-0213
Scenario: A run stops when its current step has passed its gate
  # Verified by: api/internal/server/control_test.go::TestARunIsStartedStoppedAfterItsStepAndContinuedEachUnderAName
  Given a run whose agent session is at work at a step
  When the requester asks to stop the run after the step
  Then the session goes on to its end and the gate of the step runs
  And the factory records the run as stopped after that step, with the name of the requester
  When the requester continues the run
  Then no second session starts at that step
```

### 3a. Stop now
```gherkin
@AC-0310-02 @alt-3a @BR-0213
Scenario: A stop now ends the session at once
  # Verified by: api/internal/server/control_test.go::TestAStopNowEndsTheSessionAtOnce
  Given a run whose agent session is at work
  When the requester stops the run now
  Then the session ends and no further session starts
  And the record says that the run stopped at that step and names the requester
```

### 3b. Keep it running
```gherkin
@AC-0310-03 @alt-3b
Scenario: A stop that is not confirmed changes nothing
  # Verified by: web/src/live/StopSheet.test.tsx::a person who keeps the run running sends nothing
  Given a run that is at work
  When the requester asks to stop it and then keeps it running
  Then the record of the run holds no request to stop
```

### 5a. The step fails
```gherkin
@AC-0310-04 @alt-5a @BR-0202
Scenario: A run that fails before it could stop is recorded as failed
  # Verified by: core/runner/stop_test.go::TestARunThatFailsBeforeItCouldStopIsRecordedAsFailed
  Given a run that was asked to stop after its current step
  When that step fails its gate in every attempt
  Then the factory records the run as failed
```

## Traceability
- Commands: `factory stop [run-id]`, `factory stop --now`, `--by <name>`, then `factory produce --resume <run-id>`. In the web UI: the two buttons of a step at work, the address `/runs/<id>/stop`, and `Continue the run` in the panel of a stopped run.
- Code: `core/journal/stop.go`, `core/ops/control.go` (`Stop`), `core/runner/runner.go` (`watch`, `stopAfter`, `halt`), `cli/internal/cli/control.go`, `api/internal/runs`, `web/src/live/StopSheet.tsx`.
- Documents: [UX specification](../../architecture/ux/README.md), artboards "Stop a run: after the step, or now", "Live: the factory as one map". ADR-0039 says how the request reaches a run.
