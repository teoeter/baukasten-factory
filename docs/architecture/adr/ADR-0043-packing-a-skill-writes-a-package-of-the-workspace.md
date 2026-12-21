---
id: ADR-0043
title: Packing a skill writes a package of the workspace
status: accepted
date: 2026-12-21
source: design
---
# ADR-0043 Packing a skill writes a package of the workspace

## Context
A step is extended only by an installed package that ships what it gives (BR-0003, BR-0007). The UX specification lets a person choose a step and a skill, and packs the skill onto the step as guidance or as a judge. The skill is a folder of the workspace that no package ships.

The first form of this decision also packed a skill as a judge: a rubric made from the text of the skill, a threshold of 0.8, and a check that blocks. Such a judge has no sample that it must pass and none that it must fail, which Article 13 asks of every judge.

## Decision
Packing puts a skill onto a step as guidance: the agent of the step loads it. Packing writes no judge.

Packing writes into one package that lives in the workspace, in a folder that the operator names, by default `team-skills/`. It is an operation of the engine with a command, `factory pack`, so that a terminal does the same as the web UI (BR-0701):

- A skill of the workspace is a folder with a `SKILL.md` below `.claude/skills/` that no installed package put there.
- The operation copies the skill into the package, below `.apm/skills/`. A package that is not there yet gets its `apm.yml` and its `contract.yaml`.
- It adds one component of the type `skill` to the contract of the package, and the skill to the entry of `extends` for the step. An entry is added when the step has none.
- It adds the package to `apm.yml` of the workspace as a local dependency when it is not there.
- It writes nothing when the skill is already a component of the package at that step, when the step is not a step of the factory, or when a file it would write has changes that are not committed.
- With a preview it writes nothing and gives the entry of the contract that it would write. The person sees that entry before it is written.

The engine starts no package manager (ADR-0006). After `factory pack` a person runs `apm install` and `factory packages commit`. The web API does the three in one request: it has the engine pack, starts `apm install` (ADR-0042), opens the workspace again, and has the engine commit (ADR-0050).

The web UI shows the choice "A judge scores with it" and does not offer it. It says why: a judge needs a sample that must pass and one that must fail.

The user decided this on 2026-12-21, with the words "Guidance only".

## Consequences
- A packed skill is a normal component of a normal package. The engine learns nothing new, and Article 1 holds: the package only adds to a step that exists.
- The package of the workspace is under version control with the workspace, so a review sees what was packed.
- No judge without samples is made, so Article 13 holds. A person who wants a judge writes it with its rubric and its samples, as UC-0602 describes.
- The contract of the package of the workspace and `apm.yml` are written again from their parsed form when a skill is added. Every key, value and comment stays. The indentation of a line can change.
- The skill is in the workspace twice after packing: in the package, and where the package manager puts it for the agent. That second place is the folder it was copied from, so the copy that a person edited is now a file of the package manager.

## Alternatives
- Pack a skill as a judge too, as the artboard draws it. Not taken: Article 13, see the context.
- Pack a judge only when the author gives the two samples. Not taken now: the artboard has no fields for them, and a rubric made from the text of a skill is not reviewed.
- Let the analyst model write the rubric from the skill. Not taken: it costs a call and gives a text that nobody reviewed.
- Add the skill to the factory without a package. Not taken: only an installed package extends a step (BR-0003).
- Write the component into an installed package under `apm_modules/`. Not taken: the next install replaces that folder.

## Evidence
- `docs/requirements/use-cases/UC-0605-pack-a-skill-into-a-component-of-a-step.md`
- `core/ops/pack.go` (`Pack`, `Skills`), `cli/internal/cli/packages.go` (`factory pack`), `api/internal/packages` (`Desk.Pack`), `web/src/design/GatePanel.tsx`
- `core/ops/pack_test.go::TestPackWritesTheSkillIntoAPackageOfTheWorkspaceThatExtendsTheStep`, `core/ops/pack_test.go::TestPackOntoASecondStepKeepsThePackageAndItsComments`, `api/internal/server/packages_test.go::TestASkillIsPackedOntoAStepAndTheStepLoadsIt`
