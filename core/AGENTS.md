# AGENTS.md: core

The engine without a terminal: it assembles the factory, runs the gates, runs a change through the steps, and records the run.

## What is here

- Public packages: the ones that `cli` or `evals` import. `ops` is the layer of operations that the commands and the workbench share (ADR-0017). `runner`, `gate`, `check`, `journal`, `progress`, `report`, `stats`, `step`, `intent` and `agent` are used by the faces to show a run.
- `internal/`: the rest. Nothing outside this module can import it.
- `factorytest/`: a small factory with stand-ins for the agent and the judge. Only tests import it.
- `agent/claudecli`, `check/claudecli`, `intent/claudecli`: the adapters to the Claude Code CLI behind the interfaces (ADR-0009).

[The components of the engine](../docs/architecture/c4/c3-engine-components.md) has every package and its imports.

## Boundaries

- Imports `fgc` only, of the modules of the repository. No terminal library: no Bubble Tea, no Lip Gloss, no Cobra. They belong to `cli`.
- No package prints or reads flags. The runner reports through events (ADR-0025).
- Make a package public only when another module needs it. A new package goes under `internal/` first.
- A new package is added to the component view in the same change: `docs/docs_test.go` checks it.
- A workspace holds one run at work (Article 10). The runner takes the lock of `journal` through `Runner.Admit`, which `ops` gives it. A run may work in a run workspace: `ops.RunWorkspace` makes one, `ops.LoadRun` finds a run in it from its home workspace, and `ops.WorkspaceOf` names the workspace of a run. Read the runs of a workspace with `ops.AllRuns` or `ops.Runs`, not with `journal.All`, unless only that one folder is meant.
- No agent changes what judges it (Article 6). A change near `gate`, `guard` or the snapshot needs its tests first.

## Commands

```sh
make check-core        # or, in this folder: go vet ./... && go test ./...
```

Tests start no model: they use `factorytest`.
