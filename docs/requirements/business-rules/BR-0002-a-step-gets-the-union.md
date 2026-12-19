---
id: BR-0002
title: A step gets the union of what the packages give it
---
# BR-0002 A step gets the union of what the packages give it

## Statement
A step gets the union of what the installed packages give it, with no override between packages.

## Rationale
No central place lists what a step loads or what its gate checks. Packages combine by addition, so teams can extend a factory they do not own without a change to it, and no package can override or remove the contribution of another. The order of the packages in the lock decides only the sequence.

## Enforced by
- `internal/step/step.go` (`Resolve`): the brief of a step collects the instructions, skills, actions and tools of every installed package. Tests: `internal/step/step_test.go::TestResolveCollectsInPackageThenEntryThenListedOrder`, `internal/step/step_test.go::TestTheBriefNamesTheToolsItsGuidanceNeeds`.
- `internal/gate/resolve.go` (`Resolve`): the gate of a step collects the checks of every installed package. Test: `internal/gate/resolve_test.go::TestResolveFollowsPackageThenEntryThenListedOrder`.

## Applies to
- UC-0001
- UC-0003
- UC-0004
- UC-0101
- UC-0102
- UC-0601
