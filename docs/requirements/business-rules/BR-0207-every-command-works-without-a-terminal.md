---
id: BR-0207
title: Every command works without a terminal and reports with an exit code
---
# BR-0207 Every command works without a terminal and reports with an exit code

## Statement
Every command except the workbench runs without a terminal, with an exit code that says how it ended.

## Rationale
The factory runs on the machine of a developer and alone in a pipeline job, where there is no terminal. The person is not part of the factory, and a pipeline reads the outcome of a command from its exit code.

## Enforced by
- `cli/internal/cli/cli.go` (`Run`, `verdict`): exit code 0 for passed or completed, 1 for a failed gate or run, 2 for a configuration error, 3 for a gate that waits for approval. Without a command and without a terminal, the help is printed. Tests: `cli/internal/cli/cli_test.go::TestGateExitsZeroWhenItPasses`, `cli/internal/cli/cli_test.go::TestGateExitsOneAndPrintsFindingsWhenItFails`, `cli/internal/cli/cli_test.go::TestValidateFailsWithoutALockfile`, `cli/internal/cli/produce_test.go::TestGateWaitsForAnApprovalWithExitCode3`, `cli/internal/cli/cli_test.go::TestWithoutACommandAndWithoutATerminalTheHelpIsPrinted`.
- `cli/internal/cli/cli.go` (`workbench`): the workbench is the one command that refuses to start without a terminal. Test: `cli/internal/cli/cli_test.go::TestTheWorkbenchNeedsATerminal`.

## Applies to
- UC-0002
- UC-0101
- UC-0102
- UC-0103
- UC-0104
- UC-0202
- UC-0203
- UC-0301
- UC-0303
- UC-0305
- UC-0311
- UC-0312
- UC-0313
- UC-0403
- UC-0404
- UC-0501
