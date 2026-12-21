import { expect, test } from "vitest";
import { exampleSearch, exampleSearchText } from "../api/examples";
import { actionOf, groupsOf, standsOf } from "./words";

test("what can be done is a sentence with where it leads", () => {
  const [approval, gate, budget, start, pack] = exampleSearch.actions.map(actionOf);
  expect(approval).toMatchObject({ text: "Approve the gate of review: Cancel an order", chip: { text: "Waits for you", tone: "wait" }, hint: "Opens the decision", to: "/inbox/20261219-121100-aaaa" });
  expect(gate.text).toBe("Decide what happens after review failed: Refund a cancelled order");
  expect(budget.text).toBe("Raise the cost limit of a run that stopped: List all orders of a customer");
  expect(start).toMatchObject({ text: "Start a new run", to: "/new" });
  expect(pack).toMatchObject({ text: "Pack a skill onto a block", to: "/design" });
  expect(actionOf({ kind: "stop", run: "r1", title: "Cancel an order", loop: "inner", step: "verify", wait: "" })).toMatchObject({ text: "Stop this run after the current step", to: "/runs/r1/stop" });
});

test("a run says how it stands", () => {
  const stands = exampleSearch.runs.map((r) => standsOf(r).text);
  expect(stands).toEqual(["Awaiting approval", "Failed at review", "Completed", "Cost limit", "Failed at review"]);
  expect(standsOf({ ...exampleSearch.runs[0], wait: "", status: "running" })).toEqual({ text: "Works now", tone: "rest" });
  expect(standsOf({ ...exampleSearch.runs[0], wait: "", status: "stopped" }).text).toBe("Stopped");
});

test("the results stand in groups, and a group without a result is left out", () => {
  const now = groupsOf(exampleSearch);
  expect(now.map((g) => g.title)).toEqual(["Do", "Runs", "Steps of the newest run"]);
  expect(now[1].results[0]).toMatchObject({ text: "Cancel an order", hint: "$0.58", to: "/runs/20261219-121100-aaaa" });
  const review = now[2].results.find((r) => r.text === "review")!;
  expect(review).toMatchObject({ chip: { text: "Waits for a person", tone: "wait" }, hint: "outer loop · 2 checks", to: "/runs/20261219-121100-aaaa" });
  expect(now[2].results.find((r) => r.text === "build")?.hint).toBe("outer loop");

  const text = groupsOf(exampleSearchText);
  expect(text.map((g) => g.title)).toEqual(["Do", "Runs", "Steps of the newest run", "Modules"]);
  expect(text[3].results[0]).toMatchObject({ text: "strict", hint: "The strict rules of the house for a review.", to: "/design/packages/strict" });
  // The steps of a factory without a run lead to the design.
  const none = groupsOf({ q: "", actions: [], runs: [], packages: [], steps: [{ run: "", loop: "outer", step: "specify", state: "todo", checks: 0 }] });
  expect(none).toEqual([{ title: "Steps of the factory", results: [{ key: "step outer/specify", text: "specify", chip: undefined, hint: "outer loop", to: "/design" }] }]);
});
