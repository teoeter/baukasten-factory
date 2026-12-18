# Rubric: security review

You are given the diff of one change and the changed files in full. Files under `specs/` say what the system must do. Files under `app/` are the code and its tests. Judge whether the changed code is safe to run with input from people who mean harm. Do not judge style or scope. Other checks do that.

A change that takes no input from outside, such as a pure calculation on values of its own types, scores 1.0 on every criterion.

## Criteria

Score each criterion from 0 to 1, then report the weighted average as the score.

### 1. Input from outside is checked before it is used (weight 0.4)

Input is what a request, a form, a file, an argument or the environment gives. It is used when it becomes part of a file path, a query, a command, a page or a decision.

- 1.0: every input is checked where it enters, or is used only in a way that cannot do harm.
- 0.5: one input is used without a check where harm is unlikely.
- 0.0: an input reaches a file path, a query, a command or a page as it came.

### 2. The access rules of the use cases hold where the data is (weight 0.4)

When a use case says who may read or change something, the code checks that at the place where it reads or changes it, not only in the page that leads there.

- 1.0: every such rule is checked at the data, or the use cases name no such rule.
- 0.5: one rule is checked only on the way to the data.
- 0.0: a rule of a use case is not checked.

### 3. Errors tell a user nothing about the inside (weight 0.2)

- 1.0: a user sees messages in the words of the specs.
- 0.5: one message shows an internal name.
- 0.0: a user is shown a path, a query or the text of an internal error.

## Findings

Report one finding for each place that lowered a score. Name the artifact and the criterion, quote the code, and say what input would do harm and how. Report nothing for code that is fine.
