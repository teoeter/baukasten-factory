# Requirements

This directory says what Baukasten Factory does, reverse engineered from its documents and its code. Each use case, business rule and actor is one file with a stable id.

## How to read

- A use case (`UC-`) is one goal of one actor: a main flow, the alternative flows that leave it, and one acceptance criterion for each flow.
- A business rule (`BR-`) is one statement that holds in every use case, with what enforces it.
- An actor is a role: a person or a system that the factory works with.
- Ids come in blocks of 100 by area. Use cases: 00xx set up a factory, 01xx inspect and check, 02xx intent, 03xx produce, 04xx approve and hand over, 05xx measure, 06xx extend. Business rules: 00xx shape of the factory, 01xx gates, 02xx runs, 03xx integrity, 04xx approval and release, 05xx tasks, 06xx intent.
- `status` of a use case: `implemented` when every flow works in the code, `partial` when a flow does not, `planned` when the documents promise it and the code does not have it.
- Where the documents and the code disagree, the files here follow the code. [Findings](findings.md) lists each difference.

## How to write

- Start from a template in [templates/](templates/). Keep the headings and their order.
- Take the next free id of the block. Never reuse or renumber an id.
- Main flows and alternative flows name no command, file or Go package. These go into `Traceability`.
- Every flow has its own Gherkin scenario, in its own `gherkin` block under a `###` heading that names the flow: one tagged `@main` for the main flow, and one tagged `@alt-2a` for every alternative flow `2a`. A block holds one scenario.
- Every criterion has one line `# Verified by:`. It names a test file and a test function that exist, as `<file>::<TestName>`, or says `nothing yet`.
- `go test ./docs` checks these rules.
