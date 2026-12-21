import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { copyOf, exampleConflict, exampleNotificationAside, exampleNotifications, exampleNotificationsRead } from "../api/examples";
import { standIn } from "../design/standin";
import { text } from "../ui/testing";
import { Notes } from "./Notes";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const now = new Date("2026-12-19T12:34:00Z");

test("the list shows what needs the person before what happened, and counts what is new", () => {
  render(<Notes notes={exampleNotifications} now={now} onChanged={() => {}} onClose={() => {}} />);

  const panel = screen.getByRole("dialog", { name: "Notifications" });
  expect(text(panel)).toContain("4 new");
  const cards = within(panel).getAllByRole("article");
  expect(cards.map((c) => c.getAttribute("aria-label"))).toEqual(["May this change pass review?", "Review failed three times. What now?", "This run spent its $10.00. Raise the limit?"]);
  expect(text(cards[0])).toContain("Approval waits 17 min");
  expect(text(cards[0])).toContain("Cancel an order · review · 4 files");
  expect(text(cards[1])).toContain("Escalation waits 1 d 2 h");
  expect(text(cards[2])).toContain("Cost limit waits 22 h");
  // Decide opens the decision of that run.
  expect(within(cards[0]).getByRole("link", { name: "Decide" }).getAttribute("href")).toBe("/inbox/20261219-121100-aaaa");
  expect(within(cards[0]).getByRole("img", { name: "4 of 5 steps passed" })).toBeDefined();

  // What happened stands below what needs the person.
  const happened = within(panel).getByText("A tool call was refused: Bash(go install *)");
  expect(cards[2].compareDocumentPosition(happened) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  expect(text(panel)).toContain("In the last day, for your information");
  expect(within(panel).getAllByRole("img", { name: "New" })).toHaveLength(4);
  expect(text(panel)).toContain("No quiet hours");
  expect(within(panel).getByRole("link", { name: "Who is told, and how" }).getAttribute("href")).toBe("/notifications/rules");
});

test("the list can be narrowed to what needs the person, to the runs and to the factory", () => {
  const notes = copyOf(exampleNotifications);
  notes.happened.push({ ...notes.happened[0], id: "f1", event: "factory-not-valid", run: "", title: "", step: "", text: "The factory is not valid, so no run starts", detail: "package strict requires package demo" });
  notes.quiet = { from: "19:00", to: "07:00" };
  render(<Notes notes={notes} now={now} onChanged={() => {}} onClose={() => {}} />);

  expect(screen.getByRole("button", { name: "All 5" }).getAttribute("aria-pressed")).toBe("true");
  fireEvent.click(screen.getByRole("button", { name: "Needs you 3" }));
  expect(screen.getAllByRole("article")).toHaveLength(3);
  expect(screen.queryByText(/A tool call was refused/)).toBeNull();

  fireEvent.click(screen.getByRole("button", { name: "Runs 1" }));
  expect(screen.queryAllByRole("article")).toHaveLength(0);
  expect(screen.getByText(/A tool call was refused/)).toBeDefined();
  expect(screen.queryByText(/The factory is not valid/)).toBeNull();

  fireEvent.click(screen.getByRole("button", { name: "Factory 1" }));
  expect(screen.getByText("The factory is not valid, so no run starts")).toBeDefined();
  expect(screen.getByText("package strict requires package demo")).toBeDefined();
  expect(text(screen.getByRole("dialog"))).toContain("No push and no chat from 19:00 to 07:00");
});

test("mark all as read asks the web API, and then nothing is new", async () => {
  const sent = standIn({ "POST /api/v1/notifications/read": { status: 200, body: exampleNotificationsRead } });
  const onChanged = vi.fn();
  const { rerender } = render(<Notes notes={exampleNotifications} now={now} onChanged={onChanged} onClose={() => {}} />);

  fireEvent.click(screen.getByRole("button", { name: "Mark all as read" }));
  await waitFor(() => expect(onChanged).toHaveBeenCalledOnce());
  expect(sent).toEqual([{ method: "POST", path: "/api/v1/notifications/read", body: {} }]);

  rerender(<Notes notes={exampleNotificationsRead} now={now} onChanged={onChanged} onClose={() => {}} />);
  expect(screen.queryAllByRole("img", { name: "New" })).toHaveLength(0);
  expect(screen.getAllByRole("article")).toHaveLength(3);
  expect((screen.getByRole("button", { name: "Mark all as read" }) as HTMLButtonElement).disabled).toBe(true);
});

test("later puts a notification aside, and it keeps waiting in the list", async () => {
  const sent = standIn({ "POST /api/v1/notifications/8bff295ea47293f5/aside": { status: 200, body: exampleNotificationAside } });
  const onChanged = vi.fn();
  const { rerender } = render(<Notes notes={exampleNotifications} now={now} onChanged={onChanged} onClose={() => {}} />);

  fireEvent.click(within(screen.getAllByRole("article")[0]).getByRole("button", { name: "Later" }));
  await waitFor(() => expect(onChanged).toHaveBeenCalledOnce());
  expect(sent.map((s) => `${s.method} ${s.path}`)).toEqual(["POST /api/v1/notifications/8bff295ea47293f5/aside"]);

  rerender(<Notes notes={exampleNotificationAside} now={now} onChanged={onChanged} onClose={() => {}} />);
  const card = screen.getAllByRole("article")[0];
  expect(text(card)).toContain("It keeps waiting.");
  expect(within(card).getByRole("link", { name: "Decide" })).toBeDefined();
  // The person can take it back.
  vi.unstubAllGlobals();
  const again = standIn({ "DELETE /api/v1/notifications/8bff295ea47293f5/aside": { status: 200, body: exampleNotifications } });
  fireEvent.click(within(card).getByRole("button", { name: "Show again" }));
  await waitFor(() => expect(again.map((s) => s.method)).toEqual(["DELETE"]));
});

test("a request that is refused says why, and the escape key closes the list", async () => {
  standIn({ "POST /api/v1/notifications/read": { status: 409, body: exampleConflict } });
  const onClose = vi.fn();
  render(<Notes notes={exampleNotifications} now={now} onChanged={() => {}} onClose={onClose} />);

  fireEvent.click(screen.getByRole("button", { name: "Mark all as read" }));
  expect(text(await screen.findByRole("alert"))).toBe(exampleConflict.message);

  fireEvent.keyDown(window, { key: "Escape" });
  expect(onClose).toHaveBeenCalledOnce();
});

test("a list with nothing to tell says so", () => {
  render(<Notes notes={{ new: 0, needs: [], happened: [], quiet: null, chat: false }} now={now} onChanged={() => {}} onClose={() => {}} />);
  expect(screen.getByText("Nothing needs you, and nothing happened in the last day.")).toBeDefined();
  expect(text(screen.getByRole("dialog"))).toContain("No chat channel is set");
});
