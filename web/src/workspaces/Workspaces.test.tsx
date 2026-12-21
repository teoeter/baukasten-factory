import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import * as client from "../api/client";
import { ApiError } from "../api/client";
import { exampleFolders, exampleWorkspaces } from "../api/examples";
import type { Folders as Listing, Place } from "../api/types";
import { text } from "../ui/testing";
import { Workspaces } from "./Workspaces";

const billing: Listing = { ...exampleFolders.folders[3], parent: "/home/ana/work", root: "/home/ana", folders: [] };

beforeEach(() => {
  vi.spyOn(client, "listFolders").mockImplementation(async (path = "") => (path === billing.path ? billing : exampleFolders));
});

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  window.history.replaceState(null, "", "/");
});

function show(places: Place[] = exampleWorkspaces.workspaces, onChanged = vi.fn()) {
  render(<Workspaces places={places} person="ana" onChanged={onChanged} />);
  return onChanged;
}

test("the view lists the workspaces with their runs at work and what waits", async () => {
  show();

  expect(screen.getByRole("heading", { level: 1, name: "Choose where the factory works" })).toBeDefined();
  const list = screen.getByRole("list", { name: "Workspaces that the web API serves" });
  const [orders, shop] = within(list).getAllByRole("listitem");
  expect(text(orders)).toContain("orders /home/ana/work/orders");
  expect(text(orders)).toContain("1 run at work 2 runs wait Named at the start");
  expect(text(shop)).toContain("shop /home/ana/work/shop");
  // Each workspace leads into itself and to a new run in it, by an address that names it.
  expect(within(orders).getByRole("link", { name: "Open orders" }).getAttribute("href")).toBe("/w/orders-1f0c9a2b");
  expect(within(orders).getByRole("link", { name: "New run in orders" }).getAttribute("href")).toBe("/w/orders-1f0c9a2b/new");
  expect(within(shop).getByRole("link", { name: "New run in shop" }).getAttribute("href")).toBe("/w/shop-77d0e4c1/new");
  // Only a workspace that a person opened can be closed.
  expect(within(orders).queryByRole("button", { name: "Close orders" })).toBeNull();
  expect(within(shop).getByRole("button", { name: "Close shop" })).toBeDefined();
  // The file view stands below the list.
  expect(await screen.findByRole("list", { name: "Folders in /home/ana/work" })).toBeDefined();
});

test("without a workspace the view says so and shows the file view", async () => {
  show([]);

  expect(screen.getByText("No workspace is served yet. Open a folder below.")).toBeDefined();
  expect(screen.queryByRole("list", { name: "Workspaces that the web API serves" })).toBeNull();
  expect(await screen.findByRole("button", { name: "Open this folder as a workspace" })).toBeDefined();
});

test("the file view opens a folder as a workspace and moves to it", async () => {
  const opened: Place = { id: "billing-0a1b2c3d", name: "billing", path: billing.path, named: false, current: false, at_work: 0, waiting: 0, max_runs: 1 };
  const open = vi.spyOn(client, "openWorkspace").mockResolvedValue(opened);
  const onChanged = show();
  fireEvent.click(within(await screen.findByRole("list", { name: "Folders in /home/ana/work" })).getByRole("button", { name: "billing" }));
  await screen.findByRole("list", { name: "Folders in /home/ana/work/billing" });

  fireEvent.click(screen.getByRole("button", { name: "Open this folder as a workspace" }));

  await waitFor(() => expect(window.location.pathname).toBe("/w/billing-0a1b2c3d"));
  expect(open).toHaveBeenCalledWith("/home/ana/work/billing");
  expect(onChanged).toHaveBeenCalled();
});

test("a workspace that a person opened can be closed", async () => {
  const close = vi.spyOn(client, "closeWorkspace").mockResolvedValue("shop-77d0e4c1");
  const onChanged = show();

  fireEvent.click(screen.getByRole("button", { name: "Close shop" }));

  await waitFor(() => expect(onChanged).toHaveBeenCalled());
  expect(close).toHaveBeenCalledWith("shop-77d0e4c1");
  // The file view asks for its folders again: the folder of the closed workspace is no longer served.
  await waitFor(() => expect(client.listFolders).toHaveBeenCalledTimes(2));
  expect(text(screen.getByRole("main"))).toContain("Closing a workspace removes no file");
});

test("what the web API refuses at a close is said, and the workspace stays", async () => {
  const refused = "1 run is at work in the workspace /home/ana/work/shop. Closing the workspace would interrupt it: stop it first, or wait until the work is done.";
  vi.spyOn(client, "closeWorkspace").mockRejectedValue(new ApiError(409, { kind: "conflict", message: refused }));
  const onChanged = show();

  fireEvent.click(screen.getByRole("button", { name: "Close shop" }));

  expect(text(await screen.findByRole("alert"))).toBe(refused);
  expect(onChanged).not.toHaveBeenCalled();
  expect(screen.getByRole("button", { name: "Close shop" })).toBeDefined();
});
