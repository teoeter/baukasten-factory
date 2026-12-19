# AGENTS.md: fgc

The format `fgc/v1alpha1` of the Federated Gate Contracts: what a package and a factory definition may say.

## What is here

- `schemas/`: the JSON Schemas, in YAML, of a contract, a factory definition and a task file. Embedded into the program.
- `schema/`: validates a YAML document against a schema.
- `contract/`: the types and the loader of a `contract.yaml`.
- `factory/`: the types and the loader of a `factory.yaml`.

## Boundaries

- Imports no module of the repository. `core` and `cli` import this module.
- The format grows by optional fields only, under the one version `fgc/v1alpha1` (ADR-0018, Article 12). Never add a required field and never change the meaning of a field.
- The settings of the runner are not part of the format. Their schema is in `core/internal/runcfg` (ADR-0012).
- A change of a schema needs an ADR, and the use cases and business rules it touches (BR-0006).

## Commands

```sh
make check-fgc         # or, in this folder: go vet ./... && go test ./...
```

The tests read the contracts of the packages under `../packages`.
