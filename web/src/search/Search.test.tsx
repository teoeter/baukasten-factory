import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { exampleSearchText, exampleToolFailed } from "../api/examples";
import { standIn } from "../design/standin";
import { text } from "../ui/testing";
import { Search } from "./Search";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

test("the search shows what can be done now, the runs and the steps of the newest run", async () => {
  const sent = standIn();
  render(<Search onClose={() => {}} />);

  const box = screen.getByRole("dialog", { name: "Find or do anything" });
  const field = within(box).getByRole("combobox", { name: "Find a run, a step, a module, or do something" });
  expect(document.activeElement).toBe(field);
  const options = await within(box).findAllByRole("option");
  // Three decisions, a new run, packing, five runs and five steps.
  expect(options).toHaveLength(15);
  expect(within(box).getAllByRole("group").map((g) => g.getAttribute("aria-label"))).toEqual(["Do", "Runs", "Steps of the newest run"]);
  expect(text(options[0])).toBe("Approve the gate of review: Cancel an order Waits for you Opens the decision");
  // The first result is marked.
  expect(options[0].getAttribute("aria-selected")).toBe("true");
  expect(text(box)).toContain("↑ ↓ to move");
  expect(sent.map((s) => s.path)).toEqual(["/api/v1/search?q="]);
});

test("a text narrows the results, and the enter key opens the one that is marked", async () => {
  const sent = standIn();
  const onClose = vi.fn();
  render(<Search onClose={onClose} />);
  await screen.findAllByRole("option");

  const field = screen.getByRole("combobox");
  fireEvent.change(field, { target: { value: " review " } });
  await waitFor(() => expect(screen.getAllByRole("option")).toHaveLength(exampleSearchText.actions.length + exampleSearchText.runs.length + exampleSearchText.steps.length + exampleSearchText.packages.length));
  expect(sent.map((s) => s.path)).toContain("/api/v1/search?q=review");
  expect(screen.getByRole("group", { name: "Modules" })).toBeDefined();

  // The arrow keys move the mark, and it stops at the ends.
  fireEvent.keyDown(field, { key: "ArrowUp" });
  expect(screen.getAllByRole("option")[0].getAttribute("aria-selected")).toBe("true");
  fireEvent.keyDown(field, { key: "ArrowDown" });
  fireEvent.keyDown(field, { key: "ArrowDown" });
  const marked = screen.getAllByRole("option")[2];
  expect(marked.getAttribute("aria-selected")).toBe("true");
  expect(field.getAttribute("aria-activedescendant")).toBe(marked.id);
  // The third result is the first run: the search leads to it.
  expect(text(marked)).toContain("Cancel an order");
  fireEvent.keyDown(field, { key: "Enter" });
  expect(window.location.pathname).toBe("/runs/20261219-121100-aaaa");
  expect(onClose).toHaveBeenCalledOnce();
});

test("a click opens a result, and a text that matches nothing says so", async () => {
  standIn({ "GET /api/v1/search?q=zeppelin": { status: 200, body: { q: "zeppelin", actions: [], runs: [], steps: [], packages: [] } } });
  const onClose = vi.fn();
  render(<Search onClose={onClose} />);

  fireEvent.click(await screen.findByRole("option", { name: /Start a new run/ }));
  expect(window.location.pathname).toBe("/new");
  expect(onClose).toHaveBeenCalledOnce();

  fireEvent.change(screen.getByRole("combobox"), { target: { value: "zeppelin" } });
  expect(await screen.findByText(/Nothing matches “zeppelin”/)).toBeDefined();
  expect(screen.queryAllByRole("option")).toHaveLength(0);
  // The enter key has nothing to open.
  fireEvent.keyDown(screen.getByRole("combobox"), { key: "Enter" });
  expect(window.location.pathname).toBe("/new");
});

test("closing the search changes nothing: the escape key, the button and a click beside it", async () => {
  standIn();
  const onClose = vi.fn();
  const { container } = render(<Search onClose={onClose} />);
  await screen.findAllByRole("option");

  fireEvent.keyDown(screen.getByRole("combobox"), { key: "Escape" });
  fireEvent.click(screen.getByRole("button", { name: "Close" }));
  fireEvent.mouseDown(container.querySelector(".find-veil") as HTMLElement);
  expect(onClose).toHaveBeenCalledTimes(3);
  expect(window.location.pathname).toBe("/");
});

test("a web API that does not answer says so", async () => {
  standIn({ "GET /api/v1/search?q=": { status: 502, body: exampleToolFailed } });
  render(<Search onClose={() => {}} />);
  expect(text(await screen.findByRole("alert"))).toContain("The web API did not answer");
});
