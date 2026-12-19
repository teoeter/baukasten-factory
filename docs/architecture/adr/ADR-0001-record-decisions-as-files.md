---
id: ADR-0001
title: Record architecture decisions as files
status: accepted
date: 2026-12-19
source: design
---
# ADR-0001 Record architecture decisions as files

## Context
The decisions of this project are spread over design documents that are not published. They live in `docs/superpowers/`, which `.gitignore` leaves out. A reader of the repository sees the code and the guides, but cannot see why the factory is built as it is. The plan of the requirements and architecture documents, 2026-12-19, asks for the architecture as decision records plus the C4 views, reverse engineered from the design documents and the code.

## Decision
Every architecture decision is one Markdown file in `docs/architecture/adr/`, named after its id, and written from the template `docs/architecture/templates/adr.md`. A record has five sections: Context, Decision, Consequences, Alternatives and Evidence. This is the Nygard form plus what a reverse engineered record needs: where the proof is. A record is never deleted. When a decision changes, a new record supersedes it, and the old one gets the status `superseded by` the new id.

## Consequences
- A reader of the repository finds the reason of a decision without the design documents.
- A record that is reverse engineered says `source: inferred` when no document gives its reason, so a reader can tell a recorded reason from a missing one.
- The check of the documents reads every record. It fails when a record lacks a section of the template, has them in another order, or cites an id that has no document.
- Whoever changes a decision writes a new record. The old one stays, so the history of the design stays readable.

## Alternatives
None recorded.

## Evidence
- `docs/architecture/templates/adr.md`
- `docs/architecture/README.md`
- `docs/docs_test.go::TestEveryDocumentHasTheSectionsOfItsTemplateInOrder`
- `docs/docs_test.go::TestEveryCitedIdHasADocumentAndEveryLinkHasAFile`
- `.gitignore`
