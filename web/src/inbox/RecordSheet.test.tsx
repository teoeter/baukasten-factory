import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { exampleDecisions } from "../api/examples";
import { text } from "../ui/testing";
import { RecordSheet } from "./RecordSheet";

afterEach(() => {
  cleanup();
  window.history.replaceState(null, "", "/");
});

const now = new Date("2026-12-19T12:34:00Z");

test("the record shows each decision with its person, its time, its run and its digest", () => {
  render(<RecordSheet log={exampleDecisions} now={now} onClose={vi.fn()} />);

  const dialog = screen.getByRole("dialog", { name: "The record of decisions" });
  expect(within(dialog).getByRole("heading", { level: 2, name: "Every decision, and what it was for" })).toBeDefined();
  expect(within(dialog).getAllByRole("columnheader").map((h) => h.textContent)).toEqual(["When", "Who", "Decision", "Run and gate", "Files and digest", "Reason, and what followed"]);
  const rows = within(dialog).getAllByRole("row").slice(1);
  expect(rows).toHaveLength(4);
  // The newest first.
  expect(within(rows[0]).getAllByRole("cell").map(text)).toEqual(["Today 12:21", "ana", "Approved, then asked again", "Cancel an orderreview · demo/sign", "4 filesa16b…10e1", "A file changed after it. The approval no longer counted."]);
  expect(within(rows[1]).getAllByRole("cell").map(text)).toEqual(["Today 09:14", "ana", "Rejected", "Export the orders as CSVreview · demo/sign", "4 filesa07d…41f2", "“UC-004 misses the empty list.” The run failed."]);
  expect(within(rows[1]).getByRole("link", { name: "Export the orders as CSV" }).getAttribute("href")).toBe("/runs/20261219-090000-eeee");
});

test("both decisions at one check are kept, and the first says that it no longer counted", () => {
  render(<RecordSheet log={exampleDecisions} now={now} onClose={vi.fn()} />);

  const rows = screen.getAllByRole("row").slice(1);
  const again = within(rows[2]).getAllByRole("cell").map(text);
  const first = within(rows[3]).getAllByRole("cell").map(text);
  expect(again).toEqual(["Yesterday 16:58", "ben", "Approved again", "Rename a customerreview · demo/sign", "3 filesc2e9…0b15", "The run went on and completed."]);
  expect(first).toEqual(["Yesterday 16:40", "ben", "Approved, then asked again", "Rename a customerreview · demo/sign", "3 files77aa…d3c0", "A file changed after it. The approval no longer counted."]);
  expect(text(screen.getByRole("dialog"))).toContain("4 decisions in 2 days: 3 approvals, 1 rejection. Two approvals were asked again after the files changed.");
});

test("an empty record says that nothing was decided", () => {
  render(<RecordSheet log={{ decisions: [], approved: 0, rejected: 0, lapsed: 0 }} now={now} onClose={vi.fn()} />);

  expect(screen.getByRole("status").textContent).toBe("No decision was recorded in this workspace.");
  expect(screen.queryByRole("table")).toBeNull();
});

test("the record leads back to the inbox and closes", () => {
  const onClose = vi.fn();
  render(<RecordSheet log={exampleDecisions} now={now} onClose={onClose} />);

  fireEvent.click(screen.getByRole("button", { name: "Close" }));
  expect(onClose).toHaveBeenCalledTimes(1);
  fireEvent.click(screen.getByRole("link", { name: "Back to the inbox" }));
  expect(window.location.pathname).toBe("/inbox");
});
