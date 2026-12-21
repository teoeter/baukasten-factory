---
id: ADR-0050
title: The factory commits what a change of the packages wrote
status: accepted
date: 2026-12-21
source: design
---
# ADR-0050 The factory commits what a change of the packages wrote

## Context
ADR-0048 says that the factory commits a file that it wrote for a person, alone, with the person as author, and that the files of the package manager and a packed skill use the same step. That step was built for one file that the engine writes itself: the runner settings.

A change of the packages is different in three ways. The package manager writes the files, not the engine (ADR-0042). It writes several: `apm.yml`, `apm.lock.yaml`, and the files it puts into the workspace for the agent, such as `.claude/rules/`, which some workspaces keep under version control. And the factory can be not valid after the change: a package was removed that another one requires, and the next step of the person is to remove that one too.

## Decision
The engine has one operation that commits a change of the packages, with a command: `factory packages commit`. It makes one commit that holds:

- `apm.yml` and `apm.lock.yaml`;
- every file that the lock file names as put into the workspace by a package, in the lock file of the last commit and in the lock file now, so that a file of a removed package leaves with it;
- the folders that the caller names, each a package of the workspace. Packing names the folder it wrote (ADR-0043).

A file that version control ignores, or that did not change, is not in the commit. A workspace outside a repository gets no commit. The author is the person, as ADR-0048 says. Other changes of the workspace stay as they are, and nothing is pushed.

The commit is made also when the factory is not valid after the change. Its message then says so, with the first error. The web UI shows every error (BR-0707).

When version control refuses the commit, the files stay as the package manager left them. The operation reports what version control said, and the person commits or discards the files. This differs from ADR-0048, where the one file is put back: the lock file and the installed packages belong together, and putting two files back would leave them apart.

Before a change of the packages through the web API, the engine checks that the change can be committed alone: no run of the workspace is at work, and `apm.yml`, `apm.lock.yaml` and the folders that the change writes have no changes that are not committed. The installed packages are a protected path, so a session would end its run when they change under it.

## Consequences
- A person can add a package and start a run at once. The workspace has no change that is not committed.
- The history of the repository shows each change of the packages as a commit of its own, with the person who made it.
- A commit can hold a factory that is not valid. No run starts from it (BR-0008), and the message of the commit says so. The person can make the next change in the web UI, which a file that is not committed would refuse.
- At a terminal, `factory packages commit` commits what the person changed with `apm`. It asks for nothing before: the changes are the person's own.
- A file that the package manager puts into the workspace and that an earlier hand also edited is committed with that edit. Such files are written by the package manager and are not edited by hand.

## Alternatives
- Commit only when the factory is valid. Not taken: the artboard "one module on the map" removes a package and says that the factory is not valid until a second package goes too. That second change would be refused for files that are not committed.
- Take the change back when the factory is not valid after it. Not taken: UC-0606 and UC-0607 say that the person sees the errors and repairs the factory.
- Commit every changed file of the workspace. Not taken: the commit would carry the edits of another hand (ADR-0048).
- Let the web API call version control itself. Not taken, as in ADR-0048: a command would not do the same.

## Evidence
- `docs/requirements/business-rules/BR-0218-a-change-of-the-packages-is-committed-as-one-commit.md`
- `core/ops/packages.go` (`PackagesFree`, `CommitPackages`), `cli/internal/cli/packages.go` (`factory packages commit`), `api/internal/packages/packages.go` (`Desk.change`)
- `core/ops/packages_test.go::TestCommitPackagesCommitsTheFilesOfThePackageManagerAlone`, `core/ops/packages_test.go::TestCommitPackagesCommitsAFactoryThatIsNotValidAndSaysSo`, `core/ops/packages_test.go::TestCommitPackagesLeavesTheFilesWhenTheCommitFails`, `cli/internal/cli/packages_test.go::TestPackagesCommitCommitsAFactoryThatIsNotValidAndSaysSo`
