import { expect, test } from "vitest";
import { exampleFactory } from "../api/examples";
import type { FactoryStep } from "../api/types";
import { layout, onLoop } from "./layout";

function step(loop: string, id: string, children: FactoryStep[] = []): FactoryStep {
  return {
    loop,
    step: id,
    description: "",
    runs_loop: children.length > 0 ? children[0].loop : "",
    per_task: false,
    agent: true,
    max_attempts: 3,
    session: { model: "", budget_usd: 0, timeout_ms: 0, tools: [], protect: [] },
    packages: [],
    checks: [],
    steps: children,
  };
}

// The factory that the artboard draws.
const artboard = [
  step("outer", "specify"),
  step("outer", "plan"),
  step("outer", "scenarios"),
  step("outer", "build", [step("inner", "implement"), step("inner", "verify"), step("inner", "refine")]),
  step("outer", "review"),
  step("outer", "release"),
  step("outer", "observe"),
];

function at(l: ReturnType<typeof layout>, key: string) {
  const box = l.boxes.find((b) => b.key === key);
  if (!box) {
    throw new Error(`no box for ${key}`);
  }
  return [box.x, box.y, box.width, box.height];
}

test("the factory of the artboard gets the positions of the artboard", () => {
  const l = layout(artboard);

  expect([l.width, l.height]).toEqual([960, 356]);
  expect(at(l, "outer/specify")).toEqual([24, 36, 96, 72]);
  expect(at(l, "outer/plan")).toEqual([160, 36, 96, 72]);
  expect(at(l, "outer/build")).toEqual([432, 36, 96, 72]);
  expect(at(l, "outer/observe")).toEqual([840, 36, 96, 72]);
  expect(at(l, "inner/implement")).toEqual([212, 206, 96, 60]);
  expect(at(l, "inner/verify")).toEqual([432, 276, 96, 60]);
  expect(at(l, "inner/refine")).toEqual([652, 206, 96, 60]);
});

test("the lines of the artboard: a join before each step but the first, and the loop below build", () => {
  const l = layout(artboard);

  expect(l.joins).toHaveLength(6);
  expect(l.joins[0]).toEqual({ from: "outer/specify", to: "outer/plan", x1: 124, x2: 156, y: 72 });
  expect(l.loops).toHaveLength(1);
  expect(l.loops[0].parent).toBe("outer/build");
  expect(l.loops[0].name).toBe("inner");
  expect(l.loops[0].stem).toBe("M480 112V166");
  expect(l.loops[0].path).toBe(
    "M480 166H300a40 40 0 0 0-40 40v60a40 40 0 0 0 40 40H660a40 40 0 0 0 40-40v-60a40 40 0 0 0-40-40H480",
  );
  expect(l.loops[0].label).toEqual({ x: 330, y: 178, width: 300 });
});

test("a factory without a loop is one row", () => {
  const l = layout([step("main", "write"), step("main", "check")]);

  expect([l.width, l.height]).toEqual([280, 120]);
  expect(l.loops).toEqual([]);
  expect(l.boxes.map((b) => b.inner)).toEqual([false, false]);
});

test("a small factory with a loop is wide enough for the loop, and its row stands in the middle", () => {
  const l = layout(exampleFactory.steps);

  // The loop is 440 wide, and a step stands half outside it on each side.
  expect(l.width).toBe(584);
  expect(at(l, "outer/specify")[0]).toBe(108);
  expect(at(l, "outer/build")[0]).toBe(244);
  // Two steps on the loop: one on each side of its bottom.
  const [implement, verify] = [at(l, "inner/implement"), at(l, "inner/verify")];
  expect(implement[0]).toBeLessThan(verify[0]);
  expect(implement[1]).toBe(verify[1]);
  for (const box of l.boxes) {
    expect(box.x).toBeGreaterThanOrEqual(0);
    expect(box.x + box.width).toBeLessThanOrEqual(l.width);
    expect(box.y + box.height).toBeLessThanOrEqual(l.height);
  }
});

test("the loop of the first step stays inside the map, and its stem bends to meet it", () => {
  const l = layout([
    step("outer", "build", [step("inner", "a"), step("inner", "b"), step("inner", "c")]),
    step("outer", "review"),
    step("outer", "release"),
    step("outer", "observe"),
    step("outer", "learn"),
    step("outer", "rest"),
  ]);

  expect(at(l, "inner/a")[0]).toBeGreaterThanOrEqual(0);
  expect(l.loops[0].stem).toBe("M72 112V139H112V166");
});

test("two steps that run a loop get their loops one below the other", () => {
  const l = layout([
    step("outer", "build", [step("inner", "a")]),
    step("outer", "harden", [step("second", "b")]),
  ]);

  expect(l.loops.map((x) => x.name)).toEqual(["inner", "second"]);
  expect(at(l, "second/b")[1] - at(l, "inner/a")[1]).toBe(190);
  expect(l.height).toBe(546);
});

test("a point on the loop: the quarters of the way round", () => {
  const round = (p: { x: number; y: number }) => [Math.round(p.x), Math.round(p.y)];

  expect(round(onLoop(260, 166, 440, 140, 40, 0))).toEqual([480, 166]);
  expect(round(onLoop(260, 166, 440, 140, 40, 0.25))).toEqual([260, 236]);
  expect(round(onLoop(260, 166, 440, 140, 40, 0.5))).toEqual([480, 306]);
  expect(round(onLoop(260, 166, 440, 140, 40, 0.75))).toEqual([700, 236]);
  expect(round(onLoop(260, 166, 440, 140, 40, 1))).toEqual([480, 166]);
});

test("room above the row and between the row and its loops moves the steps down", () => {
  const plain = layout(artboard);
  const roomy = layout(artboard, { above: 50, between: 30, inside: 0 });
  const at = (l: ReturnType<typeof layout>, key: string) => l.boxes.find((b) => b.key === key)!;

  expect(at(roomy, "outer/specify").y).toBe(at(plain, "outer/specify").y + 50);
  expect(at(roomy, "inner/implement").y).toBe(at(plain, "inner/implement").y + 80);
  expect(at(roomy, "outer/specify").x).toBe(at(plain, "outer/specify").x);
  expect(roomy.height).toBe(plain.height + 80);

  // A higher loop keeps its top and moves the step at its bottom down.
  const high = layout(artboard, { above: 0, between: 0, inside: 40 });
  expect(at(high, "inner/verify").y).toBe(at(plain, "inner/verify").y + 40);
  expect(high.loops[0].label.y).toBe(plain.loops[0].label.y);
  expect(high.height).toBe(plain.height + 40);
});
