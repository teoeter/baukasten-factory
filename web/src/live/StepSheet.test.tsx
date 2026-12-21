import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { copyOfRun, exampleFactory, exampleRun } from "../api/examples";
import { text } from "../ui/testing";
import { StepSheet } from "./StepSheet";

afterEach(cleanup);

const [specify, build] = exampleFactory.steps;
const verify = build.steps[1];
const at = (step: string) => exampleRun.steps.find((s) => s.step === step);

test("the sheet names the step, says where it stands and what it cost in one line", () => {
  render(<StepSheet step={verify} at={at("verify")} run={exampleRun} />);

  const sheet = screen.getByRole("complementary", { name: "The step verify" });
  expect(screen.getByRole("heading", { name: "verify" })).toBeDefined();
  expect(text(sheet)).toContain("inner loop");
  expect(screen.getByText("Works now").className).toBe("c cr");
  expect(text(sheet)).toContain("Attempt 1 of 3 · $0.05 · 36s");
});

test("the console and the stop of a run at work are one tap away", () => {
  render(<StepSheet step={verify} at={at("verify")} run={exampleRun} />);

  expect(screen.getByRole("link", { name: "Console" }).getAttribute("href")).toBe("/runs/20261219-123000-a1b2/console?step=inner/verify");
  expect(screen.getByRole("link", { name: "Stop after it" }).getAttribute("href")).toBe("/runs/20261219-123000-a1b2/stop");
});

test("a run that stopped offers to continue, and says why it could not", () => {
  const run = { ...copyOfRun(), status: "stopped" as const };
  const onContinue = vi.fn();
  render(<StepSheet step={specify} at={at("specify")} run={run} onContinue={onContinue} problem="Run 2026 is at work in this workspace." />);

  expect(screen.queryByRole("link", { name: "Stop after it" })).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "Continue the run" }));
  expect(onContinue).toHaveBeenCalledOnce();
  expect(text(screen.getByRole("alert"))).toBe("Run 2026 is at work in this workspace.");
});

test("a step without a run and without an agent says so and offers nothing", () => {
  render(<StepSheet step={{ ...build, agent: false }} />);

  expect(text(screen.getByRole("complementary"))).toContain("No agent · $0.00 · 0s");
  expect(screen.queryByRole("link")).toBeNull();
});
