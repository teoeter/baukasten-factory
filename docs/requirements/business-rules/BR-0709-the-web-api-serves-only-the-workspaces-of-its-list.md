---
id: BR-0709
title: The web API serves only the workspaces of its list
---
# BR-0709 The web API serves only the workspaces of its list

## Statement
The web API reads and changes only the home workspaces of its list, which holds the workspaces that the operator named when starting it and the workspaces that a person opened, and the run workspaces of these.

## Rationale
A request must not point the program at another folder of the machine by naming it. The operator decides what is served: by the flags, and by the folder below which a person may open a workspace (ADR-0066, ADR-0069).

## Enforced by
- `api/cmd/factory-api/main.go`: takes each workspace as a flag, and refuses one that is no folder or that is named twice. Test: `api/cmd/factory-api/main_test.go::TestTheProgramServesEachWorkspaceThatIsNamed`.
- `api/internal/server/workspaces.go` (`Site`, `noWorkspace`): a path names a workspace by an id that the web API made, never by a folder, and an id of no served workspace is answered as not found without reading a file. Test: `api/internal/server/workspaces_test.go::TestAWorkspaceThatIsNotServedIsNotFound`.
- `api/internal/server/workspaces.go` (`Site.open`): a folder comes into the list only through the file view, which checks it (BR-0710). Test: `api/internal/server/places_test.go::TestAPersonOpensAFolderAsAWorkspaceInTheFileView`.
- A run workspace is served only when its run store names a served workspace as its home: `core/ops/runs.go` (`RunWorkspaces`).

## Applies to
- UC-0707
- UC-0709
