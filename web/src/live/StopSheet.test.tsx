import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import * as client from "../api/client";
import { ApiError } from "../api/client";
import { copyOfFactory, copyOfRun, exampleConflict } from "../api/examples";
import { walk } from "../api/types";
import { text } from "../ui/testing";
import { StopSheet } from "./StopSheet";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

const steps = walk(copyOfFactory().steps);

function show(now = false, onClose = vi.fn()) {
  render(<StopSheet run={copyOfRun()} steps={steps} now={now} person="ana" onClose={onClose} />);
  return onClose;
}

test("the sheet says what each way to stop does and where the run continues", () => {
  show();

  const dialog = screen.getByRole("dialog", { name: "Stop the run" });
  expect(text(dialog)).toContain("Live run · works now at verify");
  expect(text(dialog)).toContain("Cancel an order. 2 of 5 steps passed, $0.64 spent. Nothing that passed is lost");
  const after = screen.getByRole("button", { name: /^Stop after this step/ });
  expect(after.getAttribute("aria-pressed")).toBe("true");
  expect(text(after)).toContain("The agent of verify finishes and its gate runs. Then the run stops. It continues at build.");
  expect(text(screen.getByRole("button", { name: /^Stop now/ }))).toContain("The session of verify ends at once.");
});

test("a stop after the step is sent when the person confirms it", async () => {
  const stop = vi.spyOn(client, "stopRun").mockResolvedValue("20261219-123000-a1b2");
  show();

  fireEvent.click(screen.getByRole("button", { name: "Stop after verify" }));

  expect(text(await screen.findByRole("status"))).toContain("The run stops when verify has passed its gate.");
  expect(stop).toHaveBeenCalledWith("20261219-123000-a1b2", false);
  expect(text(screen.getByRole("status"))).toContain("The record of the run says that ana stopped it.");
});

test("a stop now is sent when the person chooses it and confirms", async () => {
  const stop = vi.spyOn(client, "stopRun").mockResolvedValue("20261219-123000-a1b2");
  show();

  fireEvent.click(screen.getByRole("button", { name: /^Stop now/ }));
  fireEvent.click(screen.getByRole("button", { name: "Stop the run now" }));

  expect(text(await screen.findByRole("status"))).toContain("The run was asked to stop now.");
  expect(stop).toHaveBeenCalledWith("20261219-123000-a1b2", true);
});

test("the sheet opens with stop now chosen when the person asked for that", () => {
  show(true);

  expect(screen.getByRole("button", { name: /^Stop now/ }).getAttribute("aria-pressed")).toBe("true");
  expect(screen.getByRole("button", { name: "Stop the run now" })).toBeDefined();
});

test("a person who keeps the run running sends nothing", () => {
  const stop = vi.spyOn(client, "stopRun");
  const onClose = show();

  fireEvent.click(screen.getByRole("button", { name: "Keep it running" }));

  expect(onClose).toHaveBeenCalled();
  expect(stop).not.toHaveBeenCalled();
});

test("what the web API refuses is said, and the question stays", async () => {
  vi.spyOn(client, "stopRun").mockRejectedValue(new ApiError(409, exampleConflict));
  show();

  fireEvent.click(screen.getByRole("button", { name: "Stop after verify" }));

  expect(text(await screen.findByRole("alert"))).toContain("is not at work");
  expect(screen.getByRole("button", { name: "Stop after verify" })).toBeDefined();
});

test("a run that is not at work cannot be stopped", () => {
  const run = copyOfRun();
  run.status = "completed";
  render(<StopSheet run={run} steps={steps} now={false} person="ana" onClose={() => {}} />);

  expect(screen.getByRole("heading", { name: "This run is not at work" })).toBeDefined();
  expect(screen.queryByRole("button", { name: /^Stop/ })).toBeNull();
});
