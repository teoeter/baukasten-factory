# C4 level 4: the contract model

This view is for a person who changes the engine or writes a package and wants to know what the engine reads before it does anything: the factory definition with its loops and steps, the installed packages, and the contract of each package with its components and its entries of `extends`. It is level 4 of the C4 model, the code. Two class diagrams show the types, and one sequence diagram shows how `factory validate` puts them together and checks them. Everything is taken from `internal/factory`, `internal/contract`, `internal/apm` and `internal/assembly`.

## Types of the factory definition and its assembly

```mermaid
classDiagram
  class Assembly {
    +Workspace string
    +Factory Factory
    +FactoryFile string
    +FactoryPackage string
    +FactoryDir string
    +Packages []Package
    +Notes []string
    +Origin() string
  }
  class Factory {
    +APIVersion string
    +Kind string
    +Name string
    +Entry string
    +Loops map[string]Loop
    +Has(a Address) bool
    +StepAt(a Address) Step, bool
    +RunsLoop(a Address) bool
    +Walk() []Address
  }
  class Loop {
    +Description string
    +Steps []Step
  }
  class Step {
    +ID string
    +Description string
    +Loop string
    +Tasks string
    +Requires []string
  }
  class Address {
    +Loop string
    +Step string
    +String() string
  }
  class Installation {
    +Names []string
    +Packages []Package
    +Factories []FactoryFile
  }
  class Package {
    +Name string
    +Dir string
    +Contract Contract
  }
  class FactoryFile {
    +Package string
    +Dir string
    +Path string
  }
  Assembly --> Factory : the definition in use
  Assembly "1" --> "*" Package : packages with a contract, in lockfile order
  Installation ..> Assembly : read by Load
  Installation "1" *-- "*" Package : packages with a contract
  Installation "1" *-- "*" FactoryFile : definitions that packages ship
  Factory "1" *-- "*" Loop : loops by id
  Loop "1" *-- "*" Step : steps in order
  Step ..> Loop : Loop names a loop the step runs
  Factory ..> Address : Walk gives the gates in order
```

Packages: `internal/assembly` holds Assembly. `internal/factory` holds Factory, Loop, Step and Address. `internal/apm` holds Installation, Package and FactoryFile.

## Types of a contract

```mermaid
classDiagram
  class Package {
    +Name string
    +Dir string
    +Contract Contract
  }
  class Contract {
    +APIVersion string
    +Kind string
    +Package string
    +Requires []string
    +Components map[string]Component
    +Extends []Extension
  }
  class Component {
    +Type string
    +Description string
    +Tools []string
    +Artifacts []string
    +Only string
    +Context []string
    +Run Run
    +Judge Judge
    +IsGuidance() bool
    +IsCheck() bool
    +IsAction() bool
    +Wants(context string) bool
  }
  class Extension {
    +Loop string
    +Step string
    +With []string
    +OnFail string
    +OnEmpty string
  }
  class Run {
    +Exec []string
    +TimeoutSeconds int
  }
  class Judge {
    +Rubric string
    +Threshold float64
    +Model string
    +PassScore() float64
  }
  Package --> Contract : ships contract.yaml
  Contract "1" *-- "*" Component : components by id
  Contract "1" *-- "*" Extension : extends in file order
  Extension ..> Component : With names component ids
  Component o-- Run : a validator or an action
  Component o-- Judge : a judge
```

Packages: `internal/apm` holds Package. `internal/contract` holds Contract, Component, Extension, Run and Judge.

## Sequence: validate the factory

```mermaid
sequenceDiagram
  actor op as Factory operator
  participant cli as validate command
  participant ops as Session
  participant asm as assembly
  participant apm as apm
  participant con as contract
  participant fac as factory
  participant gat as gate
  participant stp as step
  op->>cli: factory validate
  cli->>ops: Open the workspace and the factory file
  ops->>asm: Load the workspace and the factory file
  asm->>apm: Installed in the workspace
  apm->>apm: read apm.lock.yaml
  loop each package the lockfile lists, in lockfile order
    apm->>apm: the package is installed below apm_modules
    apm->>apm: read its name from its apm.yml
    apm->>apm: note a factory.yaml that the package ships
    opt the package ships contract.yaml
      apm->>con: Load contract.yaml
      con->>con: Parse against the contract schema, then check requires and extends and fill defaults
      con-->>apm: Contract
      apm->>apm: the contract names this package
      apm->>apm: each rubric, skill and instruction is a file of the package
    end
  end
  apm-->>asm: Installation
  asm->>asm: locate the definition, the named file first, then factory.yaml of the workspace, then the one package that ships one
  asm->>fac: Load the factory definition
  fac->>fac: Parse against the factory schema and its rules
  fac-->>asm: Factory
  asm->>asm: every package a contract requires is installed
  loop each gate of Walk, each package its step requires
    asm->>asm: the package is installed
    asm->>gat: Resolve the gate with the installed packages
    gat-->>asm: Plan
    asm->>asm: the plan has a blocking check of that package
  end
  asm-->>ops: Assembly
  ops-->>cli: Session
  cli->>ops: Warnings
  ops->>gat: UnknownAddresses
  ops->>stp: Warnings
  ops-->>cli: the notes of the assembly and the warnings
  cli-->>op: warnings, then the factory, its origin and the number of contracts are valid
  Note over cli,fac: any error ends the command with exit code 2
```

This sequence shows [UC-0002](../../requirements/use-cases/UC-0002-validate-the-factory-and-its-contracts.md) and the rules [BR-0001](../../requirements/business-rules/BR-0001-only-the-factory-names-loops-and-steps.md), [BR-0003](../../requirements/business-rules/BR-0003-only-installed-packages-extend-a-step.md), [BR-0004](../../requirements/business-rules/BR-0004-a-required-package-gives-a-blocking-check.md), [BR-0008](../../requirements/business-rules/BR-0008-a-required-package-must-be-installed.md), [BR-0009](../../requirements/business-rules/BR-0009-one-factory-definition-is-used.md) and [BR-0207](../../requirements/business-rules/BR-0207-every-command-works-without-a-terminal.md). Code path: `validateCmd` in `internal/cli/cli.go`, `ops.Open` and `Session.Warnings` in `internal/ops/ops.go`, `assembly.Load`, `apm.Installed`, `contract.Load` and `factory.Load`.

## Elements

| Element | Kind | What it does |
|---|---|---|
| Assembly | struct, `internal/assembly` | A factory with the packages installed into it: the definition in use, where it comes from, the packages with a contract and the notes for the user. `Load` builds it. |
| Factory | struct, `internal/factory` | A parsed factory definition: its name, its entry loop and its loops. `Walk` gives every gate in the order the factory reaches it. |
| Loop | struct, `internal/factory` | An ordered list of steps. |
| Step | struct, `internal/factory` | One unit of work. `Loop` names a loop the step runs, `Tasks` a glob for task files, `Requires` the packages that must give its gate a blocking check. |
| Address | struct, `internal/factory` | One gate: the step of a loop, written `loop/step`. |
| Installation | struct, `internal/apm` | What the installed packages give a factory, in the order of `apm.lock.yaml`: every name, the packages with a contract and the factory definitions they ship. |
| Package | struct, `internal/apm` | An installed package that ships a contract, with its directory and its parsed contract. |
| FactoryFile | struct, `internal/apm` | A factory definition that an installed package ships. |
| Contract | struct, `internal/contract` | A parsed `contract.yaml`: the package, the packages it requires, its components and its entries of `extends`. |
| Component | struct, `internal/contract` | One thing a package gives a factory. Its type decides where it acts: guidance for the work (skill, instruction), work after the agent (action), or a check at the gate (validator, judge, approval). |
| Extension | struct, `internal/contract` | One entry of `extends`: the address of a step, the components it gives that step, and `on_fail` and `on_empty` for its checks. |
| Run | struct, `internal/contract` | How to run a validator or an action: the program and its time limit. |
| Judge | struct, `internal/contract` | How to run a judge: the rubric, the threshold and the model. `PassScore` is the lowest score that passes. |

## Decisions

- [ADR-0002](../adr/ADR-0002-the-factory-owns-the-steps.md): why only the factory definition has loops and steps, and a contract only names the addresses it extends.
- [ADR-0003](../adr/ADR-0003-the-type-decides-where-a-component-acts.md): why the type of a component, and not its entry, decides where it acts.
- [ADR-0004](../adr/ADR-0004-packages-combine-by-addition.md): why the contracts of several packages add up, in lockfile order, with no override.
- [ADR-0006](../adr/ADR-0006-packages-come-from-apm.md): why the engine reads `apm.lock.yaml` and `apm_modules`.
- [ADR-0018](../adr/ADR-0018-the-format-grows-by-optional-fields.md): why fields such as `requires`, `only`, `context` and `on_empty` are optional.
- [ADR-0020](../adr/ADR-0020-deterministic-work-is-an-action.md): why an action is a component with a `run` block.
- [ADR-0026](../adr/ADR-0026-the-factory-definition-is-a-package.md): why the assembly looks for the definition in the workspace and then in an installed package.
