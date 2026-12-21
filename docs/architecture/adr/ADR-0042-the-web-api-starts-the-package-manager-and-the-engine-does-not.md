---
id: ADR-0042
title: The web API starts the package manager, and the engine still does not
status: accepted
date: 2026-12-21
source: design
---
# ADR-0042 The web API starts the package manager, and the engine still does not

## Context
Packages are installed and locked with APM, and the engine never starts it: the operator runs `apm install` (ADR-0006). The UX specification lets a person connect a marketplace, browse its packages and add or remove a package from the web UI.

Open item O-43 asked whether a marketplace gives the contract of a package that is not installed. A try with `apm` 0.27.0 against a marketplace on 2026-12-21 decided it: `apm marketplace browse` gives the name, the description and the version of each package, and nothing of its contract.

## Decision
The web API starts the program `apm` for these actions: to list, add and browse marketplaces, and to install and remove a package. After each change of the packages it opens the workspace again through `core/ops`, which validates the factory and its contracts, and it reports every error. The engine stays as it is: `core/` starts no package manager.

The web API reads what `apm` prints. `apm` has no output for a program, so the web API reads the rows of its tables. It starts `apm` with a wide terminal, so that no cell is cut. An exit code that is not zero is a failure, and the answer holds what `apm` said.

- A package is installed by its name in its marketplace: `apm install <package>@<marketplace>`.
- A package is removed by its key in the lock file: `apm uninstall <key>`. The key is the folder of the package below `apm_modules/`.
- A marketplace is added by its address: `apm marketplace add <address>`. `apm` takes an address a second time without a word, so the web API refuses an address that a connected marketplace already has.

What a package adds to which step is read from its contract, so the web UI shows it for an installed package only. For a package that is not installed, the web UI shows the name, the description and the version, and says that the steps show when the package is in the factory.

`apm` keeps the marketplaces for the user of the machine, not for the workspace. A marketplace that a person adds in the web UI is there for every workspace of that user.

The web API refuses a change of the packages while a run of the workspace is at work, and while the files of the package manager have changes that are not committed. After the change the engine commits those files: ADR-0050.

The user decided this on 2026-12-21, with the words "Accept it".

## Consequences
- The web UI can do what UC-0004 describes without a terminal.
- The machine of the web API needs `apm` and the access to the sources of the packages that the operator set up. The web API holds no token.
- An install changes `apm.yml` and `apm.lock.yaml`, which are files of the workspace. ADR-0048 and ADR-0050 say who commits them: the engine, after the change.
- These actions are not operations of the engine and have no command of `factory`: the command is `apm` itself. That is the one exception that ADR-0034 names. Reading the installed packages and committing the change are operations of the engine with a command: `factory packages` and `factory packages commit`.
- The web UI marks no step for a package before it is installed. The yellow marks of the artboard "browse the marketplace and add packages" are not drawn.
- The web API depends on the form of the tables that `apm` prints. A new version of `apm` can change it. The tests hold the tables of version 0.27.0, and a table that cannot be read is an error that names the command.
- A warning that `apm` prints after a change, such as a file that it could not remove, is passed on to the person.
- When `apm` fails after it changed a file, that file stays with a change that is not committed. The next change of the packages is refused and names the file.

## Alternatives
- An operation of `core/ops` that starts `apm`. Not taken: the engine would depend on a program it only reads the output of today.
- Show the command and let the person run it. Not taken: the UX adds the package in place.
- Read the files in which `apm` keeps its marketplaces and its cache. Not taken: they are not an interface of `apm`, and its tables are what a person sees too.
- Fetch the source of each package of a marketplace to read its contract before the install. Not taken: it is an install by another name, with the tokens and the network that only `apm` has.

## Evidence
- `docs/requirements/use-cases/UC-0606-add-a-package-from-a-marketplace.md`
- `docs/requirements/use-cases/UC-0607-see-where-a-package-sits-and-what-it-did.md`
- `docs/requirements/business-rules/BR-0707-a-change-of-the-packages-through-the-web-ui-is-validated.md`
- `api/internal/packages/apm.go` (`Apm`, `readTable`), `api/internal/packages/packages.go` (`Desk`)
- `api/internal/packages/apm_test.go::TestReadTableReadsTheRowsOfWhatApmPrints`, `api/internal/packages/apm_test.go::TestATableWithoutTheColumnIsAnErrorThatNamesTheCommand`, `api/internal/packages/packages_test.go::TestConnectAddsAMarketplaceOnceAndSaysWhyNot`
- A check in a browser on 2026-12-21 with `apm` 0.27.0 in a scratch workspace: a skill was packed, and a package of a marketplace was added and removed. `apm` warned that it could not remove a file of the package, and the web UI showed the warning.
