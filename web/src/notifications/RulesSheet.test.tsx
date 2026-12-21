import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { copyOf, exampleNotValid, exampleNotificationRules, exampleNotificationRulesSaved, exampleNotificationTest } from "../api/examples";
import { standIn } from "../design/standin";
import { text } from "../ui/testing";
import { RulesSheet } from "./RulesSheet";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

test("the sheet shows one rule for each event: who is told, by which channel, and what happens when nobody answers", async () => {
  standIn();
  render(<RulesSheet onSaved={() => {}} onClose={() => {}} />);

  const sheet = screen.getByRole("dialog", { name: "Who is told, and how" });
  const rows = await within(sheet).findAllByRole("row");
  // One row of titles and nine rules.
  expect(rows).toHaveLength(10);
  expect(text(rows[1])).toContain("A gate waits for a person");
  expect(text(rows[1])).toContain("The approvers of the gate");
  expect(text(rows[1])).toContain("everyone");
  expect(text(rows[1])).toContain("Again after 30 min, then the factory operators after 2 h");
  expect(text(rows[2])).toContain("The requester of the run");
  expect(text(rows[5])).toContain("A run reaches 80% of its cost limit");
  expect(text(sheet)).toContain("A notification only tells.");
  expect(text(sheet)).toContain("The workspace has no notifications.json yet");
});

test("the web UI is on for every rule and cannot be turned off, and push and email are not built yet", async () => {
  standIn();
  render(<RulesSheet onSaved={() => {}} onClose={() => {}} />);

  const console = (await screen.findAllByRole("checkbox", { name: /the web UI, always on/ })) as HTMLInputElement[];
  expect(console).toHaveLength(9);
  expect(console.every((c) => c.checked && c.disabled)).toBe(true);
  expect(console[0].title).toContain("cannot be turned off");
  const push = screen.getAllByRole("checkbox", { name: /: push/ }) as HTMLInputElement[];
  expect(push.every((c) => c.disabled && c.title.includes("phase 7"))).toBe(true);
  // The chat channel of a rule is as the rules say, and can be changed.
  expect((screen.getByRole("checkbox", { name: "A gate waits for a person: chat channel" }) as HTMLInputElement).checked).toBe(true);
  expect((screen.getByRole("checkbox", { name: "A run is escalated: chat channel" }) as HTMLInputElement).checked).toBe(false);
});

test("a changed rule and the quiet hours are saved, and the sheet says where", async () => {
  const sent = standIn({ "PUT /api/v1/notification-rules": { status: 200, body: { ...copyOf(exampleNotificationRulesSaved), commit: "0123456789abcdef" } } });
  const onSaved = vi.fn();
  render(<RulesSheet onSaved={onSaved} onClose={() => {}} />);

  fireEvent.click(await screen.findByRole("checkbox", { name: "A run is escalated: chat channel" }));
  fireEvent.change(screen.getByLabelText("No push and no chat from"), { target: { value: "19:00" } });
  fireEvent.change(screen.getByLabelText("to"), { target: { value: "07:00" } });
  fireEvent.click(screen.getByRole("button", { name: "Save the rules" }));

  // Only the rule that changed is sent.
  expect(await screen.findByText("Saved. Commit 0123456 holds notifications.json alone.")).toBeDefined();
  expect(sent.filter((s) => s.method === "PUT")).toEqual([{ method: "PUT", path: "/api/v1/notification-rules", body: { quiet: { from: "19:00", to: "07:00" }, chat: { "run-escalated": true } } }]);
  expect(onSaved).toHaveBeenCalledOnce();
});

test("rules that are not valid are not saved, and every error is shown", async () => {
  const refused = { ...exampleNotValid, message: "The rules are not valid. Nothing was written.", errors: ["The chat channel has no address, so the rule \"A run is escalated\" cannot use it. Start the web API with --chat-webhook."] };
  const sent = standIn({ "PUT /api/v1/notification-rules": { status: 422, body: refused } });
  const onSaved = vi.fn();
  render(<RulesSheet onSaved={onSaved} onClose={() => {}} />);

  fireEvent.click(await screen.findByRole("checkbox", { name: "A run is escalated: chat channel" }));
  fireEvent.click(screen.getByRole("button", { name: "Save the rules" }));
  expect(text(await screen.findByRole("alert"))).toContain("The chat channel has no address");
  expect(onSaved).not.toHaveBeenCalled();
  // Without quiet hours the request says so.
  expect(sent.find((s) => s.method === "PUT")?.body).toEqual({ no_quiet: true, chat: { "run-escalated": true } });
});

test("a test message says whether the chat channel took it", async () => {
  const sent = standIn({ "POST /api/v1/notification-rules/test": { status: 200, body: exampleNotificationTest } });
  render(<RulesSheet onSaved={() => {}} onClose={() => {}} />);

  fireEvent.click(await screen.findByRole("button", { name: "Send a test to the chat channel" }));
  expect(await screen.findByText("The chat channel took the test message.")).toBeDefined();
  expect(sent.some((s) => s.method === "POST" && s.path === "/api/v1/notification-rules/test")).toBe(true);
});

test("the sheet shows the people of each group, the channels, and a file that is not valid", async () => {
  const rules = copyOf(exampleNotificationRules);
  rules.groups = { approvers: ["ana", "ben"], operators: [] };
  rules.chat = false;
  rules.exists = true;
  rules.problems = ["The quiet hours need two times of the day, such as 19:00 and 07:00."];
  standIn({ "GET /api/v1/notification-rules": { status: 200, body: rules } });
  render(<RulesSheet onSaved={() => {}} onClose={() => {}} />);

  const sheet = screen.getByRole("dialog");
  expect(text(await within(sheet).findByRole("alert"))).toContain("The quiet hours need two times of the day");
  expect(text(sheet)).toContain("The approvers of a gate ana, ben");
  expect(text(sheet)).toContain("The factory operators everyone");
  expect(text(sheet)).toContain("Chat channel No address: start the web API with --chat-webhook");
  expect(text(sheet)).toContain("Console inbox Always on");
  expect((within(sheet).getByRole("button", { name: "Send a test to the chat channel" }) as HTMLButtonElement).disabled).toBe(true);
  expect(text(sheet)).toContain("The rules are in notifications.json of the workspace.");
});
