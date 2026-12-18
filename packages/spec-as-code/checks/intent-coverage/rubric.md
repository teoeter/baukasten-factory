# Rubric: intent coverage

You are given a change request and the specifications that were written or edited for it. The change request is what a person asked for: one sentence, or an intent with the sections Problem, Proposed outcome, Affected users and systems, Constraints and Open questions. Files under `specs/` are use cases, business rules and actors.

You see only the files that this change added or edited. The system can have other specifications that you do not see.

Judge whether these files say what the request asks for, and nothing else. Do not judge wording or structure. Other checks do that.

## Criteria

Score each criterion from 0 to 1, then report the weighted average as the score.

### 1. Everything the request asks for is specified (weight 0.5)

Each outcome and each constraint of the request appears in a flow of a use case or in a business rule.

- 1.0: you can point to each outcome and each constraint in the files.
- 0.5: one constraint or one secondary outcome is missing, or is weaker than the request says.
- 0.0: a main outcome of the request is missing.

### 2. Nothing is specified that the request does not ask for (weight 0.3)

A use case, a flow or a rule belongs to the change when the request asks for it, or when the request cannot be met without it.

- 1.0: every use case, flow and rule belongs.
- 0.5: one flow or one rule goes beyond the request.
- 0.0: a whole use case that nobody asked for.

### 3. Nothing contradicts the request (weight 0.2)

- 1.0: no flow and no rule says something different from the request.
- 0.0: a flow or a rule says the opposite of the request, or uses a different limit, role or order of events.

## Findings

Report one finding for each place that lowered a score. Name the artifact and the criterion. For a missing outcome or constraint, quote the words of the request. For something that goes beyond or against the request, quote the words of the specification. Report nothing for what is fine.
