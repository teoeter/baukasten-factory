import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { text } from "../ui/testing";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import * as client from "../api/client";
import { copyOfFactory, copyOfRun, exampleAttempt, exampleAttemptLive, exampleConsole, exampleConsoleLive, exampleConsoleNone } from "../api/examples";
import { walk } from "../api/types";
import { SessionSheet } from "./SessionSheet";

const steps = walk(copyOfFactory().steps);
const implement = steps.find((s) => s.step === "implement")!;
const verify = steps.find((s) => s.step === "verify")!;

beforeEach(() => {
  vi.spyOn(client, "getAttempt").mockImplementation(async (_run, seq) => (seq === 6 ? exampleAttemptLive : exampleAttempt));
  vi.spyOn(client, "getConsole").mockImplementation(async (_run, seq) => (seq === 6 ? exampleConsoleLive : exampleConsole));
});

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

// The text beside the name of a row of the sheet.
function row(name: string): string {
  const cells = [...document.querySelectorAll(".kv > span:first-child, .rw > span:first-child")];
  const cell = cells.find((c) => text(c) === name);
  if (!cell) {
    throw new Error(`the sheet has no row ${name}`);
  }
  return text(cell.nextSibling);
}

function show(seq: number, step = implement) {
  render(<SessionSheet run={copyOfRun()} step={step} seq={seq} working={{ seq: 6, lines: 3 }} onClose={() => {}} timeZone="UTC" />);
}

test("the sheet of a session that ended shows its console and what it cost", async () => {
  show(5);

  const dialog = await screen.findByRole("dialog", { name: "The agent of implement" });
  expect(await within(dialog).findByText("Passed its gate")).toBeDefined();
  expect(text(dialog)).toContain("inner loop · task 2 of 3 · attempt 1 of 3");
  const log = await within(dialog).findByRole("log", { name: "Console of the agent" });
  expect(await within(log).findByText(/go -C app build/)).toBeDefined();
  expect(log.querySelectorAll(".ln-plain")).toHaveLength(4);
  expect(row("Cost of its limit")).toContain("$0.22, no limit");
  expect(row("Time of its limit")).toContain("1m 30s of 30 min");
  expect(row("Turns")).toContain("23");
  expect(row("Model")).toContain("sonnet");
  expect(row("Tool calls")).toContain("4, 1 refused");
  expect(screen.getByText(/It may use Read, Glob, Grep, Edit and Write/)).toBeDefined();
});

test("the brief, the task, the report and the gate of a session are one tab each", async () => {
  show(5);
  await screen.findByText("Passed its gate");

  fireEvent.click(screen.getByRole("button", { name: "Brief" }));
  expect(screen.getByText(/What the agent was given before it started/)).toBeDefined();
  expect(row("Your instructions")).toContain("Do the work of this step.");
  expect(row("The gate of this step")).toContain("demo/format (validator)");

  fireEvent.click(screen.getByRole("button", { name: "Task" }));
  expect(row("Change request")).toContain("Customers cannot cancel an order.");
  expect(row("Your task")).toContain("T2");

  fireEvent.click(screen.getByRole("button", { name: "Report" }));
  expect(row("Report")).toContain("I did the work of implement.");

  fireEvent.click(screen.getByRole("button", { name: "Its gate" }));
  expect(screen.getByText("The gate passed.")).toBeDefined();
});

test("a session that runs says that its report is not written and its gate has not run", async () => {
  show(6, verify);

  expect(await screen.findByText("Works now")).toBeDefined();
  expect(row("Turns")).toContain("Not known yet");
  expect(row("Tool calls")).toContain("3, none refused");

  fireEvent.click(screen.getByRole("button", { name: "Report" }));
  expect(screen.getByText(/This session has not ended yet/)).toBeDefined();
  expect(row("Report")).toContain("Not written yet");

  fireEvent.click(screen.getByRole("button", { name: "Its gate" }));
  expect(screen.getByText(/The gate runs when the session ends/)).toBeDefined();
  expect(row("demo / format")).toContain("validator · blocks");
});

test("a session of a run at work can be stopped and opened in full screen", async () => {
  show(6, verify);
  await screen.findByText("Works now");

  expect(screen.getByRole("link", { name: "Open in full screen" }).getAttribute("href")).toBe("/runs/20261219-123000-a1b2/console?step=inner/verify");
  expect(screen.getByRole("link", { name: "Stop after this step" }).getAttribute("href")).toBe("/runs/20261219-123000-a1b2/stop");
  expect(screen.getByRole("link", { name: "Stop the run now" }).getAttribute("href")).toBe("/runs/20261219-123000-a1b2/stop?now=1");
});

test("a session whose record has no console says so and shows its report", async () => {
  vi.mocked(client.getConsole).mockResolvedValue(exampleConsoleNone);
  vi.mocked(client.getAttempt).mockResolvedValue({ ...exampleAttempt, console_kept: false, calls: 0, refused: 0 });
  show(1);

  expect(await screen.findByText(/The record of this session has no console/)).toBeDefined();
  expect(row("Report")).toContain("I did the work of implement.");
  expect(row("Tool calls")).toContain("Not kept");
});
