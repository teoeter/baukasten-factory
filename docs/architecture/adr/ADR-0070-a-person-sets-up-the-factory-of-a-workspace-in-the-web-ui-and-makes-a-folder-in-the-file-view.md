---
id: ADR-0070
title: A person sets up the factory of a workspace in the web UI, and makes a folder in the file view
status: accepted
date: 2026-12-21
source: user
---
# ADR-0070 A person sets up the factory of a workspace in the web UI, and makes a folder in the file view

## Context
ADR-0069 lets a person open any folder below the root as a workspace, also a folder that holds no factory. The web UI then showed the error of the engine and stopped there: "apm.lock.yaml not found: run `apm install`". The person had to go to a terminal and follow the guide [Start a new factory](../../start-a-new-factory.md): `git init`, `apm init`, `apm install` with the path of each package, and a commit. The file view also showed only folders that are there, so the folder of a new project was made at a terminal too.

The user opened an empty folder on 2026-12-21, saw that error, and said: "if so you should ask me to set it up also add an option to create folders".

## Decision
The web UI asks to set up a workspace that has no factory, and the web API does the steps of the guide. The file view makes a folder.

- The web API says for each workspace what it has of what a factory needs: a repository, `apm.yml`, the packages that `apm.yml` names, and whether they are installed. From this it gives one state. `empty`: `apm.yml` is not there or names no package. `not_installed`: it names packages, and the lock file or the folder of the installed packages is not there. `not_valid`: the packages are installed and the factory is not valid. `ready`: the factory is valid.
- In the state `empty` the web UI asks the person which packages the workspace takes. The choice is a workspace that the web API serves and whose `apm.yml` names packages: the new workspace takes the same packages. A package that is named by a path is named by the path from the new workspace. A package that lies inside the other workspace is left out: it is a package of that workspace.
- In the state `not_installed` the web UI asks to install the packages that the workspace names.
- In the state `not_valid` the web UI lists the errors, as before. The person repairs the factory in the design view.
- The set up is one request for a named person. The engine makes a repository when the workspace is in none, and adds the run store to `.gitignore` when version control does not ignore it. The web API starts the package manager: `apm init -y --target claude` when `apm.yml` is not there, then `apm install` with the packages. Then the factory is validated, and the engine commits `apm.yml`, the lock file, the files that the package manager put into the workspace, and `.gitignore` when the set up wrote it. ADR-0042 and ADR-0050 hold as they are: the web API starts the package manager, and the engine commits.
- The set up is refused while a run is at work in the workspace, as every change of the packages is. A workspace whose factory is valid is not set up again.
- The file view makes one folder in the folder that it shows, for a named person. The name is one name of a folder: no path, no name that starts with a dot. The folder that it is made in is below the root (BR-0710). The file view removes, moves and renames nothing.

## Consequences
- A person gets from an empty folder to a factory that can run without a terminal, when one workspace with a factory is served.
- The first factory of a machine still starts at a terminal, or with the packages of a marketplace in the design view: the web API knows no packages by itself.
- The web API writes into a folder that a person opened: a repository, `apm.yml`, the installed packages and one commit. It writes only on the request of a named person, and only what the guide writes.
- In a workspace that lies inside a larger repository the commit of the set up is a commit of that repository, on the branch that is checked out there. This is how every change of the packages through the web UI works (ADR-0050).
- A workspace that takes its packages by path depends on the folder of those packages, as the guide says.
- The package manager can take minutes. The request of the set up waits for it, and the web UI says so.

## Alternatives
- Only say better what to type at a terminal. Not taken: the user asked to be asked, and the web API already starts the package manager for every other change of the packages.
- Name a folder of packages with a flag of the program, and let the person tick packages. Not taken now: a person who ticks packages must know which a factory needs, and a served workspace is a list that is known to work. It can be added beside this.
- Let the person type the packages, as paths or references. Not taken: the words of a person would go to the command line of the package manager.
- Set up the folder when it is opened, without a question. Not taken: opening only serves a folder (BR-0711 and ADR-0069), and the set up writes into it.
- Take a package that lies inside the other workspace too. Not taken: the new workspace would depend on a file of another project.
- A file view that also removes and renames folders. Not taken: nobody asked, and a folder that is removed is lost.

## Evidence
- The user asked for it on 2026-12-21, after the web UI showed "apm.lock.yaml not found in examples/todo: run `apm install`" for an empty folder: "if so you should ask me to set it up also add an option to create folders".
- UC-0710, UC-0709, BR-0707, BR-0710, BR-0712.
- `core/ops/setup.go`
- `core/ops/setup_test.go::TestPrepareMakesARepositoryAndIgnoresTheRunStore`
- `api/internal/packages/setup.go`
- `api/internal/packages/setup_test.go::TestSetUpMakesAFactoryInAnEmptyFolder`
- `api/internal/server/setup.go`
- `api/internal/server/setup_test.go::TestAPersonSetsUpAnEmptyWorkspaceLikeAnother`
- `api/internal/places/places_test.go::TestTheFileViewMakesAFolderBelowTheRoot`
- `web/src/setup/SetUp.tsx`
- `web/src/workspaces/Folders.tsx`
