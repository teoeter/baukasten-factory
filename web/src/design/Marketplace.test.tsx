import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { copyOf, exampleConflict, exampleFactory, exampleMarketplaceAdded, examplePackageRemoved, examplePackages, examplePackagesAdded, exampleToolFailed } from "../api/examples";
import { text } from "../ui/testing";
import { Marketplace } from "./Marketplace";
import { standIn } from "./standin";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

function open(onChanged = () => {}, onClose = () => {}) {
  return render(<Marketplace factory={exampleFactory} packages={examplePackages} onChanged={onChanged} onClose={onClose} />);
}

test("the marketplace lists the marketplaces and their packages, and says which are in the factory", async () => {
  standIn();
  open();

  const sheet = screen.getByRole("dialog", { name: "Add packages to the factory" });
  expect(await within(sheet).findByRole("button", { name: /All marketplaces 1 connected · 4 packages/ })).toBeDefined();
  expect(within(sheet).getByRole("button", { name: /teoeter\/baukasten 4 packages · 1 in the factory/ })).toBeDefined();
  expect(within(sheet).getByRole("button", { name: "All 4" }).getAttribute("aria-pressed")).toBe("true");
  expect(within(sheet).getByRole("button", { name: "Not in the factory 3" })).toBeDefined();
  expect(within(sheet).getByRole("button", { name: "In the factory 1" })).toBeDefined();

  // A package of the factory shows what it adds and where it sits.
  const demo = within(sheet).getByRole("link", { name: "demo" }).closest(".card") as HTMLElement;
  expect(within(demo).getByText("Loaded")).toBeDefined();
  expect(within(demo).getByText("Writes the specs and checks them.")).toBeDefined();
  expect(within(demo).getByText("1 skill · 1 instruction · 1 validator · 1 judge · 1 approval")).toBeDefined();
  expect(text(demo)).toContain("Sits on specify, implement, verify, review");
  expect(demo.querySelectorAll(".bricks span")).toHaveLength(5);
  expect(demo.querySelectorAll(".bricks span.on")).toHaveLength(4);
  // A package that is not in the factory shows only what the marketplace gives.
  const security = within(sheet).getByRole("checkbox", { name: "Select go-security" }).closest(".card") as HTMLElement;
  expect(within(security).getByText("Keeps secrets and risky calls out of the code.")).toBeDefined();
  expect(within(security).getByText("Its bricks and its blocks show when it is in the factory.")).toBeDefined();
  expect(text(security)).not.toContain("Sits on");
});

test("the packages can be narrowed by a text and to the ones that are not in the factory", async () => {
  standIn();
  open();
  await screen.findByRole("checkbox", { name: "Select go-security" });

  fireEvent.click(screen.getByRole("button", { name: "Not in the factory 3" }));
  expect(screen.queryByRole("link", { name: "demo" })).toBeNull();
  expect(screen.getAllByRole("checkbox")).toHaveLength(3);

  fireEvent.change(screen.getByLabelText("Find a package"), { target: { value: "licence" } });
  expect(screen.getAllByRole("checkbox").map((c) => c.getAttribute("aria-label"))).toEqual(["Select license-check"]);
  expect(screen.getByRole("button", { name: "Not in the factory 1" })).toBeDefined();

  fireEvent.change(screen.getByLabelText("Find a package"), { target: { value: "nothing like it" } });
  expect(screen.getByText("No package matches.")).toBeDefined();
});

test("selected packages are added, and the sheet says that the factory is valid", async () => {
  const sent = standIn({ "POST /api/v1/packages": { status: 200, body: { ...copyOf(examplePackagesAdded), commit: "0123456789abcdef", files: ["apm.yml", "apm.lock.yaml"] } } });
  const onChanged = vi.fn();
  open(onChanged);

  const add = screen.getByRole("button", { name: "Add to the factory" }) as HTMLButtonElement;
  expect(add.disabled).toBe(true);
  expect(screen.getByText("No package selected")).toBeDefined();

  fireEvent.click(await screen.findByRole("checkbox", { name: "Select go-security" }));
  fireEvent.click(screen.getByRole("checkbox", { name: "Select docs-review" }));
  expect(screen.getByText("2 packages selected: go-security, docs-review")).toBeDefined();
  fireEvent.click(screen.getByRole("checkbox", { name: "Select docs-review" }));
  expect(screen.getByText("1 package selected: go-security")).toBeDefined();

  fireEvent.click(screen.getByRole("button", { name: "Add 1 to the factory" }));
  expect(text(await screen.findByRole("status"))).toBe("go-security is in the factory. The factory and its contracts are valid. Commit 0123456 holds the change alone.");
  expect(sent.filter((s) => s.method === "POST")).toEqual([{ method: "POST", path: "/api/v1/packages", body: { packages: [{ name: "go-security", marketplace: "baukasten" }] } }]);
  expect(onChanged).toHaveBeenCalledOnce();
  // The marketplaces are asked again: the package is in the factory now.
  await waitFor(() => expect(sent.filter((s) => s.path === "/api/v1/marketplaces")).toHaveLength(2));
});

test("a failed install shows the message of the package manager, and a factory that is not valid its errors", async () => {
  standIn({ "POST /api/v1/packages": { status: 502, body: exampleToolFailed } });
  const onChanged = vi.fn();
  open(onChanged);

  fireEvent.click(await screen.findByRole("checkbox", { name: "Select license-check" }));
  fireEvent.click(screen.getByRole("button", { name: "Add 1 to the factory" }));
  expect(text(await screen.findByRole("alert"))).toContain("Failed to download the package");
  expect(onChanged).not.toHaveBeenCalled();
  expect(screen.queryByRole("status")).toBeNull();

  vi.unstubAllGlobals();
  standIn({ "POST /api/v1/packages": { status: 200, body: examplePackageRemoved } });
  fireEvent.click(screen.getByRole("button", { name: "Add 1 to the factory" }));
  await waitFor(() => expect(text(screen.getByRole("alert"))).toContain("The factory is not valid now, so no run starts."));
  expect(text(screen.getByRole("alert"))).toContain("package strict requires package demo");
});

test("a marketplace is connected by its address, and one that is connected already says so", async () => {
  const sent = standIn({ "POST /api/v1/marketplaces": { status: 409, body: { ...exampleConflict, message: "The marketplace baukasten is connected already. Nothing changed." } } });
  open();
  await screen.findByRole("button", { name: /teoeter\/baukasten/ });

  const form = screen.getByRole("form", { name: "Add a marketplace" });
  const connect = within(form).getByRole("button", { name: "Add the marketplace" }) as HTMLButtonElement;
  expect(connect.disabled).toBe(true);
  fireEvent.change(within(form).getByLabelText("The address of a marketplace"), { target: { value: " teoeter/baukasten " } });
  fireEvent.click(connect);
  expect(text(await within(form).findByRole("alert"))).toBe("The marketplace baukasten is connected already. Nothing changed.");
  expect(sent.filter((s) => s.method === "POST")).toEqual([{ method: "POST", path: "/api/v1/marketplaces", body: { address: "teoeter/baukasten" } }]);
  expect(screen.getAllByRole("button", { name: /packages · \d in the factory/ })).toHaveLength(1);

  vi.unstubAllGlobals();
  const again = standIn({ "POST /api/v1/marketplaces": { status: 201, body: exampleMarketplaceAdded }, "GET /api/v1/marketplaces": { status: 200, body: exampleMarketplaceAdded } });
  fireEvent.change(within(form).getByLabelText("The address of a marketplace"), { target: { value: "acme/factory-packages" } });
  fireEvent.click(connect);
  expect(text(await within(form).findByRole("status"))).toBe("Connected. The package manager knows 2 marketplaces.");
  expect(await screen.findByRole("button", { name: /acme\/factory-packages/ })).toBeDefined();
  expect(again.some((s) => s.method === "GET" && s.path === "/api/v1/marketplaces")).toBe(true);
});

test("the sheet closes with its button and has a way back to the map", async () => {
  standIn();
  const onClose = vi.fn();
  open(undefined, onClose);

  expect(screen.getByRole("link", { name: "Back to the map" }).getAttribute("href")).toBe("/design");
  fireEvent.click(screen.getByRole("button", { name: "Close" }));
  expect(onClose).toHaveBeenCalledOnce();
});
