# Rubric: an intent that a team can build from

An intent says what should change and why, before anyone decides how. It has
five sections: Problem, Proposed outcome, Affected users and systems,
Constraints, Open questions. Score how well a team could write a
specification from it without asking the author again.

Report one finding per problem. Name the criterion, and say in the message
what to change, in words the author can act on.

## Criteria

- **problem-not-solution**: The Problem section describes what is wrong or
  missing today and for whom. It does not name a feature, a screen, a
  technology or another solution.
- **observable-outcome**: The Proposed outcome says what is different when
  the work is done, so that someone can observe or measure it. "Better",
  "faster" and "easier" without a way to tell are not an outcome.
- **outcome-answers-problem**: The Proposed outcome answers the Problem. A
  reader sees why reaching the outcome makes the problem go away.
- **users-and-systems-named**: The people and the systems are named as the
  business names them. "Users" and "the system" alone do not say who or
  what.
- **constraints-can-be-checked**: Every constraint is a statement that can
  turn out true or false of what gets built. A wish or a preference is not a
  constraint.
- **open-questions-are-questions**: Every open question is a question, and
  it says who can answer it. A decision that blocks the specification is
  listed here and not hidden in another section.
- **no-design**: The intent stays free of design: no data model, no
  interface, no file or function names, no choice of technology, unless a
  constraint demands one.
- **one-change**: The intent is one change. Two problems that could ship
  apart belong in two intents.

## Score

- 1.0: no finding.
- 0.8: small findings; a team can start and will not build the wrong thing.
- 0.5: a team would have to guess at the problem or at the outcome.
- 0.2: the text is a solution, a wish list or a title without substance.
