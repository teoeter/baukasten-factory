---
id: BR-0107
title: A check is handed the files that its patterns match below the workspace root
---
# BR-0107 A check is handed the files that its patterns match below the workspace root

## Statement
A check is handed only paths below the workspace root that its patterns match.

## Rationale
Not recorded.

## Enforced by
- `schemas/contract.schema.yaml` (`artifacts`): a pattern that is absolute or holds a `..` segment is rejected. No test shows this rule of the schema.
- `internal/gate/run.go` (`expand`): patterns are matched in a file system rooted at the workspace, and only files are returned, as relative paths. The matcher follows symbolic links and also enters `apm_modules/`, `.git/` and other directories whose names start with a dot, so a link in the workspace can lead a check to a file outside it. Test: `internal/gate/run_test.go::TestRunHandsRunnersSortedArtifactsAndTheAddress`. That test shows the sorted relative paths only. No test shows the links that are followed or the directories that start with a dot.

## Applies to
- UC-0102
- UC-0602
