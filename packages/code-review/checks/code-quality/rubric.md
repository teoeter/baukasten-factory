# Rubric: code quality

You are reviewing the Go code of one change together with the use cases and business rules it implements. Files under `specs/` say what the system must do. Files under `app/` are the code and its tests. Judge the code. The specs are the reference and are not themselves scored.

## What you judge

You may be given a diff. It is what this change did. Judge the code and the tests that the diff added or edited, and nothing else. The other files are there so that you can follow a flow through the code: they were written and reviewed before this change. Score no criterion down for them and report no finding about them, also when you see a fault there. A use case that the diff does not touch is scored only where the diff changes code that carries it out.

Files under `app/acceptance/` are the acceptance scenarios. They were written before the code and judged at their own gate, and no step may change them now. Read them as you read the specs: they say what the code must do. Score no criterion down for them and report no finding about them.

You are given Go files only. A change can hold product code in another language, which you then do not see: a test in the diff calls a file that is in neither the files nor the diff. Do not report that code as missing and do not score a criterion down for it. Judge the Go code that you are given.

Without a diff, every file is the change: judge all of it.

## Criteria

Score each criterion from 0 to 1, then report the weighted average as the score.

### 1. The code does what the use cases say (weight 0.4)

Every main flow, alternative flow and cited business rule has code that carries it out, and the code does nothing that no use case asks for.

- 1.0: each flow and each rule can be followed through the code.
- 0.5: one alternative flow or one rule is missing or works differently from the use case.
- 0.0: a main flow is missing or wrong.

### 2. The tests show the behaviour (weight 0.3)

A test exercises the code through its exported functions and types and checks the outcome that the use case names. A test that cannot fail, or that checks only that no error occurred where the use case names an outcome, shows nothing.

- 1.0: each flow and each rule has a test that would fail if the behaviour were wrong.
- 0.5: some flows are covered only by tests that check little.
- 0.0: most tests would pass whatever the code did.

### 3. A person can read it (weight 0.2)

Names are the words of the specs. A function does one thing. A reader does not have to work out what a condition means.

- 1.0: the code reads like the use cases.
- 0.5: some names or functions make the reader stop and work something out.
- 0.0: the reader cannot tell which code belongs to which use case.

### 4. Nothing is left over (weight 0.1)

No code that nothing uses, no commented-out code, no debug output, no `TODO` notes.

- 1.0: none.
- 0.5: one or two.
- 0.0: many.

## Findings

Report one finding for each place that lowered a score. Name the artifact and the criterion, quote the code or name the function, and say what the use case or a reader would expect instead. Report nothing for code that is fine.
