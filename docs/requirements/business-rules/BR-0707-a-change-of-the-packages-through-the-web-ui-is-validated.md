---
id: BR-0707
title: A change of the packages through the web UI is validated before it is shown as done
---
# BR-0707 A change of the packages through the web UI is validated before it is shown as done

## Statement
After the web API added, removed or packed a package, it validates the factory and its contracts and reports every error before it says that the change is done.

## Rationale
A package that is installed and not valid stops every later run (BR-0008). The person who made the change must see that at once, and not when the next run starts.

## Enforced by
- `api/internal/packages` (`Desk.change`): after the package manager ran, it opens the workspace again through `core/ops` and puts every error into the answer, before the change is committed (ADR-0042, ADR-0050). `Desk.Install`, `Desk.Remove` and `Desk.Pack` all go through it. `Desk.SetUp` validates and commits the same way, through `Desk.settle`.
- `web/src/design/GatePanel.tsx` (`Outcome`): says that the factory is valid, or lists every error and says that no run starts.
- `api/internal/packages/packages_test.go::TestInstallReportsAFactoryThatIsNotValidAndStillCommits`, `api/internal/packages/setup_test.go::TestSetUpReportsAFactoryThatIsNotValid`, `api/internal/packages/packages_test.go::TestRemoveTakesAPackageAwayAndReportsAFactoryThatIsNotValid`, `api/internal/server/packages_test.go::TestAPackageThatNeedsAMissingPackageShowsTheErrorAndNoRunStarts`, `web/src/design/GatePanel.test.tsx::a change that leaves the factory not valid lists every error and what the package manager warned of`

## Applies to
- UC-0605
- UC-0606
- UC-0607
- UC-0710
