---
id: BR-0225
title: A run workspace has the commit and the packages of its home workspace
---
# BR-0225 A run workspace has the commit and the packages of its home workspace

## Statement
A run workspace starts from the commit that its home workspace is on, with the installed packages of its home workspace as that commit locks them.

## Rationale
The factory that a person sees in a workspace is the factory that runs for it. A run workspace whose packages differed from its commit would be judged by checks that no commit names (Article 3). Git ignores the installed packages, so a fresh worktree has none, and the engine does not start the package manager (ADR-0042, ADR-0064).

## Enforced by
- `core/ops/runworkspace.go` (`RunWorkspace`, `lockedAsCommitted`, `copyMissing`): adds the worktree at the commit of the home workspace with no branch, and copies what the package manager installed and the commit does not hold. It makes no run workspace when the list of the packages or its lock differs between the home workspace and that commit. Tests: `core/ops/runworkspace_test.go::TestARunWorkspaceIsAWorktreeAtTheCommitOfItsHomeWorkspace`, `core/ops/runworkspace_test.go::TestARunWorkspaceGetsTheInstalledPackagesOfItsHomeWorkspace`, `core/ops/runworkspace_test.go::TestNoRunWorkspaceWhenTheLockOfThePackagesDiffersFromTheCommit`, `core/ops/runworkspace_test.go::TestARunWorkspaceBelowTheRootOfTheRepositoryIsTheSameFolderOfTheWorktree`.
- The factory of the run workspace is assembled before the run starts, as in any workspace. Nothing compares the installed packages of the home workspace with their lock: a package that was changed by hand there is copied as it is.

## Applies to
- UC-0311
