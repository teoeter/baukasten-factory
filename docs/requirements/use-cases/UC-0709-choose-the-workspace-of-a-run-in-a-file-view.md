---
id: UC-0709
title: Choose the workspace of a run in a file view
primary_actor: requester
status: implemented
---
# UC-0709 Choose the workspace of a run in a file view

## Goal
The requester wants to start a run in a project without starting the web API again: to find the folder of the project in the web UI, to open it as a workspace, and to start a run there that works in a folder of its own.

## Actors
- [requester](../actors/requester.md) (primary)
- [factory-operator](../actors/factory-operator.md)

## Preconditions
- The operator started the web API and named no workspace.
- The web API has a root for the file view: on the local machine the home folder of the user, or the folder that the operator named.
- No person opened a workspace before.

## Main flow
1. The requester opens the web UI.
2. The web UI shows the view of the workspaces: it says that no workspace is served yet, and it shows the file view at the folder that the web API started in.
3. The requester moves through the folders. The file view lists the folders of each folder by name, and marks a folder that holds a repository, a folder that holds `apm.yml`, and a folder that is served.
4. The requester opens a folder as a workspace.
5. The web API serves the folder as a workspace and keeps it in its list.
6. The web UI shows the factory of that workspace, and its address names the workspace.
7. The requester starts a run in the sheet that starts a run.
8. The web UI asks for a run workspace, so the run works in a new folder, and shows the run.

## Alternative flows
- 2a. The list of the web API holds a workspace: the web UI shows the first workspace, and its header names it. The requester reaches the view of the workspaces from the header. The flow continues at step 3.
- 2b. The web API has no root for the file view: the view of the workspaces says that the file view is off and names the flag `--browse`. The use case ends.
- 3a. A request names a folder that is not below the root, also through a link of the file system: the web API lists nothing and opens nothing, and says which folder it may browse. The use case ends.
- 3b. The folder of the project is not there yet: the requester names a new folder, and the web API makes it in the folder that the file view shows. The file view moves into it. The flow continues at step 4.
- 3c. The name of the new folder is no name of a folder, or a folder of that name is there: the web API makes nothing and says why. The flow continues at step 3.
- 4a. The folder is served already: the web API adds nothing, and the web UI moves to that workspace. The flow continues at step 6.
- 4b. Nobody is named for the request: the web API opens nothing. The use case ends.
- 5a. The operator starts the web API again: it serves the workspaces that people opened again, after the ones that the operator names.
- 6a. The factory of the folder is not valid: the web UI asks to set the workspace up when it has no packages, as UC-0710 describes, and else shows the errors of the factory. The use case ends.
- 7a. The requester takes the tick of the run workspace away: the run works in the workspace itself, as BR-0224 says. The flow continues at step 8.
- 8a. The requester closes a workspace that a person opened, and no run is at work there: the web API stops serving it and removes no file. The use case ends.
- 8b. The requester closes a workspace with a run at work, or one that the operator named: the web API keeps serving it and says why. The use case ends.

## Postconditions
- The web API serves the workspace that the requester opened, and serves it again after a new start.
- The run of the requester works in a run workspace, and the workspace stays as it is.

## Business rules
- BR-0224
- BR-0702
- BR-0709
- BR-0710
- BR-0711

## Acceptance criteria

### Main flow
```gherkin
@AC-0709-01 @main @BR-0709 @BR-0710
Scenario: A person opens a folder as a workspace in the file view
  # Verified by: api/internal/server/places_test.go::TestAPersonOpensAFolderAsAWorkspaceInTheFileView
  Given a web API that serves no workspace, with a root for the file view
  When the requester lists the folders of the root and opens one of them as a workspace
  Then the file view names the folders and no file
  And the web API serves the folder as a workspace under an id
  And a path without a workspace means that workspace
```

### Main flow, in the web UI
```gherkin
@AC-0709-02 @main
Scenario: The view of the workspaces opens a folder and moves to its workspace
  # Verified by: web/src/workspaces/Workspaces.test.tsx::the file view opens a folder as a workspace and moves to it
  Given the view of the workspaces with the file view at a folder
  When the requester chooses a folder and opens it as a workspace
  Then the web UI asks the web API to open that folder
  And the address of the web UI names the new workspace
```

### Main flow, the new run
```gherkin
@AC-0709-03 @main @BR-0224
Scenario: A new run of the web UI asks for a run workspace
  # Verified by: web/src/live/StartSheet.test.tsx::a new run asks for a run workspace unless the person says otherwise
  Given the sheet that starts a run
  When the requester writes a sentence and starts the run
  Then the request asks for a run workspace
```

### 2a. The list holds a workspace
```gherkin
@AC-0709-04 @alt-2a
Scenario: The header names the workspace and leads to the view of the workspaces
  # Verified by: web/src/app/Header.test.tsx::the header names the workspace and leads to the view of the workspaces
  Given a web API that serves a workspace
  When the requester opens the web UI
  Then the header names the workspace
  And its name leads to the view of the workspaces
```

### 2a. Without a workspace in the list
```gherkin
@AC-0709-05 @alt-2a
Scenario: Without a workspace the web UI shows the view of the workspaces
  # Verified by: web/src/app/App.test.tsx::without a workspace the web UI shows the view of the workspaces
  Given a web API that serves no workspace
  When the requester opens the start address of the web UI
  Then the web UI shows the view of the workspaces
  And it asks the web API for no run
```

### 2b. No root for the file view
```gherkin
@AC-0709-06 @alt-2b @BR-0710
Scenario: Without a root the file view is off
  # Verified by: api/internal/places/places_test.go::TestWithoutARootTheFileViewIsOff
  Given a web API without a root for the file view
  When a request asks for the folders of a folder, or opens a folder
  Then the web API lists nothing and opens nothing
  And it names the flag that sets the root
```

### 3a. A folder outside the root
```gherkin
@AC-0709-07 @alt-3a @BR-0710
Scenario: A folder outside the root is not listed and not opened
  # Verified by: api/internal/places/places_test.go::TestAFolderOutsideTheRootIsNotListedAndNotOpened
  Given a root, a folder beside it, and a link below the root that leads to that folder
  When a request names the folder beside the root, by its path, with ".." or through the link
  Then the web API lists nothing and opens nothing
  And it names the root
```

### 3b. A new folder
```gherkin
@AC-0709-16 @alt-3b @BR-0710 @BR-0702
Scenario: A person makes a folder in the file view
  # Verified by: api/internal/server/places_test.go::TestAPersonMakesAFolderInTheFileView
  Given a web API with a root for the file view
  When the requester makes a folder in a folder below the root
  Then the folder is there, and the file view lists it
  And a request without a person, or for a folder outside the root, makes nothing
```

### 3b. A new folder, in the web UI
```gherkin
@AC-0709-17 @alt-3b
Scenario: The file view makes a folder and moves into it
  # Verified by: web/src/workspaces/Folders.test.tsx::the file view makes a folder and moves into it
  Given the file view at a folder
  When the requester names a new folder and makes it
  Then the web UI asks the web API to make it in that folder
  And the file view shows the new folder
```

### 3c. A name that is no name of a folder
```gherkin
@AC-0709-18 @alt-3c @BR-0710
Scenario: A folder with a name that is no name is not made
  # Verified by: api/internal/places/places_test.go::TestAFolderWithANameThatIsNoNameIsNotMade
  Given a folder below the root
  When a request makes a folder there whose name is empty, holds a path, starts with a dot, or is taken
  Then the web API makes nothing and says why
```

### 4a. The folder is served already
```gherkin
@AC-0709-08 @alt-4a
Scenario: Opening a served folder gives the same workspace
  # Verified by: api/internal/server/places_test.go::TestOpeningAServedFolderGivesTheSameWorkspace
  Given a web API that serves a folder
  When the requester opens that folder again
  Then the web API answers with the workspace that it serves
  And its list is as long as before
```

### 4b. Nobody is named
```gherkin
@AC-0709-09 @alt-4b @BR-0702
Scenario: Nobody named opens no workspace
  # Verified by: api/internal/server/places_test.go::TestNobodyNamedOpensNoWorkspace
  Given a web API that serves no workspace
  When a request without a person opens a folder
  Then the web API opens nothing and says that nobody is named
```

### 5a. A new start
```gherkin
@AC-0709-10 @alt-5a
Scenario: The workspaces that a person opened are served again after a start
  # Verified by: api/cmd/factory-api/main_test.go::TestTheWorkspacesThatAPersonOpenedAreServedAgainAfterAStart
  Given a web API in which a person opened a workspace
  When the operator starts the web API again with the same data folder
  Then the web API serves that workspace again, after the ones that the operator names
  And a kept folder that is gone is left out
```

### 6a. The factory is not valid
```gherkin
@AC-0709-11 @alt-6a
Scenario: A folder without a factory is served, and its factory is not valid
  # Verified by: api/internal/server/places_test.go::TestAFolderWithoutAFactoryIsServedAsNotValid
  Given a folder below the root that holds no factory
  When the requester opens it as a workspace
  Then the web API serves it
  And the factory of that workspace is not valid, with its errors
```

### 7a. Without a run workspace
```gherkin
@AC-0709-12 @alt-7a @BR-0224
Scenario: Without the tick the run works in the workspace itself
  # Verified by: web/src/live/StartSheet.test.tsx::a run without the tick works in the workspace itself
  Given the sheet that starts a run
  When the requester takes the tick of the run workspace away and starts the run
  Then the request asks for no run workspace
```

### 8a. Close a workspace
```gherkin
@AC-0709-13 @alt-8a @BR-0711
Scenario: Closing a workspace stops serving it and removes no file
  # Verified by: api/internal/server/places_test.go::TestClosingAWorkspaceStopsServingItAndRemovesNoFile
  Given a workspace that a person opened, with no run at work
  When the requester closes it
  Then the web API no longer lists it and no longer finds its id
  And every file of its folder is still there
```

### 8b. A workspace that is not closed
```gherkin
@AC-0709-14 @alt-8b @BR-0711
Scenario: A workspace with a run at work is not closed
  # Verified by: api/internal/server/places_test.go::TestAWorkspaceWithARunAtWorkIsNotClosed
  Given a workspace that a person opened, with a run at work
  When the requester closes it
  Then the web API keeps serving it
  And it says that a run is at work there
```

### 8b. A workspace that the operator named
```gherkin
@AC-0709-15 @alt-8b @BR-0711
Scenario: A workspace that the operator named is not closed
  # Verified by: api/internal/server/places_test.go::TestAWorkspaceThatTheOperatorNamedIsNotClosed
  Given a web API that serves a workspace that the operator named
  When the requester closes it
  Then the web API keeps serving it
  And it says that the operator named it
```

## Traceability
- Commands: `factory-api --web <dir>`, `--browse <dir>`; `GET /folders`, `POST /folders`, `GET /workspaces`, `POST /workspaces`, `DELETE /workspaces/{workspace}`, `POST /runs` with `run_workspace`
- Code: `api/internal/places` (the file view and the kept list), `api/internal/server/workspaces.go` (`Site`), `api/cmd/factory-api/main.go` (`build`, `homeOf`), `web/src/workspaces/` (the view and the file view), `web/src/ui/place.ts` (the workspace of an address), `web/src/live/StartSheet.tsx`
- Documents: ADR-0069, ADR-0070, ADR-0066. [The view of the workspaces](../../architecture/ux/README.md#the-view-of-the-workspaces) is a part without an artboard. Not checked with a real model: a run that the web UI started in a run workspace of a workspace that a person opened.
