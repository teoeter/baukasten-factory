---
id: BR-0111
title: The rubric of a judge is a file of its package
---
# BR-0111 The rubric of a judge is a file of its package

## Statement
The rubric of a judge is a file inside the package that declares the judge.

## Rationale
Not recorded.

## Enforced by
- `fgc/schemas/contract.schema.yaml`: host rule 3, `judge.rubric` points to a file inside the package.
- `core/internal/apm/apm.go` (`checkRubrics`): a rubric path that leaves the package, or a rubric file that is missing, is a configuration error. Test: `core/internal/apm/apm_test.go::TestDiscoverErrors`.
- `core/check/judge.go` (`JudgeRunner`): reads the rubric from the directory of the package, and a rubric that cannot be read gives the judge no verdict. Test: `core/check/judge_test.go::TestJudgeFailsClosed`.

## Applies to
- UC-0002
- UC-0602
