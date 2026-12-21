# AGENTS.md

Baukasten Factory: a Go engine (`factory`) that runs an agentic software factory built from APM packages. The repository is a monorepo (ADR-0029).

Read this file, then the `AGENTS.md` of the package you work in. The nearer file adds to this one and wins where they differ.

## Read first

- [Mission](MISSION.md): why the project exists and what it does not do.
- [Constitution](CONSTITUTION.md): the principles every change must keep.
- [Requirements](docs/requirements/README.md): use cases, business rules and actors.
- [Architecture](docs/architecture/README.md): C4 views and decision records (ADRs).

## Map

| Package | What it is | Instructions |
|---|---|---|
| `fgc/` | The format `fgc/v1alpha1`: schemas, contract and factory definition. Go module | [fgc/AGENTS.md](fgc/AGENTS.md) |
| `core/` | The engine without a terminal: gates, runs, records, operations. Go module | [core/AGENTS.md](core/AGENTS.md) |
| `cli/` | The program `factory`: commands, workbench, live view. Go module | [cli/AGENTS.md](cli/AGENTS.md) |
| `api/` | The web API, the program `factory-api`: serves one workspace to the web UI. Go module | [api/AGENTS.md](api/AGENTS.md) |
| `web/` | The web UI. React and TypeScript | [web/AGENTS.md](web/AGENTS.md) |
| `extension/` | The browser extension for Chrome: starts a run from a Jira ticket and shows it there. TypeScript | [extension/AGENTS.md](extension/AGENTS.md) |
| `packages/` | The APM packages that the factory is built from, and the GitLab jobs | [packages/AGENTS.md](packages/AGENTS.md) |
| `examples/` | Workspaces that install the packages | [examples/AGENTS.md](examples/AGENTS.md) |
| `evals/` | The checks of the factory with real models. Go module | [evals/AGENTS.md](evals/AGENTS.md) |
| `docs/` | Requirements, architecture, guides, and the test of the documents. Go module | [docs/AGENTS.md](docs/AGENTS.md) |

## The dependency rule

`fgc` imports no module of the repository. `core` imports `fgc`. `cli` imports `core` and `fgc`. `api` imports `core` and `fgc`. Nothing imports `cli` or `api`. `evals` imports `core`. A package under `packages/` imports no module of the repository. `web` has no Go. `extension` has no Go: no module imports it, and it imports none.

Each `go.mod` holds the rule with a `replace` to its sibling. Do not add a `go.work` to the repository: Go would use it for the modules of the packages and the examples too, which it does not list.

## Spec driven

We work spec driven. The spec and the architecture come first, the code follows.

1. Before you change any code, update the [requirements](docs/requirements/README.md): the use case, business rule or actor that the change touches. Add a new one if none fits.
2. Update the [architecture](docs/architecture/README.md) in the same step: the C4 view that changes, and an ADR for every decision.
3. Then change the code so that it does what the spec says. The code never runs ahead of the spec.

## Commands

```sh
make build             # build the engine into bin/factory
make check             # every check of every package: what CI runs
make build-api         # build the web API into bin/factory-api
make check-core        # one Go module: check-fgc, check-core, check-cli, check-api, check-docs, check-evals
make check-packages    # the Go code of the packages
make check-examples    # validate the examples and run their gates that need no model
make check-web         # the web UI, after npm ci in web/
make check-extension   # the browser extension, after npm ci in extension/
```

Run `go` commands inside a module folder, not at the root: the root has no `go.mod`.

## Rules

- Keep every article of the constitution. An article changes only with an ADR in the same merge request.
- Write comments and docs in short plain sentences, one word per thing, no em dashes.
- Update the spec and the architecture before the code (see Spec driven). `docs/docs_test.go` checks ids, sections, links and that every test a document names exists.
- A move or a rename of a file updates every document that names it in the same change.
- No container, sandbox or network work: isolation belongs to the operator (ADR-0023).
- Do not edit `apm_modules/` or `.claude/`: APM generates them from `apm.yml`.
- Keep each package within its boundary. A change that crosses the dependency rule needs an ADR.
