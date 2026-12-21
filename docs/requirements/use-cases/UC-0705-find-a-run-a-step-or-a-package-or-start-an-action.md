---
id: UC-0705
title: Find a run, a step or a package, or start an action
primary_actor: requester
status: implemented
---
# UC-0705 Find a run, a step or a package, or start an action

## Goal
A person wants to reach a run, a step, a package or an action from any view with the keyboard, without knowing in which view it is.

## Actors
- [requester](../actors/requester.md) (primary)
- [approver](../actors/approver.md)
- [factory-operator](../actors/factory-operator.md)

## Preconditions
- The person has opened the web UI, as UC-0701 describes.

## Main flow
1. The person opens the search from any view.
2. The web UI shows the actions that fit now, such as to decide a gate that waits, to start a run, to stop the run on the map after its current step, and to pack a skill. It shows the runs with their state and cost, and the steps of the run on the map.
3. The person types a text.
4. The web UI shows the actions, runs, steps and packages that match.
5. The person moves to one with the keyboard and opens it.
6. The web UI opens the view of that run, step or package, or starts the action as its own use case describes.

## Alternative flows
- 4a. Nothing matches the text: the web UI says so. The flow continues at step 3.
- 5a. The person closes the search: the web UI shows the view as it was. The use case ends.

## Postconditions
- The person is at the run, the step or the package, or the action has started.
- The search itself changed nothing.

## Business rules
- BR-0701

## Acceptance criteria

### Main flow
```gherkin
@AC-0705-01 @main @BR-0701
Scenario: The search leads to a run by a part of its request
  # Verified by: web/src/search/Search.test.tsx::a text narrows the results, and the enter key opens the one that is marked
  Given two runs with different requests
  When the person opens the search and types a word of the second request
  Then the web UI shows the second run
  When the person opens it
  Then the map shows the second run
```

### 4a. Nothing matches
```gherkin
@AC-0705-02 @alt-4a
Scenario: A text that matches nothing says so
  # Verified by: web/src/search/Search.test.tsx::a click opens a result, and a text that matches nothing says so
  Given the search
  When the person types a text that no run, step, package or action holds
  Then the web UI says that nothing matches
```

### 5a. Close
```gherkin
@AC-0705-03 @alt-5a
Scenario: Closing the search changes nothing
  # Verified by: web/src/app/App.test.tsx::the key opens the search over the view, and closing it shows the view as it was
  Given the search over the live view
  When the person closes the search
  Then the web UI shows the live view as it was
```

## Traceability
- Commands: none of its own. Each list of the search comes from an operation that has its command: `factory waiting`, `factory costs`, `factory status` and `factory packages`. In the web UI: the key `⌘K` or `Ctrl K`, or the field of the header, from any view.
- Code: `api/internal/view/search.go` (`Search`) gives what can be done now and what matches, `api/internal/server/search.go` has the route `GET /search`. `web/src/search`: `Search` is the overlay with its keys, `words.ts` writes the sentence of each result and knows where it leads. `web/src/app/App.tsx` opens it.
- Not as the artboard: an action has no key of its own, such as `N` for a new run. A step leads to its run, since a step has no address. Without a text the search lists no package.
- Documents: [UX specification](../../architecture/ux/README.md), artboards "Find or do anything".
