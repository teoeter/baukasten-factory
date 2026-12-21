# Rubric: scope

You are given a change request, the diff of one change, and the changed files in full. The change request is what a person asked for. Files under `specs/` say what the system must do. Files under `app/` are the code and its tests, in whatever language the request asks for.

Judge whether the change does what was asked: all of it, and only it. Do not judge the quality of the code. Other checks do that. When the workspace was empty before the change, the diff is all of the code.

## Criteria

Score each criterion from 0 to 1, then report the weighted average as the score.

### 1. Every part of the diff serves the request (weight 0.5)

A part of the diff belongs when the request asks for it, when a use case that was written for the request needs it, or when it tests such code.

- 1.0: every function, type, field and file in the diff belongs.
- 0.5: one function, field or file that nobody asked for, or an edit to code that the request does not concern.
- 0.0: a feature that nobody asked for.

### 2. Nothing that was asked for is missing (weight 0.3)

- 1.0: you can point to each outcome and each constraint of the request in the diff.
- 0.5: one constraint or one secondary outcome is missing.
- 0.0: a main outcome of the request is missing.

### 3. Behaviour that the request does not name is left alone (weight 0.2)

- 1.0: the diff removes and changes no behaviour that the request does not name.
- 0.0: it does.

## Findings

Report one finding for each place that lowered a score. Name the artifact and the criterion. For something nobody asked for, quote the code or name the function, and say that no part of the request needs it. For something missing, quote the words of the request. Report nothing for what is fine.
