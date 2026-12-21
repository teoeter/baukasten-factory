# AGENTS.md: docs

The spec and the architecture of the factory, the guides, and the test that keeps the documents true.

## What is here

- `requirements/`: use cases, business rules and actors, one file each, from the templates in `requirements/templates/`.
- `architecture/`: the C4 views in `c4/` and the decision records in `adr/`, from the templates in `architecture/templates/`, and the UX specification of the web UI in `ux/`.
- `run-the-factory.md`, `run-in-a-pipeline.md`, `start-a-new-factory.md`, `start-from-a-ticket.md`: the guides.
- `docs_test.go`: checks ids, sections, front matter, Gherkin blocks, links, that every test a document names exists, that the component view names every package of the engine, and that every package of the map has an `AGENTS.md`.
- `ci_test.go`: checks that the GitHub workflow and `.gitlab-ci.yml` of the repository both run every check of `make check` (ADR-0071).

## Boundaries

- The spec comes before the code: a change of behaviour updates its use case or business rule, and a decision gets an ADR, before the code changes.
- Take the next free id of a block. Never reuse or renumber an id. An ADR is never deleted: a new one supersedes it (ADR-0001).
- Name a test as `<path from the root>::<TestName>`. The path is from the root of the repository, as `core/gate/run_test.go`. A test of the web UI has no function name: name it by its title, as `web/src/app/theme.test.ts::<title of the test>`. A test of the browser extension is named the same way, as `extension/src/jira/ticket.test.ts::<title of the test>`.
- `superpowers/` holds working notes and is ignored by git.

## Commands

```sh
make check-docs        # or, in this folder: go test ./...
```
