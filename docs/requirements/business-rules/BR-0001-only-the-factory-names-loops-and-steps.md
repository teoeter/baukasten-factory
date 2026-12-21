---
id: BR-0001
title: Only the factory definition names loops and steps
---
# BR-0001 Only the factory definition names loops and steps

## Statement
The loops and steps of a factory come from its factory definition alone.

## Rationale
One team predefines the loops and steps of the factory, and every feature comes from an installed package. Packages extend the steps that exist. They do not add, remove or reorder steps or loops, so the shape of the factory stays with the team that operates it.

## Enforced by
- `fgc/schemas/factory.schema.yaml`: the factory definition is the only format that declares loops and steps.
- `fgc/schemas/contract.schema.yaml`: a contract rejects unknown keys, and an entry of `extends` can only address a loop and a step by id.
- `fgc/factory/factory.go`: loads the definition and walks its steps. Test: `fgc/factory/factory_test.go::TestWalkVisitsANestedLoopBeforeItsOwnersGate`, which shows the walk order only, not the rule.
- `core/gate/resolve.go` (`UnknownAddresses`): an entry of `extends` for a step that the factory lacks never applies, and the user is warned. Tests: `core/gate/resolve_test.go::TestUnknownAddressesReportsEntriesThisFactoryCannotApply`, `cli/internal/cli/cli_test.go::TestValidateWarnsAboutExtensionsOfStepsTheFactoryLacks`.
- `core/internal/assembly/assembly.go` (`locate`): one definition is used, from the workspace or from the one installed package that ships it. Test: `core/internal/assembly/assembly_test.go::TestLoadFailsWithoutAFactoryAndWithMoreThanOne`.

## Applies to
- UC-0001
- UC-0002
- UC-0003
- UC-0004
- UC-0005
- UC-0601
- UC-0602
- UC-0605
- UC-0702
