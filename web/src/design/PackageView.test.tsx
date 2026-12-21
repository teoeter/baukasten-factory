import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { copyOf, exampleConflict, exampleFactory, exampleNotFound, examplePackage, examplePackageRemoved, examplePackages } from "../api/examples";
import { text } from "../ui/testing";
import { PackageView } from "./PackageView";
import { standIn } from "./standin";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

test("one module is marked on the map, with its bricks, their types, their blocks and the threshold of a judge", async () => {
  // A second module sits on review beside demo.
  const factory = copyOf(exampleFactory);
  factory.steps[2].packages.push({ name: "strict", components: [{ id: "strict-rules", type: "instruction" }] });
  standIn();
  const { container } = render(<PackageView name="demo" factory={factory} again={0} onChanged={() => {}} />);

  expect(screen.getByRole("heading", { level: 1, name: "Where demo sits" })).toBeDefined();
  const side = screen.getByRole("complementary", { name: "The module demo" });
  await within(side).findByText("Its 5 bricks");
  expect(text(screen.getByRole("main"))).toContain("Loaded On 4 blocks strict requires it");
  // The bricks of the module are marked, the others are dimmed.
  const onReview = Array.from(container.querySelectorAll('[data-bricks="outer/review"] > span'));
  expect(onReview.map((b) => `${b.textContent} ${b.className}`)).toEqual(["demo brick brick-on", "strict brick brick-dim"]);
  expect(text(screen.getByRole("main"))).toContain("Marked The bricks of this module. The others are dimmed.");

  expect(text(side)).toContain("Writes the specs and checks them.");
  expect(text(side)).toContain("wording judge, needs 0.80 review");
  expect(text(side)).toContain("writer skill specify, implement");
  expect(text(side)).toContain("Installed in apm_modules/_local/demo.");
});

test("the runs say which check of the module failed most often", async () => {
  const module = copyOf(examplePackage);
  module.checks = module.checks.filter((c) => c.check !== "sign");
  standIn({ "GET /api/v1/packages/demo": { status: 200, body: module } });
  render(<PackageView name="demo" factory={exampleFactory} again={0} onChanged={() => {}} />);

  const runs = await screen.findByRole("region", { name: "In the runs" });
  expect(text(runs)).toContain("In the runs wording failed 3 of 4");
  expect(text(runs)).toContain("Mean score 0.63, needs 0.80. Its finding “precise wording” came back 22 times.");
  expect((runs.querySelector(".spent-bar > div") as HTMLElement).style.width).toBe("75%");
});

test("a module in a workspace without a run has no numbers yet", async () => {
  standIn({ "GET /api/v1/packages/demo": { status: 200, body: { ...copyOf(examplePackage), runs: 0, checks: [], findings: [] } } });
  render(<PackageView name="demo" factory={exampleFactory} again={0} onChanged={() => {}} />);

  expect(text(await screen.findByRole("region", { name: "In the runs" }))).toBe("In the runs No run was recorded, so the runs have no numbers for this module yet.");
  expect(screen.getByText("Its 5 bricks")).toBeDefined();
});

test("removing a required module names what requires it, asks, and then shows that the factory is not valid", async () => {
  const sent = standIn({ "DELETE /api/v1/packages/demo": { status: 200, body: examplePackageRemoved } });
  const onChanged = vi.fn();
  const { rerender } = render(<PackageView name="demo" factory={exampleFactory} again={0} onChanged={onChanged} />);

  const side = screen.getByRole("complementary", { name: "The module demo" });
  fireEvent.click(await within(side).findByRole("button", { name: "Remove it" }));
  expect(text(side)).toContain("Strict requires this module. Removing it makes the factory not valid until strict goes too. The package manager removes it, and the change is committed.");
  expect(sent.filter((s) => s.method === "DELETE")).toHaveLength(0);

  // The person can still keep it.
  fireEvent.click(within(side).getByRole("button", { name: "Keep it" }));
  expect(within(side).getByRole("button", { name: "Remove it" })).toBeDefined();

  fireEvent.click(within(side).getByRole("button", { name: "Remove it" }));
  fireEvent.click(within(side).getByRole("button", { name: "Yes, remove demo" }));
  const alert = await within(side).findByRole("alert");
  expect(text(alert)).toContain("demo is removed from the factory. The factory is not valid now, so no run starts.");
  expect(text(alert)).toContain("package strict requires package demo, which is not installed");
  expect(sent.filter((s) => s.method === "DELETE").map((s) => s.path)).toEqual(["/api/v1/packages/demo"]);
  expect(onChanged).toHaveBeenCalledOnce();
  // The design asks everything again. The module is gone: it is not asked for.
  rerender(<PackageView name="demo" factory={exampleFactory} again={1} onChanged={onChanged} />);
  expect(sent.filter((s) => s.method === "GET" && s.path === "/api/v1/packages/demo")).toHaveLength(1);
  expect(within(side).getByRole("alert")).toBeDefined();
  expect(text(screen.getByRole("main"))).toContain("Removed");
  expect(screen.getByRole("link", { name: "Back to all modules" }).getAttribute("href")).toBe("/design");
});

test("a removal that is refused says why and removes nothing", async () => {
  standIn({ "GET /api/v1/packages/strict": { status: 200, body: { ...copyOf(examplePackage), ...examplePackages.packages[1] } }, "DELETE /api/v1/packages/strict": { status: 409, body: exampleConflict } });
  render(<PackageView name="strict" factory={exampleFactory} again={0} onChanged={() => {}} />);

  fireEvent.click(await screen.findByRole("button", { name: "Remove it" }));
  // Nothing requires strict.
  expect(text(screen.getByRole("complementary"))).toContain("Remove strict from the factory? The package manager removes it, and the change is committed.");
  fireEvent.click(screen.getByRole("button", { name: "Yes, remove strict" }));
  expect(text(await screen.findByRole("alert"))).toBe(exampleConflict.message);
  expect(screen.getByRole("button", { name: "Yes, remove strict" })).toBeDefined();
});

test("a module that is not installed says so", async () => {
  standIn({ "GET /api/v1/packages/nothing": { status: 404, body: exampleNotFound } });
  render(<PackageView name="nothing" factory={exampleFactory} again={0} onChanged={() => {}} />);

  expect(text(await screen.findByRole("alert"))).toBe("No package nothing is installed. Go to all modules.");
});
