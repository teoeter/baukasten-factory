---
id: UC-0502
title: Evaluate the judges of a factory
primary_actor: factory-operator
status: implemented
---
# UC-0502 Evaluate the judges of a factory

## Goal
The factory operator wants to know that each judge of the factory tells good work from bad work: it passes a sample that is known to be good and fails a sample that is known to be bad. The operator runs this evaluation before and after a change to a rubric, an instruction or a model, because the verdict of a judge is not deterministic.

## Actors
- [factory-operator](../actors/factory-operator.md) (primary)
- [judge-model](../actors/judge-model.md)
- [package-manager](../actors/package-manager.md)
- [version-control](../actors/version-control.md)

## Preconditions
- The evaluation is a test program of the repository that the factory operator starts, and that runs the factory.
- The machine has the package manager, the command line of the judge model, the version control and the Go toolchain.
- The judge model can be reached with the account of the factory operator.
- Each sample names a judge, the step whose gate runs it, the files of the sample, an optional request, and whether the judge must pass it.

## Main flow
1. The factory operator starts the evaluation of the judges.
2. The evaluation builds the engine from the repository and keeps it with the results of this session.
3. The evaluation makes a workspace for each sample that installs the packages of the repository, without the package that asks a person for an approval.
4. The version control commits the empty workspace, so that every file copied in after it counts as the change.
5. The evaluation copies the sample specifications of the repository and the files of the sample into the workspace.
6. The factory runs the gate of the step of the sample, with the request of the sample when it has one, and gives the result of the gate as data.
7. The judge model scores the files of the sample against the rubric of the judge, and the factory passes the judge when the score reaches its threshold.
8. The evaluation finds the judge of the sample in the result of the gate and records its score, its threshold, the number of its findings and the model that judged.
9. The evaluation passes the sample, because the judge passed the good sample or failed the bad one.

## Alternative flows
- 2a. A program that the evaluation needs is missing from the machine: the evaluation fails before any sample runs. The use case ends.
- 6a. The gate gives no result, or its result has no check of the judge of the sample: the evaluation fails the sample. The use case ends for this sample.
- 7a. A validator of the gate did not pass the sample: the evaluation fails the sample and asks for the sample to be repaired. The use case ends for this sample.
- 7b. The judge gave no score: the factory reports the judge with the status error, and the evaluation fails the sample. The use case ends for this sample.
- 9a. The judge failed the good sample or passed the bad one: the evaluation fails the sample, says why the sample must pass or fail, and lists the findings of the judge. The use case ends for this sample.

## Postconditions
- Every judge under evaluation passed its good sample and failed its bad sample.
- The workspace of each sample stays with the results of this session, so that a person can look at it.

## Business rules
- BR-0104
- BR-0108

## Acceptance criteria

### Main flow
```gherkin
@AC-0502-01 @main @BR-0108
Scenario: The judge of the code passes the good sample and fails the bad one
  # Verified by: evals/eval_test.go::TestJudges
  Given a good sample whose code does every flow and whose tests check the outcomes
  And a bad sample that lets a customer cancel an order that was dispatched, with tests that check nothing
  And every validator of the gate of "outer/review" passes both samples
  When the factory operator starts the evaluation of the judges
  Then the judge "code-review/code-quality" passes the good sample
  And it fails the bad sample
  And the evaluation passes
```

### 2a. A program is missing
```gherkin
@AC-0502-02 @alt-2a
Scenario: The evaluation stops when a program it needs is missing
  # Verified by: nothing yet
  Given the machine has no command line of the judge model
  When the factory operator starts the evaluation of the judges
  Then the evaluation fails before any sample runs
  And it names the program that is missing
```

### 6a. No result or no such judge
```gherkin
@AC-0502-03 @alt-6a
Scenario: A sample fails when the gate has no check of its judge
  # Verified by: nothing yet
  Given a sample names a judge that the gate of its step does not run
  When the factory operator starts the evaluation of the judges
  Then the evaluation fails the sample
  And it says that the gate has no such check
```

### 7a. A validator did not pass the sample
```gherkin
@AC-0502-04 @alt-7a
Scenario: A sample that a validator did not pass is reported as a sample to repair
  # Verified by: nothing yet
  Given a validator of the gate of "outer/review" did not pass the sample
  When the factory operator starts the evaluation of the judges
  Then the evaluation fails the sample and asks for the sample to be repaired
```

### 7b. The judge gave no score
```gherkin
@AC-0502-05 @alt-7b @BR-0104
Scenario: A judge that gives no score fails its sample
  # Verified by: nothing yet
  Given the judge model gives no verdict for the sample
  When the factory operator starts the evaluation of the judges
  Then the factory reports the judge with the status error
  And the evaluation fails the sample
```

### 9a. The judge gave the wrong verdict
```gherkin
@AC-0502-06 @alt-9a @BR-0108
Scenario: A judge that passes the bad sample fails the evaluation
  # Verified by: nothing yet
  Given the score of the judge for the bad sample reaches its threshold
  When the factory operator starts the evaluation of the judges
  Then the evaluation fails the sample
  And it says why the sample must fail
  And it lists the findings of the judge
```

## Traceability
- Commands: `go test -tags eval ./evals -run TestJudges -v`, `factory gate --loop <loop> --step <step> --json --judge-timeout 5m --request-file <file>`
- Code: `evals/eval_test.go` (`TestJudges`, `workspace`, `commit`), `evals/doc.go`, `evals/testdata/judges`, `internal/check/judge.go`
- Documents: [Run the evals](../../run-the-factory.md#run-the-evals)
