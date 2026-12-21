# AGENTS.md: examples

Workspaces that install the packages and run the factory, as a user's repository would.

## What is here

- `orders/`: every package of the factory, and the specs, intents, plans and code of a small shop with orders, notes and tasks, written by runs of the factory.
- `shop/`: a factory with a sign-off, and a to-do web app with specs, a plan and tested code.
- `todo/`: a factory with `git-release` and no sign-off, which the pipeline of the repository on GitLab runs (ADR-0073). Its specs and code are what those runs wrote.

Each example has its own `apm.yml`, `apm.lock.yaml`, Go module under `app/`, and `.claude/` that APM writes.

## Boundaries

- An example installs the packages by path, `../../packages/<name>`, like a user who cloned the factory beside their repository.
- Do not edit `apm_modules/` or `.claude/` of an example. Run `apm install` there.
- The specs, plans and code of an example are the work of the factory. Change them by a run of the factory, or keep a change by hand small and say so in the commit.
- The tests of the engine read `shop/` and `orders/`. A change here can break `make check-core` and `make check-cli`.

## Commands

```sh
make check-examples    # validate each example and run the gates that need no model. Needs Node.js: the tests of orders run its web page
cd examples/orders && ../../bin/factory   # the workbench, after make build
```
