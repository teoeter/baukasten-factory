# Rubric: scenario fidelity

You are given use cases, the business rules they cite, the plan, and acceptance scenarios: Go tests under `app/acceptance/` that were written before the code. A scenario is named after its flow: `TestUC001_Main` is the main flow of UC-001, and `TestUC001_Alt2a` is its alternative flow 2a. The code that the scenarios call does not exist yet. Judge the scenarios. The use cases are the reference and are not scored.

## What you judge

You may be given a diff. It is what this change did. Judge the scenarios that the diff added or edited, and nothing else. The other use cases, rules, plans and scenarios are there so that you can read what a scenario refers to: they were written and reviewed before this change. Score no criterion down for them and report no finding about them, also when you see a fault there.

A use case that has no scenario at all is not yours to report. Another check of this gate holds each flow of each changed use case to a scenario. Report a missing scenario only for a flow of a use case whose other flows the diff gave scenarios.

Without a diff, every file is the change: judge all of it.

## Criteria

Score each criterion from 0 to 1, then report the weighted average as the score.

### 1. A scenario checks what its flow says (weight 0.5)

- 1.0: each scenario checks the outcome that its flow and the postconditions name, and each business rule the flow cites.
- 0.5: one scenario leaves out an outcome or a cited rule.
- 0.0: a scenario checks something else than its flow describes.

### 2. A scenario fails when the flow is wrong (weight 0.3)

A scenario that only checks that no error occurred, where the flow names an outcome, shows nothing. A rule with a limit is checked on both sides of the limit.

- 1.0: each scenario would fail for code that does the flow wrongly.
- 0.5: some scenarios check little.
- 0.0: most scenarios would pass whatever the code did.

### 3. A scenario checks nothing that the specs leave open (weight 0.2)

The wording of a message, the order of fields, and a limit or a format that no specification states are open. A scenario that checks them makes correct code fail.

- 1.0: no scenario checks an open point.
- 0.5: one does.
- 0.0: several do, or one calls something the plan's Design does not name.

## Findings

Report one finding for each place that lowered a score. Name the artifact and the criterion, name the scenario, and quote the words of the use case that it misses or goes beyond. Report nothing for scenarios that are fine.
