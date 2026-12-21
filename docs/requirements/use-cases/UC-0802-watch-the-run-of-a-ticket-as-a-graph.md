---
id: UC-0802
title: Watch the run of a ticket as a graph
primary_actor: requester
status: implemented
---
# UC-0802 Watch the run of a ticket as a graph

## Goal
The requester wants to see on the ticket where its run stands: which phase of the pipeline and which step of the factory is at work, what passed and what failed, and at the end the merge request.

## Actors
- [requester](../actors/requester.md) (primary)
- [forge](../actors/forge.md)
- [pipeline](../actors/pipeline.md)
- [ticket-system](../actors/ticket-system.md)

## Preconditions
- The extension started a run from the ticket (UC-0801).
- The requester is signed in to the forge in this browser.

## Main flow
1. The requester opens a ticket that has a run.
2. The extension reads the pipeline of the run and its jobs from the forge.
3. The extension reads the log of the job that produces the change, and takes from it the steps of the factory and their states.
4. The panel shows the graph: the three phases that produce the change, run the gates again and open the merge request, each with its state and a link, and below the first phase the steps of the factory with the attempt, the task and the pass at work.
5. While the run is at work, the extension reads again every few seconds, and the graph follows.
6. When the change is produced, the extension reads the pipeline of the branch of the run, and the graph shows the state of the gates and of the merge request.
7. When the merge request is open, the panel shows a link to it, and the run of the ticket has ended.

## Alternative flows
- 2a. The pipeline has no job that produces the change: the panel says that the pipeline started no run and what the reasons can be. The use case ends.
- 2b. The run was started through the web API: the extension reads the run from the web API, and the graph shows one phase with the steps of the factory and a link to the run in the web UI. The flow continues at step 5.
- 3a. The run fails: the graph marks the step that failed, the panel says what the factory reported, and the requester can start again. The use case ends.
- 4a. The requester folds the panel: a small mark keeps the state of the run, and a click opens the panel again. The flow continues at step 5.
- 4b. The requester opens the graph as an overlay over the ticket: the graph is shown large, and closes with a click or the escape key. The flow continues at step 5.
- 5a. The requester is signed out of the forge while the run is at work: the panel keeps the last state and says that the requester must sign in. The flow continues at step 5.
- 6a. The branch of the run has no pipeline: the phase of the gates stays waiting, and the panel says that the pipeline of the branch has not started. The flow continues at step 5.

## Postconditions
- The panel shows the last state of the run that the forge gave.
- A run that ended shows its result, and a link to the merge request or what failed.

## Business rules
- BR-0801
- BR-0804

## Acceptance criteria

### Main flow
```gherkin
@AC-0802-01 @main
Scenario: A run at work shows its jobs and the steps of the factory
  # Verified by: extension/src/workflow/gitlab.test.ts::a run at work shows its jobs and the steps of the log
  Given a pipeline whose job that produces the change is at work
  And the log of the job names the steps "specify" and "implement"
  When the extension builds the graph
  Then the first phase is at work and the other two are waiting
  And the steps of the log are below the first phase, with "specify" passed and "implement" at work
```

### 2a. The pipeline started no run
```gherkin
@AC-0802-02 @alt-2a
Scenario: A pipeline without the job that produces the change started no run
  # Verified by: extension/src/workflow/gitlab.test.ts::a pipeline without the job factory-produce started no run
  Given a pipeline that has no job that produces the change
  When the extension builds the graph
  Then the run is shown as failed
  And the message says that the pipeline started no run
```

### 2b. A run of the web API
```gherkin
@AC-0802-03 @alt-2b
Scenario: A run of the web API shows one phase with its steps
  # Verified by: extension/src/workflow/factory.test.ts::a run of the web API shows one phase with its steps
  Given a run of the web API that is at work at the step "verify" of the inner loop
  When the extension builds the graph
  Then the graph has one phase, at work
  And the steps of the inner loop are one group, with the task at work
  And a link leads to the run in the web UI
```

### 3a. The run fails
```gherkin
@AC-0802-04 @alt-3a
Scenario: A failed run names the step that failed and what the factory said
  # Verified by: extension/src/workflow/gitlab.test.ts::a failed run names the step that failed and what the factory said
  Given a job that produces the change and failed
  And its log ends with the failure of the gate of the step "verify"
  When the extension builds the graph
  Then the step "verify" and the first phase are failed
  And the message is what the factory reported
```

### 4a. The panel is folded
```gherkin
@AC-0802-05 @alt-4a
Scenario: A folded panel keeps the state of the run
  # Verified by: extension/src/content/panel.test.ts::a folded panel keeps the state of the run
  Given a panel that shows a run at work
  When the requester folds the panel
  Then a small mark shows that the run is at work
  And a click on it shows the graph again
```

### 4b. The graph as an overlay
```gherkin
@AC-0802-06 @alt-4b
Scenario: The graph opens as an overlay over the ticket
  # Verified by: extension/src/content/panel.test.ts::the graph opens as an overlay over the ticket
  Given a panel that shows a run
  When the requester opens the overlay
  Then the graph is shown in a dialog over the ticket
  And the escape key closes the dialog
```

### 5a. Signed out while the run is at work
```gherkin
@AC-0802-07 @alt-5a
Scenario: A requester who is signed out sees the last state and is told to sign in
  # Verified by: extension/src/background/runs.test.ts::a person who is signed out sees the last state and is told to sign in
  Given a run whose state the extension read once
  And the requester is signed out of the forge
  When the extension reads the state again
  Then it gives the last state with a note that the requester must sign in
```

### 6a. No pipeline of the branch
```gherkin
@AC-0802-08 @alt-6a
Scenario: A branch without a pipeline leaves the gates waiting and says so
  # Verified by: extension/src/workflow/gitlab.test.ts::a branch without a pipeline leaves the gates waiting and says so
  Given a job that produced the change and pushed the branch of the run
  And the branch has no pipeline
  When the extension builds the graph
  Then the phase of the gates is waiting
  And the message says that the pipeline of the branch has not started
```

## Traceability
- Commands: the panel of the extension on a ticket. It reads `GET /api/v4/projects/<id>/pipelines/<id>/jobs`, `GET /api/v4/projects/<id>/jobs/<id>/trace`, `GET /api/v4/projects/<id>/pipelines?ref=factory/<run id>` and `GET /api/v4/projects/<id>/merge_requests?source_branch=factory/<run id>` of GitLab, or `GET /api/v1/runs/<id>` of the web API
- Code: `extension/src/background/runs.ts` (`refresh`), `extension/src/gitlab/api.ts`, `extension/src/gitlab/log.ts` (`parseLog`), `extension/src/workflow/gitlab.ts` (`fromGitLab`), `extension/src/workflow/factory.ts` (`fromRun`), `extension/src/workflow/graph.ts` (`graph`), `extension/src/content/panel.ts`
- Documents: [Start from a ticket](../../start-from-a-ticket.md), [the lines of a run](../../architecture/adr/ADR-0057-the-graph-reads-the-steps-from-the-log-of-the-job.md)
