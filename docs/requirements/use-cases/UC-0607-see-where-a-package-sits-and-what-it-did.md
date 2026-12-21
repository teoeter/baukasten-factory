---
id: UC-0607
title: See where a package sits and what it did in the runs
primary_actor: factory-operator
status: implemented
---
# UC-0607 See where a package sits and what it did in the runs

## Goal
The factory operator wants to see one package at a time: which steps it extends, with which components, and how its checks did in the runs. The operator wants to know what removing it would break.

## Actors
- [factory-operator](../actors/factory-operator.md) (primary)
- [package-author](../actors/package-author.md)
- [package-manager](../actors/package-manager.md)

## Preconditions
- The person has opened the web UI, as UC-0701 describes.
- The packages are installed, and the factory definition and the installed contracts are valid.

## Main flow
1. The operator chooses a package on the map of the design.
2. The web UI marks the components of the package on the map and dims the others.
3. The web UI lists the components of the package: each with its type, the steps it sits on and the threshold of a judge. It names the packages that require this package, and where the package is installed.
4. The web UI shows how the checks of the package did in the runs: how often each failed, the mean score of a judge against its threshold, and a finding that came back, as UC-0501 and UC-0604 describe.

## Alternative flows
- 4a. The workspace has no run: the web UI says that the runs have no numbers for this package yet. The use case ends.
- 4b. The operator asks to remove the package: the web UI names the packages that require it and says that the factory will not be valid without it. When the operator confirms, the package manager removes it, as UC-0004 describes, the factory is validated, and the files of the package manager are committed, also when the factory is not valid (ADR-0050). The use case ends.
- 4c. The operator works at a terminal: `factory packages` lists the packages with their components and steps, and `factory packages <name>` shows one package with the numbers of its checks. The use case ends.

## Postconditions
- The operator saw the components of the package and their numbers.
- The packages changed only when the operator removed the package.

## Business rules
- BR-0003
- BR-0008
- BR-0218
- BR-0701
- BR-0707

## Acceptance criteria

### Main flow
```gherkin
@AC-0607-01 @main @BR-0003
Scenario: One package is shown with its components and its steps
  # Verified by: web/src/design/PackageView.test.tsx::one module is marked on the map, with its bricks, their types, their blocks and the threshold of a judge
  Given a package with a skill at one step and a judge at another
  When the operator chooses the package
  Then the map marks both components and dims the components of the other packages
  And the web UI lists both, each with its type and its step, and the threshold of the judge
```

### 4a. No run yet
```gherkin
@AC-0607-02 @alt-4a
Scenario: A package without runs shows no numbers
  # Verified by: web/src/design/PackageView.test.tsx::a module in a workspace without a run has no numbers yet
  Given a workspace without a run
  When the operator chooses a package
  Then the web UI shows its components and says that the runs have no numbers yet
```

### 4b. Remove the package
```gherkin
@AC-0607-03 @alt-4b @BR-0008 @BR-0707
Scenario: Removing a required package is announced and then reported
  # Verified by: api/internal/server/packages_test.go::TestRemovingARequiredPackageIsReportedWithTheError
  Given a package that another installed package requires
  When the operator asks to remove it
  Then the web UI names the package that requires it
  When the operator confirms
  Then the package manager removes it
  And the web UI shows that the factory is not valid, with the error
```

### 4c. At a terminal
```gherkin
@AC-0607-04 @alt-4c @BR-0701
Scenario: A command shows the packages and one package
  # Verified by: cli/internal/cli/packages_test.go::TestPackagesPrintsEachPackageWithItsComponentsAndItsSteps
  Given a package with a skill at one step and a judge at another
  When the operator asks for the packages with the command
  Then it prints the package with both components, each with its type and its step
```

## Traceability
- Commands: `factory packages` lists the packages, `factory packages <name>` shows one with the numbers of its checks. `apm uninstall`, which the web API starts (ADR-0042), then `factory packages commit`. In the web UI: the address `/design/packages/<name>`, and `Remove it`.
- Code: `core/ops/packages.go` (`Packages`, `PackageList`, `NumbersOf`), `cli/internal/cli/packages.go`. `api/internal/view/packages.go` builds the list and one package, `api/internal/packages` (`Desk.Remove`) removes one. `api/internal/server/packages.go` has the routes `GET /packages`, `GET /packages/{name}` and `DELETE /packages/{name}`. `web/src/design/PackageView.tsx`, and `web/src/map/FactoryMap.tsx` draws the packages above each step.
- Not as the artboard: `Turn it into a check` and `Read its contract` are not drawn, because no route gives a finding as a check or the text of a contract. `Pack a skill into it` is not drawn: a skill is packed into the package of the workspace, from the design.
- Documents: [UX specification](../../architecture/ux/README.md), artboards "Design: one module on the map".
