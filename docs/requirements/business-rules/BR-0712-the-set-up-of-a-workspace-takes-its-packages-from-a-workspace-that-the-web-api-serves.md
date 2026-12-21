---
id: BR-0712
title: The set up of a workspace takes its packages from a workspace that the web API serves
---
# BR-0712 The set up of a workspace takes its packages from a workspace that the web API serves

## Statement
When a person sets up a workspace in the web UI, the web API installs only the packages that the `apm.yml` of that workspace names, or the packages that the `apm.yml` of another workspace of its list names. The request names that other workspace by its id and names no package itself.

## Rationale
The web API starts the package manager on the machine of the operator (ADR-0042). A package that a person could name freely would put the words of the person on that command line, and would install code from anywhere. A workspace of the list is a folder that the operator named or that a person opened below the root (BR-0709, BR-0710), and its packages are already in use there (ADR-0070). A package that lies inside the other workspace is left out, so that no project depends on a file of another project.

## Enforced by
- `api/internal/server/setup.go` (`Server.setUp`): reads `like` as the id of a workspace of the list and refuses any other. Tests: `api/internal/server/setup_test.go::TestTheSetUpTakesPackagesOnlyOfAServedWorkspace`, `api/internal/server/setup_test.go::TestAPersonSetsUpAnEmptyWorkspaceLikeAnother`.
- `api/internal/packages/setup.go` (`Like`): gives the packages of a workspace as another workspace names them, and leaves out a package inside the first and a name that the package manager would read as an option. Test: `api/internal/packages/setup_test.go::TestLikeGivesThePackagesOfAWorkspaceAsPathsFromAnother`.

## Applies to
- UC-0710
