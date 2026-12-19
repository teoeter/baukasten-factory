# AGENTS.md

Baukasten Factory: a Go engine (`factory`) that runs an agentic software factory built from APM packages.

## Read first

- [Mission](MISSION.md): why the project exists and what it does not do.
- [Constitution](CONSTITUTION.md): the principles every change must keep.
- [Requirements](docs/requirements/README.md): use cases, business rules and actors.
- [Architecture](docs/architecture/README.md): C4 views and decision records (ADRs).

## Commands

```sh
apm install                            # restore packages from apm.lock.yaml
go build -o bin/factory ./cmd/factory  # build the engine
go vet ./... && go test ./...          # what CI runs
bin/factory validate                   # check the factory and the contracts
```

## Rules

- Keep every article of the constitution. An article changes only with an ADR in the same merge request.
- Write comments and docs in short plain sentences, one word per thing, no em dashes.
- A change of behaviour updates the use case or business rule that it touches. `docs/docs_test.go` checks ids, sections and links.
- No container, sandbox or network work: isolation belongs to the operator (ADR-0023).
- Do not edit `apm_modules/` or `.claude/`: APM generates them from `apm.yml`.
