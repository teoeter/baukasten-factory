---
id: ADR-0053
title: The engine writes a settings file that a face hands it
status: accepted
date: 2026-12-21
source: design
---
# ADR-0053 The engine writes a settings file that a face hands it

## Context
The rules of the notifications are a file of the workspace (ADR-0037). The web API writes no file of the workspace: the engine writes it and commits it alone, so that a command does the same (ADR-0034, ADR-0048). But the engine knows no notification (ADR-0044), so it cannot make the content of that file, as it makes the cost limits in the runner settings.

## Decision
The engine has one operation that writes a settings file whose content the caller gives: `ops.SaveFile`, with the command `factory save <file>`, which reads the content from standard input. The operation knows nothing about the content. The caller checks it before.

Without content, the operation keeps the file as it is in the workspace: a person edited it by hand. The changes are then the person's own, so they are committed, and they stay when the commit fails.

The file is a plain file name at the root of the workspace. The operation follows ADR-0048: it writes nothing over a file that has changes that are not committed, it writes nothing while a run of the workspace is at work, it commits the file alone with the person as author, and it puts the file back when the commit fails. Outside a repository, and for a file that version control ignores, it writes the file and makes no commit.

It does not write the files that have an operation of their own, or that the engine reads as its own: the factory definition, the runner settings, and the two files of the package manager.

## Consequences
- The web API saves the rules of the notifications without writing a file itself, and a person at a terminal saves a file they edited with the same operation.
- The engine stays without a word about notifications.
- The operation is refused while a run is at work, also when the file is no protected path. The engine cannot know cheaply which file a step protects, and a rule that changes while a run waits for nobody is rare.
- A later settings file of a face needs no new operation.

## Alternatives
- The web API writes the rules file, and the engine only commits it. Not taken: ADR-0048 says that the operation that commits is the one that wrote.
- The engine reads and writes the rules of the notifications. Not taken: ADR-0044.
- Keep the rules in the data folder of the web API. Not taken: ADR-0037 says that settings which a team shares are under version control with the workspace.

## Evidence
- `docs/requirements/business-rules/BR-0217-a-settings-file-that-the-factory-writes-is-committed-alone.md`
- `core/ops/save.go` (`SaveFile`), `cli/internal/cli/save.go` (`factory save`), `api/internal/notify/desk.go` (`SetRules`)
- `core/ops/save_test.go::TestSaveFileWritesASettingsFileAndCommitsItAloneWithThePersonAsAuthor`, `core/ops/save_test.go::TestSaveFileWithoutContentCommitsTheFileAsThePersonEditedIt`, `core/ops/save_test.go::TestSaveFileRefusesWhatIsNoSettingsFileAndWritesNothing`
