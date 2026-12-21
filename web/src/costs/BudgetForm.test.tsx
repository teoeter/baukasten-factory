import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import * as client from "../api/client";
import { ApiError } from "../api/client";
import { exampleConflict, exampleLimits, exampleLimitsSaved, exampleNotificationRulesSaved } from "../api/examples";
import { text } from "../ui/testing";
import { BudgetForm } from "./BudgetForm";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

const field = (name: string) => screen.getByLabelText(name) as HTMLInputElement;

test("the form shows the three limits, and an empty field for a limit that is not set", () => {
  render(<BudgetForm limits={exampleLimits} onSaved={vi.fn()} />);

  const form = screen.getByRole("form", { name: "Budget" });
  expect(field("One run, $").value).toBe("10");
  expect(field("More for each task, $").value).toBe("8");
  expect(field("One agent session, $").value).toBe("");
  expect(field("One agent session, $").placeholder).toBe("no limit");
  expect(text(form)).toContain("Holds for every later run");
  expect(text(form)).toContain("From runner.yaml of the workspace.");
  // The share to warn at is a rule of the notifications: without it the field cannot be used.
  expect(field("Warn the requester at, %").disabled).toBe(true);
});

test("the share to warn at comes from the rules of the notifications and is saved to them", async () => {
  const save = vi.spyOn(client, "setLimits").mockResolvedValue(exampleLimitsSaved);
  const rules = vi.spyOn(client, "setNotificationRules").mockResolvedValue({ ...exampleNotificationRulesSaved, warn_at_percent: 60 });
  render(<BudgetForm limits={exampleLimits} warnAt={80} onSaved={vi.fn()} />);

  expect(field("Warn the requester at, %").value).toBe("80");
  // A share that did not change is not saved again.
  fireEvent.click(screen.getByRole("button", { name: "Save the budget" }));
  await screen.findByRole("status");
  expect(rules).not.toHaveBeenCalled();

  fireEvent.change(field("Warn the requester at, %"), { target: { value: "60" } });
  fireEvent.click(screen.getByRole("button", { name: "Save the budget" }));
  await waitFor(() => expect(rules).toHaveBeenCalledWith({ warn_at_percent: 60 }));
  await waitFor(() => expect(save).toHaveBeenCalledTimes(2));

  // What is no share is not sent, and an empty field means no warning.
  fireEvent.change(field("Warn the requester at, %"), { target: { value: "half" } });
  fireEvent.click(screen.getByRole("button", { name: "Save the budget" }));
  expect(text(await screen.findByRole("alert"))).toContain("The share to warn at is a whole number from 0 to 100.");
  expect(save).toHaveBeenCalledTimes(2);
  fireEvent.change(field("Warn the requester at, %"), { target: { value: "" } });
  fireEvent.click(screen.getByRole("button", { name: "Save the budget" }));
  await waitFor(() => expect(rules).toHaveBeenLastCalledWith({ warn_at_percent: 0 }));
});

test("a saved limit is sent with the others, and the form names the commit", async () => {
  const save = vi.spyOn(client, "setLimits").mockResolvedValue({ ...exampleLimitsSaved, commit: "0a1b2c3d4e5f60718293a4b5c6d7e8f901234567" });
  const onSaved = vi.fn();
  render(<BudgetForm limits={exampleLimits} onSaved={onSaved} />);

  fireEvent.change(field("One run, $"), { target: { value: "15" } });
  fireEvent.change(field("One agent session, $"), { target: { value: "2" } });
  fireEvent.click(screen.getByRole("button", { name: "Save the budget" }));

  expect(text(await screen.findByRole("status"))).toBe("Saved. Commit 0a1b2c3 holds runner.yaml alone.");
  expect(save).toHaveBeenCalledWith({ run_usd: 15, task_usd: 8, session_usd: 2 });
  expect(onSaved).toHaveBeenCalledTimes(1);
});

test("where no commit is made, the form says so", async () => {
  vi.spyOn(client, "setLimits").mockResolvedValue(exampleLimitsSaved);
  render(<BudgetForm limits={exampleLimits} onSaved={vi.fn()} />);

  fireEvent.click(screen.getByRole("button", { name: "Save the budget" }));

  expect(text(await screen.findByRole("status"))).toBe("Saved in runner.yaml. No commit was made.");
});

test("an empty field takes a limit away", async () => {
  const save = vi.spyOn(client, "setLimits").mockResolvedValue(exampleLimitsSaved);
  render(<BudgetForm limits={exampleLimits} onSaved={vi.fn()} />);

  fireEvent.change(field("More for each task, $"), { target: { value: "" } });
  fireEvent.click(screen.getByRole("button", { name: "Save the budget" }));

  await screen.findByRole("status");
  expect(save).toHaveBeenCalledWith({ run_usd: 10, task_usd: 0, session_usd: 0 });
});

test("a value that is no number is named and not sent", () => {
  const save = vi.spyOn(client, "setLimits").mockResolvedValue(exampleLimitsSaved);
  render(<BudgetForm limits={exampleLimits} onSaved={vi.fn()} />);

  fireEvent.change(field("One run, $"), { target: { value: "-5" } });
  fireEvent.change(field("One agent session, $"), { target: { value: "two" } });
  fireEvent.click(screen.getByRole("button", { name: "Save the budget" }));

  const alert = text(screen.getByRole("alert"));
  expect(alert).toContain("The limit of one run is not a number of dollars. Leave the field empty for no limit.");
  expect(alert).toContain("The limit of one agent session is not a number of dollars.");
  expect(save).not.toHaveBeenCalled();
});

test("what the web API refuses is said: each limit that is not valid, or why nothing was written", async () => {
  const save = vi
    .spyOn(client, "setLimits")
    .mockRejectedValueOnce(new ApiError(422, { kind: "not-valid", message: "A limit is not valid. Nothing was written.", errors: ["What each task adds needs a limit of one run: without it a run has no limit."] }))
    .mockRejectedValueOnce(new ApiError(409, { ...exampleConflict, message: "runner.yaml has changes that are not committed. Commit or discard them, then save the limits again. Nothing was written." }));
  const onSaved = vi.fn();
  render(<BudgetForm limits={exampleLimits} onSaved={onSaved} />);

  fireEvent.change(field("One run, $"), { target: { value: "" } });
  fireEvent.click(screen.getByRole("button", { name: "Save the budget" }));
  expect(text(await screen.findByRole("alert"))).toBe("What each task adds needs a limit of one run: without it a run has no limit.");

  fireEvent.click(screen.getByRole("button", { name: "Save the budget" }));
  expect(await screen.findByText(/runner.yaml has changes that are not committed/)).toBeDefined();
  expect(save).toHaveBeenCalledTimes(2);
  expect(onSaved).not.toHaveBeenCalled();
  expect(screen.queryByRole("status")).toBeNull();
});
