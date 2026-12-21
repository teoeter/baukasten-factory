---
id: ADR-0069
title: A person opens a workspace in the web UI, below the folder that the operator lets it browse
status: accepted
date: 2026-12-21
source: user
---
# ADR-0069 A person opens a workspace in the web UI, below the folder that the operator lets it browse

## Context
ADR-0066 has the web API serve the workspaces that the operator names when starting it. It left one alternative out: add a workspace while the program runs, from the web UI, because that would let a person of the web UI point the program at any folder of the machine. So a person who wants a run in another project ends the program and starts it again with one more flag. The web UI itself still showed only the first workspace.

The user asked on 2026-12-21 to start the web API with no workspace, as `bin/factory-api --web web/dist`, and to choose the project in the web UI: a file view to name and to see the workspaces. The user also said that a new run goes to a new folder.

## Decision
The web API keeps a list of workspaces. A person adds a workspace to the list in the web UI and takes it away again.

- The list holds first the workspaces that the operator named with `--workspace`, then the workspaces that a person opened, in the order in which they were opened. A path without an id means the first workspace of the list.
- Without `--workspace` the operator names no workspace. The program no longer takes the folder it starts in as a workspace. With an empty list the web API answers only the routes of the list, the file view and the person, and the web UI shows the view of the workspaces.
- The file view is a resource of the web API: it lists the folders of one folder, by name. It lists no file and gives no content. For each folder it says whether it holds a repository, whether it holds `apm.yml`, the file of the package manager, and whether it is served.
- The file view reaches only the folders below one folder, the root. The operator names the root with `--browse`. On the local machine the root is the home folder of the user who runs the program, when the operator names none. On an address that other machines reach there is no root unless the operator names one, and then the file view is off. The file view starts at the folder the program started in, when that folder is below the root.
- A person opens a folder below the root as a workspace. The web API serves it at once, as it serves a workspace that the operator named, with an id and a data folder of its own. A folder whose factory is not valid is served too: the web UI shows the errors of its factory, as for every workspace.
- A person closes a workspace that a person opened. The web API then stops serving it and removes no file. A workspace with a run at work is not closed, and a workspace that the operator named is not closed.
- The web API keeps the workspaces that people opened in its data folder, in `workspaces.json`, outside every workspace (ADR-0037). At the next start it serves them again, after the ones that the operator names. A kept folder that is gone, or that is no longer below the root, is left out, and the program says so when it starts.
- Opening and closing act for a named person (BR-0702). With no workspace, the person on the local machine is the user name that git has in the folder the program started in.
- The web UI names the workspace in its address: every address of today is also below `/w/<id>`, and an address without it means the first workspace. `/workspaces` is the view of the workspaces. The header names the workspace and leads to that view.
- The sheet that starts a run in the web UI asks for a run workspace unless the person takes the tick away, so a new run works in a new folder. The web API, the command `factory produce` and the pipeline job ask for none unless told: BR-0224 stays as it is.

This decision adds to ADR-0066 and takes back one of its alternatives. Everything else of ADR-0066 holds.

## Consequences
- One start of the program serves every project of a person. A new project needs no new start.
- The operator still decides what can be served: the workspaces of the flags, and the folder below which people may open more. BR-0709 and BR-0710 say so.
- A person of the web UI can read the names of the folders below the root. On the local machine that person is the user of the machine. Behind a sign-in proxy every signed-in person can, so there the operator must name the root on purpose.
- The web API has state that is not of one workspace: the list. It is in the data folder, and the engine knows nothing of it.
- A program that started `factory-api` without `--workspace`, to serve the folder it starts in, must now name it: `--workspace .`. The guides and the instructions of the packages always named it.
- The list of the web API can change while it runs. The server looks up the workspace of each request, and no longer builds its routes once.
- A link of a notification names its workspace with `/w/<id>`, except for the first workspace that the operator named.
- The header of a phone has no way to the view of the workspaces. Its address works.

## Alternatives
- Keep the fixed list and start the program again for each new project. Not taken: the user asked for the choice in the web UI.
- A field in which the person types a path. Not taken: the user asked for a file view, and a typed path gives no help in finding the folder.
- Let the file view reach every folder of the machine. Not taken: ADR-0066 named this risk. The root keeps the decision with the operator, and the default on the local machine is the folder where the projects of the user are.
- Refuse a folder whose factory is not valid. Not taken: the web UI already shows a factory that is not valid with every error, and the person repairs it from there or in a terminal.
- Find the repositories below the root and list them all. Not taken: it reads every folder of the home folder, and a folder can hold repositories that have no factory.
- Keep the folder that the program starts in as the default workspace. Not taken: started in a folder that is no workspace, the web UI would open on a factory that is not valid, and the list would never be empty.
- Give every run of the web API a run workspace, in the web API. Not taken: the browser extension and other programs use the same route, and BR-0224 says that a run workspace is asked for.

## Evidence
- The user asked for it on 2026-12-21: "let me create new runs and specify a project i should be able to start the factory with bin/factory-api --web web/dist and it offers me a file view to specify and view workspaces", and "when i create a new run it gets to a new folder".
- UC-0709, BR-0709, BR-0710, BR-0711.
- `api/internal/places/places.go`
- `api/internal/places/places_test.go::TestAFolderOutsideTheRootIsNotListedAndNotOpened`
- `api/internal/server/workspaces.go`
- `api/internal/server/places_test.go::TestAPersonOpensAFolderAsAWorkspaceInTheFileView`
- `api/cmd/factory-api/main_test.go::TestWithoutAWorkspaceTheProgramNamesNone`
- `api/cmd/factory-api/main_test.go::TestTheWorkspacesThatAPersonOpenedAreServedAgainAfterAStart`
- `web/src/workspaces/Workspaces.tsx`
- `web/src/ui/place.ts`
