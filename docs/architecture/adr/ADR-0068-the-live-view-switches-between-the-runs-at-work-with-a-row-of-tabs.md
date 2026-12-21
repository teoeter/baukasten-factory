---
id: ADR-0068
title: The live view switches between the runs at work with a row of tabs
status: accepted
date: 2026-12-21
source: user
---
# ADR-0068 The live view switches between the runs at work with a row of tabs

## Context
ADR-0063 lets several runs work at once. The live view shows one run on the map. Another run is reached by its address, `/runs/<id>`, or through the search, which takes a key, a look at a list and a second key. A person who watches three runs moves between them all the time and knows them by what they are for, not by an id that is a date and four letters.

UC-0707 asks for a list of the runs at work in the web UI, and the plan of ADR-0063 drew it as a strip above the map. Neither says how a run is named, which runs the list holds, or how the keyboard reaches it. The UX specification has no artboard for it.

## Decision
The live view shows a row of tabs above the map, one tab for each run at work.

- The name of a run is the title that the web API gives: the first line of the request. A run without one is named by its id. When two tabs have the same name, both add the time at which their run started.
- A tab shows the name and how many steps of the run passed. The tab of the run on the map is marked. A click on a tab moves the live view to `/runs/<id>`.
- The tabs stand in the order in which the runs started, the oldest first, so a tab keeps its place while its run works.
- The row is there only when it leads somewhere: when two or more runs are at work, or when one is at work and the map shows another run.
- The keys `1` to `9` show the run of the first to the ninth tab, and each of these tabs shows its number. A key does nothing while the focus is in a field or a sheet is open. The web UI reads the place of the key and not its sign, so the keys are the same on every keyboard layout.
- The shell asks the route `GET /runs` every five seconds, as it asks for what waits, keeps the runs that say `at_work`, and gives them to the live view. So the row keeps its tabs when the map changes its run. The web API gets no new route and no new field.
- The row lists the runs of the workspace that the web UI shows, with its run workspaces. It follows the choice of a workspace when the web UI gets one (UC-0707).
- The row is a part of `live` and is built from the pills of the header (ADR-0046). On a narrow screen its tabs go onto more lines.

## Consequences
- One click or one key moves between the runs at work, and each is known by its name.
- A live view with one run at work looks as its artboard draws it, because the row is not there.
- A run that waits for a person is not at work and has no tab. The inbox and the bar under the header lead to it.
- A new run shows in the row up to five seconds after it started, and a run that ended leaves it as late.
- The keys `1` to `9` are taken in the live view. A later key of the live view must not use them. A tenth run at work has a tab and no key.
- The row is the list of the runs at work that UC-0707 asks for at its step 6. The choice of a workspace and the removal of a run workspace are still open there.

## Alternatives
- The search with the runs at work first. Not taken as the switch: it is two keys and a look at a list for each move, and it shows nothing until it is opened. It stays the way to a run by a word of its name.
- A choice in the header, beside the views. Not taken: the header is the same on every view, and the run on the map belongs to the live view only.
- A list that opens on a key, with a field that narrows it by name. Not taken now: a workspace holds a few runs at work, because the runner settings limit them (BR-0223), and a row that is always there shows every name at once.
- A tab also for a run that waits for a person. Not taken: the inbox lists those, and a row with two kinds of runs needs a mark for each kind.
- The step at work on each tab. Not taken now: the list of the runs does not give it, and a new field of the web API is a change of the interface that this switch does not need.
- The keys `]` and `[` for the next run and the one before. Not taken: on a German, Swiss or French keyboard they need a second key held, and a number leads to a run in one step where they go through the row.
- The newest events of every run sent to the browser as one stream. Not taken: the header already asks every five seconds for what waits, and the row can do the same.

## Evidence
- The user accepted the reading, the points of the decision and the sketch on 2026-12-21 with the words "yes, implement it".
- The user asked on 2026-12-21 for "a quick switch between working sessions by name in the web ui in the life view". The reading of "working sessions" as the runs at work is of the design, and so is every point of the decision.
- UC-0708 holds the flows and the acceptance criteria.
- `web/src/live/RunSwitch.tsx`, `web/src/live/words.ts` (`tabsOf`), `web/src/api/useLive.ts` (`useRunsAtWork`), `web/src/app/App.tsx`
- `web/src/app/App.test.tsx::a tab of the row moves the map to another run at work`
- `web/src/live/RunSwitch.test.tsx::a digit shows the run of the tab with that number`
- `web/src/api/useLive.test.tsx::the runs at work are asked for again every five seconds`
- `api/internal/view/run.go`: `RunSummary` has `title` and `at_work`, and `Workspace.Runs` lists the runs of a home workspace with its run workspaces.
