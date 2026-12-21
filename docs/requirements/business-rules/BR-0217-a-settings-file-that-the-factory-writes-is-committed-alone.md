---
id: BR-0217
title: A settings file that the factory writes for a person is committed alone
---
# BR-0217 A settings file that the factory writes for a person is committed alone

## Statement
When the factory writes a settings file of the workspace for a person, it commits that file alone, with the person as author, in a workspace under version control. It does not write a file that already has changes that are not committed, and it puts the file back when the commit fails. It does not write the runner settings while a run of the workspace is at work.

## Rationale
A run starts only from a workspace without changes that are not committed (BR-0208), and a release carries every change of the workspace. A settings file that stays uncommitted would block the next run or end up in the commit of a change it does not belong to. The runner settings are a protected path, so a session would end its run when they change under it.

## Enforced by
- `core/ops/limits.go` (`SetLimits`, `commit`): writes the three cost limits to the runner settings of the workspace and, in a repository, commits that file alone with the person as author (ADR-0048). It writes nothing over a file that has changes that are not committed, or while the record of a run says that the run is at work. When the commit fails, the file and the index are put back. A workspace outside a repository and a file that version control ignores get no commit.
- `core/internal/runcfg/budgets.go` (`SetBudgets`): changes only the lines of the three keys, so that every other setting and every comment stays.
- `cli/internal/cli/costs.go`: `factory limits`. `api/internal/runs/limits.go` (`SetLimits`): the route `PUT /limits`, which also refuses while a run of the web API is at work.
- `core/ops/limits_test.go::TestSetLimitsWritesTheRunnerSettingsAndCommitsThatFileAlone`, `core/ops/limits_test.go::TestSetLimitsDoesNotWriteOverSettingsThatAreNotCommitted`, `core/ops/limits_test.go::TestSetLimitsIsRefusedWhileARunIsAtWork`, `core/ops/limits_test.go::TestSetLimitsPutsTheFileBackWhenTheCommitFails`, `core/ops/limits_test.go::TestSetLimitsDoesNotCommitAFileThatVersionControlIgnores`, `api/internal/server/costs_test.go::TestTheLimitsAreSavedAndCommittedAloneWithThePersonAsAuthor`

- `core/ops/save.go` (`SaveFile`): writes a settings file whose content a face gives, such as the rules of the notifications, and commits it alone with the same refusals (ADR-0053). `cli/internal/cli/save.go`: `factory save`.
- `core/ops/save_test.go::TestSaveFileWritesASettingsFileAndCommitsItAloneWithThePersonAsAuthor`, `core/ops/save_test.go::TestSaveFileDoesNotWriteOverChangesThatAreNotCommittedOrUnderARunAtWork`, `core/ops/save_test.go::TestSaveFilePutsTheFileBackWhenTheCommitFails`

## Applies to
- UC-0006
- UC-0308
- UC-0504
- UC-0704
