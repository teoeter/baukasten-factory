import type { Setup } from "../api/types";

// The words of the question that sets up a workspace. The component shows
// what these functions give and holds no sentence of its own.

/** What the question is about, as its title. */
export function titleOf(setup: Setup): string {
  switch (setup.state) {
    case "empty":
      return "This workspace has no factory yet";
    case "not_installed":
      return "The packages of this workspace are not installed";
    case "ready":
      return "The factory of this workspace is valid";
    default:
      return "The factory of this workspace is not valid";
  }
}

/** What the set up will do, or what the person can do, in one paragraph. */
export function leadOf(setup: Setup): string {
  const repository = setup.repository ? "" : "makes a repository in this folder, ";
  switch (setup.state) {
    case "empty":
      if (setup.like.length === 0) {
        return "A factory comes from packages, and no other workspace that is served here names packages to take.";
      }
      return `A factory comes from packages. The set up ${repository}${setup.manifest ? "" : "writes apm.yml, "}installs the packages and commits them.`;
    case "not_installed":
      return `Its apm.yml names ${setup.packages.length === 1 ? "1 package" : `${setup.packages.length} packages`}: ${setup.packages.join(", ")}. The set up ${repository}installs them and commits what the package manager wrote.`;
    case "ready":
      return "The workspace is set up.";
    default:
      return "Repair what is listed here. `factory validate` checks the same.";
  }
}

/** What the button of the set up says. Empty when the state has no set up. */
export function actionOf(setup: Setup, busy: boolean): string {
  if (setup.state === "empty" && setup.like.length > 0) {
    return busy ? "Setting up the workspace" : "Set up this workspace";
  }
  if (setup.state === "not_installed") {
    return busy ? "Installing the packages" : "Install the packages";
  }
  return "";
}

/** What the question says while the package manager works. */
export const working = "The package manager installs the packages. This can take a minute.";

/** What the question says to a browser without a person. */
export const nobody = "Nobody is named for this browser, so nothing is set up.";
