---
id: ADR-0048
title: The factory commits a settings file that a person saved through it
status: accepted
date: 2026-12-20
source: design
---
# ADR-0048 The factory commits a settings file that a person saved through it

## Context
The web UI lets a person save settings that are files of the workspace: the cost limits in the runner settings, later the rules of the notifications, a packed skill, and through the package manager `apm.yml` and `apm.lock.yaml`. Each is then a change that is not committed. A new run refuses such a workspace (BR-0208), and a release would carry the file into the commit of a change it does not belong to (ADR-0015). Open item O-40 asked who commits such a file: the factory, or a person at a terminal.

## Decision
The factory commits the file it wrote. The operation that writes a settings file for a person makes one commit that holds only that file. The author of the commit is the person who saved. The message says what was set and that the factory wrote it.

The operation is one of the engine, so that a command does the same as the web UI (ADR-0034). The first one writes the cost limits: `factory limits`.

The commit is made only where it is needed and safe:

- A workspace outside a repository gets the file and no commit.
- A file that version control ignores gets no commit.
- A file that already has changes that are not committed is not written. The person commits or discards them first, so that the commit of the factory never carries the edits of another hand.
- Other changes of the workspace, staged or not, stay as they are. The commit names only the one file.
- When the commit fails, the file is put back as it was and the operation reports the error of version control. Nothing is saved by half.
- Nothing is pushed. The branch and its remote belong to the person.

When the name of the person is the user name of version control on the machine, the commit has the identity of version control. When the operator's environment names another person (ADR-0036), that name is the author, without an email address, and the identity of version control is the committer.

The runner settings are a protected path: a session ends its run when the file changes under it. So the operation refuses to write the runner settings while a run of the workspace is at work.

The user decided this on 2026-12-20, with the words "Factory commits it".

## Consequences
- A person can save the limits and start a run at once. The workspace has no change that is not committed.
- The history of the repository shows each change of a setting as a commit of its own, with the person who made it.
- The factory now makes commits outside a release. ADR-0015 still holds for a change: a run ends with one commit that a package makes. This decision covers only a settings file that a person saved through the factory.
- The commit is on the branch that is checked out, also while a run waits with its work not committed. The run keeps the commit it started from, so the settings file then counts as a change since that commit, as it does when a person edits it by hand.
- A repository that refuses the commit, for example through a hook or without an identity, keeps its settings as they were, and the person reads why.
- Each later operation that writes a file for a person uses the same step: the rules of the notifications, a packed skill, the files of the package manager.

## Alternatives
- The web API only writes the file, and a person commits it. Not taken: `New run` would be refused until someone commits at a terminal, and a release could carry the file.
- Keep the limits in a file below `.factory/` that is never committed. Not taken: the limits would not travel with the repository to a pipeline or a colleague, and the files of the package manager would still need an answer.
- Let the web API call version control itself. Not taken: a command would not do the same, and the web API writes nothing into the workspace (ADR-0034, ADR-0037).

## Evidence
- `docs/requirements/business-rules/BR-0217-a-settings-file-that-the-factory-writes-is-committed-alone.md`
- `docs/requirements/use-cases/UC-0504-see-the-costs-of-a-run-and-of-all-runs.md`
- `docs/requirements/use-cases/UC-0308-raise-the-cost-limit-of-a-run-that-stopped-at-it.md`
- `core/ops/limits.go` (`SetLimits`, `commit`), `core/internal/runcfg/budgets.go` (`SetBudgets`), `cli/internal/cli/costs.go` (`factory limits`), `api/internal/runs/limits.go`
- `core/ops/limits_test.go::TestSetLimitsWritesTheRunnerSettingsAndCommitsThatFileAlone`, `core/ops/limits_test.go::TestSetLimitsOfThePersonOfVersionControlCommitsAsThatPerson`, `core/ops/limits_test.go::TestSetLimitsPutsTheFileBackWhenTheCommitFails`
