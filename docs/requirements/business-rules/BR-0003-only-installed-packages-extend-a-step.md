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
- `internal/apm/apm.go` (`Installed`): reads the packages that the lock lists, in its order, from the directory of installed packages. A locked package that is not installed is a configuration error. Tests: `internal/apm/apm_test.go::TestDiscoverReturnsContractPackagesInLockfileOrder`, `internal/apm/apm_test.go::TestDiscoverErrors`.
- `internal/assembly/assembly.go` (`Load`): the factory gets the contracts of the installed packages only. Test: `internal/apm/apm_test.go::TestTheProjectInstallationIsAFactoryBuiltFromPackages`.

## Applies to
None.
