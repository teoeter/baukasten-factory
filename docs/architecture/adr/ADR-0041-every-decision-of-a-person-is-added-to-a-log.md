---
id: ADR-0041
title: Every decision of a person is added to a log
status: accepted
date: 2026-12-19
source: design
---
# ADR-0041 Every decision of a person is added to a log

## Context
An approval is a file for one check of one gate, bound to the content of its files (ADR-0014). A new decision at the same check replaces the file. The UX specification shows a record of decisions: every approval and rejection, also the one that no longer counted after a file changed.

## Decision
Each decision is also added as one line to a log below `.factory/approvals/`, the file `decisions.jsonl`: the time, the person, the decision, the run, the gate, the check, the number of files, their digest and the reason. The run is the one that waited at the gate. It is empty when a person decided at a gate that no run waited at. The gate still reads the one file of its check, as ADR-0014 says. The log is only read by people. An operation of `core/ops` reads it, and the command `factory decisions` prints it.

The file of a check also names each file that the decision covers, with a digest of its own. The gate does not read these: it compares the one digest of all files. A face reads them to say which files changed after a decision.

A face can give the digest that the person saw with a decision. The operation then records nothing for a check whose files have another digest now, and says so: a person never approves content that they did not have in view.

The user accepted this decision on 2026-12-20.

## Consequences
- A person can read who decided what and for which content, after later decisions.
- The log is below `.factory/`, a protected path, and git ignores it. It lives as long as the workspace does. A team that needs it for longer must keep it elsewhere.
- Decisions from before this change are not in the log. Only the newest of each check can be read from its file, and it names no single files.
- The log says that an approval no longer counted only through what follows: a later decision at the same check for another digest, or files that differ now. It keeps no time of the change of a file.

## Alternatives
- Read the history from the records of the runs. Not taken: a run records the verdict of an approval check, not each decision of a person.
- Keep the log in the web API. Not taken: a decision at a terminal would be missing (ADR-0034).

## Evidence
- `docs/requirements/business-rules/BR-0407-every-decision-of-a-person-is-kept.md`
- `docs/requirements/use-cases/UC-0407-read-the-record-of-decisions.md`
- `core/check/approval.go` (`Decided`, `LogDecision`, `Decisions`, `Approval.Files`), `core/ops/approve.go` (`Decision.Expect`, `StaleError`, `Decisions`)
- `cli/internal/cli/decide.go` (`factory decisions`), `api/internal/view/decision.go` (`Decisions`)
- `core/ops/decisions_test.go::TestEveryDecisionIsAddedToTheLogAlsoASecondAtTheSameCheck`, `core/ops/decisions_test.go::TestADecisionForFilesThatChangedSinceThePersonReadThemIsNotRecorded`
