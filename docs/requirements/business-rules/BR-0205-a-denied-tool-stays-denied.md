---
id: BR-0205
title: A denied tool stays denied when a package asks for it
---
# BR-0205 A denied tool stays denied when a package asks for it

## Statement
A tool that the runner settings deny is never granted to an agent, also when a package asks for it.

## Rationale
The team that operates the factory owns the runner settings. Its denied rules keep agents from changing what lies outside the workspace, such as the installed programs and the settings of the toolchain of the user, which the checks of the gates run with.

## Enforced by
- `internal/runcfg/runcfg.go` (`Grant`): a rule in `deny_tools` is left out of the tools of the step and of the tools that the guidance needs, and is reported as refused. Test: `internal/runcfg/runcfg_test.go::TestAnAgentGetsTheToolsItsGuidanceNeedsExceptTheDeniedOnes`.
- `internal/agent/claudecli/claudecli.go` (`Args`): the denied rules go to the session as disallowed tools, so they also win over a wider allowed rule. Test: `internal/agent/claudecli/claudecli_test.go::TestDeniedToolsAreRefusedBesideTheProtectedPaths`.
- `internal/runner/runner.go` (`session`): grants the tools and reports the refused ones as an event. Test: `internal/runner/runner_test.go::TestAnAgentGetsTheToolsThatTheGuidanceOfItsStepNeeds`.

## Applies to
- UC-0006
- UC-0301
- UC-0601
