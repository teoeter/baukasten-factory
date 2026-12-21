---
id: UC-0307
title: Take over a run that failed its gate
primary_actor: requester
status: implemented
---
# UC-0307 Take over a run that failed its gate

## Goal
The requester wants to see why a step still failed its gate after the last attempt, and to decide how the run goes on: with a repair by hand, with new attempts of the agent, or not at all.

## Actors
- [requester](../actors/requester.md) (primary)
- [coding-agent](../actors/coding-agent.md)
- [judge-model](../actors/judge-model.md)

## Preconditions
- The person has opened the web UI, as UC-0701 describes.
- A run failed because a step did not pass its gate in its attempts.

## Main flow
1. The inbox shows the run, as UC-0406 describes.
2. The requester opens the run. The web UI shows the checks that still fail, and for each attempt the score of a failing judge against its threshold, the number of findings and the cost.
3. The web UI shows the findings of the last attempt, each with the place it names and the attempts it came up in.
4. The requester repairs the files by hand and asks the factory to continue the run at the gate.
5. The factory runs the gate of the failed step without a new agent session, as UC-0304 describes.
6. The gate passes, and the run goes on to the next step.

## Alternative flows
- 3a. The requester asks for the findings that came up in every attempt, or for those that are new in the last attempt: the web UI shows only those. The flow continues at step 4.
- 4a. The requester asks for new attempts instead: the factory starts the agent of the step again with the findings of the last gate and a new count of attempts, and runs no check first. The flow continues at step 6 when the gate passes.
- 4b. The requester leaves the run failed: the factory records that with the name of the requester, starts nothing, and the run no longer waits in the inbox. The use case ends.
- 5a. The gate fails again: the findings go back to the work of the step with a new count of attempts, as UC-0304 describes. When the last attempt fails, the run waits in the inbox again. The use case ends.

## Postconditions
- The record of the run names the requester and what the requester chose.
- The run went on, or it is recorded as left failed.

## Business rules
- BR-0201
- BR-0202
- BR-0206
- BR-0213
- BR-0216
- BR-0701

## Acceptance criteria

### Main flow
```gherkin
@AC-0307-01 @main @BR-0206 @BR-0213
Scenario: A repair by hand lets a failed run go on at its gate
  # Verified by: api/internal/server/decide_test.go::TestARepairByHandLetsAFailedRunGoOnAtItsGate
  Given a run that failed because a judge at a step scored below its threshold in three attempts
  And the web UI shows the score of each attempt and the findings of the last one
  When the requester repairs the files and continues the run at the gate
  Then the gate of the step passes without a new agent session
  And the record of the run names the requester as the person who continued it
```

### 3a. Findings that came back
```gherkin
@AC-0307-02 @alt-3a
Scenario: The findings can be narrowed to those that came back every time
  # Verified by: web/src/inbox/FindingsSheet.test.tsx::the findings can be narrowed to those that came back every time, and to the new ones
  Given a step that failed in three attempts, with findings that came up in all three and findings that came up once
  When the requester asks for the findings that came back every time
  Then the web UI shows only the findings that came up in all three attempts
```

### 4a. New attempts
```gherkin
@AC-0307-03 @alt-4a @BR-0201 @BR-0202
Scenario: New attempts start the agent with the findings of the last gate
  # Verified by: api/internal/server/decide_test.go::TestNewAttemptsStartTheAgentWithTheFindingsOfTheLastGate
  Given a run that failed at a step after its last attempt
  When the requester asks for new attempts
  Then the factory starts a session of the agent of that step as attempt 1
  And the brief of the session holds the findings of the last gate
```

### 4b. Leave it failed
```gherkin
@AC-0307-04 @alt-4b @BR-0213 @BR-0216
Scenario: A run that is left failed waits for nobody
  # Verified by: api/internal/server/decide_test.go::TestARunThatIsLeftFailedWaitsForNobody
  Given a run that failed at a step after its last attempt
  When the requester leaves the run failed
  Then the record of the run names the requester and says that the run was left failed
  And the inbox no longer shows the run
```

### 5a. The gate fails again
```gherkin
@AC-0307-05 @alt-5a @BR-0201
Scenario: A repair that does not pass sends the findings back to the work
  # Verified by: api/internal/server/decide_test.go::TestARepairThatDoesNotPassSendsTheFindingsBackToTheWork
  Given a run that failed at a step, and a repair by hand that does not satisfy the gate
  When the requester continues the run at the gate
  Then the gate fails
  And the factory starts a session of the agent of that step with the findings
```

## Traceability
- Commands: `factory waiting` lists the run, `factory produce --resume <run-id>` continues it at its gate, `factory produce --resume <run-id> --work` gives the agent new attempts, `factory leave [run-id] [--by <name>]` leaves it failed. In the web UI: the address `/inbox/<id>` with the three ways on, and `/inbox/<id>/findings` for the findings, attempt by attempt.
- Code: `core/runner/runner.go` (`Options.Work`, `FailedGate`), `core/ops/waiting.go` (`WaitOf`, `Leave`, `FailedGate`), `cli/internal/cli/decide.go`. `api/internal/view/decision.go` (`Findings`) builds the attempts and the findings, `api/internal/runs` continues and leaves the run, `api/internal/server/decide.go` has the routes `GET /runs/{id}/findings`, `POST /runs/{id}/continue` and `POST /runs/{id}/leave`. `web/src/inbox`: `EscalationPanel`, `FindingsSheet`.
- Not as the artboard: the web UI names no cost of a new attempt, because the factory knows the limit of a session and not what an attempt will cost. A finding counts as the same in two attempts when its check, its file, its rule, its criterion and its text are the same.
- Documents: [UX specification](../../architecture/ux/README.md), artboards "Inbox: a run that failed its gate", "Escalation: the findings, attempt by attempt". ADR-0040 says how a failed run continues.
