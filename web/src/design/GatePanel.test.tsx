import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { copyOf, exampleConflict, exampleFactory, examplePackageRemoved, examplePacked, examplePackagesAdded, examplePreview, exampleToolFailed } from "../api/examples";
import { walk } from "../api/types";
import { text } from "../ui/testing";
import { GatePanel, Outcome } from "./GatePanel";
import { standIn } from "./standin";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const steps = walk(exampleFactory.steps);
const review = steps.find((s) => s.step === "review")!;
const packing = { "POST /api/v1/components": { status: 200, body: examplePreview } };

test("a chosen skill shows the entry of the contract before anything is written", async () => {
  const sent = standIn(packing);
  render(<GatePanel step={review} steps={steps} choice={{ kind: "skill", name: "house-rules" }} onSelect={() => {}} onChanged={() => {}} />);

  const card = screen.getByRole("region", { name: "Put house-rules on this block" });
  const entry = await within(card).findByLabelText("The entry of the contract");
  expect(entry.textContent).toBe(examplePreview.entry);
  expect(text(card)).toContain("The agent of review loads the skill before it works. It adds no check to the gate.");
  expect(sent).toEqual([{ method: "POST", path: "/api/v1/components", body: { loop: "outer", step: "review", skill: "house-rules", preview: true } }]);
});

test("a skill is not packed as a judge, and the panel says why", async () => {
  standIn(packing);
  render(<GatePanel step={review} steps={steps} choice={{ kind: "skill", name: "house-rules" }} onSelect={() => {}} onChanged={() => {}} />);

  expect(screen.getByRole("button", { name: "The agent loads it" }).getAttribute("aria-pressed")).toBe("true");
  const judge = screen.getByRole("button", { name: "A judge scores with it" }) as HTMLButtonElement;
  expect(judge.disabled).toBe(true);
  expect(judge.title).toContain("a judge needs a sample that must pass and one that must fail");
  expect(text(screen.getByRole("region", { name: "Put house-rules on this block" }))).toContain("A judge is not packed: it needs a sample that must pass and one that must fail.");
});

test("packing sends the skill and the block, and says that it is on the block and committed", async () => {
  const sent = standIn(packing);
  const onChanged = vi.fn();
  render(<GatePanel step={review} steps={steps} choice={{ kind: "skill", name: "house-rules" }} onSelect={() => {}} onChanged={onChanged} />);
  await screen.findByLabelText("The entry of the contract");

  vi.unstubAllGlobals();
  const again = standIn({ "POST /api/v1/components": { status: 200, body: { ...copyOf(examplePacked), commit: "0123456789abcdef", files: ["apm.yml", "apm.lock.yaml", "team-skills"] } } });
  fireEvent.click(screen.getByRole("button", { name: "Pack it and add it" }));

  const said = await screen.findByRole("status");
  expect(text(said)).toBe("Packed into team-skills/ and on review. The factory and its contracts are valid. Commit 0123456 holds the change alone.");
  expect(again).toEqual([{ method: "POST", path: "/api/v1/components", body: { loop: "outer", step: "review", skill: "house-rules", preview: false } }]);
  expect(sent).toHaveLength(1);
  // The map is asked again only when the person has read what happened.
  expect(onChanged).not.toHaveBeenCalled();
  fireEvent.click(screen.getByRole("button", { name: "Show it on the map" }));
  expect(onChanged).toHaveBeenCalledOnce();
});

test("a packing that is refused shows why, and the person can try again", async () => {
  standIn({ "POST /api/v1/components": { status: 409, body: exampleConflict } });
  render(<GatePanel step={review} steps={steps} choice={{ kind: "skill", name: "house-rules" }} onSelect={() => {}} onChanged={() => {}} />);

  expect(text(await screen.findByRole("alert"))).toBe(exampleConflict.message);
  // Without the entry nothing can be packed.
  expect((screen.getByRole("button", { name: "Pack it and add it" }) as HTMLButtonElement).disabled).toBe(true);
});

test("a package of a marketplace is added as a package, with what the package manager said when it fails", async () => {
  const sent = standIn({ "POST /api/v1/packages": { status: 502, body: exampleToolFailed } });
  const onChanged = vi.fn();
  render(<GatePanel step={review} steps={steps} choice={{ kind: "offer", name: "license-check", marketplace: "baukasten" }} onSelect={() => {}} onChanged={onChanged} />);

  const card = screen.getByRole("region", { name: "Add license-check to the factory" });
  expect(text(card)).toContain("license-check is a package");
  expect(text(card)).toContain("It brings its own contract");
  fireEvent.click(within(card).getByRole("button", { name: "Add license-check to the factory" }));
  expect(text(await screen.findByRole("alert"))).toContain("Failed to download the package");
  expect(sent).toEqual([{ method: "POST", path: "/api/v1/packages", body: { packages: [{ name: "license-check", marketplace: "baukasten" }] } }]);

  vi.unstubAllGlobals();
  standIn({ "POST /api/v1/packages": { status: 200, body: examplePackagesAdded } });
  fireEvent.click(within(card).getByRole("button", { name: "Add license-check to the factory" }));
  await waitFor(() => expect(text(screen.getByRole("status"))).toBe("license-check is in the factory. The factory and its contracts are valid. No commit was made."));
});

test("a change that leaves the factory not valid lists every error and what the package manager warned of", () => {
  render(<Outcome done={{ ...copyOf(examplePackageRemoved), warnings: ["Integration cleanup failed"] }} what="demo is removed from the factory." />);

  const alert = screen.getByRole("alert");
  expect(text(alert)).toContain("demo is removed from the factory. The factory is not valid now, so no run starts. No commit was made.");
  expect(text(alert)).toContain("package strict requires package demo, which is not installed");
  expect(text(screen.getByRole("list", { name: "What the package manager warned of" }))).toBe("The package manager warned: Integration cleanup failed");
});
