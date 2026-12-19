---
id: BR-0004
title: A required package gives its step a blocking check
---
# BR-0004 A required package gives its step a blocking check

## Statement
Each package that a step requires must attach a blocking check to the gate of that step, or the factory is not valid.

## Rationale
A gate that no package attaches a check to passes. When a package the factory relies on is removed, or its contract names a step that this factory does not have, that gate would pass with nothing checked. Naming the package under `requires` turns the gap into a configuration error.

## Enforced by
- `fgc/schemas/factory.schema.yaml`: a step can carry `requires`, a list of package names. Test: `fgc/factory/factory_test.go::TestAStepNamesThePackagesItReliesOn`.
- `core/internal/assembly/assembly.go` (`requiredAtSteps`): a required package must be installed and must attach a check under `on_fail: block` to the gate of that step. Test: `core/internal/assembly/assembly_test.go::TestAStepRequiresABlockingCheckOfEachPackageItNames`.

## Applies to
- UC-0001
- UC-0002
- UC-0004
- UC-0005
- UC-0602
