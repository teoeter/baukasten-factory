---
id: ADR-0064
title: A run workspace is a worktree that the engine makes, with the packages of its home workspace
status: accepted
date: 2026-12-21
source: design
---
# ADR-0064 A run workspace is a worktree that the engine makes, with the packages of its home workspace

## Context
ADR-0063 lets a run work in a workspace of its own. The engine treats a workspace as one folder that holds everything: the files of the change, the factory definition, the runner settings, the installed packages and the run store (ADR-0013). Every operation takes that one folder.

Version control gives a second set of files of the same repository at low cost: a worktree. A fresh worktree holds what the commit holds. It does not hold what git ignores, and git ignores the installed packages. The engine does not start the package manager (ADR-0042).

## Decision
The engine makes a run workspace when a requester asks for one. The workspace in which the requester asks is the home workspace of the run workspace.

- The engine adds a worktree of the repository at the commit that the home workspace is on, with no branch. The release action makes the branch of the run there, as it does in a checkout of the pipeline.
- The worktrees are in a folder beside the root of the repository, named after the repository with `-runs` at its end. The operator can name another folder when starting the program. The folder of a run workspace has the id of its run as its name. When the home workspace is a folder below the root of the repository, the run workspace is the same folder below the root of the worktree.
- The engine copies into the run workspace what the package manager installed in the home workspace and the commit does not hold. It does so only when the list of packages and its lock are the same in the home workspace and in the commit. Otherwise it makes no run workspace and says that the change of the packages must be committed first.
- The engine writes into the run store of the run workspace which workspace is its home.
- The request of the run is written in the run workspace, not in the home workspace.
- A run workspace is a workspace in full. Every operation of the engine works in it as in any workspace, and the engine has no second kind of run.
- When the run cannot start, the engine removes the run workspace that it made for it.

## Consequences
- The engine starts version control to add and to remove a worktree. It did so before only to read, to take a snapshot and to commit a settings file.
- The run of a run workspace uses the same packages as a run in its home workspace, without the package manager and without a network.
- A run workspace costs the disk space of one checkout and of the installed packages.
- The record of the run is in the run workspace while it exists. A reader that starts in the home workspace looks in its run workspaces too (UC-0312), and the record moves home when the run workspace is removed: ADR-0067.
- A check that copies the workspace must leave out the file `.git` of a worktree, as it leaves out the folder `.git` of a checkout. The two checks of `go-tdd` that copy it do.
- The intent of a run in a run workspace is not in the home workspace. It reaches the home workspace with the merge of the branch of the run.

## Alternatives
- One run store in the home workspace, and a second folder only for the files of the change. Not taken: every operation of the engine would need two folders, the protected paths and the approvals are bound to one workspace, and a worktree that a person made would work in another way than a run workspace.
- The package manager installs the packages in each run workspace. Not taken: it needs a network and time for each run, and the engine does not start the package manager. A face may still do it in a worktree that a person made.
- A link from the run workspace to the installed packages of the home workspace. Not taken: the comparison of hashes does not follow a link (Article 6, `Not yet held`), so the packages would not be protected.
- A full clone for each run. Not taken: it costs more, and the branch of the run would have to be fetched from it.
- The worktrees below the run store of the home workspace. Not taken: the tools and the checks of the home workspace would walk into them.

## Evidence
- The user left this decision to the design on 2026-12-21, with the words "you decide continue".
- UC-0311, BR-0224 and BR-0225.
- `.gitignore`: git ignores `apm_modules/` and `.factory/`.
- `packages/git-release/actions/commit-change/main.go`: makes the branch of the run with a switch in the workspace, which moves only the worktree it runs in.
- `packages/go-tdd/checks/mutation/run.go`, `packages/go-tdd/checks/go-test/main.go`: leave out `.git` when they copy the workspace, a folder or a file.
- `core/ops/runworkspace.go`
- `core/ops/runworkspace_test.go::TestARunWorkspaceIsAWorktreeAtTheCommitOfItsHomeWorkspace`
- `core/ops/runworkspace_test.go::TestARunWorkspaceGetsTheInstalledPackagesOfItsHomeWorkspace`
- `packages/git-release/actions/commit-change/main_test.go::TestTheChangeIsCommittedOnABranchOfTheRunInAWorktree`
- `packages/go-tdd/checks/mutation/run_test.go::TestTheCopyLeavesOutTheGitFileOfAWorktree`
