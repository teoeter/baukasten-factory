import { expect, test } from "vitest";
import { copyOfFactory, copyOfRun, exampleConsolePrompted, exampleFactory, exampleRun, runAtWork } from "../api/examples";
import type { FactoryStep, RunEvent } from "../api/types";
import { attemptsOf, colourOf, eventOf, labelOf, lineOf, nowOf, passesOf, resultOf, stateOf, statusOf, tabsOf, whatOf } from "./words";
import { walk } from "../api/types";

const [specify, build, review] = exampleFactory.steps;
const [implement, verify] = build.steps;
const at = (step: string) => exampleRun.steps.find((s) => s.step === step);

function withApproval(step: FactoryStep): FactoryStep {
  return { ...step, agent: false, checks: [{ package: "sign-off", check: "release-sign-off", type: "approval", on_fail: "block" }] };
}

test("the words on a step of the map", () => {
  expect(labelOf("passed", specify, exampleRun)).toBe("passed");
  expect(labelOf("works", verify, exampleRun)).toBe("works now");
  expect(labelOf("loop", build, exampleRun)).toBe("task 2 of 3");
  expect(labelOf("loop", build, { ...exampleRun, task: null })).toBe("runs its loop");
  expect(labelOf("todo", review, exampleRun)).toBe("to do");
  expect(labelOf("todo", withApproval(review), exampleRun)).toBe("a person");
  expect(labelOf("failed", review, exampleRun)).toBe("failed");
  expect(labelOf("awaiting-approval", review, exampleRun)).toBe("waits for you");
  expect(labelOf("skipped", review, exampleRun)).toBe("skipped");
});

test("the chip of a step", () => {
  expect(stateOf("passed", specify)).toEqual({ text: "Passed", tone: "ok" });
  expect(stateOf("works", verify)).toEqual({ text: "Works now", tone: "rest" });
  expect(stateOf("loop", build)).toEqual({ text: "Runs its loop", tone: "rest" });
  expect(stateOf("failed", review)).toEqual({ text: "Failed", tone: "bad" });
  expect(stateOf("todo", review)).toEqual({ text: "To do", tone: "rest" });
  expect(stateOf("todo", withApproval(review))).toEqual({ text: "Will wait for a person", tone: "wait" });
  expect(stateOf("awaiting-approval", review)).toEqual({ text: "Waits for a person", tone: "wait" });
});

test("the chip of a run", () => {
  expect(statusOf(exampleRun)).toEqual({ text: "Works now", tone: "rest" });
  expect(statusOf({ ...exampleRun, status: "completed" }).tone).toBe("ok");
  expect(statusOf({ ...exampleRun, status: "failed" }).tone).toBe("bad");
  expect(statusOf({ ...exampleRun, status: "awaiting-approval" }).tone).toBe("wait");
  expect(statusOf({ ...exampleRun, status: "stopped" }).text).toBe("Stopped");
});

test("what a step is for, when the factory does not say", () => {
  expect(whatOf({ ...specify, description: "Write the use cases." })).toBe("Write the use cases.");
  expect(whatOf(specify)).toBe("An agent does the work of this step. No check is attached to its gate.");
  expect(whatOf(build)).toBe("This step runs the inner loop, then its own gate.");
  expect(whatOf({ ...build, per_task: true })).toBe(
    "This step runs the inner loop once for each task, then checks the whole change.",
  );
  expect(whatOf(verify)).toBe("An agent does the work of this step. 1 check decides at its gate.");
  expect(whatOf(review)).toBe("No package gives guidance to this step, so no agent starts here.");
  expect(whatOf(withApproval(review))).toBe("The gate asks a person to approve the change.");
  expect(whatOf({ ...review, packages: [], checks: [], agent: false })).toBe("No package extends this step yet.");
});

test("the attempts of a step", () => {
  expect(attemptsOf(specify, at("specify"))).toBe("2 of 3");
  expect(attemptsOf(specify, undefined)).toBe("0 of 3");
  expect(attemptsOf(build, at("build"))).toBe("No agent");
});

test("the passes of the loop of a step", () => {
  expect(passesOf(specify, at("specify"), undefined)).toBe("Not in a loop");
  expect(passesOf(implement, at("implement"), build)).toBe("2");
  expect(passesOf(implement, at("implement"), { ...build, per_task: true })).toBe("2, one for each task");
  expect(passesOf(implement, undefined, build)).toBe("None yet");
  expect(passesOf(build, at("build"), undefined)).toBe("2 so far");
  expect(passesOf(build, { ...at("build")!, state: "passed" }, undefined)).toBe("2");
  expect(passesOf(build, undefined, undefined)).toBe("None yet");
});

test("what happens now", () => {
  const steps = walk(exampleFactory.steps);
  expect(nowOf(exampleRun, steps)).toBe("The agent of verify works.");

  // A step without an agent that is at work: its gate runs.
  const noAgent = copyOfFactory();
  noAgent.steps[1].steps[1].agent = false;
  expect(nowOf(exampleRun, walk(noAgent.steps))).toBe("The gate of verify runs.");

  expect(nowOf({ ...exampleRun, status: "completed" }, steps)).toBe("Every step passed its gate.");
  expect(
    nowOf({ ...exampleRun, status: "failed", message: "step outer/review did not pass its gate in 3 attempt(s)" }, steps),
  ).toBe("Step outer/review did not pass its gate in 3 attempt(s).");
  expect(nowOf({ ...exampleRun, status: "stopped", message: "" }, steps)).toBe("The run was stopped.");

  const waiting = copyOfRun();
  waiting.status = "awaiting-approval";
  waiting.steps[4].state = "awaiting-approval";
  expect(nowOf(waiting, steps)).toBe("The gate of review waits for a person.");
});

test("an event as a sentence", () => {
  const event = (over: Partial<RunEvent>): RunEvent => ({
    at: "2026-12-19T12:33:00Z", kind: "gate", loop: "inner", step: "verify", attempt: 1, max_attempts: 3, status: "", detail: "", ...over,
  });

  expect(eventOf(event({ status: "pass" }))).toBe("The gate of verify passed");
  expect(eventOf(event({ status: "fail" }))).toBe("The gate of verify failed, attempt 1 of 3");
  expect(eventOf(event({ status: "fail", max_attempts: 0 }))).toBe("The gate of verify failed");
  expect(eventOf(event({ status: "pending", step: "release" }))).toBe("The gate of release waits for a person");
  expect(eventOf(event({ kind: "refused", step: "implement", detail: "Bash(go install *)" }))).toBe(
    "A tool call was refused at implement: Bash(go install *)",
  );
  expect(eventOf(event({ kind: "agent-failed", detail: "the session timed out" }))).toBe(
    "The session of verify failed: the session timed out",
  );
  expect(eventOf(event({ kind: "action-failed", detail: "go-tdd/gofmt-fix" }))).toBe(
    "An action failed at verify: go-tdd/gofmt-fix",
  );
  expect(eventOf(event({ kind: "left", detail: "ana" }))).toBe("ana left the run as it is");
  expect(eventOf(event({ kind: "left" }))).toBe("The run was left as it is");
});

test("the result of a check", () => {
  expect(resultOf("pass", "passed")).toEqual({ text: "pass", tone: "pass" });
  expect(resultOf("fail", "failed")).toEqual({ text: "fail", tone: "fail" });
  expect(resultOf("", "works")).toEqual({ text: "next", tone: "wait" });
  expect(resultOf("", "todo")).toEqual({ text: "to do", tone: "wait" });
  expect(resultOf("skipped", "passed")).toEqual({ text: "skipped", tone: "wait" });
});

test("a prompt of a person and the answer of the agent as lines of the console", () => {
  const [call, , , prompt, answer] = exampleConsolePrompted.lines.map(lineOf);

  expect(call).toMatchObject({ kind: "Read", group: "files" });
  expect(prompt).toMatchObject({ key: "call-4", kind: "ana", by: "ana", text: "Explain what you did so far", output: "Explain what you did so far", group: "said" });
  expect(answer).toMatchObject({ kind: "Agent", group: "said", text: "So far I read the tests of task T2 and ran vet. I changed no file in this session." });
  expect(answer.output).toBe("So far I read the tests of task T2 and ran vet.\nI changed no file in this session.");
  expect(colourOf("Agent")).toBe("#ffffff");

  const late = lineOf({ ...exampleConsolePrompted.lines[3], by: "", failed: true });
  expect(late).toMatchObject({ kind: "A person", text: "Explain what you did so far  (the session ended before it took this prompt)" });
});

const cancel = runAtWork("20261219-123000-a1b2", "Cancel an order", "2026-12-19T12:30:00Z");
const refund = runAtWork("20261219-124100-b2c3", "Refund an order", "2026-12-19T12:41:00Z", 1);

test("a tab names its run and counts its steps, in the order in which the runs started", () => {
  expect(tabsOf([refund, cancel], "UTC")).toEqual([
    { id: cancel.id, name: "Cancel an order", started: "", passed: "2 of 5", label: "Cancel an order, 2 of 5 steps passed", to: "/runs/20261219-123000-a1b2" },
    { id: refund.id, name: "Refund an order", started: "", passed: "1 of 5", label: "Refund an order, 1 of 5 steps passed", to: "/runs/20261219-124100-b2c3" },
  ]);
});

test("two runs with the same name show when each started", () => {
  const again = runAtWork("20261219-123500-e5f6", "Cancel an order", "2026-12-19T12:35:00Z", 1);

  const tabs = tabsOf([again, cancel, refund], "UTC");

  expect(tabs.map((t) => [t.name, t.started, t.label])).toEqual([
    ["Cancel an order", "12:30", "Cancel an order, started at 12:30, 2 of 5 steps passed"],
    ["Cancel an order", "12:35", "Cancel an order, started at 12:35, 1 of 5 steps passed"],
    ["Refund an order", "", "Refund an order, 1 of 5 steps passed"],
  ]);
});

test("a run without a name is named by its id", () => {
  const bare = runAtWork("20261219-125000-c3d4", "", "2026-12-19T12:50:00Z");

  expect(tabsOf([bare], "UTC")[0]).toMatchObject({ name: "20261219-125000-c3d4", label: "20261219-125000-c3d4, 2 of 5 steps passed" });
});

test("a long name is cut on the tab and whole in the label", () => {
  const long = runAtWork("20261219-125000-c3d4", "Let a customer cancel an order that was not dispatched yet", "2026-12-19T12:50:00Z");

  const [tab] = tabsOf([long], "UTC");

  expect(tab.name).toBe("Let a customer cancel an order that was…");
  expect(tab.label).toBe("Let a customer cancel an order that was not dispatched yet, 2 of 5 steps passed");
});
