---
id: ADR-0062
title: The judges of the review score the change, and not the workspace
status: accepted
date: 2026-12-21
source: design
---
# ADR-0062 The judges of the review score the change, and not the workspace

## Context
A loop can go back when a gate fails (ADR-0061). That repairs a run only when some step of the run may repair what the gate finds. The gate of `outer/review` of a run in the example `orders` showed on 2026-12-21 that this did not hold, for three reasons.

- `code-review/code-quality` and `spec-as-code/business-wording` read every file that their patterns match. Of 19 findings on the code, 18 named code and use cases of earlier changes. No agent of a change for a todo list should repair the code of the orders.
- `code-review/scope` read `app/**/*.go` only. The request asked for a React application, the change held one under `app/web/`, and the judge reported that it was missing.
- `spec-as-code/intent-coverage` asks that each constraint of the request is in a use case or a rule. `spec-as-code/business-wording` and the skill of the package ask that no implementation term is in a specification. A request that names a framework can pass only one of the two. A run that was continued on 2026-12-21 went back to `outer/specify`, repaired the wording, and then failed `intent-coverage` at that gate.

## Decision
A judge of the review scores what the change did.

- `business-wording` reads only the specifications that the change wrote or edited (`only: changed`).
- `code-quality` still reads every use case, every rule and all of the Go code, so that it can follow a flow. It is given the diff of the change, and its rubric says to score only the code and the tests that the diff touched.
- The rubric of `code-quality` also says to read the acceptance scenarios under `app/acceptance/` as it reads the specs, and to report nothing about them. They passed their own judge at `outer/scenarios`, and the review protects them, so no agent of the review can repair such a finding. It says too that product code in another language than Go is not given to the judge and is not reported as missing. The continued run of 2026-12-21 reached the review with a web application in JavaScript, and `code-quality` scored 0.40: one finding said that the change holds no product code, and eight were about the scenarios.
- `scope` reads every changed file under `app/`, in whatever language.
- A constraint of a request on how the software is built or delivered is not part of a specification. The rubric of `intent-coverage` does not ask for it and counts it as beyond the request when a specification states it. The skill of `spec-as-code` says to leave it out. The instruction for the plan says that the plan carries it under `Design`. `scope` looks for it in the change.
- The instruction of the review says to repair only what the change wrote or edited.
- The judge of the scenarios follows the same rule, although its gate is `outer/scenarios` and not the review. `go-acceptance/scenario-fidelity` is given the diff, and its rubric says to score only the scenarios that the diff touched. The run of 2026-12-21, continued the same day, failed that gate in part because two use cases of earlier changes have no scenarios. The validator `scenario-coverage` holds each flow of each changed use case to a scenario, so the judge reports a missing scenario only beside scenarios of the change.
- An agent can put a file of an earlier change back as it was. A file that differs from the commit the run started from counts as part of the change, so an edit that should not have been made must be undone exactly. An agent does not see the committed file and cannot do that by hand: a run on 2026-12-21 went back to `outer/specify` to undo such an edit, and its agent rewrote the use case from memory three times. The skill of `spec-as-code` now asks for `git status`, `git diff` and `git restore specs/*`, and the instructions of `go-tdd` for the code and of `code-review` ask for the same with `git restore app/*`. A finding of `intent-coverage` says when a file must be put back and not rewritten.

## Consequences
- A finding at the review is one that a step of the run can repair, so a return can end in a gate that passes.
- A fault in code of an earlier change is no longer found by the review of a later change. It is found when a change touches that code.
- `code-quality` depends on the judge keeping to its rubric: a model can still report a file that the diff does not touch. `only: changed` would enforce it, but then the judge would not see the use case of code that a change repairs.
- `scope` now reads files that are not Go. A workspace keeps what a package manager fetches, such as `node_modules/`, out of version control, or the judge is given it.
- An agent of these steps now has three git commands. `git restore` only puts a file back to its committed state, below `specs/` or `app/`. An agent that restores a protected file, such as an acceptance scenario, ends the run for integrity (BR-0302), as any other change to it does.
- No gate of `go-factory` runs code that is not Go, and no agent of it may fetch the packages of another language. `scope` sees such code, `code-quality` does not, and it is tested only where a Go test starts its tests. A person must then put those packages into the workspace, as in the run of 2026-12-21, where `npm install` was run by hand.

## Alternatives
- Give `code-quality` only the changed files. Not taken: the use case of repaired code is then missing, and the samples of the evals rely on specifications that the change does not touch.
- Ask for the technology of a request in a business rule and let `business-wording` allow it. Not taken: the skill and the rubric of the wording say that a specification holds no implementation term, and a domain expert cannot confirm such a rule.
- Leave the judges as they are and let the run use up its returns. Not taken: each return costs a pass of the loop and ends at the same findings.

## Evidence
- `packages/spec-as-code/contract.yaml` (`business-wording`), `packages/spec-as-code/checks/intent-coverage/rubric.md`, `packages/spec-as-code/.apm/skills/spec-as-code/SKILL.md`
- `packages/code-review/contract.yaml` (`code-quality`, `scope`), `packages/code-review/checks/code-quality/rubric.md`, `packages/code-review/.apm/instructions/code-review.instructions.md`
- `packages/go-tdd/.apm/instructions/go-tdd-plan.instructions.md`
- `packages/go-acceptance/contract.yaml` (`scenario-fidelity`), `packages/go-acceptance/checks/scenario-fidelity/rubric.md`
- `evals/eval_test.go::TestJudges` gives samples to `code-quality`, `scope`, `intent-coverage` and `scenario-fidelity`. It was not run with a model after this change, and no sample shows yet that a judge leaves the code of an earlier change alone.
