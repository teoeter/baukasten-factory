import { expect, test } from "vitest";
import { exampleSetup } from "../api/examples";
import type { Setup } from "../api/types";
import { actionOf, leadOf, titleOf } from "./words";

const named: Setup = { state: "not_installed", repository: true, manifest: true, packages: ["../packages/go-factory", "../packages/go-tdd"], errors: ["apm.lock.yaml not found"], like: [] };

test("the title says what the workspace lacks", () => {
  expect(titleOf(exampleSetup)).toBe("This workspace has no factory yet");
  expect(titleOf(named)).toBe("The packages of this workspace are not installed");
  expect(titleOf({ ...named, state: "not_valid" })).toBe("The factory of this workspace is not valid");
  expect(titleOf({ ...named, state: "ready" })).toBe("The factory of this workspace is valid");
});

test("the lead names only what the set up still has to make", () => {
  expect(leadOf(exampleSetup)).toBe("A factory comes from packages. The set up makes a repository in this folder, writes apm.yml, installs the packages and commits them.");
  expect(leadOf({ ...exampleSetup, repository: true, manifest: true })).toBe("A factory comes from packages. The set up installs the packages and commits them.");
  expect(leadOf({ ...exampleSetup, like: [] })).toContain("no other workspace that is served here names packages");
  expect(leadOf(named)).toBe("Its apm.yml names 2 packages: ../packages/go-factory, ../packages/go-tdd. The set up installs them and commits what the package manager wrote.");
  expect(leadOf({ ...named, repository: false, packages: ["./one"] })).toBe("Its apm.yml names 1 package: ./one. The set up makes a repository in this folder, installs them and commits what the package manager wrote.");
});

test("a state without a set up has no button", () => {
  expect(actionOf(exampleSetup, false)).toBe("Set up this workspace");
  expect(actionOf(exampleSetup, true)).toBe("Setting up the workspace");
  expect(actionOf(named, false)).toBe("Install the packages");
  expect(actionOf(named, true)).toBe("Installing the packages");
  expect(actionOf({ ...exampleSetup, like: [] }, false)).toBe("");
  expect(actionOf({ ...named, state: "not_valid" }, false)).toBe("");
  expect(actionOf({ ...named, state: "ready" }, false)).toBe("");
});
