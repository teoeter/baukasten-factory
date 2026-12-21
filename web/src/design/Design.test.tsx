import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { copyOf, exampleFactory, examplePackageRemoved, examplePackages, exampleToolFailed } from "../api/examples";
import { text } from "../ui/testing";
import { Design } from "./Design";
import { standIn } from "./standin";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

test("the design shows the factory as blocks with the modules on each, and counts them", async () => {
  standIn();
  render(<Design />);

  expect(await screen.findByRole("heading", { level: 1, name: "Steps are blocks. Modules are bricks." })).toBeDefined();
  const main = screen.getByRole("main");
  expect(text(main)).toContain("Design · demo is valid");
  expect(text(main)).toContain("Factory and 2 contracts are valid 2 modules loaded 2 loops · 5 steps");
  // Each block says the checks of its gate.
  expect(screen.getByRole("img").getAttribute("aria-label")).toBe("The steps of the factory as a graph: specify no check, implement no check, verify 1 check, build no check, review 1 check.");
  // The modules of a block stand above it.
  expect(text(main.querySelector('[data-bricks="outer/review"]'))).toBe("demo");
  expect(main.querySelector('[data-bricks="outer/build"]')).toBeNull();
  expect(screen.getByRole("link", { name: "Browse the marketplace" }).getAttribute("href")).toBe("/design/marketplace");
});

test("the panel shows the gate of the chosen block, and a block that nothing extends says so", async () => {
  standIn();
  render(<Design />);

  const side = await screen.findByRole("complementary", { name: "The gate of specify" });
  expect(text(side)).toContain("On this block now");
  expect(text(side)).toContain("house-style instruction demo");
  expect(text(side)).toContain("writer skill demo");
  expect(text(side)).toContain("Choose a brick below the map to put it on this block.");

  fireEvent.click(screen.getByRole("button", { name: "review, 1 check" }));
  expect(text(screen.getByRole("complementary", { name: "The gate of review" }))).toContain("wording judge demo");

  // The arrows go through the blocks in the order of the factory.
  fireEvent.click(screen.getByRole("button", { name: "The block before" }));
  const build = screen.getByRole("complementary", { name: "The gate of build" });
  expect(text(build)).toContain("No package extends this block. It runs a loop, and its gate follows the gates of that loop.");
  expect(screen.getByRole("button", { name: "build, no check" }).getAttribute("aria-pressed")).toBe("true");
});

test("a block without a package says that a skill gives it its first agent", async () => {
  const bare = copyOf(exampleFactory);
  bare.steps[0].packages = [];
  standIn({ "GET /api/v1/factory": { status: 200, body: bare } });
  render(<Design />);

  const side = await screen.findByRole("complementary", { name: "The gate of specify" });
  expect(text(side)).toContain("No package extends this block. A skill gives it its first agent.");
});

test("the bricks below the map are the skills of the workspace and the packages of a marketplace that are not in the factory", async () => {
  standIn();
  render(<Design />);

  const skill = await screen.findByRole("button", { name: "house-rules" });
  expect(skill.getAttribute("title")).toBe("The rules of the house for a review.");
  expect(await screen.findByText("From teoeter/baukasten")).toBeDefined();
  expect(screen.getByRole("button", { name: "go-security" })).toBeDefined();
  expect(screen.getByRole("button", { name: "license-check" })).toBeDefined();
  // demo is in the factory: it is no brick to add.
  expect(screen.queryByRole("button", { name: "demo" })).toBeNull();

  // A skill is packed, a package of a marketplace is added as it is.
  fireEvent.click(skill);
  expect(skill.getAttribute("aria-pressed")).toBe("true");
  expect(await screen.findByRole("region", { name: "Put house-rules on this block" })).toBeDefined();
  fireEvent.click(screen.getByRole("button", { name: "go-security" }));
  const offer = screen.getByRole("region", { name: "Add go-security to the factory" });
  expect(text(offer)).toContain("It brings its own contract");
  expect(within(offer).getByRole("button", { name: "Add go-security to the factory" })).toBeDefined();
  expect(screen.queryByRole("region", { name: "Put house-rules on this block" })).toBeNull();
});

test("a package manager that fails says so where its packages would stand", async () => {
  standIn({ "GET /api/v1/marketplaces": { status: 502, body: exampleToolFailed } });
  render(<Design />);

  expect(await screen.findByText(/The package manager failed at/)).toBeDefined();
  expect(screen.getByRole("button", { name: "house-rules" })).toBeDefined();
});

test("a click on a module opens it on the map", async () => {
  standIn();
  render(<Design />);

  fireEvent.click(await screen.findByRole("button", { name: "demo on review" }));
  expect(window.location.pathname).toBe("/design/packages/demo");
});

test("a factory that is not valid shows its errors and its modules, and no map", async () => {
  const broken = { ...copyOf(exampleFactory), valid: false, errors: examplePackageRemoved.errors, steps: [] };
  const packages = { ...copyOf(examplePackages), valid: false, errors: examplePackageRemoved.errors };
  packages.packages = packages.packages.slice(1);
  standIn({ "GET /api/v1/factory": { status: 200, body: broken }, "GET /api/v1/packages": { status: 200, body: packages } });
  render(<Design />);

  const alert = await screen.findByRole("alert");
  expect(text(alert)).toContain("The factory is not valid, so no run starts");
  expect(text(alert)).toContain("package strict requires package demo, which is not installed");
  expect(within(alert).getByRole("link", { name: "strict" }).getAttribute("href")).toBe("/design/packages/strict");
  expect(text(screen.getByRole("main"))).toContain("The factory is not valid 1 module loaded");
  expect(screen.queryByRole("img")).toBeNull();
  expect(screen.queryByRole("complementary")).toBeNull();
});

test("a workspace without packages leads to the set up and to the marketplace", async () => {
  const errors = ["apm.lock.yaml not found in /home/ana/work/todo: run `apm install`"];
  const broken = { ...copyOf(exampleFactory), valid: false, errors, steps: [] };
  standIn({ "GET /api/v1/factory": { status: 200, body: broken }, "GET /api/v1/packages": { status: 200, body: { ...copyOf(examplePackages), valid: false, errors, packages: [] } } });
  render(<Design />);

  const alert = await screen.findByRole("alert");
  expect(text(alert)).toContain("No package is installed.");
  expect(within(alert).getByRole("link", { name: "The live view asks to set the workspace up" }).getAttribute("href")).toBe("/");
  expect(within(alert).getByRole("link", { name: "add packages of a marketplace" }).getAttribute("href")).toBe("/design/marketplace");
});

test("the address of a module shows that module, and the address of the marketplace the sheet", async () => {
  standIn();
  const { unmount } = render(<Design pkg="demo" />);
  expect(await screen.findByRole("heading", { level: 1, name: "Where demo sits" })).toBeDefined();
  unmount();

  render(<Design sheet="marketplace" />);
  expect(await screen.findByRole("dialog", { name: "Add packages to the factory" })).toBeDefined();
  expect(screen.getByRole("heading", { level: 1, name: "Steps are blocks. Modules are bricks." })).toBeDefined();
});
