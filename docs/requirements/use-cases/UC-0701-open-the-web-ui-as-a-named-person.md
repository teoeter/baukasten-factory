---
id: UC-0701
title: Open the web UI as a person the operator names
primary_actor: requester
status: implemented
---
# UC-0701 Open the web UI as a person the operator names

## Goal
A person wants to work with the factory in a browser, and wants every action to be recorded under their own name. The operator wants only the people of the operator to reach the factory, without a login that the factory keeps.

## Actors
- [requester](../actors/requester.md) (primary)
- [sign-in-proxy](../actors/sign-in-proxy.md)
- [factory-operator](../actors/factory-operator.md)
- [version-control](../actors/version-control.md)

## Preconditions
- The web API runs for one workspace.
- The packages are installed in that workspace.

## Main flow
1. The person opens the web UI through the environment of the operator.
2. The sign-in proxy signs the person in and names the person to the web API with every request.
3. The web UI shows the name of the person and the views of the factory: the live run, the inbox, the design and the costs. It shows them in the light theme.
4. The person acts, and the factory records each action with that name.

## Alternative flows
- 2a. The web API runs on the local machine and no proxy stands before it: the web API takes the name of the person from the settings of version control. The flow continues at step 3.
- 2b. A request that changes the factory or a run reaches the web API without the name of a person: the web API refuses it and changes nothing. The use case ends.
- 2c. The operator starts the web API on an address that other machines can reach and names no header for the person: the web API does not start, and says why. The use case ends.
- 2d. A page of another site sends a request that changes the factory or a run, or a request names a host that is not the local machine while no proxy stands before the web API: the web API refuses it and changes nothing. The use case ends.
- 3a. The person switches to the dark theme: the web UI shows every view in the dark theme and keeps the choice in that browser. The flow continues at step 4.
- 3b. The factory definition or an installed contract is not valid: the web UI shows every error and offers no new run. The use case ends.

## Postconditions
- The person sees the factory of the workspace.
- Every action of the person is recorded with the name that the environment of the operator gave.

## Business rules
- BR-0213
- BR-0701
- BR-0702
- BR-0703
- BR-0708

## Acceptance criteria

### Main flow
```gherkin
@AC-0701-01 @main @BR-0213 @BR-0702
Scenario: A person whom the proxy names sees the factory and acts under that name
  # Verified by: api/internal/server/control_test.go::TestARunIsStartedStoppedAfterItsStepAndContinuedEachUnderAName
  Given a web API behind a sign-in proxy that names the person in a header
  When the person opens the web UI
  Then the web UI shows that name and the views of the factory in the light theme
  When the person stops a run
  Then the record of the run names that person
```

### 2a. On the local machine
```gherkin
@AC-0701-02 @alt-2a @BR-0702
Scenario: On the local machine the name comes from version control
  # Verified by: api/internal/person/person_test.go::TestOfTakesTheNameOfVersionControlWithoutAHeader
  Given a web API that listens on the local machine only, without a header for the person
  When a person opens the web UI
  Then the web UI shows the user name of version control as the person
```

### 2b. No name
```gherkin
@AC-0701-03 @alt-2b @BR-0702
Scenario: A request without a person is refused
  # Verified by: api/internal/server/control_test.go::TestARequestThatChangesSomethingWithoutAPersonIsRefused
  Given a web API that takes the person from a header
  When a request to start a run comes without that header
  Then the web API refuses the request
  And nothing is recorded
```

### 2c. An open address without a proxy
```gherkin
@AC-0701-04 @alt-2c @BR-0703
Scenario: The web API does not listen openly without a sign-in proxy
  # Verified by: api/cmd/factory-api/main_test.go::TestAnAddressThatOthersReachIsRefusedWithoutTheHeaderOfThePerson
  Given no header for the person
  When the operator starts the web API on an address that other machines can reach
  Then the web API does not start
  And it says that the header of the person must be named
```

### 2d. A request of another site
```gherkin
@AC-0701-07 @alt-2d @BR-0708
Scenario: A request that another site sent is refused
  # Verified by: api/internal/server/control_test.go::TestARequestThatAnotherSiteSentIsRefused
  Given a web API on the local machine and a run that is at work
  When a page of another site asks the web API to stop the run
  Then the web API refuses the request
  And the record of the run holds no request to stop
```

### 3a. The dark theme
```gherkin
@AC-0701-05 @alt-3a
Scenario: The dark theme stays after a reload
  # Verified by: web/src/app/theme.test.ts::the choice that was kept is the theme at the start
  Given the web UI in the light theme
  When the person switches to the dark theme and opens the web UI again
  Then the web UI shows the dark theme
```

### 3b. The factory is not valid
```gherkin
@AC-0701-06 @alt-3b
Scenario: A factory that is not valid offers no new run
  # Verified by: web/src/live/Live.test.tsx::a factory that is not valid shows every error and no map
  Given a workspace whose contract is not valid
  When a person opens the web UI
  Then the web UI shows the error of the contract
  And it offers no new run
```

## Traceability
- Commands: `factory-api --workspace <folder> --listen <address> --user-header <header> --web <folder>`.
- Code: `api/cmd/factory-api` checks the address. `api/internal/person` names the person. `web/src/app` is the header, the four views and the theme.
- Code of the names: `api/internal/server` asks for the person before each route that changes something and checks where the request comes from. `core/runner` records the name with each start, stop and continuation.
- Not built yet: the views inbox, design and costs say which phase builds them.
- Documents: [UX specification](../../architecture/ux/README.md), artboards "Live: the factory as one map", "Live, dark theme". ADR-0036 says why the factory has no login.
