---
id: BR-0213
title: The record of a run names the person who started, stopped or continued it
---
# BR-0213 The record of a run names the person who started, stopped or continued it

## Statement
The record of a run keeps the name of the person for each start, each stop and each continuation of the run, and for each time a person leaves the run as it is. For a continuation it also says whether the run went on with its gate or with its work.

## Rationale
In the web UI more than one person works with the same run. The record must say who did what. The name is what the environment of the operator gives: it is not authentication by the factory, as BR-0402 says for an approval.

## Enforced by
- `core/runner/runner.go`, `Runner.Run` and `execution.note`: the record of a run gets an act for each start, each continuation and each stop, with the name that the face gave in `Options.By` or in the request to stop (ADR-0036). The engine does not check the name.
- `core/ops/waiting.go` (`Leave`): the act `left` names the person who left a run. An act of a continuation says with `work` that it started with the work of the step (ADR-0040).
- `cli/internal/cli`: the flag `--by` of `factory produce`, `factory stop` and `factory leave`. `api/internal/runs`: the name of the person of the request.
- `core/runner/stop_test.go::TestARunAskedToStopAfterItsStepStopsWhenTheStepPassed`, `api/internal/server/control_test.go::TestARunIsStartedStoppedAfterItsStepAndContinuedEachUnderAName`, `api/internal/server/decide_test.go::TestARunThatIsLeftFailedWaitsForNobody`

## Applies to
- UC-0307
- UC-0308
- UC-0310
- UC-0701
