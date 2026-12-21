import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import * as client from "../api/client";
import { ApiError } from "../api/client";
import { exampleSetup } from "../api/examples";
import type { PackagesChanged, Setup } from "../api/types";
import { text } from "../ui/testing";
import { SetUp } from "./SetUp";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  window.history.replaceState(null, "", "/");
});

const done: PackagesChanged = { valid: true, errors: [], warnings: [], commit: "4c1d2e9", files: ["apm.yml", "apm.lock.yaml", ".gitignore"] };
const named: Setup = { state: "not_installed", repository: true, manifest: true, packages: ["../packages/go-factory", "../packages/go-tdd"], errors: ["apm.lock.yaml not found in /home/ana/work/todo: run `apm install`"], like: [] };

test("setting up asks the web API and shows the factory when it is valid", async () => {
  vi.spyOn(client, "getSetup").mockResolvedValue(exampleSetup);
  const sent = vi.spyOn(client, "setUpWorkspace").mockResolvedValue(done);
  const onDone = vi.fn();
  render(<SetUp errors={exampleSetup.errors} person="ana" onDone={onDone} />);

  expect(await screen.findByRole("heading", { level: 2, name: "This workspace has no factory yet" })).toBeDefined();
  const choice = screen.getByRole("group", { name: "Take the packages of" });
  const radios = within(choice).getAllByRole("radio") as HTMLInputElement[];
  // The first workspace is chosen, and each names its folder and its packages.
  expect(radios.map((r) => r.checked)).toEqual([true, false]);
  expect(within(choice).getAllByText(/\/home\/ana\/work\//).map(text)).toEqual(["/home/ana/work/orders", "/home/ana/work/shop"]);
  expect(choice.textContent).toContain("go-factory, spec-as-code, go-tdd");

  fireEvent.click(radios[1]);
  fireEvent.click(screen.getByRole("button", { name: "Set up this workspace" }));

  // While the package manager works the button says so.
  expect(screen.getByRole("button", { name: "Setting up the workspace" })).toBeDefined();
  expect(text(screen.getByRole("status"))).toContain("This can take a minute");
  await waitFor(() => expect(onDone).toHaveBeenCalledTimes(1));
  expect(sent).toHaveBeenCalledWith("shop-77d0e4c1");
});

test("a workspace whose packages are not installed asks to install them", async () => {
  vi.spyOn(client, "getSetup").mockResolvedValue(named);
  const sent = vi.spyOn(client, "setUpWorkspace").mockResolvedValue(done);
  const onDone = vi.fn();
  render(<SetUp errors={named.errors} person="ana" onDone={onDone} />);

  expect(await screen.findByRole("heading", { level: 2, name: "The packages of this workspace are not installed" })).toBeDefined();
  expect(screen.getByText(/Its apm.yml names 2 packages: ..\/packages\/go-factory, ..\/packages\/go-tdd\./)).toBeDefined();
  expect(screen.queryByRole("group")).toBeNull();

  fireEvent.click(screen.getByRole("button", { name: "Install the packages" }));

  await waitFor(() => expect(onDone).toHaveBeenCalledTimes(1));
  // The request names no other workspace.
  expect(sent).toHaveBeenCalledWith(undefined);
});

test("without a workspace to take packages of the set up names the ways", async () => {
  vi.spyOn(client, "getSetup").mockResolvedValue({ ...exampleSetup, like: [] });
  window.history.replaceState(null, "", "/w/todo-00000000/");
  render(<SetUp errors={exampleSetup.errors} person="ana" onDone={() => {}} />);

  expect(await screen.findByRole("heading", { level: 2, name: "This workspace has no factory yet" })).toBeDefined();
  expect(screen.getByText(/no other workspace that is served here names packages/)).toBeDefined();
  expect(screen.queryByRole("button")).toBeNull();
  // The view of the workspaces is outside the workspace, and the marketplace inside it.
  expect(screen.getByRole("link", { name: "Open a workspace that has a factory" }).getAttribute("href")).toBe("/workspaces");
  expect(screen.getByRole("link", { name: "add packages of a marketplace" }).getAttribute("href")).toBe("/w/todo-00000000/design/marketplace");
});

test("a factory that is installed and not valid lists its errors", async () => {
  const errors = ["factory.yaml: entry names no loop", "demo: contract.yaml is missing"];
  vi.spyOn(client, "getSetup").mockResolvedValue({ ...named, state: "not_valid", errors });
  render(<SetUp errors={["an older error"]} person="ana" onDone={() => {}} />);

  const alert = await screen.findByRole("alert");
  expect(within(alert).getByRole("heading", { level: 2, name: "The factory of this workspace is not valid" })).toBeDefined();
  expect(within(alert).getAllByRole("listitem").map(text)).toEqual(errors);
  expect(screen.queryByRole("button")).toBeNull();
  expect(within(alert).getByRole("link", { name: "Open the design view" }).getAttribute("href")).toBe("/design");
});

test("a web API that says nothing about the set up still shows the errors of the factory", async () => {
  vi.spyOn(client, "getSetup").mockRejectedValue(new ApiError(404, { kind: "not-found", message: "The web API has no route GET /api/v1/setup." }));
  render(<SetUp errors={["apm.lock.yaml not found"]} person="ana" onDone={() => {}} />);

  const alert = await screen.findByRole("alert");
  expect(alert.textContent).toContain("The factory of this workspace is not valid");
  expect(within(alert).getAllByRole("listitem").map(text)).toEqual(["apm.lock.yaml not found"]);
});

test("nobody named sets up nothing, and what the web API refuses is said", async () => {
  vi.spyOn(client, "getSetup").mockResolvedValue(exampleSetup);
  const { unmount } = render(<SetUp errors={[]} person="" onDone={() => {}} />);
  const button = (await screen.findByRole("button", { name: "Set up this workspace" })) as HTMLButtonElement;
  expect(button.disabled).toBe(true);
  expect(screen.getByText("Nobody is named for this browser, so nothing is set up.")).toBeDefined();
  unmount();

  const refused = "Run 20261221-170551-3c93 is at work. The installed packages are a protected path: a session ends its run when they change under it. Change the packages when the run has stopped or ended.";
  vi.spyOn(client, "setUpWorkspace").mockRejectedValue(new ApiError(409, { kind: "conflict", message: refused }));
  const onDone = vi.fn();
  render(<SetUp errors={[]} person="ana" onDone={onDone} />);
  fireEvent.click(await screen.findByRole("button", { name: "Set up this workspace" }));

  expect(text(await screen.findByRole("alert"))).toBe(refused);
  expect(onDone).not.toHaveBeenCalled();
  expect(screen.getByRole("button", { name: "Set up this workspace" })).toBeDefined();
});

test("a set up that leaves the factory not valid lists the errors", async () => {
  const errors = ["no installed package ships a factory definition"];
  const asked = vi.spyOn(client, "getSetup").mockResolvedValueOnce(exampleSetup).mockResolvedValue({ ...named, state: "not_valid", errors });
  vi.spyOn(client, "setUpWorkspace").mockResolvedValue({ ...done, valid: false, errors });
  const onDone = vi.fn();
  render(<SetUp errors={[]} person="ana" onDone={onDone} />);

  fireEvent.click(await screen.findByRole("button", { name: "Set up this workspace" }));

  const alert = await screen.findByRole("alert");
  expect(within(alert).getAllByRole("listitem").map(text)).toEqual(errors);
  expect(asked).toHaveBeenCalledTimes(2);
  expect(onDone).not.toHaveBeenCalled();
});
