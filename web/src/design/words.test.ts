import { expect, test } from "vitest";
import { copyOf, exampleFactory, examplePackage, examplePackages } from "../api/examples";
import { walk } from "../api/types";
import { bricksOf, commitOf, countsOf, detailOf, kindOf, labelOf, marketOf, notesOf, removalOf, rowsOf, shapeOf, sitsOn, worstOf } from "./words";

const at = (name: string) => walk(exampleFactory.steps).find((s) => s.step === name)!;
const [specify, build, review] = [at("specify"), at("build"), at("review")];

test("a block says the checks of its gate", () => {
  expect(labelOf(review)).toBe("1 check");
  expect(labelOf(build)).toBe("no check");
  expect(labelOf({ ...review, checks: [review.checks[0], review.checks[0]] })).toBe("2 checks");
  // A gate with only an approval asks a person.
  expect(labelOf({ ...review, checks: [{ ...review.checks[0], type: "approval" }] })).toBe("a person");
});

test("the modules stand above each block, and with a focus one is marked and the others dimmed", () => {
  expect(bricksOf(exampleFactory.steps)["outer/specify"]).toEqual([{ name: "demo", tone: undefined }]);
  expect(bricksOf(exampleFactory.steps)["outer/build"]).toEqual([]);
  expect(bricksOf(exampleFactory.steps, "demo")["outer/specify"]).toEqual([{ name: "demo", tone: "on" }]);
  expect(bricksOf(exampleFactory.steps, "strict")["outer/specify"]).toEqual([{ name: "demo", tone: "dim" }]);
});

test("the factory is counted in loops and steps, and a block lists its bricks", () => {
  expect(shapeOf(exampleFactory)).toBe("2 loops · 5 steps");
  expect(rowsOf(specify)).toEqual([
    { id: "house-style", type: "instruction", module: "demo" },
    { id: "writer", type: "skill", module: "demo" },
  ]);
});

test("a module is counted by the types of its bricks, with the blocks it sits on", () => {
  const demo = examplePackages.packages[0];
  expect(countsOf(demo.components)).toBe("1 skill · 1 instruction · 1 validator · 1 judge · 1 approval");
  expect(sitsOn(demo.steps)).toBe("Sits on specify, implement, verify, review");
  expect(sitsOn([])).toBe("Sits on no block of this factory");
  expect(kindOf(demo.components.find((c) => c.id === "wording")!)).toBe("judge, needs 0.80");
  expect(kindOf(demo.components.find((c) => c.id === "writer")!)).toBe("skill");
});

test("the runs name the check that failed most often, its mean score and the finding that came back", () => {
  const worst = worstOf(examplePackage.checks)!;
  // sign failed 1 of 1, wording 3 of 4, format 2 of 6.
  expect(worst.check).toBe("sign");
  const wording = examplePackage.checks.find((c) => c.check === "wording")!;
  expect(detailOf(examplePackage, wording)).toBe("Mean score 0.63, needs 0.80. Its finding “precise wording” came back 22 times.");
  expect(worstOf([{ ...wording, failed: 0 }])).toBeUndefined();
  const twice = copyOf(examplePackage);
  twice.findings = [{ check: "format", key: "missing-section", count: 2 }];
  expect(detailOf(twice, twice.checks.find((c) => c.check === "format")!)).toBe("Its finding “missing-section” came back twice.");
});

test("removing a module says what requires it", () => {
  const [demo, strict] = examplePackages.packages;
  expect(removalOf(demo)).toBe("Strict requires this module. Removing it makes the factory not valid until strict goes too.");
  expect(removalOf(strict)).toBe("");
  expect(removalOf({ ...strict, required_at: [{ loop: "outer", step: "review" }] })).toBe("The block review requires this module. Removing it makes the factory not valid.");
  expect(removalOf({ ...strict, factory: true })).toContain("ships the factory definition");
});

test("a loop says when it runs once for each task, and a marketplace is named by a short address or by its name", () => {
  expect(notesOf(exampleFactory.steps)).toEqual({ "outer/build": { title: "inner loop", detail: exampleFactory.steps[1].per_task ? "Once for each task of the plan" : undefined } });
  expect(notesOf([{ ...build, per_task: true }])["outer/build"].detail).toBe("Once for each task of the plan");
  expect(marketOf({ name: "baukasten", source: "teoeter/baukasten" })).toBe("teoeter/baukasten");
  expect(marketOf({ name: "baukasten", source: "gitlab.example.com/team/baukasten" })).toBe("gitlab.example.com/team/baukasten");
  expect(marketOf({ name: "baukasten", source: "https://github.com/teoeter/baukasten" })).toBe("baukasten");
  expect(marketOf({ name: "mkt", source: "/srv/marketplaces/mkt" })).toBe("mkt");
});

test("a change says its commit, or that none was made", () => {
  expect(commitOf({ commit: "0123456789abcdef" })).toBe("Commit 0123456 holds the change alone.");
  expect(commitOf({ commit: "" })).toBe("No commit was made.");
});
