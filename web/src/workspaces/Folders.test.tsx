import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import * as client from "../api/client";
import { ApiError } from "../api/client";
import { exampleFolders } from "../api/examples";
import type { Folders as Listing } from "../api/types";
import { text } from "../ui/testing";
import { Folders } from "./Folders";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  window.history.replaceState(null, "", "/");
});

// The folder billing of the example, as the file view shows it from inside.
const billing: Listing = { ...exampleFolders.folders[3], parent: "/home/ana/work", root: "/home/ana", folders: [] };

function fileView(byPath: Record<string, Listing>) {
  return vi.spyOn(client, "listFolders").mockImplementation(async (path = "") => {
    const found = byPath[path];
    if (!found) {
      throw new ApiError(404, { kind: "not-found", message: `${path} is no folder that the web API can read.` });
    }
    return found;
  });
}

test("the file view lists the folders and moves into one", async () => {
  const asked = fileView({ "": exampleFolders, "/home/ana/work": exampleFolders, "/home/ana/work/billing": billing, "/home/ana": { ...exampleFolders, name: "ana", path: "/home/ana", parent: "", folders: [] } });
  render(<Folders person="ana" onOpen={async () => {}} />);

  const list = await screen.findByRole("list", { name: "Folders in /home/ana/work" });
  expect(within(list).getAllByRole("listitem").map(text)).toEqual(["Up to /home/ana", "notes", "orders Repository Packages Served", "shop Repository Packages Served", "billing Repository Packages"]);
  // The path is one step for each folder from the root down, and the folder that shows is the current one.
  const path = screen.getByRole("navigation", { name: "The folder that the file view shows" });
  expect(within(path).getAllByRole("button").map((b) => b.textContent)).toEqual(["/home/ana", "work"]);
  expect(within(path).getByRole("button", { name: "work" }).getAttribute("aria-current")).toBe("location");
  expect(text(screen.getByText(/holds no apm.yml/))).toContain("the web UI then asks to set its factory up");

  fireEvent.click(within(list).getByRole("button", { name: "billing" }));

  expect(await screen.findByRole("list", { name: "Folders in /home/ana/work/billing" })).toBeDefined();
  expect(asked).toHaveBeenLastCalledWith("/home/ana/work/billing");
  expect(within(screen.getByRole("list", { name: "Folders in /home/ana/work/billing" })).getAllByRole("listitem").map(text)).toEqual(["Up to /home/ana/work", "This folder holds no folder."]);
  expect(screen.getByText(/holds apm.yml/)).toBeDefined();

  // Up leads to the folder above, and the root has no way up.
  fireEvent.click(screen.getByRole("button", { name: "Up to /home/ana/work" }));
  await screen.findByRole("list", { name: "Folders in /home/ana/work" });
  fireEvent.click(screen.getByRole("button", { name: "/home/ana" }));
  await screen.findByRole("list", { name: "Folders in /home/ana" });
  expect(screen.queryByRole("button", { name: /^Up to/ })).toBeNull();
});

test("the file view opens the folder that it shows", async () => {
  fileView({ "": exampleFolders, "/home/ana/work/billing": billing });
  const onOpen = vi.fn(async () => {});
  render(<Folders person="ana" onOpen={onOpen} />);
  fireEvent.click(within(await screen.findByRole("list", { name: "Folders in /home/ana/work" })).getByRole("button", { name: "billing" }));
  await screen.findByRole("list", { name: "Folders in /home/ana/work/billing" });

  fireEvent.click(screen.getByRole("button", { name: "Open this folder as a workspace" }));

  await waitFor(() => expect(onOpen).toHaveBeenCalledWith("/home/ana/work/billing"));
});

test("a folder that is served leads to its workspace, and what the web API refuses is said", async () => {
  fileView({ "": { ...exampleFolders, workspace: "work-00000000" } });
  const { unmount } = render(<Folders person="ana" onOpen={async () => {}} />);

  const go = await screen.findByRole("link", { name: "Go to this workspace" });
  expect(go.getAttribute("href")).toBe("/w/work-00000000");
  expect(screen.queryByRole("button", { name: "Open this folder as a workspace" })).toBeNull();
  unmount();

  fileView({ "": exampleFolders });
  const refused = "The folder /home/ana/work is not below /home/ana/other, the folder that this web API may browse. The operator names that folder with --browse.";
  render(<Folders person="ana" onOpen={() => Promise.reject(new ApiError(403, { kind: "forbidden", message: refused }))} />);
  fireEvent.click(await screen.findByRole("button", { name: "Open this folder as a workspace" }));

  expect(text(await screen.findByRole("alert"))).toBe(refused);
});

test("nobody named opens no folder", async () => {
  fileView({ "": exampleFolders });
  render(<Folders person="" onOpen={async () => {}} />);

  const open = (await screen.findByRole("button", { name: "Open this folder as a workspace" })) as HTMLButtonElement;
  expect(open.disabled).toBe(true);
  expect(screen.getByText(/Nobody is named for this browser/)).toBeDefined();
});

test("the file view says why it is off", async () => {
  const off = "The file view is off: this web API serves only the workspaces that the operator named. Start factory-api with --browse and the folder below which a person may open a workspace.";
  vi.spyOn(client, "listFolders").mockRejectedValue(new ApiError(409, { kind: "conflict", message: off }));
  render(<Folders person="ana" onOpen={async () => {}} />);

  expect(text(await screen.findByRole("alert"))).toBe(off);
  expect(screen.queryByRole("button", { name: "Open this folder as a workspace" })).toBeNull();
});

test("the file view makes a folder and moves into it", async () => {
  const todo: Listing = { name: "todo", path: "/home/ana/work/todo", repository: false, packages: false, workspace: "", parent: "/home/ana/work", root: "/home/ana", folders: [] };
  const asked = fileView({ "": exampleFolders, "/home/ana/work/todo": todo });
  const made = vi.spyOn(client, "makeFolder").mockResolvedValue({ name: "todo", path: "/home/ana/work/todo", repository: false, packages: false, workspace: "" });
  render(<Folders person="ana" onOpen={async () => {}} />);

  fireEvent.click(await screen.findByRole("button", { name: "New folder" }));
  const name = screen.getByRole("textbox", { name: "Name of the new folder in /home/ana/work" });
  // Without a name nothing is made.
  expect((screen.getByRole("button", { name: "Make the folder" }) as HTMLButtonElement).disabled).toBe(true);
  fireEvent.change(name, { target: { value: "todo" } });
  fireEvent.click(screen.getByRole("button", { name: "Make the folder" }));

  await waitFor(() => expect(made).toHaveBeenCalledWith("/home/ana/work", "todo"));
  expect(await screen.findByRole("list", { name: "Folders in /home/ana/work/todo" })).toBeDefined();
  expect(asked).toHaveBeenLastCalledWith("/home/ana/work/todo");
  // The line for the name is closed, and the new folder is the one to open.
  expect(screen.queryByRole("textbox")).toBeNull();
  expect(screen.getByRole("button", { name: "Open this folder as a workspace" })).toBeDefined();
});

test("a folder that is not made says why", async () => {
  fileView({ "": exampleFolders });
  const taken = "/home/ana/work/orders is there already. Give another name, or move into that folder.";
  vi.spyOn(client, "makeFolder").mockRejectedValue(new ApiError(409, { kind: "conflict", message: taken }));
  const { unmount } = render(<Folders person="ana" onOpen={async () => {}} />);

  fireEvent.click(await screen.findByRole("button", { name: "New folder" }));
  fireEvent.change(screen.getByRole("textbox"), { target: { value: "orders" } });
  fireEvent.click(screen.getByRole("button", { name: "Make the folder" }));

  expect(text(await screen.findByRole("alert"))).toBe(taken);
  // The name stays, so that the person can change it. Cancel closes the line.
  expect((screen.getByRole("textbox") as HTMLInputElement).value).toBe("orders");
  fireEvent.click(screen.getByRole("button", { name: "Cancel" }));
  expect(screen.queryByRole("textbox")).toBeNull();
  unmount();

  // Nobody named makes no folder.
  render(<Folders person="" onOpen={async () => {}} />);
  expect(((await screen.findByRole("button", { name: "New folder" })) as HTMLButtonElement).disabled).toBe(true);
});
