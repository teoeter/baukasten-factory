---
id: UC-0303
title: Watch a run
primary_actor: requester
status: implemented
---
# UC-0303 Watch a run

## Goal
The requester wants to see while a run goes on where it is, what is left, what the agent of the working step does, and what a failed gate found. At the end the requester wants to know how the run ended and what to do next.

## Actors
- [requester](../actors/requester.md) (primary)

## Preconditions
- The output of the factory is a terminal that can show the live view: the terminal type is known and is not a dumb one, the locale is UTF-8, and the factory does not run in a CI job.
- The requester did not ask for machine-readable output.

## Main flow
1. The requester starts a run at the terminal, as UC-0301 describes.
2. The factory chooses the live view, because its output is a terminal that can show it.
3. The factory shows the factory as a tree with one row for each step, under a header with the name of the factory, the id of the run and the request.
4. While a step works, the factory shows in the row of the step what its agent does now, or which check of its gate runs.
5. When the gate of a step passes, the factory marks the row as passed with the number of its checks, and with the turns, the cost and the time of all attempts of the step.
6. The factory keeps the footer up to date with the steps that are done, the cost of the run with its cost limit, and the time.
7. When the run completes, the factory leaves the tree on the screen with a block that gives the totals of the run and the place of its record.

## Alternative flows
- 1a. The requester watches the run in the workbench: the workbench shows the steps of the run, and the detail of the selected step shows what its agent does, the newest result of its gate with all findings, and the report of its agent. The use case ends when the run ends.
- 2a. The output is not a terminal that can show the live view, for example a pipe or a CI job: the factory prints one line for each event and the result of each gate, and a summary of the run at the end. The use case ends.
- 2b. The requester asks for one line for each event: the factory prints the lines as in 2a, also at a terminal. The use case ends.
- 2c. The requester asks for the live view where the factory would not choose it, such as in a CI job with a terminal: the factory shows the live view. The flow continues at step 3.
- 2d. The requester asks for the live view without a terminal or together with machine-readable output, or asks for a mode that does not exist: the factory reports a configuration error and records no run. The use case ends.
- 2e. The requester asks for machine-readable output: the factory prints the lines of the events on the error output, and the record of the run in machine-readable form on the output when the run ends. The use case ends.
- 4a. An agent session fails, tool calls of an agent are refused, or the settings of the run deny tools that the guidance of a step needs: the factory prints a notice above the view that stays on the screen. The flow continues at step 4.
- 5a. The gate of a step fails: the factory prints above the view a digest that stays on the screen, with the verdict, the attempt and what follows, the failed checks first with one line for each finding, and how to read all findings. The flow continues at step 4.
- 5b. The gate of a step that runs a loop fails and sends the loop back: the digest says that the loop runs again, and the factory starts the rows of the loop over. The flow continues at step 4.
- 7a. The run fails at a gate: the factory prints the findings of that gate in full, then a block with the message of the run, the record of the attempt, and the advice to repair the findings and continue the run. The use case ends.
- 7b. The run fails for another reason, such as a changed protected file or a used up cost limit: the block names the reason in the row of the step and says what to do before the run is continued. The use case ends.
- 7c. The run waits for approval: the block names the gate and the approval checks that wait, and how to approve, continue or reject. The use case ends.
- 7d. The run stopped: the block says where it stopped and how to continue it. The use case ends.
- 7e. The live view stops working during the run: the factory warns, and prints the summary of the run as lines when the run ends. The use case ends.

## Postconditions
- The tree of the run and the block that says how it ended stay on the screen.
- The view changed nothing of the run: the record of the run and the exit code are the same as with lines.

## Business rules
- BR-0207

## Acceptance criteria

### Main flow
```gherkin
@AC-0303-01 @main
Scenario: The live view shows the factory as a tree with what each step does
  # Verified by: cli/internal/ui/view_test.go::TestTheViewShowsTheFactoryAsATreeWithWhatEachStepIsDoing
  Given a run whose first step passed and whose inner loop runs
  And the agent of a step of the loop works on its second attempt and runs a test command
  When the view is drawn at a width of 80 columns
  Then the header names the factory, the run and the request
  And the row of the passed step shows its checks, turns, cost and time
  And the row of the working step shows its attempt and the tool call of its agent
  And the steps that did not start are marked as such
  And the footer shows 2 of 5 steps, the cost of the run with its limit, and the time
```

### 1a. Watch in the workbench
```gherkin
@AC-0303-02 @alt-1a
Scenario: The workbench shows a run while it goes on
  # Verified by: cli/internal/tui/run_test.go::TestARunIsWatchedWhileItGoesOn
  Given the workbench has started a run whose agent is at work
  When the requester looks at the screen of the run
  Then the workbench shows the working step, what its agent writes, and 0 of 5 steps done
  And the keys of the screen include stopping the run
  When the agent finishes
  Then the workbench shows the run as completed
```

### 2a. No terminal that can show the view
```gherkin
@AC-0303-03 @alt-2a @BR-0207
Scenario: The live view is only for a terminal that can show it
  # Verified by: cli/internal/cli/progress_test.go::TestTheLiveViewIsForATerminalThatCanShowIt
  Given an output that is a pipe, a CI job, a dumb terminal, a terminal of no known type, or a locale without UTF-8
  When the factory chooses how to show the run
  Then it chooses one line for each event
```

### 2b. One line for each event
```gherkin
@AC-0303-04 @alt-2b
Scenario: The requester asks for one line for each event
  # Verified by: cli/internal/cli/progress_test.go::TestProducePrintsTheLinesWhenPlainIsAskedFor
  Given a valid factory
  When the requester starts a run and asks for one line for each event
  Then the factory prints a line when an agent starts, with its attempt
  And it prints the summary of the completed run
```

### 2c. The live view where the factory would not choose it
```gherkin
@AC-0303-05 @alt-2c
Scenario: The requester asks for the live view in a CI job with a terminal
  # Verified by: cli/internal/cli/progress_test.go::TestTheLiveViewIsForATerminalThatCanShowIt
  Given an output that is a terminal in a CI job
  When the requester asks for the live view
  Then the factory chooses the live view
```

### 2d. A mode the factory cannot give
```gherkin
@AC-0303-06 @alt-2d
Scenario: A live view without a terminal, or a mode that does not exist, is refused
  # Verified by: cli/internal/cli/progress_test.go::TestProduceRefusesAProgressModeItCannotGive
  Given an output that is not a terminal
  When the requester asks for the live view, or for a mode that does not exist
  Then the factory reports a configuration error that names the terminal, or the modes that exist
```

### 2e. Machine-readable output
```gherkin
@AC-0303-07 @alt-2e
Scenario: Machine-readable output keeps the lines of the events off the output
  # Verified by: cli/internal/cli/produce_test.go::TestProduceJSONPrintsTheRunAndKeepsProgressOffStdout
  Given a valid factory
  When the requester starts a run and asks for machine-readable output
  Then the output holds the record of the completed run in machine-readable form, with every step
  And the lines of the events go to the error output
```

### 4a. Other notices
```gherkin
@AC-0303-08 @alt-4a
Scenario: A failed session, refused tool calls and denied tools are notices
  # Verified by: cli/internal/ui/view_test.go::TestTheOtherEventsThatAPersonShouldSeeAreNotices
  Given a run in the live view
  When an agent session fails, five tool calls are refused, or the settings deny two tools that the guidance needs
  Then the factory prints a notice for each that names the step and what happened
  And a session that the requester cut off gets no notice
```

### 5a. A failed gate
```gherkin
@AC-0303-09 @alt-5a
Scenario: A failed gate is a digest with the failed check first
  # Verified by: cli/internal/ui/view_test.go::TestAFailedGateIsADigestWithTheFailedCheckFirst
  Given a gate with a failed judge of eight findings, a passed judge and three other passed checks
  When the gate fails at attempt 1 of 3
  Then the digest says that the findings go back to the agent
  And the failed judge comes right under the verdict, with its score and its findings
  And the three other passed checks are folded into one line
  And the digest says how to read all findings
```

### 5b. A loop is sent back
```gherkin
@AC-0303-10 @alt-5b
Scenario: The digest says that the loop runs again
  # Verified by: cli/internal/ui/view_test.go::TestTheDigestSaysWhatFollowsTheGate
  Given the gate of a step that runs the inner loop
  When the gate fails at pass 1 of 3
  Then the digest says that the inner loop runs again
  And when the gate fails at pass 3 of 3, the digest names that pass
  And a gate that passed gets no notice
```

### 7a. The run fails at a gate
```gherkin
@AC-0303-11 @alt-7a
Scenario: A failed run ends with the findings and the next step
  # Verified by: cli/internal/ui/view_test.go::TestAFailedRunEndsWithTheFindingsAndTheNextStep
  Given a run that failed because a gate did not pass in 3 attempts
  When the view is drawn for the last time
  Then it shows the findings of that gate in full
  And a block with the step, the message of the run and the record of the attempt
  And the advice to repair the findings and continue the run
```

### 7b. The run fails for another reason
```gherkin
@AC-0303-12 @alt-7b
Scenario: The other ways a run fails name what to do
  # Verified by: cli/internal/ui/view_test.go::TestTheOtherWaysARunFailsNameWhatToDo
  Given a run that failed because an agent changed protected files, or because its cost limit was used up
  When the view is drawn for the last time
  Then the row of the step names the reason
  And the block says to restore the files, or to raise the cost limit, before the run is continued
```

### 7c. The run waits for approval
```gherkin
@AC-0303-13 @alt-7c
Scenario: A run that waits for approval says what to do next
  # Verified by: cli/internal/ui/view_test.go::TestARunThatWaitsForApprovalSaysWhatToTypeNext
  Given a run that waits for approval at its last gate
  When the view is drawn for the last time
  Then the row of the step says that it waits for approval
  And the block names the approval check and the files it waits for
  And it says how to approve, how to continue the run and how to reject
```

### 7d. The run stopped
```gherkin
@AC-0303-14 @alt-7d
Scenario: A stopped run says how to go on
  # Verified by: cli/internal/ui/view_test.go::TestAStoppedRunSaysHowToGoOn
  Given a run that stopped after a step, as asked
  When the view is drawn for the last time
  Then the block says where the run stopped and how to continue it
  Given a run that was interrupted at a step
  When the view is drawn for the last time
  Then the row of the step and the block say that the run was interrupted at that step
```

### 7e. The live view stops working
```gherkin
@AC-0303-15 @alt-7e
Scenario: A live view that breaks does not fail the run
  # Verified by: nothing yet
  Given a run in the live view
  When the live view stops working before the run ends
  Then the factory warns that the live view stopped
  And it prints the summary of the run as lines
  And the run ends as it would without the view
```

## Traceability
- Commands: `factory produce --progress auto|live|plain`, `factory produce --json`; the environment variables `TERM`, `CI`, `LC_ALL`, `LC_CTYPE`, `LANG` and `NO_COLOR`; the workbench screen `Run`
- Code: `cli/internal/cli/progress.go`, `cli/internal/cli/produce.go`, `core/progress`, `cli/internal/ui`, `core/report/lines.go`, `cli/internal/tui/run.go`
- Documents: [Watch a run](../../run-the-factory.md#watch-a-run), [The workbench](../../run-the-factory.md#the-workbench), [Exit codes and flags](../../run-the-factory.md#exit-codes-and-flags)
