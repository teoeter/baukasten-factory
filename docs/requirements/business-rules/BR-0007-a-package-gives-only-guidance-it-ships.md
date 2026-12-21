---
id: BR-0007
title: A package gives a step only the skills and instructions that it ships
---
# BR-0007 A package gives a step only the skills and instructions that it ships

## Statement
A skill or an instruction of a contract reaches a step only from the file that its own package ships for it.

## Rationale
The id of a skill or an instruction resolves inside the package that ships the contract, so a package cannot contribute the skill or the instruction of another package. A skill or an instruction without a file is a configuration error that the check of the factory finds, and not a warning at run time.

## Enforced by
- `fgc/schemas/contract.schema.yaml`: host rule 4, every skill and instruction under `components` is one that the package ships.
- `core/internal/apm/apm.go` (`checkGuidance`, `SkillDir`, `InstructionFile`): a declared skill without `.apm/skills/<id>/SKILL.md` or a declared instruction without `.apm/instructions/<id>.instructions.md` in its package is a configuration error. Tests: `core/internal/apm/apm_test.go::TestDiscoverErrors`, `cli/internal/cli/cli_test.go::TestValidateFailsWhenADeclaredSkillIsNotShipped`.
- `core/step/step.go` (`Resolve`): the brief loads each skill and instruction from the directory of its own package, and fails when the file is missing. Test: `core/step/step_test.go::TestResolveFailsWhenAComponentFileIsMissing`.

## Applies to
- UC-0002
- UC-0004
- UC-0601
- UC-0605
