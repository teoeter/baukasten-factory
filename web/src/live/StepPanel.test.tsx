import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { copyOfRun, exampleConsoleLive, exampleFactory, exampleRun } from "../api/examples";
import { text } from "../ui/testing";
import { StepPanel } from "./StepPanel";

afterEach(cleanup);

const [specify, build] = exampleFactory.steps;
const [implement, verify] = build.steps;
const at = (step: string) => exampleRun.steps.find((s) => s.step === step);
const nothing = () => {};

test("the panel names the step and its loop, and says where it stands", () => {
  render(<StepPanel step={specify} at={at("specify")} run={exampleRun} onBefore={nothing} onNext={nothing} />);

  expect(screen.getByRole("heading", { name: "specify" })).toBeDefined();
  expect(screen.getByText("outer loop")).toBeDefined();
  expect(screen.getByText("Passed").className).toBe("c cp");
  expect(screen.getByText("An agent does the work of this step. No check is attached to its gate.")).toBeDefined();
});

test("the three rows: attempts, passes of the loop, cost and time", () => {
  render(<StepPanel step={implement} at={at("implement")} above={build} run={exampleRun} onBefore={nothing} onNext={nothing} />);

  const row = (name: string) => screen.getByText(name).parentElement?.textContent;
  expect(row("Attempts")).toBe("Attempts1 of 3");
  expect(row("Passes of the loop")).toBe("Passes of the loop2");
  expect(row("Cost · time")).toBe("Cost · time$0.33 · 2m 31s");
});

test("the console shows what the record keeps of the sessions of the step", () => {
  render(<StepPanel step={implement} at={at("implement")} above={build} run={exampleRun} onBefore={nothing} onNext={nothing} />);

  const console = screen.getByRole("log", { name: "Console" });
  expect(console.textContent).toContain("Sessions  2, with 32 turns");
  expect(console.textContent).toContain("Refused  Bash(go install *)  denied by the runner settings");
  expect(console.textContent).toContain("I wrote the code of task T2.");
});

test("the console of a step without an agent says so", () => {
  render(<StepPanel step={build} at={at("build")} run={exampleRun} onBefore={nothing} onNext={nothing} />);

  expect(screen.getByRole("log").textContent).toContain("No agent at this step");
});

test("the tab of the gate lists each check with its kind and its result", () => {
  render(<StepPanel step={verify} at={at("verify")} above={build} run={exampleRun} onBefore={nothing} onNext={nothing} />);

  expect(screen.getByRole("button", { name: "Console" }).getAttribute("aria-pressed")).toBe("true");
  fireEvent.click(screen.getByRole("button", { name: "Its gate" }));

  expect(screen.getByRole("button", { name: "Its gate" }).getAttribute("aria-pressed")).toBe("true");
  expect(screen.queryByRole("log")).toBeNull();
  const row = screen.getByText("demo / format").parentElement as HTMLElement;
  expect(within(row).getByText("validator")).toBeDefined();
  expect(within(row).getByText("pass").className).toBe("pass");
});

test("a gate without a check says so", () => {
  render(<StepPanel step={specify} at={at("specify")} run={exampleRun} onBefore={nothing} onNext={nothing} />);

  fireEvent.click(screen.getByRole("button", { name: "Its gate" }));

  expect(screen.getByText("No check is attached")).toBeDefined();
});

test("without a run the panel shows the step as the factory has it", () => {
  render(<StepPanel step={verify} above={build} onBefore={nothing} onNext={nothing} />);

  expect(screen.getByText("To do")).toBeDefined();
  expect(screen.getByText("Attempts").parentElement?.textContent).toBe("Attempts0 of 3");
  expect(screen.getByRole("log").textContent).toContain("Not started");
  fireEvent.click(screen.getByRole("button", { name: "Its gate" }));
  expect(screen.getByText("to do").className).toBe("wait");
});

test("the two round buttons go to the step before and to the next", () => {
  const onBefore = vi.fn();
  const onNext = vi.fn();
  render(<StepPanel step={specify} at={at("specify")} run={exampleRun} onBefore={onBefore} onNext={onNext} />);

  fireEvent.click(screen.getByRole("button", { name: "The step before" }));
  fireEvent.click(screen.getByRole("button", { name: "The next step" }));

  expect(onBefore).toHaveBeenCalledTimes(1);
  expect(onNext).toHaveBeenCalledTimes(1);
});

test("a step of a run at work leads to its session, its console in full screen and the two ways to stop", () => {
  render(<StepPanel step={verify} at={at("verify")} above={build} run={exampleRun} onBefore={nothing} onNext={nothing} />);

  const id = exampleRun.id;
  expect(screen.getByRole("link", { name: /^The session/ }).getAttribute("href")).toBe(`/runs/${id}/sessions/6`);
  expect(screen.getByRole("link", { name: "Full screen" }).getAttribute("href")).toBe(`/runs/${id}/console?step=inner/verify`);
  expect(screen.getByRole("link", { name: "Stop after this step" }).getAttribute("href")).toBe(`/runs/${id}/stop`);
  expect(screen.getByRole("link", { name: "Stop the run now" }).getAttribute("href")).toBe(`/runs/${id}/stop?now=1`);
});

test("the console of the panel shows the tool calls of the newest session", () => {
  const console = { state: "ready" as const, kept: true, live: true, prompts: true, lines: exampleConsoleLive.lines, message: "" };
  render(<StepPanel step={verify} at={at("verify")} above={build} run={exampleRun} console={console} onBefore={nothing} onNext={nothing} timeZone="UTC" />);

  const log = screen.getByRole("log", { name: "Console" });
  expect(log.querySelectorAll(".ln-plain:not(.cursor)")).toHaveLength(3);
  expect(text(log)).toContain("12:35:46 Bash go -C app vet ./...");
  expect(log.querySelector(".cursor")).not.toBeNull();
});

test("a session whose console was not kept shows what the record has", () => {
  const console = { state: "ready" as const, kept: false, live: false, prompts: false, lines: [], message: "" };
  render(<StepPanel step={specify} at={at("specify")} run={exampleRun} console={console} onBefore={nothing} onNext={nothing} />);

  expect(text(screen.getByRole("log"))).toContain("Sessions 2, with 20 turns");
  expect(text(screen.getByRole("log"))).toContain("I wrote one use case.");
});

test("a run that was asked to stop says who asked, and offers no second stop", () => {
  const run = copyOfRun();
  run.stop = { by: "ben", at: "2026-12-19T12:36:00Z", now: false };
  render(<StepPanel step={verify} at={at("verify")} above={build} run={run} onBefore={nothing} onNext={nothing} />);

  expect(text(screen.getByRole("status"))).toBe("ben asked the run to stop after its current step.");
  expect(screen.queryByRole("link", { name: "Stop the run now" })).toBeNull();
});

test("a run that is not at work has nothing to stop", () => {
  const run = copyOfRun();
  run.status = "completed";
  render(<StepPanel step={specify} at={at("specify")} run={run} onBefore={nothing} onNext={nothing} />);

  expect(screen.queryByRole("link", { name: "Stop the run now" })).toBeNull();
  expect(screen.queryByRole("button", { name: "Continue the run" })).toBeNull();
});

test("a run that stopped can be continued from the panel", () => {
  const run = copyOfRun();
  run.status = "stopped";
  const onContinue = vi.fn();
  render(<StepPanel step={verify} at={at("verify")} above={build} run={run} onContinue={onContinue} onBefore={nothing} onNext={nothing} />);

  fireEvent.click(screen.getByRole("button", { name: "Continue the run" }));

  expect(onContinue).toHaveBeenCalledTimes(1);
});
