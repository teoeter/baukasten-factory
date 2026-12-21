---
id: BR-0710
title: The file view reaches only the folders below the root of the operator
---
# BR-0710 The file view reaches only the folders below the root of the operator

## Statement
The web API lists the folders of a folder, makes a folder in it, and opens a folder as a workspace, only when that folder is the root of the file view or below it after every link of the file system is followed. A folder that it makes has one name of a folder: no path, and no name that starts with a dot.

## Rationale
A person of the web UI must not point the program at any folder of the machine: ADR-0066 named this risk. The operator names the root with `--browse`. Without it the root is the home folder of the user on the local machine, and there is none on an address that other machines reach (ADR-0069). The file view names folders only: no file and no content leaves the machine through it. It makes a folder, so that a new project needs no terminal, and it removes, moves and renames nothing (ADR-0070).

## Enforced by
- `api/internal/places/places.go` (`Desk.Folder`, `Desk.List`): follows the links of a path, compares it with the root, and lists only entries that are folders. Tests: `api/internal/places/places_test.go::TestAFolderOutsideTheRootIsNotListedAndNotOpened`, `api/internal/places/places_test.go::TestTheFileViewListsFoldersAndNoFile`, `api/internal/places/places_test.go::TestWithoutARootTheFileViewIsOff`.
- `api/internal/places/places.go` (`Desk.Make`): checks the folder that the new folder is made in as `Desk.Folder` does, and takes only one name of a folder. Tests: `api/internal/places/places_test.go::TestTheFileViewMakesAFolderBelowTheRoot`, `api/internal/places/places_test.go::TestAFolderWithANameThatIsNoNameIsNotMade`.
- `api/cmd/factory-api/main.go` (`rootOf`): gives no root to a program that listens beyond the local machine unless the operator names one. Test: `api/cmd/factory-api/main_test.go::TestBeyondTheLocalMachineTheFileViewIsOffUnlessTheOperatorNamesARoot`.
- `api/cmd/factory-api/main.go` (`build`): leaves out a kept workspace that is no longer below the root. Test: `api/cmd/factory-api/main_test.go::TestTheWorkspacesThatAPersonOpenedAreServedAgainAfterAStart`.

## Applies to
- UC-0709
