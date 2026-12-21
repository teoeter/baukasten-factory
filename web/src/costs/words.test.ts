import { expect, test } from "vitest";
import { copyOf, copyOfRun, exampleCosts, exampleFactory, exampleLimits, exampleRun, exampleRunLimit } from "../api/examples";
import { walk } from "../api/types";
import { againstOf, amountOf, barsOf, dearestOf, fieldOf, fromOf, headOf, labelOf, loopOf, sessionsOf, shareOf, standOf, sumOf } from "./words";

const steps = exampleFactory.steps;
const step = (name: string) => walk(steps).find((s) => s.step === name)!;

test("the head says what a run spent against its limit, or that it has none", () => {
  expect(headOf(exampleRun)).toBe("$0.64 of a limit of $34.00");
  expect(shareOf(exampleRun)).toBe("2% of its limit");
  expect(sessionsOf(exampleRun)).toBe(6);

  const free = { ...copyOfRun(), limit_usd: 0 };
  expect(headOf(free)).toBe("$0.64, and no limit");
  expect(shareOf(free)).toBe("");
});

test("a step says what its sessions cost, or why it costs nothing", () => {
  expect(labelOf(step("specify"), exampleRun)).toBe("$0.26");
  expect(labelOf(step("verify"), exampleRun)).toBe("$0.05");
  // The step that runs a loop has no session of its own.
  expect(labelOf(step("build"), exampleRun)).toBe("2 passes");
  // No agent works at review in the example factory.
  expect(labelOf(step("review"), exampleRun)).toBe("no agent");

  const signed = copyOf(step("review"));
  signed.checks.push({ package: "demo", check: "sign", type: "approval", on_fail: "block" });
  expect(labelOf(signed, exampleRun)).toBe("a person");
  expect(labelOf({ ...copyOf(step("review")), agent: true }, exampleRun)).toBe("to do");
  expect(labelOf({ ...copyOf(step("build")) }, { ...copyOfRun(), steps: [] })).toBe("to do");
});

test("the bar of a step is its share of the step that cost the most", () => {
  const bars = barsOf(exampleRun);
  expect(Object.keys(bars).sort()).toEqual(["inner/implement", "inner/verify", "outer/specify"]);
  expect(bars["inner/implement"]).toBe(1);
  expect(bars["outer/specify"]).toBeCloseTo(0.26 / 0.33);
  expect(barsOf({ ...copyOfRun(), steps: [] })).toEqual({});
});

test("the dearest step is named with its cost and how it came about", () => {
  expect(dearestOf(steps, exampleRun)).toBe("implement, $0.33 in two passes of the loop.");
  // A step of the entry loop, or one pass: the sessions say it.
  expect(dearestOf(steps, exampleRunLimit)).toBe("verify, $5.59 in 2 sessions.");
  expect(dearestOf(steps, { ...copyOfRun(), steps: [] })).toBe("");
});

test("the loop of a step says its task and what its steps cost", () => {
  expect(loopOf(step("build"), exampleRun)).toBe("Task 2 of 3 · $0.38 in the loop so far");
  expect(loopOf(step("build"), exampleRunLimit)).toBe("$9.69 in the loop");
});

test("all runs are summed, and a run at its limit is named", () => {
  expect(sumOf(exampleCosts)).toEqual({ text: "5 runs, 22 agent sessions. One run reached its limit and", waits: "waits for a decision" });
  expect(sumOf({ ...exampleCosts, at_limit: 0 })).toEqual({ text: "5 runs, 22 agent sessions.", waits: "" });
  expect(sumOf({ ...exampleCosts, at_limit: 2 })).toEqual({ text: "5 runs, 22 agent sessions. Two runs reached their limit and", waits: "wait for a decision" });
  expect(sumOf({ cost_usd: 0.5, sessions: 1, at_limit: 0, runs: [exampleCosts.runs[0]] }).text).toBe("1 run, 1 agent session.");
});

test("each run of the list says where it stands and what it spent", () => {
  const [approval, left, done, limit, failed] = exampleCosts.runs;
  expect(standOf(approval)).toBe("Waits for approval");
  expect(standOf(left)).toBe("Failed at review");
  expect(standOf(done)).toBe("Completed");
  expect(standOf(limit)).toBe("Stopped at its limit at verify");
  expect(standOf(failed)).toBe("Failed at review");
  expect(standOf({ ...done, status: "running" })).toBe("Works now");
  expect(standOf({ ...done, status: "stopped", step: "build" })).toBe("Stopped at build");
  expect(standOf({ ...limit, wait: "" })).toBe("Stopped at its limit at verify, and was left");

  expect(againstOf(limit)).toBe("$10.00 of $10.00");
  expect(againstOf({ ...done, limit_usd: 0 })).toBe("$0.56, no limit");
});

test("the form of the budget says where the limits come from", () => {
  expect(fromOf(exampleLimits)).toBe("From runner.yaml of the workspace.");
  expect(fromOf({ ...exampleLimits, from: "package" })).toContain("keeps every other setting");
  expect(fromOf({ ...exampleLimits, from: "none" })).toBe("The workspace has no runner.yaml yet. Saving writes one.");
});

test("a field of the budget is a number, or empty for no limit", () => {
  expect([amountOf("15"), amountOf(" 1.5 "), amountOf(""), amountOf("0")]).toEqual([15, 1.5, 0, 0]);
  expect([amountOf("-1"), amountOf("ten"), amountOf("1e999")]).toEqual([undefined, undefined, undefined]);
  expect([fieldOf(10), fieldOf(1.5), fieldOf(0)]).toEqual(["10", "1.5", ""]);
});
