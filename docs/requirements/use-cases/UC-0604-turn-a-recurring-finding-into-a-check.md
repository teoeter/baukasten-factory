---
id: UC-0604
title: Turn a finding that keeps coming back into a check
primary_actor: package-author
status: implemented
---
# UC-0604 Turn a finding that keeps coming back into a check

## Goal
The package author wants an agent to stop making the same mistake in run after run. A finding that keeps coming back shows that something is missing: a line of guidance, a check, or a program that does the work. The author adds what is missing to the package that owns the subject, and then sees the finding come back less often.

## Actors
- [package-author](../actors/package-author.md) (primary)
- [package-manager](../actors/package-manager.md)
- [coding-agent](../actors/coding-agent.md)

## Preconditions
- The workspace holds the records of earlier runs.
- The package author owns a package that is installed in the workspace.

## Main flow
1. The package author asks the factory to sum up the runs of the workspace, as in UC-0501.
2. The factory lists the findings that came back most often, each as its check and its rule or criterion, with the first pass of each step and the runs that were escalated to a person.
3. The package author finds the step whose agent could have known better, and sees that code can check the rule of the finding.
4. The package author writes a validator for the rule into the package that owns the subject, with a message that tells the next agent what is wrong and what to do, as in UC-0602.
5. The package author attaches the validator to the gate of that step, whose agent can repair what the validator finds.
6. The package manager installs the package again, and the factory shows the new check at the gate of the step in its plan.
7. In the next runs, the gate of the step fails when the finding comes back, and sends the findings back to the coding agent of the step, which repairs its work.
8. The package author sums up the runs again, and sees the finding less often and the first pass of the step not lower.

## Alternative flows
- 3a. The finding is a fact about the codebase that the agent could not know: the package author adds one line to the instruction of the step that does the work, as in UC-0601. The flow continues at step 6.
- 3b. The rule needs judgment: the package author adds a criterion to an existing rubric or adds a judge, as in UC-0602, and proves with a good and a bad sample that the judge tells them apart, as in UC-0502. The flow continues at step 6.
- 3c. The work is the same every time: the package author adds an action to the step, as in UC-0603. The flow continues at step 6.
- 5a. The package author attaches the validator to the gate of a step where no coding agent works: a failure of that gate ends the run without a retry, because no agent can repair it. The use case ends.

## Postconditions
- The package holds an instruction, a check or an action for the finding, at the step whose work can repair it.
- The summary of the later runs shows the finding less often.

## Business rules
- BR-0201
- BR-0203

## Acceptance criteria

### Main flow
```gherkin
@AC-0604-01 @main
Scenario: The summary of the runs names the findings that keep coming back and the first pass of each step
  # Verified by: internal/stats/stats_test.go::TestTheTextNamesEscalationsFirstPassAndFindings
  Given the records of three runs, one of which failed at a gate after its last attempt
  And the validator "demo/format" reported a finding of the rule "gofmt"
  When the package author asks the factory to sum up the runs
  Then the summary says "escalated to a person: 1 of 3 run(s)"
  And it shows the first pass of each step
  And under the most frequent findings it lists "demo/format" with the rule "gofmt"
```

### 3a. A fact the agent could not know
```gherkin
@AC-0604-02 @alt-3a
Scenario: A finding about a fact of the codebase becomes a line of the instruction of its step
  # Verified by: nothing yet
  Given a finding comes back because the agent could not know a fact of the codebase
  When the package author adds one line about the fact to the instruction of the step
  And the package manager installs the package again
  Then the brief of the step holds the new line
```

### 3b. A rule that needs judgment
```gherkin
@AC-0604-03 @alt-3b
Scenario: A finding that needs judgment becomes a criterion of a judge with a good and a bad sample
  # Verified by: nothing yet
  Given a finding comes back that code cannot check
  When the package author adds a criterion to the rubric of a judge
  And adds a good sample and a bad sample of that criterion to the evaluation of the judges
  Then the evaluation passes when the judge passes the good sample and fails the bad one
```

### 3c. Work that is the same every time
```gherkin
@AC-0604-04 @alt-3c
Scenario: A finding about work that is the same every time becomes an action
  # Verified by: nothing yet
  Given a finding comes back about work that is the same every time
  When the package author adds an action for this work to the step
  Then the action does the work after the agent of the step and before its gate
```

### 5a. A check at a step without an agent
```gherkin
@AC-0604-05 @alt-5a @BR-0203
Scenario: A new check at a step without an agent ends the run when it fails
  # Verified by: internal/runner/runner_test.go::TestAFailedGateAtAStepWithoutWorkFailsAtOnce
  Given a blocking check is attached to the gate of a step where no coding agent works
  When the check fails in a run
  Then the run fails and says that no agent can repair the result
  And no agent gets the findings
```

## Traceability
- Commands: `factory stats`, `factory status <run> --findings`, `apm install`, `factory validate`, `factory plan`, `go test -tags eval ./evals -run 'TestJudges/<name>' -v`
- Code: `internal/stats/stats.go` (`Summarise`, `Text`), `internal/runner/runner.go` (`step`), `packages/factory-authoring/.apm/skills/factory-package-authoring/SKILL.md`, `.claude/skills/factory-package-authoring/SKILL.md`
- Documents: [Sum up the runs of a workspace](../../run-the-factory.md#sum-up-the-runs-of-a-workspace), [Write your own package](../../../README.md#write-your-own-package)
