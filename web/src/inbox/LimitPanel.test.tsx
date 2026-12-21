import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import * as client from "../api/client";
import { ApiError } from "../api/client";
import { exampleConflict, exampleLimits, exampleLimitsSaved, exampleWaiting } from "../api/examples";
import { text } from "../ui/testing";
import { LimitPanel } from "./LimitPanel";

beforeEach(() => {
  vi.spyOn(client, "getLimits").mockResolvedValue(exampleLimits);
});

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

const now = new Date("2026-12-19T12:34:00Z");
const wait = exampleWaiting.waiting[2];

// The field can be used once the limits of the runner settings are there.
async function field(): Promise<HTMLInputElement> {
  await screen.findByText(/may be spent on this run|must be above what the run spent/);
  return screen.getByLabelText("New limit of a run, in dollars") as HTMLInputElement;
}

test("the panel says what the run spent, where it stopped and how many steps are left", () => {
  render(<LimitPanel wait={wait} now={now} before="/inbox/b" next="/inbox/a" onDone={vi.fn()} />);

  const panel = screen.getByRole("complementary", { name: "The decision" });
  expect(text(panel)).toContain("Cost limit · waits 22 h");
  expect(screen.getByRole("heading", { level: 2, name: "This run spent its $10.00. Raise the limit?" })).toBeDefined();
  expect(text(panel)).toContain("Spent $10.00 in 4 sessions");
  expect(text(panel)).toContain("Stopped at verify, in the inner loop");
  expect(text(panel)).toContain("Steps left 3 of 5");
  expect(text(panel)).toContain("A run that continues starts verify with its work again.");
});

test("the field offers a higher limit and says how much more the run may spend", async () => {
  render(<LimitPanel wait={wait} now={now} before="" next="" onDone={vi.fn()} />);

  const input = await field();
  expect(input.disabled).toBe(false);
  expect(input.value).toBe("15");
  expect(text(screen.getByRole("complementary"))).toContain("Up to $5.00 more may be spent on this run. The limit is a runner setting, so it holds for every later run too.");
  expect((screen.getByRole("button", { name: "Raise to $15 and continue" }) as HTMLButtonElement).disabled).toBe(false);

  fireEvent.change(input, { target: { value: "12.5" } });
  expect(text(screen.getByRole("complementary"))).toContain("Up to $2.50 more may be spent on this run.");
  expect(screen.getByRole("button", { name: "Raise to $12.50 and continue" })).toBeDefined();
});

test("a higher limit is written to the runner settings, and then the run continues", async () => {
  const order: string[] = [];
  const save = vi.spyOn(client, "setLimits").mockImplementation(async () => {
    order.push("limits");
    return { ...exampleLimitsSaved, commit: "0a1b2c3d" };
  });
  const resume = vi.spyOn(client, "continueRun").mockImplementation(async () => {
    order.push("continue");
    return wait.id;
  });
  const onDone = vi.fn();
  render(<LimitPanel wait={wait} now={now} before="/inbox/b" next="/inbox/a" onDone={onDone} />);
  await field();

  fireEvent.click(screen.getByRole("button", { name: "Raise to $15 and continue" }));

  expect(text(await screen.findByRole("status"))).toContain("The run continues at verify.");
  // The other two limits stay as they are.
  expect(save).toHaveBeenCalledWith({ run_usd: 15, task_usd: 8, session_usd: 0 });
  expect(resume).toHaveBeenCalledWith(wait.id);
  expect(order).toEqual(["limits", "continue"]);
  expect(onDone).toHaveBeenCalledTimes(1);
  expect(screen.getByRole("link", { name: "Next decision" }).getAttribute("href")).toBe("/inbox/a");
});

test("a limit that is not above what the run spent is refused, and nothing is written", async () => {
  const save = vi.spyOn(client, "setLimits").mockResolvedValue(exampleLimitsSaved);
  const resume = vi.spyOn(client, "continueRun").mockResolvedValue(wait.id);
  render(<LimitPanel wait={wait} now={now} before="" next="" onDone={vi.fn()} />);
  const input = await field();

  for (const value of ["10", "9.99", "", "a lot"]) {
    fireEvent.change(input, { target: { value } });
    expect(text(screen.getByRole("complementary"))).toContain("The limit must be above what the run spent: more than $10.00.");
    const button = screen.getByRole("button", { name: "Continue the run" }) as HTMLButtonElement;
    expect(button.disabled).toBe(true);
    fireEvent.click(button);
  }
  expect(save).not.toHaveBeenCalled();
  expect(resume).not.toHaveBeenCalled();
});

test("the tasks of a run add to its limit, and the field is the limit of one run", async () => {
  // Two tasks add $16 to the limit of $10, and the run spent all $26.
  render(<LimitPanel wait={{ ...wait, cost_usd: 26, limit_usd: 26 }} now={now} before="" next="" onDone={vi.fn()} />);

  const input = await field();
  expect(input.value).toBe("15");
  expect(text(screen.getByRole("complementary"))).toContain("Up to $5.00 more may be spent on this run. The tasks of this run add $16.00 to it.");
  fireEvent.change(input, { target: { value: "10" } });
  expect(text(screen.getByRole("complementary"))).toContain("The limit must be above what the run spent: more than $10.00.");
});

test("a run that is left stopped spends nothing more", async () => {
  const leave = vi.spyOn(client, "leaveRun").mockResolvedValue(wait.id);
  const resume = vi.spyOn(client, "continueRun").mockResolvedValue(wait.id);
  const save = vi.spyOn(client, "setLimits").mockResolvedValue(exampleLimitsSaved);
  const onDone = vi.fn();
  render(<LimitPanel wait={wait} now={now} before="/inbox/b" next="/inbox/a" onDone={onDone} />);

  fireEvent.click(screen.getByRole("button", { name: "Leave it stopped" }));

  expect(text(await screen.findByRole("status"))).toContain("The run stays stopped. Nothing more is spent.");
  expect(leave).toHaveBeenCalledWith(wait.id);
  expect(resume).not.toHaveBeenCalled();
  expect(save).not.toHaveBeenCalled();
  expect(onDone).toHaveBeenCalledTimes(1);
});

test("once the limit of the workspace is above the cost, the run continues without a new limit", async () => {
  vi.spyOn(client, "getLimits").mockResolvedValue({ ...exampleLimits, run_usd: 15 });
  const save = vi.spyOn(client, "setLimits").mockResolvedValue(exampleLimitsSaved);
  const resume = vi.spyOn(client, "continueRun").mockResolvedValue(wait.id);
  render(<LimitPanel wait={{ ...wait, limit_usd: 15 }} now={now} before="" next="" onDone={vi.fn()} />);

  expect((await field()).value).toBe("15");
  fireEvent.click(screen.getByRole("button", { name: "Continue the run" }));

  expect(text(await screen.findByRole("status"))).toContain("The run continues at verify.");
  expect(resume).toHaveBeenCalledWith(wait.id);
  expect(save).not.toHaveBeenCalled();
  expect(screen.getByRole("link", { name: "Back to the inbox" })).toBeDefined();
});

test("what the web API refuses is said, and the run does not continue", async () => {
  vi.spyOn(client, "setLimits").mockRejectedValue(new ApiError(409, { ...exampleConflict, message: "runner.yaml has changes that are not committed. Commit or discard them, then save the limits again. Nothing was written." }));
  const resume = vi.spyOn(client, "continueRun").mockResolvedValue(wait.id);
  const onDone = vi.fn();
  render(<LimitPanel wait={wait} now={now} before="" next="" onDone={onDone} />);
  await field();

  fireEvent.click(screen.getByRole("button", { name: "Raise to $15 and continue" }));

  expect(text(await screen.findByRole("alert"))).toContain("runner.yaml has changes that are not committed.");
  expect(resume).not.toHaveBeenCalled();
  expect(onDone).not.toHaveBeenCalled();
  // The person can try again.
  expect((screen.getByRole("button", { name: "Raise to $15 and continue" }) as HTMLButtonElement).disabled).toBe(false);
});

test("runner settings that do not load are said, and the field stays shut", async () => {
  vi.spyOn(client, "getLimits").mockRejectedValue(new ApiError(422, { kind: "not-valid", message: "The factory or the runner settings of the workspace are not valid: runner.yaml: budget_usd must be a number." }));
  render(<LimitPanel wait={wait} now={now} before="" next="" onDone={vi.fn()} />);

  expect(await screen.findByText(/runner.yaml: budget_usd must be a number. Repair the runner settings, then raise the limit here./)).toBeDefined();
  expect((screen.getByLabelText("New limit of a run, in dollars") as HTMLInputElement).disabled).toBe(true);
  expect((screen.getByRole("button", { name: "Continue the run" }) as HTMLButtonElement).disabled).toBe(true);
  expect((screen.getByRole("button", { name: "Leave it stopped" }) as HTMLButtonElement).disabled).toBe(false);
});
