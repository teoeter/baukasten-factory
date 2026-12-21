---
id: UC-0707
title: Work with several workspaces in one web UI
primary_actor: requester
status: partial
---
# UC-0707 Work with several workspaces in one web UI

## Goal
The requester has runs in several repositories and wants one web UI for all of them: to see which runs are at work where, to move between them, and to start a run beside a run at work.

## Actors
- [requester](../actors/requester.md) (primary)
- [factory-operator](../actors/factory-operator.md)
- [approver](../actors/approver.md)

## Preconditions
- The web API serves more than one workspace: the operator named them, or a person opened them as UC-0709 describes.
- The person has opened the web UI, as UC-0701 describes.

## Main flow
1. The requester opens the web UI.
2. The web UI names the workspace that it shows in its header. In the view of the workspaces it lists the workspaces that the web API serves, each with the number of its runs at work and of what waits for a person there.
3. The requester chooses another workspace.
4. The web UI shows the factory, the runs, the inbox, the costs and the packages of that workspace, and its address names the workspace.
5. The requester starts a run and asks for a run workspace, as UC-0311 describes.
6. The web UI lists the runs at work of the workspace, and the requester moves from one run to another, as UC-0708 describes.

## Alternative flows
- 2a. The web API serves one workspace: the header names it, the view of the workspaces lists it alone, and every address without a workspace works as it did before. The flow continues at step 5.
- 3a. An address names a workspace that the web API does not serve: the web UI says that nothing is there. The use case ends.
- 3b. An address names no workspace: the web UI shows the first workspace of the list. The flow continues at step 4.
- 5a. The limit of the runs at once is reached: the web UI starts no run and says how many runs are at work and what the limit is. The use case ends.
- 6a. The requester removes the run workspace of a run that is not at work, and confirms: the factory removes it, as UC-0313 describes, and the run stays in the list. The use case ends.

## Postconditions
- Each run that the requester started is at work in its own run workspace.
- What the web UI shows of one workspace holds nothing of another.

## Business rules
- BR-0222
- BR-0223
- BR-0701
- BR-0709

## Acceptance criteria

### Main flow
```gherkin
@AC-0707-01 @main @BR-0709
Scenario: The web UI moves between the workspaces that the web API serves
  # Verified by: api/internal/server/workspaces_test.go::TestTheWorkspacesThatTheOperatorNamedAreListed
  Given a web API that serves two workspaces, and a run at work in the second
  When the requester opens the web UI and chooses the second workspace
  Then the list of the workspaces shows one run at work at the second workspace
  And the web UI shows the run of the second workspace, and its address names that workspace
  And it shows no run of the first workspace
```

### 2a. One workspace
```gherkin
@AC-0707-02 @alt-2a
Scenario: With one workspace every address works as it did before
  # Verified by: web/src/api/client.test.ts::an address without a workspace asks the web API without one
  Given a web API that serves one workspace
  When the requester opens the web UI at an address that names no workspace
  Then the header names the workspace
  And the web UI asks the web API without the id of a workspace
```

### 3a. A workspace that is not served
```gherkin
@AC-0707-03 @alt-3a @BR-0709
Scenario: A workspace that the web API does not serve is not found
  # Verified by: api/internal/server/workspaces_test.go::TestAWorkspaceThatIsNotServedIsNotFound
  Given a web API that serves one workspace
  When a request names another workspace
  Then the web API answers that nothing is there
  And it reads no file of another folder
```

### 3b. An address without a workspace
```gherkin
@AC-0707-04 @alt-3b
Scenario: A request that names no workspace means the first workspace
  # Verified by: api/internal/server/workspaces_test.go::TestARequestWithoutAWorkspaceMeansTheFirst
  Given a web API that serves two workspaces
  When a request asks for the runs and names no workspace
  Then the web API answers with the runs of the first workspace that the operator named
```

### 5a. The limit is reached
```gherkin
@AC-0707-05 @alt-5a @BR-0223
Scenario: The web UI says that the limit of the runs at once is reached
  # Verified by: api/internal/server/workspaces_test.go::TestTheLimitOfTheRunsAtOnceIsAConflict
  Given a workspace with a limit of one run at once, and a run at work
  When the requester starts a run with a run workspace in the web UI
  Then the web UI starts no run
  And it says that one run is at work and that the limit is one
```

### 6a. Remove a run workspace
```gherkin
@AC-0707-06 @alt-6a @BR-0701
Scenario: A run workspace is removed in the web UI and its run stays in the list
  # Verified by: api/internal/server/workspaces_test.go::TestRemovingARunWorkspaceKeepsTheRunInTheList
  Given a completed run with a run workspace
  When the requester removes the run workspace in the web UI and confirms
  Then the run is still in the list of the runs, without a run workspace
```

## Traceability
- Commands: `factory-api --workspace <dir> --workspace <dir>`, `--runs-folder <dir>`; `GET /workspaces`, every route below `/workspaces/{id}`; every address of the web UI below `/w/<id>`, and `/workspaces`, `POST /runs` with `run_workspace`, `DELETE /runs/{id}/workspace`
- Code: `api/cmd/factory-api/main.go` (`homeOf`, `dataOf`), `api/internal/server/workspaces.go` (`Site`), `api/internal/view/place.go`, `api/internal/runs/runs.go`
- Documents: ADR-0066, ADR-0069. The web API is built and tested. The web UI names the workspace in its address (`web/src/ui/place.ts`), asks the web API below the id of that workspace (`web/src/api/client.ts`), names the workspace in its header and lists the workspaces in the view of the workspaces (`web/src/workspaces/Workspaces.tsx`): tests `web/src/app/routes.test.ts::an address below /w names its workspace` and `web/src/workspaces/Workspaces.test.tsx::the view lists the workspaces with their runs at work and what waits`. The sheet that starts a run knows the run workspace (`web/src/live/StartSheet.tsx`), and a test of it shows the message of the limit, "the start sheet says that the limit of the runs at once is reached". The list of the runs at work of step 6 is built as a row above the map: UC-0708. The web UI does not show the removal of a run workspace yet, so the flow 6a does not work in a browser: see the open items.
