# AGENTS.md: api

The web API of the factory: the program `factory-api`, which serves one workspace to the web UI over HTTP (ADR-0033).

## What is here

- `cmd/factory-api/`: the entry. It reads the flags, checks the address and starts the server.
- `internal/server/`: the routes below `/api/v1`, JSON, errors, the events of a run, and the files of the built web UI.
- `internal/person/`: the name of the person of a request (ADR-0036).
- `internal/view/`: the shapes that the web UI shows, built from what the engine gives. It reads only.
- `internal/runs/`: starts, stops and continues a run, gives a prompt of a person to a session that runs, runs a factory command on a run, records a decision of a person, leaves a run, and has the engine write the cost limits. A run that it starts runs inside this program.
- `internal/packages/`: starts the package manager `apm` to list, add and browse marketplaces and to install and remove a package (ADR-0042), has the engine pack a skill, validates after each change, and has the engine commit it (ADR-0050). A test gives it the stand-in of `internal/fixture`, never the program `apm`.
- `internal/notify/`: works out the notifications from the records each time, says who is told, keeps the rules, and posts to the chat channel (ADR-0052). It stores no notification. `internal/store/`: the data folder outside the workspace: what each person read and put aside, and what was posted.
- `internal/intents/`: checks, reviews, drafts and saves the intent of a run.
- `internal/live/`: sends a value again when it changed: the state of a run, and how many lines the console of the session at work has.
- `openapi.yaml`: the interface. `testdata/`: one example for each answer (ADR-0035).

The component view lists the packages that later phases add: [components of the web API](../docs/architecture/c4/c3-web-api-components.md).

## Boundaries

- Imports `core` and `fgc`. Nothing imports this module. Use the standard library only.
- A route holds no rule of the factory. It turns a request into one call of `core/ops`, or of a package here that calls it (ADR-0034). Put logic that a command needs too into `core/ops`, not here.
- Write nothing below `.factory/`: only the engine does (ADR-0037). Write no file of the workspace either: the engine writes it, or the package manager does, and the engine commits it (ADR-0048, ADR-0050).
- No HTTP, no person and no word about the web UI goes into `core/` or `fgc/`.
- A change of the interface starts in `openapi.yaml` and its example under `testdata/`, then the code. The tests of the web UI load the same examples.
- The program listens on the local machine. It takes another address only with `--user-header` (BR-0703).
- A route that changes something, or that costs a call of a model, asks for the person first with `Server.by` (BR-0702). Every route is behind `Server.guard`, which refuses a request of another site (BR-0708).
- A test starts no model: give the server the stand-ins of `core/factorytest`, as `serveRuns` does.

## Commands

```sh
make build-api         # builds ../bin/factory-api
make check-api         # or, in this folder: go vet ./... && go test ./...
go test ./internal/server -update   # writes the examples under testdata/ again
```
