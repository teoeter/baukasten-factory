---
id: BR-0218
title: A change of the packages that the factory commits is one commit of the files of the package manager
---
# BR-0218 A change of the packages that the factory commits is one commit of the files of the package manager

## Statement
When the factory commits a change of the packages for a person, it makes one commit, with the person as author, that holds only the files of the package manager and the packages of the workspace that the change wrote.

## Rationale
A run starts only from a workspace without changes that are not committed (BR-0208). A change of the packages that stays uncommitted would block the next run, and the next change of the packages too. The commit must not carry the edits of another hand: ADR-0048, ADR-0050.

## Enforced by
- `core/ops/packages.go` (`CommitPackages`): makes one commit of `apm.yml`, `apm.lock.yaml`, the files that the lock file names as put into the workspace, in the lock file of the last commit and in the one now, and the folders that the caller names (ADR-0050). It commits also when the factory is not valid, and its message says so. When version control refuses the commit, the files stay.
- `core/ops/packages.go` (`PackagesFree`): refuses a change through the factory while a run is at work, and while one of those files has changes that are not committed.
- `cli/internal/cli/packages.go`: `factory packages commit`. `api/internal/packages` (`Desk.change`): every route that changes the packages checks first and commits after.
- `core/ops/packages_test.go::TestCommitPackagesCommitsTheFilesOfThePackageManagerAlone`, `core/ops/packages_test.go::TestCommitPackagesTakesTheFilesOfARemovedPackageAndOfAPackedSkill`, `core/ops/packages_test.go::TestCommitPackagesCommitsAFactoryThatIsNotValidAndSaysSo`, `core/ops/packages_test.go::TestCommitPackagesLeavesTheFilesWhenTheCommitFails`, `core/ops/packages_test.go::TestPackagesFreeRefusesFilesThatAreNotCommittedAndARunAtWork`, `api/internal/packages/packages_test.go::TestInstallAddsAPackageValidatesAndCommitsTheChangeAlone`

## Applies to
- UC-0605
- UC-0606
- UC-0607
