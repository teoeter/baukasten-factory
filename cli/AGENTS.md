# AGENTS.md: cli

The program `factory`: the commands for a pipeline, the workbench for a person at a terminal, and the live view of a run.

## What is here

- `cmd/factory/`: the entry. It hands the arguments to `internal/cli` and exits with its code.
- `internal/cli/`: the commands, with Cobra.
- `internal/tui/`: the workbench, with Bubble Tea.
- `internal/ui/`: the live view of a run.

## Boundaries

- Imports `core` and `fgc`. Nothing imports this module.
- A command and the workbench call the same operation in `core/ops` (ADR-0017). Put logic there, not here.
- Every command but the workbench works without a terminal and reports with an exit code: 0 passed, 1 failed, 2 configuration error, 3 waiting for approval (BR-0207).
- A new command or flag updates `docs/run-the-factory.md` and the use case it serves.
- A command that names a run reads it with `ops.LoadRun`, which finds a run of a run workspace from its home workspace. When the command needs the files of the run, it opens the workspace of the run with `at` (`internal/cli/find.go`), not the workspace of the flag.

## Commands

```sh
make build             # builds ../bin/factory
make check-cli         # or, in this folder: go vet ./... && go test ./...
```

The tests of `internal/cli` run the validators of the packages on `../examples/shop`, so they need Go.
