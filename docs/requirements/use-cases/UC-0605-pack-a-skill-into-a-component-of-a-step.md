---
id: UC-0605
title: Pack a skill into a component of a step
primary_actor: package-author
status: implemented
---
# UC-0605 Pack a skill into a component of a step

## Goal
The package author has a skill that is not part of a package yet and wants the agent of a step of the factory to load it. The author does not want to write the contract by hand.

## Actors
- [package-author](../actors/package-author.md) (primary)
- [package-manager](../actors/package-manager.md)

## Preconditions
- The person has opened the web UI, as UC-0701 describes.
- The packages are installed, and the factory definition and the installed contracts are valid.
- The workspace holds a skill that no installed package ships: a folder with a `SKILL.md` below `.claude/skills`.

## Main flow
1. The author opens the design. The web UI shows the map of the factory: each step with the packages that extend it and the number of checks at its gate.
2. The author chooses a step. The web UI shows what is on the step now: each component, its type and its package.
3. The author chooses the skill.
4. The author chooses that the agent of the step loads the skill.
5. The web UI shows the entry of the contract that it will write: the component, its type and the step it extends.
6. The author confirms.
7. The factory writes the skill and the entry into a package of the workspace, has the package manager install it, validates the factory and its contracts, and commits what was written.
8. The web UI shows the component on the step and says that the factory is valid.

## Alternative flows
- 2a. No package extends the step: the web UI says so, and that a skill gives the step its first agent. The flow continues at step 3.
- 3a. The author chooses a package of a marketplace and not a skill: the flow continues as UC-0606 describes. The use case ends.
- 4a. The author wants a judge to score with the skill: the web UI shows that choice and does not offer it. It says that a judge needs a sample that must pass and one that must fail, and that packing writes none (ADR-0043). The flow continues at step 4.
- 6a. The author works at a terminal: `factory pack` writes the skill and the entry, the author runs `apm install`, and `factory packages commit` commits what was written. The use case ends.
- 6b. The skill is already on that step through the package of the workspace, or a file that packing writes has changes that are not committed, or a run of the workspace is at work: the factory says which and writes nothing. The use case ends.
- 7a. The factory or a contract is not valid after the package was installed: the web UI shows every error and does not say that the component is on the step. The files that were written stay for the author to repair. The use case ends.

## Postconditions
- A package of the workspace ships the skill and names the step it extends.
- The factory and its contracts are valid, and the next run at that step loads the skill.

## Business rules
- BR-0001
- BR-0002
- BR-0003
- BR-0005
- BR-0007
- BR-0218
- BR-0701
- BR-0707

## Acceptance criteria

### Main flow
```gherkin
@AC-0605-01 @main @BR-0002 @BR-0007 @BR-0707
Scenario: A skill is packed onto a step and the step loads it
  # Verified by: api/internal/server/packages_test.go::TestASkillIsPackedOntoAStepAndTheStepLoadsIt
  Given a valid factory and a skill of the workspace that no package ships
  When the author chooses a step, the skill, and that the agent loads it, and confirms
  Then a package of the workspace ships the skill and extends that step with it
  And the factory and its contracts are valid
  And the brief of that step names the skill
```

### 2a. A step without a package
```gherkin
@AC-0605-02 @alt-2a @BR-0005
Scenario: A step that nothing extends says what a skill would give it
  # Verified by: web/src/design/Design.test.tsx::a block without a package says that a skill gives it its first agent
  Given a step that no package extends
  When the author chooses that step
  Then the web UI says that no package extends the step
  And that a skill gives it its first agent
```

### 3a. A package from a marketplace
```gherkin
@AC-0605-03 @alt-3a
Scenario: A package of a marketplace is added as a package
  # Verified by: web/src/design/Design.test.tsx::the bricks below the map are the skills of the workspace and the packages of a marketplace that are not in the factory
  Given the design with a step chosen
  When the author chooses a package of a marketplace
  Then the web UI says that the package brings its own contract
  And it offers to add the package
```

### 4a. As a judge
```gherkin
@AC-0605-04 @alt-4a
Scenario: A skill is not packed as a judge
  # Verified by: web/src/design/GatePanel.test.tsx::a skill is not packed as a judge, and the panel says why
  Given the design with a step and a skill chosen
  Then the web UI shows the choice of a judge and does not offer it
  And it says that a judge needs a sample that must pass and one that must fail
```

### 6a. At a terminal
```gherkin
@AC-0605-06 @alt-6a @BR-0701 @BR-0218
Scenario: A command packs a skill, and a second command commits it
  # Verified by: cli/internal/cli/packages_test.go::TestPackWritesThePackageAndPackagesCommitCommitsItAlone
  Given a valid factory and a skill of the workspace that no package ships
  When the author packs the skill onto a step with the command
  Then the package of the workspace ships the skill and extends that step with it
  When the package manager installed it and the author commits the packages with the command
  Then one commit holds the package of the workspace and the files of the package manager
```

### 6b. Nothing is written
```gherkin
@AC-0605-07 @alt-6b @BR-0218
Scenario: A skill that is on the step already is not packed again
  # Verified by: core/ops/pack_test.go::TestPackRefusesWhatItCannotPackAndWritesNothing
  Given a skill that the package of the workspace already puts on a step
  When the author packs it onto that step again
  Then the factory says that the skill is on the step already
  And no file changes
```

### 7a. Not valid after packing
```gherkin
@AC-0605-05 @alt-7a @BR-0707
Scenario: A packing that leaves the factory not valid shows the errors
  # Verified by: api/internal/server/packages_test.go::TestAPackingThatLeavesTheFactoryNotValidShowsTheErrors
  Given a skill that is packed while a package that a contract requires is missing
  When the author packs it
  Then the web UI shows the error of the validation
  And it does not say that the component is on the step
```

## Traceability
- Commands: `factory pack` lists the skills of the workspace, `factory pack <skill> --step <loop/step> [--package <folder>] [--preview]` packs one, and `factory packages commit <folder>` commits it after `apm install`. In the web UI: the address `/design`, a block, a skill, and `Pack it and add it`.
- Code: `core/ops/pack.go` (`Skills`, `Pack`), `core/ops/packages.go` (`PackagesFree`, `CommitPackages`), `cli/internal/cli/packages.go`. `api/internal/packages` (`Desk.Pack`) has the engine pack, starts `apm install`, validates and has the engine commit. `api/internal/server/packages.go` has the routes `GET /skills` and `POST /components`. `web/src/design`: `Design`, `GatePanel`.
- Not as the artboard: the choice `A judge scores with it` is drawn and not offered (ADR-0043). The panel lists every component of a block, and does not sum up the last ones. A gate between two blocks is drawn closed, as on a run that has not started.
- Documents: [UX specification](../../architecture/ux/README.md), artboards "Design: blocks and bricks". ADR-0043 says what packing writes. In the UX a block is a step, a brick is a component and a module is a package.
