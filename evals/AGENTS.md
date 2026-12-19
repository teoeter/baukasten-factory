# AGENTS.md: evals

The checks of the factory with real models: do the judges tell good code from bad, and how does the factory do on sample requests.

## Boundaries

- Imports `core`. The tests carry the build tag `eval`, so `go test ./...` skips them.
- They start the Claude Code CLI and cost money. Run them only when asked to, or when a judge or a rubric changed.
- A new judge gets a sample that must pass and one that must fail under `testdata/judges/` (Article 13).
- `results/` is written by a run and ignored by git.

## Commands

```sh
make check-evals                                   # vet only, no model
go test -tags eval ./ -run TestJudges -v           # the judges, with a model
go test -tags eval ./ -run TestRequests -v -timeout 60m
```
