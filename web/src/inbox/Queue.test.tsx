import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { exampleDecisions, exampleFactory, exampleWaiting } from "../api/examples";
import { text } from "../ui/testing";
import { Queue, innerOf } from "./Queue";

afterEach(() => {
  cleanup();
  window.history.replaceState(null, "", "/");
});

const now = new Date("2026-12-19T12:34:00Z");
const waits = exampleWaiting.waiting;
const today = exampleDecisions.decisions.slice(0, 2);

test("the inbox shows each run that waits, with its kind and its question", () => {
  render(<Queue waits={waits} selected="" onSelect={vi.fn()} today={today} now={now} />);

  expect(screen.getByRole("heading", { level: 1, name: "Three runs wait for you" })).toBeDefined();
  const list = screen.getByRole("group", { name: "What waits for you" });
  const rows = within(list).getAllByRole("button");
  expect(rows).toHaveLength(3);
  expect(text(rows[0])).toContain("Approval waits 17 min · at review $0.58 of $10.00 May this change pass review? Cancel an order");
  expect(text(rows[1])).toContain("Escalation waits 1 d 2 h · at review");
  expect(text(rows[1])).toContain("Review failed three times. What now? Refund a cancelled order");
  expect(text(rows[2])).toContain("Cost limit waits 22 h · at verify $10.00 of $10.00 This run spent its $10.00. Raise the limit?");
  expect(within(rows[1]).getByRole("img", { name: "Four of five steps passed. The run failed at review." })).toBeDefined();
  expect(text(screen.getByRole("main"))).toContain("1 approval 1 escalation 1 cost limit Longest wait 1 d 2 h");
});

test("the first run is chosen, and its summary stands beside the list", () => {
  render(<Queue waits={waits} selected="" onSelect={vi.fn()} today={today} now={now} />);

  const side = screen.getByRole("complementary", { name: "The run that is chosen" });
  expect(within(side).getByRole("heading", { level: 2, name: "May this change pass review?" })).toBeDefined();
  expect(text(side)).toContain("Every blocking check of the gate passed, so the gate of review asks a person.");
  expect(text(side)).toContain("Waits at the gate of review");
  expect(text(side)).toContain("It covers 4 files, as they are now");
  expect(text(side)).toContain("You canApprove. The run goes on. Reject with a reason. The agent of review works again with it.");
  expect(within(side).getByRole("link", { name: "Open this decision" }).getAttribute("href")).toBe("/inbox/20261219-121100-aaaa");
  expect(text(side)).toContain("Only a signed-in person can answer. An agent cannot approve, and a notification cannot either.");
});

test("a click on a run chooses it, and the arrows go round the list", () => {
  const onSelect = vi.fn();
  render(<Queue waits={waits} selected={waits[1].id} onSelect={onSelect} today={today} now={now} />);

  const side = screen.getByRole("complementary", { name: "The run that is chosen" });
  expect(within(side).getByRole("heading", { level: 2 }).textContent).toBe("Review failed three times. What now?");
  expect(text(side)).toContain("The judge that fails wording, 0.52 of 0.80");
  expect(within(side).getByRole("link", { name: "Open this decision" }).getAttribute("href")).toBe(`/inbox/${waits[1].id}`);

  fireEvent.click(within(screen.getByRole("group", { name: "What waits for you" })).getAllByRole("button")[2]);
  expect(onSelect).toHaveBeenLastCalledWith(waits[2].id);
  fireEvent.click(screen.getByRole("button", { name: "The decision before" }));
  expect(onSelect).toHaveBeenLastCalledWith(waits[0].id);
  fireEvent.click(screen.getByRole("button", { name: "The next decision" }));
  expect(onSelect).toHaveBeenLastCalledWith(waits[2].id);
});

test("an empty inbox says that no run waits for a person", () => {
  render(<Queue waits={[]} selected="" onSelect={vi.fn()} today={[]} now={now} />);

  expect(screen.getByRole("heading", { level: 1, name: "No run waits for you" })).toBeDefined();
  expect(text(screen.getByRole("main"))).toContain("No gate waits for an approval, no run failed its gate after the last attempt, and no run stopped at its cost limit.");
  expect(screen.queryByRole("complementary")).toBeNull();
  expect(text(screen.getByRole("main"))).toContain("No decision was recorded today.");
});

test("the decisions of today stand under the list, with a link to the record", () => {
  render(<Queue waits={waits} selected="" onSelect={vi.fn()} today={today} now={now} />);

  const main = text(screen.getByRole("main"));
  expect(main).toContain("Approved, then asked again Cancel an order · review · 4 files ana · 12:21");
  expect(main).toContain("Rejected Export the orders as CSV · review · “UC-004 misses the empty list.” ana · 09:14");
  fireEvent.click(screen.getByRole("link", { name: "The record of decisions" }));
  expect(window.location.pathname).toBe("/inbox/record");
});

test("the bricks of the steps that a loop of a step runs are lower, when the run has the steps of the factory", () => {
  const inner = innerOf(exampleFactory.steps);
  expect(inner).toEqual([false, true, true, false, false]);

  const { rerender } = render(<Queue waits={waits} selected="" onSelect={vi.fn()} today={today} inner={inner} now={now} />);
  const strip = () => screen.getByRole("img", { name: "Four of five steps passed. The run failed at review." });
  expect([...strip().children].map((b) => b.className)).toEqual(["s-p", "s-p s-in", "s-p s-in", "s-p", "s-f"]);

  // A factory with other steps than the run says nothing about its bricks.
  rerender(<Queue waits={waits} selected="" onSelect={vi.fn()} today={today} inner={[false, true]} now={now} />);
  expect([...strip().children].map((b) => b.className)).toEqual(["s-p", "s-p", "s-p", "s-p", "s-f"]);
});
