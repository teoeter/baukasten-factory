# AGENTS.md: packages

The APM packages that a factory is built from. A workspace installs them with `apm install`. Each folder is one package with an `apm.yml`.

## What is here

- `go-factory`: the factory definition, `factory.yaml`, and the settings of the runner.
- `spec-as-code`, `go-tdd`, `go-acceptance`, `tasks`, `go-security`, `code-review`, `sign-off`, `git-release`: what the steps know and check, each with a `contract.yaml`.
- `factory-authoring`: a skill for the people who maintain the factory. No contract.
- `gitlab-pipeline`: the GitLab CI jobs. No contract. The only place that knows a forge (ADR-0016, ADR-0030).

[The components of the packages](../docs/architecture/c4/c3-package-components.md) says which step each package extends.

## Boundaries

- A package imports no module of the repository. It runs from `apm_modules/` in another repository, so each package keeps its own copy of the validator protocol (ADR-0008).
- A package extends the steps that the factory names. It never adds a step (ADR-0002) and never overrides another package (ADR-0004).
- A validator or an action is a Go program that uses the standard library only, and fails closed (ADR-0007).
- A new judge comes with a sample that must pass and one that must fail, under `evals/testdata/judges/` (Article 13).
- A script of the GitLab jobs names no host. Every source is an input (BR-0406).
- To turn a finding into a check, use the skill `factory-package-authoring`.

## Commands

```sh
make check-packages    # go vet and go test in every package that has a go.mod
```

After a change, run `apm install` in the examples to see it there: `make check-examples`.
