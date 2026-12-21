---
id: BR-0222
title: A workspace holds one run at work
---
# BR-0222 A workspace holds one run at work

## Statement
No run starts or continues in a workspace while another run is at work in that workspace.

## Rationale
Two runs in one workspace write the same files, and the release of one would commit the change of the other. ADR-0063 lets several runs work at once only in a workspace each. ADR-0065 says how a run at work is told from a dead one.

## Enforced by
- `core/journal/lock.go` (`Acquire`, `AtWork`): a lock file in the run store that the operating system frees when the program ends. Tests: `core/journal/lock_test.go::TestAWorkspaceGivesItsLockToOneRun`, `core/journal/lock_test.go::TestTheLockOfAProgramThatEndedIsFree`.
- `core/runner/runner.go` (`Run`, `Admit`): the runner asks for the lock before it starts or continues a run, and gives it back when the run ends, stops or waits. Tests: `core/runner/admit_test.go::TestTheRunnerHoldsTheLockUntilTheRunEnds`, `core/runner/admit_test.go::TestARunnerThatIsRefusedStartsNoSession`.
- `core/ops/admit.go` (`Free`, `admit`) and `core/ops/ops.go` (`start`): a run that is refused leaves no record. Tests: `core/ops/admit_test.go::TestASecondRunInTheSameWorkspaceIsRefused`, `core/ops/admit_test.go::TestAContinuedRunIsRefusedWhileAnotherRunIsAtWork`, `core/ops/admit_test.go::TestARunThatWaitsHoldsNoLock`, `cli/internal/cli/runworkspace_test.go::TestProduceRefusesASecondRunInTheWorkspace`.
- The runner also refuses a run whose record is in another workspace than the one it works in.
- On a system without such locks (`core/journal/lock_other.go`, which is Windows) every run is let through, and only the web API holds the rule, for the runs of its own process.

## Applies to
- UC-0301
- UC-0311
- UC-0312
- UC-0313
- UC-0707
