---
id: BR-0112
title: Running all gates stops at the first gate that does not pass
---
# BR-0112 Running all gates stops at the first gate that does not pass

## Statement
When the gates run in the order of the factory, no gate runs after the first gate that did not pass, whether that gate failed or waits for an approval.

## Rationale
Not recorded.

## Enforced by
- `cli/internal/cli/cli.go` (`runCmd`, `verdict`): the loop over the steps in the order of the factory breaks at the first gate whose verdict is not pass, and its verdict sets the exit code, 1 for a failed gate and 3 for a gate that waits for approval. Tests: `cli/internal/cli/cli_test.go::TestRunStopsAfterTheFirstFailedGate`, `cli/internal/cli/produce_test.go::TestGateWaitsForAnApprovalWithExitCode3`.

## Applies to
- UC-0103
- UC-0104
