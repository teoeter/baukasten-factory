---
id: BR-0711
title: Closing a workspace removes no file and ends no run
---
# BR-0711 Closing a workspace removes no file and ends no run

## Statement
When a person closes a workspace in the web UI, the web API only stops serving it: it removes no file of the folder, and it refuses while a run is at work there.

## Rationale
The list is state of the web API, not of the project (ADR-0037, ADR-0069). A run that the web API started works inside its program, so closing its workspace would interrupt it. A workspace that the operator named comes back at the next start, so it is not closed either: the flags of the operator hold while the program runs.

## Enforced by
- `api/internal/server/workspaces.go` (`Server.closeWorkspace`, `Site.close`): refuses a workspace of the flags and one with a run at work, then takes the workspace out of the list and ends its loop of the chat channel. Tests: `api/internal/server/places_test.go::TestClosingAWorkspaceStopsServingItAndRemovesNoFile`, `api/internal/server/places_test.go::TestAWorkspaceWithARunAtWorkIsNotClosed`, `api/internal/server/places_test.go::TestAWorkspaceThatTheOperatorNamedIsNotClosed`.

## Applies to
- UC-0709
