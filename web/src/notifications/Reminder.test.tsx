import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { exampleNotificationAside, exampleNotifications } from "../api/examples";
import { standIn } from "../design/standin";
import { text } from "../ui/testing";
import { Reminder } from "./Reminder";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const now = new Date("2026-12-19T12:34:00Z");

test("the bar asks the question of the run that waits longest, and leads to its decision", () => {
  render(<Reminder notes={exampleNotifications} now={now} onChanged={() => {}} />);

  const bar = screen.getByRole("status", { name: "A run waits for you" });
  expect(text(bar)).toContain("Another run waits for you · 1 d 2 h");
  expect(text(bar)).toContain("Review failed three times. What now?");
  expect(text(bar)).toContain("Refund a cancelled order · review · 8 findings");
  expect(screen.getByRole("link", { name: "Decide" }).getAttribute("href")).toBe("/inbox/20261218-100000-bbbb");
});

test("later puts the bar aside, and the next run that waits shows", async () => {
  const sent = standIn({ "POST /api/v1/notifications/a3f19ad5045b68ce/aside": { status: 200, body: exampleNotificationAside } });
  const onChanged = vi.fn();
  render(<Reminder notes={exampleNotifications} now={now} onChanged={onChanged} />);

  fireEvent.click(screen.getByRole("button", { name: "Later" }));
  await waitFor(() => expect(onChanged).toHaveBeenCalledOnce());
  expect(sent.map((s) => `${s.method} ${s.path}`)).toEqual(["POST /api/v1/notifications/a3f19ad5045b68ce/aside"]);
});

test("a run that is put aside, or whose decision is open, has no bar", () => {
  // The approval is put aside: the bar shows another run.
  const { rerender } = render(<Reminder notes={exampleNotificationAside} now={now} onChanged={() => {}} />);
  expect(text(screen.getByRole("status"))).not.toContain("May this change pass review?");

  // The person has the decision of the run that waits longest open.
  rerender(<Reminder notes={exampleNotifications} open="20261218-100000-bbbb" now={now} onChanged={() => {}} />);
  expect(text(screen.getByRole("status"))).toContain("This run spent its $10.00. Raise the limit?");

  // After one hour the run that was put aside shows again.
  rerender(<Reminder notes={{ ...exampleNotificationAside, needs: [exampleNotificationAside.needs[0]] }} now={now} onChanged={() => {}} />);
  expect(screen.queryByRole("status")).toBeNull();
  rerender(<Reminder notes={{ ...exampleNotificationAside, needs: [exampleNotificationAside.needs[0]] }} now={new Date("2026-12-19T13:35:00Z")} onChanged={() => {}} />);
  expect(text(screen.getByRole("status"))).toContain("A run waits for you · 1 h");
});

test("nothing that waits means no bar", () => {
  render(<Reminder notes={{ ...exampleNotifications, needs: [] }} now={now} onChanged={() => {}} />);
  expect(screen.queryByRole("status")).toBeNull();
});
