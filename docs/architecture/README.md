# Architecture

This directory says how Baukasten Factory is built: views of the system at the four levels of the C4 model, and the decisions that explain them. Both are reverse engineered from the design documents and the code.

## Views

- `c4/c1-system-context.md`: the factory, the people who use it and the systems it works with.
- `c4/c2-containers.md`: the program, the packages, the files and the stores that make up the factory.
- `c4/c3-engine-components.md`: the Go packages of the engine and how they depend on each other.
- `c4/c3-package-components.md`: the components of each package and the steps they extend.
- `c4/c3-pipeline-components.md`: the jobs of the pipeline and what each hands to the next.
- `c4/c4-contract-model.md`: the types of the factory definition and of a contract.
- `c4/c4-gate.md`: the types of a gate and the order of its checks.
- `c4/c4-runner-and-ledger.md`: the types of a run, and how one step and one task go.
- `c4/c4-run-record.md`: the record of a run and how a run continues from it.

## Decisions

Each decision is one file in [adr/](adr/), written from the template in [templates/adr.md](templates/adr.md). A decision is never deleted. A new one supersedes it.
