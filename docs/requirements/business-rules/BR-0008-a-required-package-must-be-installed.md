---
id: BR-0008
title: A package that a contract requires must be installed
---
# BR-0008 A package that a contract requires must be installed

## Statement
Every package that the contract of an installed package requires must also be installed, or the factory is not valid.

## Rationale
A package names under `requires` the packages it works only together with, for example because its checks read the files that their skills write (`fgc/schemas/contract.schema.yaml`, `requires`). The host rejects the installation while one of them is missing.

## Enforced by
- `fgc/schemas/contract.schema.yaml`: a contract can carry `requires`, a list of package names.
- `fgc/contract/contract.go` (`Parse`): a contract that requires its own package is rejected. Test: `fgc/contract/contract_test.go::TestParseRejectsAPackageThatRequiresItself`.
- `core/internal/assembly/assembly.go` (`requiredPackages`): a required package that is not installed is a configuration error, also when it ships no contract. Tests: `core/internal/assembly/assembly_test.go::TestAPackageThatRequiresAMissingPackageIsRejected`, `core/internal/assembly/assembly_test.go::TestARequiredPackageNeedsNoContract`, `cli/internal/cli/produce_test.go::TestAnInstallationWithAMissingPackageIsAConfigurationError`.

## Applies to
- UC-0001
- UC-0002
- UC-0003
- UC-0004
- UC-0606
- UC-0607
