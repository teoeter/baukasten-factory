---
id: UC-0606
title: Add a package from a marketplace
primary_actor: factory-operator
status: implemented
---
# UC-0606 Add a package from a marketplace

## Goal
The factory operator wants to see which packages a marketplace offers and which of them are in the factory, and to add some of them to the factory without leaving the web UI.

## Actors
- [factory-operator](../actors/factory-operator.md) (primary)
- [package-manager](../actors/package-manager.md)

## Preconditions
- The person has opened the web UI, as UC-0701 describes.
- The package manager is installed on the machine of the web API.

## Main flow
1. The operator opens the marketplace.
2. The web UI lists the marketplaces that the package manager knows, and their packages. Each package has its name, its description and whether it is in the factory. A package that is in the factory also has what it adds and the steps it sits on.
3. The operator selects packages that are not in the factory.
4. The web UI names the packages that it will add, and says that their steps show when they are in the factory: a marketplace does not give the contract of a package (ADR-0042).
5. The operator confirms.
6. The factory has the package manager install the packages, as UC-0004 describes, validates the factory and its contracts, and commits the files of the package manager.
7. The web UI shows the components on the map and says that the factory is valid.

## Alternative flows
- 2a. The operator gives the address of a marketplace: the package manager registers it, and the web UI lists its packages. The flow continues at step 3.
- 2b. The address has no valid form, or the marketplace is connected already, or the package manager cannot read it: the web UI says which, and nothing changes. The flow continues at step 2.
- 2c. The operator types a text, or asks only for the packages that are not in the factory: the web UI shows the packages that match, and says so when none does. The flow continues at step 3.
- 5a. A run of the workspace is at work, or the files of the package manager have changes that are not committed: the web UI says which, and nothing changes. The use case ends.
- 6a. The package manager fails: the web UI shows its message. The flow continues at step 3.
- 6b. The factory or a contract is not valid after the install, for example because a package that a contract requires is missing: the web UI shows every error, and no run starts until the factory is valid. The use case ends.

## Postconditions
- The packages are installed and locked, and their components are on their steps.
- The factory and its contracts are valid.

## Business rules
- BR-0003
- BR-0008
- BR-0218
- BR-0707

## Acceptance criteria

### Main flow
```gherkin
@AC-0606-01 @main @BR-0003 @BR-0218 @BR-0707
Scenario: A package of a marketplace is added and its components are on the map
  # Verified by: api/internal/server/packages_test.go::TestAPackageOfAMarketplaceIsAddedAndItsComponentsAreOnTheMap
  Given a valid factory and a marketplace with a package that is not in the factory
  When the operator selects the package and confirms
  Then the package manager installs it
  And the factory and its contracts are valid
  And one commit holds the files of the package manager, with the operator as author
  And the map shows the components of the package on the steps that its contract names
```

### 2a. Connect a marketplace
```gherkin
@AC-0606-02 @alt-2a
Scenario: A marketplace is connected by its address
  # Verified by: api/internal/server/packages_test.go::TestAMarketplaceIsConnectedByItsAddressAndOnlyOnce
  Given the marketplace view
  When the operator gives the address of a marketplace that the package manager can read
  Then the web UI lists that marketplace and its packages
```

### 2b. An address that cannot be used
```gherkin
@AC-0606-03 @alt-2b
Scenario: An address that cannot be used changes nothing
  # Verified by: web/src/design/Marketplace.test.tsx::a marketplace is connected by its address, and one that is connected already says so
  Given the marketplace view with one marketplace
  When the operator gives the address of that marketplace again
  Then the web UI says that it is connected already
  And the list of marketplaces does not change
```

### 2c. Find a package
```gherkin
@AC-0606-04 @alt-2c
Scenario: The packages can be narrowed
  # Verified by: web/src/design/Marketplace.test.tsx::the packages can be narrowed by a text and to the ones that are not in the factory
  Given a marketplace with packages in the factory and packages not in it
  When the operator asks for the packages that are not in the factory
  Then the web UI shows only those
```

### 5a. The packages cannot change now
```gherkin
@AC-0606-07 @alt-5a @BR-0218
Scenario: Files of the package manager that are not committed stop the change
  # Verified by: api/internal/server/packages_test.go::TestPackagesChangeOnlyForAPersonAndNotOverFilesThatAreNotCommitted
  Given a workspace whose apm.yml has a change that is not committed
  When the operator adds a package
  Then the web UI says that apm.yml has changes that are not committed
  And the package manager is not started
```

### 6a. The install fails
```gherkin
@AC-0606-05 @alt-6a
Scenario: A failed install shows the message of the package manager
  # Verified by: api/internal/server/packages_test.go::TestAFailedInstallShowsTheMessageOfThePackageManager
  Given a package that the package manager cannot fetch
  When the operator adds it
  Then the web UI shows the message of the package manager
  And it does not say that the package was added
```

### 6b. Not valid after the install
```gherkin
@AC-0606-06 @alt-6b @BR-0008 @BR-0707
Scenario: A package that needs a missing package shows the error
  # Verified by: api/internal/server/packages_test.go::TestAPackageThatNeedsAMissingPackageShowsTheErrorAndNoRunStarts
  Given a package whose contract requires a package that is not installed
  When the operator adds it
  Then the web UI shows that the required package is missing
  And it offers no new run
```

## Traceability
- Commands: `apm marketplace list`, `apm marketplace add`, `apm marketplace browse` and `apm install <package>@<marketplace>`, which the web API starts (ADR-0042), then `factory packages commit`. In the web UI: the address `/design/marketplace`, and `Add to the factory`.
- Code: `api/internal/packages` (`Desk.Marketplaces`, `Desk.Connect`, `Desk.Browse`, `Desk.Install`) starts `apm` and reads its tables. `core/ops/packages.go` (`PackagesFree`, `CommitPackages`) checks and commits the change. `api/internal/server/packages.go` has the routes `GET` and `POST /marketplaces`, `GET /marketplaces/{name}/packages` and `POST /packages`. `web/src/design/Marketplace.tsx`.
- Not as the artboard: a package that is not in the factory shows its name, its version and its description, and no bricks and no blocks. A marketplace does not give the contract of a package (ADR-0042). So no block is marked in yellow before a package is added.
- Documents: [UX specification](../../architecture/ux/README.md), artboards "Design: browse the marketplace and add packages". ADR-0042 says why the web API starts the package manager.
