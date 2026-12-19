---
id: BR-0009
title: One factory definition is used
---
# BR-0009 One factory definition is used

## Statement
The factory uses one factory definition: the file that is named, else the one of the workspace, else the one of the only installed package that ships one.

## Rationale
A factory is a package with a factory definition, and a project changes the factory for itself only by a factory definition of its own (`docs/run-the-factory.md`, "Use a different factory"). Why two packages that ship a factory definition are an error, and not ordered, is not recorded.

## Enforced by
- `internal/assembly/assembly.go` (`locate`): a named file is used and must exist; else the factory definition of the workspace is used, with a note for each installed package whose factory definition is not used; else the one of the only installed package that ships one; none or more than one is a configuration error. Tests: `internal/assembly/assembly_test.go::TestANamedFactoryFileMustExist`, `internal/assembly/assembly_test.go::TestTheFactoryOfTheWorkspaceIsUsedWhenThereIsOne`, `internal/assembly/assembly_test.go::TestTheWorkspaceFactoryWinsOverAPackageAndSaysSo`, `internal/assembly/assembly_test.go::TestAnInstalledPackageShipsTheFactory`, `internal/assembly/assembly_test.go::TestLoadFailsWithoutAFactoryAndWithMoreThanOne`.
- `internal/apm/apm.go` (`Installed`): finds the installed packages that ship a factory definition. Test: `internal/apm/apm_test.go::TestInstalledNamesEveryPackageAndFindsTheFactoriesTheyShip`.
- `internal/cli/cli.go`: the flag `--factory` names the file, relative to the workspace or absolute. Test: `internal/cli/cli_test.go::TestFactoryFlagAcceptsAnAbsolutePath`.

## Applies to
- UC-0001
- UC-0002
- UC-0005
