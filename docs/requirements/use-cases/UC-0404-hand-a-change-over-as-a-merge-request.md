---
id: UC-0404
title: Hand a change over as a merge request
primary_actor: pipeline
status: implemented
---
# UC-0404 Hand a change over as a merge request

## Goal
The pipeline checks the branch of a run again on a clean machine and opens a merge request for it, so that a person reviews the change where the project decides who may approve and merge.

## Actors
- [pipeline](../actors/pipeline.md) (primary)
- [forge](../actors/forge.md)
- [reviewer](../actors/reviewer.md)
- [requester](../actors/requester.md)

## Preconditions
- The repository on the forge includes the jobs of the factory, and the forge runs a pipeline for each branch that is pushed.
- A branch of a run, with the release commit of the run, is pushed to the forge: by the pipeline, as in UC-0403, or by the requester from their machine.
- The pipeline can call the forge for merge requests, with the credentials that its environment gives or with a push token.

## Main flow
1. The forge starts a pipeline for the branch of the run.
2. The pipeline installs the package manager and the engine from the sources that the inputs name, unless the machine has them, installs the packages on a clean machine, and validates the factory.
3. The pipeline finds the base, the commit where the branch left the default branch, and the commit of the run, the newest commit since the base whose message names a run.
4. The pipeline takes the request from the file that the commit of the run names.
5. The pipeline has the factory run the validators of every gate in the order of the factory, for the change since the base and with that request, as in UC-0104.
6. The factory reports that every gate passed.
7. The pipeline asks the forge for an open merge request of the branch, and the forge has none.
8. The pipeline opens a merge request from the branch to the default branch, with the subject of the commit of the run as its title, the body of that commit as its description, and the branch removed after the merge.

## Alternative flows
- 3a. A person pushed commits on top of the commit of the run: the pipeline still takes the commit of the run, so the request and the text of the merge request stay those of the run, and the validators check the whole branch. The flow continues at step 4.
- 3b. No commit since the base names a run: the pipeline takes the newest commit of the branch as the commit of the run. The flow continues at step 4.
- 4a. The commit of the run names no file of the request, or the file is not in the workspace: the pipeline takes the message of the commit of the run as the request. The flow continues at step 5.
- 6a. A gate fails, or the factory reports a configuration error: the job of the gates fails, and no merge request is opened. The use case ends.
- 7a. A merge request for the branch is open already: the pipeline opens none, and the job passes. The use case ends.
- 7b. The forge refuses the question for open merge requests: the job fails with the answer of the forge, and no merge request is opened. The use case ends.
- 8a. Another pipeline of the branch opened the merge request in the meantime: the forge says that it exists, and the job passes. The use case ends.
- 8b. The forge refuses the merge request for another reason: the job fails and prints the answer of the forge. The use case ends.

## Postconditions
- The forge holds one open merge request from the branch of the run to the default branch.
- Its title is the subject of the commit of the run, and its description holds the rest of the request, the summary of the run with the scores of the judges, and the trailers of the run.
- The merge request waits for the reviewer: the pipeline approves nothing and merges nothing.

## Business rules
- BR-0207
- BR-0404
- BR-0406

## Acceptance criteria

### Main flow
```gherkin
@AC-0404-01 @main @BR-0404
Scenario: A branch of a run whose validators pass becomes a merge request
  # Verified by: nothing yet
  Given a branch of a run, pushed to the forge, whose last commit is the commit of the run
  And no merge request for the branch is open
  When the forge runs the pipeline for the branch
  Then the validators of every gate run for the change since the base, with the request of the run
  And every gate passes
  And a merge request from the branch to the default branch is opened
  And its title is the subject of the commit of the run, and its description is the body of that commit
  And nobody approves or merges it in the pipeline
```

### 3a. A fix on top of the commit of the run
```gherkin
@AC-0404-02 @alt-3a
Scenario: A fix pushed on top does not replace the request or the text of the run
  # Verified by: nothing yet
  Given a branch of a run with a commit of a person on top of the commit of the run
  When the forge runs the pipeline for the branch
  Then the validators check the whole branch with the request of the commit of the run
  And the merge request takes its title and its description from the commit of the run
```

### 3b. No commit names a run
```gherkin
@AC-0404-03 @alt-3b
Scenario: Without a commit that names a run the newest commit is taken
  # Verified by: nothing yet
  Given a branch named as a branch of a run whose commits name no run
  When the forge runs the pipeline for the branch
  Then the request and the text of the merge request come from the newest commit of the branch
```

### 4a. No file of the request
```gherkin
@AC-0404-04 @alt-4a
Scenario: The message of the commit is the request when no file of the request is there
  # Verified by: nothing yet
  Given a commit of a run that names no file of the request
  When the pipeline runs the validators
  Then the validators that read the request get the message of the commit of the run
```

### 6a. A gate fails
```gherkin
@AC-0404-05 @alt-6a @BR-0207
Scenario: A failed gate on the clean machine stops the handoff
  # Verified by: nothing yet
  Given a branch of a run whose change fails a validator
  When the forge runs the pipeline for the branch
  Then the factory reports a failure
  And the job of the gates fails
  And no merge request is opened
```

### 7a. A merge request is open already
```gherkin
@AC-0404-06 @alt-7a
Scenario: A second pipeline of the branch opens no second merge request
  # Verified by: nothing yet
  Given a branch of a run with an open merge request
  When the forge runs the pipeline for the branch again and the gates pass
  Then the job says that a merge request for the branch exists
  And it passes without opening one
```

### 7b. The question is refused
```gherkin
@AC-0404-07 @alt-7b
Scenario: A refused question for open merge requests fails the job
  # Verified by: nothing yet
  Given credentials that the forge refuses
  When the job asks the forge for open merge requests of the branch
  Then the job fails with the answer of the forge
  And no merge request is opened
```

### 8a. Opened in the meantime
```gherkin
@AC-0404-08 @alt-8a
Scenario: A merge request that another pipeline opened in the meantime is no failure
  # Verified by: nothing yet
  Given two pipelines of the same branch that both found no open merge request
  When the second one opens the merge request and the forge says that it exists
  Then the job says that a merge request for the branch exists
  And it passes
```

### 8b. The merge request is refused
```gherkin
@AC-0404-09 @alt-8b
Scenario: A refused merge request fails the job
  # Verified by: nothing yet
  Given a branch of a run whose gates passed
  When the forge refuses to open the merge request for a reason other than that it exists
  Then the job fails and prints the answer of the forge
```

## Traceability
- Commands: the job `factory-gates`, which runs `factory run --checks validators --base <base> --request-file <request>`, the job `factory-merge-request`, and the hidden job `.factory-change` that both start with
- Code: `packages/gitlab-pipeline/ci/factory-gates.gitlab-ci.yml`, `packages/gitlab-pipeline/ci/factory-merge-request.gitlab-ci.yml`, `packages/gitlab-pipeline/ci/factory-tools.gitlab-ci.yml`, `cli/internal/cli/cli.go` (`runCmd`)
- Documents: [Run the factory on your machine and hand over](../../run-in-a-pipeline.md#5-run-the-factory-on-your-machine-and-hand-over), [What the handoff checks](../../run-in-a-pipeline.md#6-what-the-handoff-checks), [What the pipeline does not do](../../run-in-a-pipeline.md#7-what-the-pipeline-does-not-do)
