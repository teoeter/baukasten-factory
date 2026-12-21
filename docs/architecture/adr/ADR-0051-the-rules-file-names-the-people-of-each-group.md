---
id: ADR-0051
title: The rules file of the notifications names the people of each group
status: accepted
date: 2026-12-21
source: user
---
# ADR-0051 The rules file of the notifications names the people of each group

## Context
The rules of the UX specification tell three groups of people: the approvers of a gate, the requester of a run, and the factory operators. The factory has no roles and no list of people: the environment of the operator names the person of a request (ADR-0036), and who may approve is a rule of the forge (ADR-0015). Open item O-42 asked where the groups come from.

## Decision
The rules file of the workspace lists the names of the people of two groups: `approvers` and `operators`. A name is the name that the sign-in proxy or version control gives a person. Upper and lower case do not count.

The requester of a run is the person who started it, as its record says (BR-0213). No list names requesters.

A group without names is everyone: every person who opens the web UI is told. So a workspace without a rules file, or with one person, tells that person everything. A run whose record names nobody has everyone as its requester.

A group only says who is told. It gives no right: every person the environment names may still decide, as before (BR-0402).

The user decided this on 2026-12-21, with the words "Rules file names them".

## Consequences
- The groups are under version control with the workspace, and a review sees a change of them.
- Nothing is needed from the sign-in proxy but the name of the person.
- A name in the file that no person has tells nobody, and nothing says so. The sheet of the rules shows the names, so a person can see a wrong one.
- The web UI shows the groups and does not change them: no artboard has fields for them. A person edits the file and saves it with `factory save`, or commits it by hand.

## Alternatives
- The sign-in proxy gives the groups of a person in a second header. Not taken: it needs a proxy, and on the local machine there would be no groups.
- No groups, everyone is told everything. Not taken: it is noisy for a team.

## Evidence
- `docs/requirements/use-cases/UC-0704-set-who-is-told-and-how.md`
- `api/internal/notify/rules.go` (`Rules.Tells`, `Rules.Operator`)
- `api/internal/notify/notify_test.go::TestTheRulesFileNamesWhoIsTold`, `api/internal/notify/rules_test.go::TestTheRulesOfAWorkspaceWithoutAFileTellEveryone`
