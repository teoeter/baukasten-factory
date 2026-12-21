import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";
import { runAtWork } from "../api/examples";
import { RunSwitch } from "./RunSwitch";

const cancel = runAtWork("20261219-123000-a1b2", "Cancel an order", "2026-12-19T12:30:00Z");
const refund = runAtWork("20261219-124100-b2c3", "Refund an order", "2026-12-19T12:41:00Z", 1);
const orders = runAtWork("20261219-125000-c3d4", "Export the orders", "2026-12-19T12:50:00Z", 4);

afterEach(() => {
  cleanup();
  window.history.replaceState(null, "", "/");
});

const press = (code: string, more: KeyboardEventInit = {}) => fireEvent.keyDown(document.body, { code, ...more });

test("the row has a tab for each run at work, marks the run on the map, and a click moves to a run", () => {
  render(<RunSwitch runs={[refund, cancel]} current={refund.id} />);

  const row = screen.getByRole("navigation", { name: "Runs at work" });
  const tabs = within(row).getAllByRole("link");
  expect(tabs.map((t) => t.getAttribute("aria-label"))).toEqual(["Cancel an order, 2 of 5 steps passed", "Refund an order, 1 of 5 steps passed"]);
  expect(tabs.map((t) => t.getAttribute("aria-current"))).toEqual([null, "page"]);
  expect(Array.from(row.querySelectorAll(".key")).map((k) => k.textContent)).toEqual(["1", "2"]);
  expect(within(tabs[0]).getByText("Cancel an order")).toBeDefined();
  expect(within(tabs[0]).getByText("2 of 5")).toBeDefined();

  fireEvent.click(tabs[0]);

  expect(window.location.pathname).toBe("/runs/20261219-123000-a1b2");
});

test("one run at work that the map shows gets no row", () => {
  const { rerender } = render(<RunSwitch runs={[cancel]} current={cancel.id} />);
  expect(screen.queryByRole("navigation")).toBeNull();

  rerender(<RunSwitch runs={[]} current="" />);
  expect(screen.queryByRole("navigation")).toBeNull();

  // Without a row the keys lead nowhere.
  press("Digit1");
  expect(window.location.pathname).toBe("/");
});

test("a run that is not at work marks no tab", () => {
  render(<RunSwitch runs={[cancel]} current="20261218-090000-c3d4" />);

  const tabs = within(screen.getByRole("navigation", { name: "Runs at work" })).getAllByRole("link");
  expect(tabs).toHaveLength(1);
  expect(tabs[0].getAttribute("aria-current")).toBeNull();
});

test("two tabs with the same name show when each started", () => {
  const again = runAtWork("20261219-124100-e5f6", "Cancel an order", "2026-12-19T12:41:00Z");
  render(<RunSwitch runs={[cancel, again]} current={cancel.id} />);

  expect(screen.getAllByRole("link").map((t) => t.getAttribute("aria-label"))).toEqual([
    expect.stringMatching(/^Cancel an order, started at \d\d:\d\d, 2 of 5 steps passed$/),
    expect.stringMatching(/^Cancel an order, started at \d\d:\d\d, 2 of 5 steps passed$/),
  ]);
});

test("a digit shows the run of the tab with that number", () => {
  render(<RunSwitch runs={[cancel, refund, orders]} current={cancel.id} />);

  press("Digit3");
  expect(window.location.pathname).toBe("/runs/20261219-125000-c3d4");

  press("Digit1");
  expect(window.location.pathname).toBe("/runs/20261219-123000-a1b2");

  // A number without a tab, and a digit with another key held, do nothing.
  press("Digit5");
  press("Digit2", { metaKey: true });
  press("Digit2", { ctrlKey: true });
  press("Digit2", { altKey: true });
  press("Digit2", { shiftKey: true });
  expect(window.location.pathname).toBe("/runs/20261219-123000-a1b2");
});

test("a digit in a field or under a sheet moves to no run", () => {
  const { rerender } = render(
    <>
      <input aria-label="A field" />
      <RunSwitch runs={[cancel, refund]} current={cancel.id} />
    </>,
  );

  fireEvent.keyDown(screen.getByRole("textbox", { name: "A field" }), { code: "Digit2" });
  expect(window.location.pathname).toBe("/");

  rerender(
    <>
      <div role="dialog" aria-label="A sheet" />
      <RunSwitch runs={[cancel, refund]} current={cancel.id} />
    </>,
  );
  press("Digit2");
  expect(window.location.pathname).toBe("/");

  rerender(<RunSwitch runs={[cancel, refund]} current={cancel.id} />);
  press("Digit2");
  expect(window.location.pathname).toBe("/runs/20261219-124100-b2c3");
});

test("the keys are gone when the row is gone", () => {
  const { unmount } = render(<RunSwitch runs={[cancel, refund]} current={cancel.id} />);
  unmount();

  press("Digit2");

  expect(window.location.pathname).toBe("/");
});
