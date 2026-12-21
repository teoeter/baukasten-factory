import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import * as client from "../api/client";
import { ApiError } from "../api/client";
import { exampleConflict, exampleFindings, exampleWaiting } from "../api/examples";
import { text } from "../ui/testing";
import { EscalationPanel } from "./EscalationPanel";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

const now = new Date("2026-12-19T12:34:00Z");
const wait = exampleWaiting.waiting[1];

function show(onDone = vi.fn(), agent = true) {
  render(<EscalationPanel wait={{ ...wait, agent }} findings={exampleFindings} now={now} before="/inbox/a" next="/inbox/c" onDone={onDone} />);
  return onDone;
}

test("the panel says which judge fails, shows one finding and offers three ways on", () => {
  show();

  const panel = screen.getByRole("complementary", { name: "The decision" });
  expect(text(panel)).toContain("Escalation · waits 1 d 2 h");
  expect(screen.getByRole("heading", { level: 2, name: "Review failed three times. What now?" })).toBeDefined();
  expect(text(panel)).toContain("One judge keeps failing: wording scored 0.52 and needs 0.80.");
  expect(text(panel)).toContain("“checks that the order is acceptable” is vague.");
  expect(text(panel)).toContain("specs/b.md, line 5 · 1 of 8 findings ·");
  expect(screen.getByRole("link", { name: "Read all" }).getAttribute("href")).toBe("/inbox/20261218-100000-bbbb/findings");
  const ways = screen.getByRole("group", { name: "What to do" });
  expect(text(ways)).toContain("I repaired the files");
  expect(text(ways)).toContain("Give the agent 3 new attempts");
  expect(text(ways)).toContain("The agent of review starts again with the 8 findings. No check runs first.");
  expect(text(ways)).toContain("Leave the run failed");
  expect(screen.getByRole("button", { name: /^I repaired the files/ }).getAttribute("aria-pressed")).toBe("true");
});

test("after a repair by hand the run continues at its gate", async () => {
  const resume = vi.spyOn(client, "continueRun").mockResolvedValue(wait.id);
  const onDone = show();

  fireEvent.click(screen.getByRole("button", { name: "Run the gate of review again" }));

  expect(text(await screen.findByRole("status"))).toContain("The gate of review runs again on your repaired files.");
  expect(resume).toHaveBeenCalledWith(wait.id, false);
  expect(onDone).toHaveBeenCalledTimes(1);
  expect(screen.getByRole("link", { name: "Watch the run" }).getAttribute("href")).toBe(`/runs/${wait.id}`);
});

test("new attempts continue the run with the work of the step", async () => {
  const resume = vi.spyOn(client, "continueRun").mockResolvedValue(wait.id);
  show();

  fireEvent.click(screen.getByRole("button", { name: /^Give the agent 3 new attempts/ }));
  fireEvent.click(screen.getByRole("button", { name: "Start the agent of review again" }));

  expect(text(await screen.findByRole("status"))).toContain("The agent of review started again, attempt 1 of 3.");
  expect(resume).toHaveBeenCalledWith(wait.id, true);
});

test("a run that is left failed starts nothing", async () => {
  const resume = vi.spyOn(client, "continueRun").mockResolvedValue(wait.id);
  const leave = vi.spyOn(client, "leaveRun").mockResolvedValue(wait.id);
  const onDone = show();

  fireEvent.click(screen.getByRole("button", { name: /^Leave the run failed/ }));
  fireEvent.click(screen.getByRole("button", { name: "Leave it failed" }));

  expect(text(await screen.findByRole("status"))).toContain("The run stays failed. Nothing more is spent.");
  expect(leave).toHaveBeenCalledWith(wait.id);
  expect(resume).not.toHaveBeenCalled();
  expect(onDone).toHaveBeenCalledTimes(1);
  expect(screen.queryByRole("link", { name: "Watch the run" })).toBeNull();
  expect(screen.getByRole("link", { name: "Next decision" }).getAttribute("href")).toBe("/inbox/c");
});

test("at a step without an agent no new attempts are offered", () => {
  show(vi.fn(), false);

  expect(screen.queryByRole("button", { name: /new attempts/ })).toBeNull();
  expect(screen.getAllByRole("button", { pressed: false })).toHaveLength(1);
});

test("what the web API refuses is said, and the way can be chosen again", async () => {
  vi.spyOn(client, "continueRun").mockRejectedValue(new ApiError(409, exampleConflict));
  const onDone = show();

  fireEvent.click(screen.getByRole("button", { name: "Run the gate of review again" }));

  expect((await screen.findByRole("alert")).textContent).toBe(exampleConflict.message);
  expect(onDone).not.toHaveBeenCalled();
  expect(screen.getByRole("button", { name: "Run the gate of review again" })).toBeDefined();
});
