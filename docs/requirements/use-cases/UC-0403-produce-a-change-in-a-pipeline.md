---
id: UC-0403
title: Produce a change in a pipeline
primary_actor: pipeline
status: implemented
---
# UC-0403 Produce a change in a pipeline

## Goal
The pipeline runs the factory alone from a request, with no person in the run and no terminal, and pushes the branch of the run with its one commit. The push hands the change over to the review in a merge request.

## Actors
- [pipeline](../actors/pipeline.md) (primary)
- [requester](../actors/requester.md)
- [forge](../actors/forge.md)
- [coding-agent](../actors/coding-agent.md)
- [version-control](../actors/version-control.md)

## Preconditions
- The repository on the forge includes the jobs of the factory from a mirror of the factory, with inputs that name the sources the jobs fetch from.
- The factory of the repository has a release action that commits the change. The documents ask for no approval check in it, because nobody can answer one in a job.
- The factory is at the root of the repository, or in the folder that an input names.
- The job can reach a model, with the key that its environment gives or with the key in the variable that an input names, and it can push to the repository with the credentials that its environment gives or with a push token.

## Main flow
1. The requester starts a pipeline on the default branch with the request as an input or a variable: the path of an intent file of the repository, or the request as text.
2. The forge starts the job that produces the change, one job at a time, with a time limit of two hours.
3. The pipeline installs the package manager and the engine from the sources that the inputs name, unless the machine has them, goes into the folder of the factory, installs the packages, and validates the factory.
4. The pipeline installs the coding agent from the source that an input names, unless the machine has it, and gives it the key from the variable that an input names, when one is named.
5. The pipeline names the author of the commit: the factory, for the person who started the pipeline.
6. The pipeline runs the factory with the request, and with the model for each step that an input names, and the factory writes one line per event of the run to the log of the job.
7. The factory runs the change through its steps and ends the run with the release commit on the branch of the run, as in UC-0402.
8. The pipeline checks that the workspace is on a branch of a run, and keeps the branch as a bundle with the records of the run.
9. The pipeline pushes the branch of the run to the forge.
10. The pipeline prints the summary of the run to the log of the job.
11. The pipeline keeps the records of the run for 30 days, for members of the project with the role Developer or higher.

## Alternative flows
- 1a. The pipeline is started without the request, or on a branch other than the default branch: the job that produces the change does not run. The use case ends.
- 3a. The factory or its packages are not valid: the job fails before the run starts, and nothing is pushed. The job then prints the summary of the newest recorded run, if there is one, which is an older run. The use case ends.
- 6a. The factory reports a configuration error, for example for a request that looks like a path and names no file: the run does not start, and the job fails and pushes nothing. The job then prints the summary of the newest recorded run, if there is one, which is an older run. The use case ends.
- 4a. The input names a variable for the key that is empty or not set, for example a protected variable on a branch that is not protected: the job fails before the run starts, and nothing is pushed. The flow continues at step 10.
- 6b. The input of the models names a step that the factory does not have: the factory reports a configuration error, the run does not start, and the job fails and pushes nothing. The flow continues at step 10.
- 7a. The run fails: the factory reports a failure, and the job fails and pushes nothing. The flow continues at step 10.
- 7b. The run waits for an approval, because the factory has an approval check: the factory reports that it waits for approval, and the job fails and pushes nothing. The flow continues at step 10.
- 8a. The run made no branch of a run, because no release action is installed or the run changed nothing: the job fails and asks whether the release package is installed. The flow continues at step 10.
- 9a. The push fails: the job fails with what version control said. The bundle of the branch stays with the records of the run. The flow continues at step 10.
- 9b. The push succeeds with the token of a job: the forge starts no pipeline for the branch, so no gate runs again and no merge request is opened. The flow continues at step 10.

## Postconditions
- The forge has the branch of the run with the release commit of the run.
- When the push starts a pipeline for the branch, the handoff of UC-0404 begins.
- The log of the job holds one line per event of the run and the summary of the run.
- The records of the run and the bundle of its branch are kept with the job for 30 days.

## Business rules
- BR-0207
- BR-0224
- BR-0228
- BR-0403
- BR-0404
- BR-0406

## Acceptance criteria

### Main flow
```gherkin
@AC-0403-01 @main @BR-0404
Scenario: A pipeline produces a change and pushes the branch of the run
  # Verified by: nothing yet
  Given a repository whose factory commits the change at its release step and has no approval check
  When the requester starts a pipeline on the default branch with the path of an intent file as the request
  Then the job runs the factory with that intent and logs one line per event
  And the run ends with one commit on the branch of the run
  And the job pushes that branch to the forge
  And the log ends with the summary of the run
  And the records of the run are kept with the job
```

### 1a. No request or another branch
```gherkin
@AC-0403-02 @alt-1a
Scenario: Without a request the factory does not run
  # Verified by: nothing yet
  Given a repository that includes the jobs of the factory
  When a pipeline starts on the default branch without the request
  Then the job that produces the change does not run
```

### 3a. The factory is not valid
```gherkin
@AC-0403-03 @alt-3a
Scenario: A factory that is not valid stops the job before the run
  # Verified by: nothing yet
  Given a repository whose factory has a contract that is not valid
  When the requester starts a pipeline with a request
  Then the job fails before the run starts
  And no branch is pushed
```

### 4a. The variable of the key is empty
```gherkin
@AC-0403-12 @alt-4a
Scenario: A key that the job cannot read stops the job before the run
  # Verified by: nothing yet
  Given the input claude-token-variable names a protected variable
  When the requester starts a pipeline with a request on a branch that is not protected
  Then the job fails before the run starts and says that the variable is empty or not set
  And no branch is pushed
```

### 6a. A configuration error
```gherkin
@AC-0403-04 @alt-6a @BR-0207
Scenario: A request that looks like a missing file stops the job
  # Verified by: nothing yet
  Given a request that is the path of an intent file that does not exist in the repository
  When the requester starts a pipeline with that request
  Then the factory reports a configuration error
  And the job fails and pushes no branch
```

### 6. The model of a step
```gherkin
@AC-0403-10 @main @BR-0228
Scenario: The pipeline gives the implementation the model that its input names
  # Verified by: cli/internal/cli/produce_test.go::TestProduceGivesAStepTheModelThatTheRunIsStartedWith
  Given the runner settings give the step inner/implement the model sonnet
  When the requester starts a pipeline with a request and the input models set to inner/implement=haiku
  Then the agent of inner/implement works with the model haiku
  And every other step works with the model of the runner settings
```

### 6b. A model for a step that the factory does not have
```gherkin
@AC-0403-11 @alt-6b @BR-0228
Scenario: A model for an unknown step stops the job before the run
  # Verified by: cli/internal/cli/produce_test.go::TestProduceRefusesAModelForAStepThatTheFactoryDoesNotHave
  Given the factory has no step inner/deploy
  When the requester starts a pipeline with a request and the input models set to inner/deploy=haiku
  Then the factory reports a configuration error that names the step
  And the job fails and pushes no branch
```

### 7a. The run fails
```gherkin
@AC-0403-05 @alt-7a @BR-0207
Scenario: A failed run pushes nothing
  # Verified by: nothing yet
  Given a request whose run fails at a gate
  When the job runs the factory with it
  Then the factory reports a failure
  And the job fails and pushes no branch
  And the log ends with the summary that says where the run failed
```

### 7b. The run waits for an approval
```gherkin
@AC-0403-06 @alt-7b @BR-0207
Scenario: A run that waits for a person cannot go on in a job
  # Verified by: nothing yet
  Given a repository whose factory has an approval check at a gate
  When the job runs the factory with a request
  Then the factory reports that it waits for approval
  And the job fails and pushes no branch
```

### 8a. No branch of a run
```gherkin
@AC-0403-07 @alt-8a @BR-0403
Scenario: A run that made no branch of a run fails the job
  # Verified by: nothing yet
  Given a repository whose factory has no release action
  When the job runs the factory with a request and the run completes
  Then the job fails and asks whether the release package is installed
  And no branch is pushed
```

### 9a. The push fails
```gherkin
@AC-0403-08 @alt-9a
Scenario: A refused push fails the job
  # Verified by: nothing yet
  Given a run that ended with a commit on the branch of the run
  And the credentials of the job may not push
  When the job pushes the branch
  Then the job fails with what version control said
  And the log ends with the summary of the run
```

### 9b. A push that starts no pipeline
```gherkin
@AC-0403-09 @alt-9b
Scenario: A push with the token of a job hands nothing over
  # Verified by: nothing yet
  Given a run that ended with a commit on the branch of the run
  And the environment of the job gives it the token of the job to push with
  When the job pushes the branch
  Then the push succeeds
  And the forge starts no pipeline for the branch, so no gate runs again and no merge request is opened
```

## Traceability
- Commands: the job `factory-produce`, started with the input `intent` or the variable `FACTORY_INTENT`, which runs `factory produce --progress plain --intent "$FACTORY_INTENT"`, with `--model "$FACTORY_MODELS"` when the input `models` or the variable `FACTORY_MODELS` is set, `git push` of the branch `factory/<run id>` and `factory summary latest`
- Code: `packages/gitlab-pipeline/ci/factory-produce.gitlab-ci.yml`, `packages/gitlab-pipeline/ci/factory-tools.gitlab-ci.yml`, `cli/internal/cli/produce.go` (`produceCmd`), `core/ops/intent.go` (`StartIntent`)
- Documents: [Run the factory in the pipeline](../../run-in-a-pipeline.md#4-run-the-factory-in-the-pipeline), [Set up the repository on GitLab](../../run-in-a-pipeline.md#3-set-up-the-repository-on-gitlab), [Two places, one factory](../../run-in-a-pipeline.md#1-two-places-one-factory)
