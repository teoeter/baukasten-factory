---
id: UC-0710
title: Set up the factory of a workspace in the web UI
primary_actor: factory-operator
status: implemented
---
# UC-0710 Set up the factory of a workspace in the web UI

## Goal
The factory operator opened a folder that has no factory yet, and wants the web UI to ask for what is missing and to set it up, without a terminal.

## Actors
- [factory-operator](../actors/factory-operator.md) (primary)
- [package-manager](../actors/package-manager.md)

## Preconditions
- The web API serves the workspace, as UC-0709 describes, and the workspace holds no `apm.yml`.
- The web API serves another workspace whose `apm.yml` names packages.
- The package manager and git are installed on the machine of the web API.
- No run is at work in the workspace.

## Main flow
1. The factory operator opens the workspace in the web UI.
2. The web UI says that the workspace has no factory yet, and asks whose packages it takes: it lists each served workspace that names packages, with those packages.
3. The factory operator chooses a workspace and sets the workspace up.
4. The web API makes a repository when the workspace is in none, and has version control ignore the run store.
5. The web API has the package manager write `apm.yml` and install the packages of the chosen workspace. A package that is named by a path is named by the path from this workspace.
6. The web API validates the factory and commits what the set up wrote.
7. The web UI shows the factory of the workspace, and a run can start.

## Alternative flows
- 2a. `apm.yml` names packages and they are not installed: the web UI asks to install them, and names them. The flow continues at step 4, and the package manager installs what `apm.yml` names.
- 2b. No other served workspace names packages: the web UI says so and names the two ways: open a workspace that has a factory, or add packages of a marketplace in the design view. The use case ends.
- 2c. The packages are installed and the factory is not valid: the web UI lists the errors and leads to the design view. The use case ends.
- 3a. Nobody is named for the request: the web API sets up nothing. The use case ends.
- 4a. The request names a workspace that the web API does not serve: the web API sets up nothing and says so. The use case ends.
- 4b. A run is at work in the workspace: the web API sets up nothing and names the run. The use case ends.
- 4c. The factory of the workspace is valid: the web API sets up nothing and says that the workspace is set up. The use case ends.
- 5a. The package manager fails: the web API says what it said. What was written before stays, and the factory operator sets the workspace up again. The use case ends.
- 5b. A package of the chosen workspace lies inside that workspace: it is left out. The flow continues at step 6.
- 6a. The factory is not valid after the set up: the web API commits and reports every error, as BR-0707 says. The web UI lists them. The use case ends.

## Postconditions
- The workspace is under version control, holds `apm.yml`, the lock file and the installed packages, and its factory is valid.
- One commit holds what the set up wrote.

## Business rules
- BR-0702
- BR-0707
- BR-0712

## Acceptance criteria

### Main flow
```gherkin
@AC-0710-01 @main @BR-0712
Scenario: A person sets up an empty workspace with the packages of another
  # Verified by: api/internal/server/setup_test.go::TestAPersonSetsUpAnEmptyWorkspaceLikeAnother
  Given a web API that serves an empty folder and a workspace with a valid factory
  When the factory operator sets up the empty folder like that workspace
  Then the folder is a repository with apm.yml and the installed packages
  And its factory is valid
  And one commit holds what the set up wrote
```

### Main flow, the question
```gherkin
@AC-0710-02 @main
Scenario: A workspace without a factory asks to be set up
  # Verified by: web/src/live/Live.test.tsx::a workspace without a factory asks to be set up
  Given a workspace whose factory is not valid because it has no packages
  When the factory operator opens the live view
  Then the web UI says that the workspace has no factory yet
  And it offers the packages of a served workspace
```

### Main flow, in the web UI
```gherkin
@AC-0710-03 @main
Scenario: Setting up asks the web API and shows the factory when it is valid
  # Verified by: web/src/setup/SetUp.test.tsx::setting up asks the web API and shows the factory when it is valid
  Given the question of the set up with one served workspace to take packages of
  When the factory operator sets the workspace up
  Then the web UI asks the web API to set it up like that workspace
  And it shows the factory when the answer says that it is valid
```

### Main flow, the repository
```gherkin
@AC-0710-04 @main
Scenario: The set up makes a repository and has it ignore the run store
  # Verified by: core/ops/setup_test.go::TestPrepareMakesARepositoryAndIgnoresTheRunStore
  Given a folder that is in no repository
  When the engine prepares it for a factory
  Then the folder is a repository
  And version control ignores the run store
  And a folder that is in a repository gets no second one
```

### 2a. The packages are named and not installed
```gherkin
@AC-0710-05 @alt-2a @BR-0712
Scenario: The set up installs what the workspace names
  # Verified by: api/internal/packages/setup_test.go::TestSetUpInstallsWhatTheWorkspaceNames
  Given a workspace whose apm.yml names packages, without a lock file
  When the factory operator sets it up and names no other workspace
  Then the package manager installs what apm.yml names
  And it writes no new apm.yml
```

### 2a. The packages are named and not installed, in the web UI
```gherkin
@AC-0710-06 @alt-2a
Scenario: A workspace whose packages are not installed asks to install them
  # Verified by: web/src/setup/SetUp.test.tsx::a workspace whose packages are not installed asks to install them
  Given a workspace whose apm.yml names packages that are not installed
  When the factory operator opens it
  Then the web UI names the packages and asks to install them
  And the request names no other workspace
```

### 2b. No workspace to take packages of
```gherkin
@AC-0710-07 @alt-2b
Scenario: Without a workspace to take packages of the set up names the ways
  # Verified by: web/src/setup/SetUp.test.tsx::without a workspace to take packages of the set up names the ways
  Given an empty workspace, and no other served workspace that names packages
  When the factory operator opens it
  Then the web UI offers no set up
  And it leads to the view of the workspaces and to the marketplace
```

### 2c. Installed and not valid
```gherkin
@AC-0710-08 @alt-2c
Scenario: A factory that is installed and not valid lists its errors
  # Verified by: web/src/setup/SetUp.test.tsx::a factory that is installed and not valid lists its errors
  Given a workspace whose packages are installed and whose factory is not valid
  When the factory operator opens it
  Then the web UI lists every error
  And it offers no set up
```

### 3a. Nobody is named
```gherkin
@AC-0710-09 @alt-3a @BR-0702
Scenario: Nobody named sets up nothing
  # Verified by: api/internal/server/setup_test.go::TestNobodyNamedSetsUpNothing
  Given an empty workspace
  When a request without a person sets it up
  Then the web API writes nothing into the folder
  And it says that nobody is named
```

### 4a. A workspace that is not served
```gherkin
@AC-0710-10 @alt-4a @BR-0712
Scenario: The set up takes packages only of a served workspace
  # Verified by: api/internal/server/setup_test.go::TestTheSetUpTakesPackagesOnlyOfAServedWorkspace
  Given an empty workspace
  When a request sets it up like a workspace that is not served, or like a path
  Then the web API writes nothing into the folder
  And it says that it serves no such workspace
```

### 4b. A run is at work
```gherkin
@AC-0710-11 @alt-4b
Scenario: A workspace with a run at work is not set up
  # Verified by: core/ops/setup_test.go::TestPrepareRefusesWhileARunIsAtWork
  Given a workspace with a run at work
  When the engine prepares it for a factory
  Then it writes nothing and names the run
```

### 4c. The workspace is set up
```gherkin
@AC-0710-12 @alt-4c
Scenario: A workspace that is set up is not set up again
  # Verified by: api/internal/server/setup_test.go::TestAWorkspaceThatIsSetUpIsNotSetUpAgain
  Given a workspace whose factory is valid
  When a request sets it up
  Then the package manager is not started
  And the web API says that the workspace is set up
```

### 5a. The package manager fails
```gherkin
@AC-0710-13 @alt-5a
Scenario: A set up that the package manager fails at says what it said
  # Verified by: api/internal/packages/setup_test.go::TestASetUpThatThePackageManagerFailsAtSaysWhatItSaid
  Given an empty folder and a package that is not there
  When the factory operator sets the folder up with that package
  Then the answer names the command and what the package manager said
  And no commit is made
```

### 5b. A package inside the other workspace
```gherkin
@AC-0710-14 @alt-5b @BR-0712
Scenario: The packages of a workspace are named by the path from another
  # Verified by: api/internal/packages/setup_test.go::TestLikeGivesThePackagesOfAWorkspaceAsPathsFromAnother
  Given a workspace whose apm.yml names a package beside it, a package inside it, a package of a repository and a name that starts with a dash
  When the web API names its packages for another workspace
  Then the package beside it is named by the path from the other workspace
  And the package of a repository is named as it is
  And the package inside it and the name with the dash are left out
```

### 6a. Not valid after the set up
```gherkin
@AC-0710-15 @alt-6a @BR-0707
Scenario: A set up that leaves the factory not valid reports every error
  # Verified by: api/internal/packages/setup_test.go::TestSetUpReportsAFactoryThatIsNotValid
  Given an empty folder and packages that hold no factory definition
  When the factory operator sets the folder up with them
  Then the answer says that the factory is not valid, with its errors
  And the commit is made
```

## Traceability
- Commands: `GET /setup`, `POST /setup`. At a terminal: `git init`, `apm init -y --target claude`, `apm install <package>...`, `factory packages commit`, as the guide [Start a new factory](../../start-a-new-factory.md) lists them.
- Code: `core/ops/setup.go` (`SetupOf`, `Prepare`), `api/internal/packages/setup.go` (`Desk.SetUp`, `Like`), `api/internal/view/setup.go`, `api/internal/server/setup.go`, `web/src/setup/` (the question), `web/src/live/Live.tsx`, `web/src/design/Design.tsx` (the way to the question)
- Documents: ADR-0070, ADR-0042, ADR-0050. [The set up of a workspace](../../architecture/ux/README.md#the-set-up-of-a-workspace) is a part without an artboard. Not checked: a set up with packages that the package manager fetches from a network.
