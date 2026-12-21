---
id: BR-0003
title: Only an installed package can extend a step
---
# BR-0003 Only an installed package can extend a step

## Statement
Only a package that is locked and installed in the workspace can extend a step.

## Rationale
The installed set is the allow-list. The package manager distributes, versions and locks the packages, and the policy of an organisation for that package manager controls which packages a team can install.

## Enforced by
- `core/internal/apm/apm.go` (`Installed`): reads the packages that the lock lists, in its order, from the directory of installed packages. A locked package that is not installed is a configuration error. Tests: `core/internal/apm/apm_test.go::TestDiscoverReturnsContractPackagesInLockfileOrder`, `core/internal/apm/apm_test.go::TestDiscoverErrors`.
- `core/internal/assembly/assembly.go` (`Load`): the factory gets the contracts of the installed packages only.

## Applies to
- UC-0001
- UC-0002
- UC-0003
- UC-0004
- UC-0601
- UC-0605
- UC-0606
- UC-0607
