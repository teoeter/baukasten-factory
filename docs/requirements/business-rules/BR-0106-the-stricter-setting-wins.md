---
id: BR-0106
title: The stricter setting wins when a check is reached twice
---
# BR-0106 The stricter setting wins when a check is reached twice

## Statement
A check that one package attaches to one gate more than once runs once, with the stricter value of each setting.

## Rationale
Not recorded.

## Enforced by
- `internal/gate/resolve.go` (`Resolve`): a check is keyed by package and id. A second entry raises `warn` to `block` and `skip` to `fail`, never the other way. Tests: `internal/gate/resolve_test.go::TestResolveRunsACheckOncePerPackageAndBlockWins`, `internal/gate/resolve_test.go::TestResolveCarriesOnEmptyAndFailWinsOverSkip`.

## Applies to
- UC-0102
- UC-0602
