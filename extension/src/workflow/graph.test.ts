import { expect, test } from "vitest";
import passedRun from "../../../core/runner/testdata/lines.log?raw";
import { fromGitLab } from "./gitlab";
import { graph } from "./graph";

const base = "https://gitlab.example.com/shop/orders/-";
const working = fromGitLab({
  title: "SHOP-12: Customers can cancel an order",
  startedAt: "2026-12-19T10:15:00Z",
  pipeline: { id: 41, status: "running", web_url: `${base}/pipelines/41` },
  jobs: [{ id: 1, name: "factory-produce", status: "running", web_url: `${base}/jobs/1` }],
  log: passedRun.split("\n").slice(0, 9).join("\n") + "\nstep inner/verify: agent started, attempt 2 of 3\n",
  branch: null,
  mergeRequest: null,
});

test("the graph has one node for each phase and for each step", () => {
  const svg = graph(working, 384);

  expect([...svg.querySelectorAll(".phase")].map((g) => g.getAttribute("data-phase"))).toEqual(["produce", "gates", "merge-request"]);
  expect([...svg.querySelectorAll(".step .chip-name")].map((t) => t.firstChild?.textContent)).toEqual(["specify", "implement", "verify"]);
  expect(svg.querySelectorAll(".loop")).toHaveLength(1);
  expect(svg.querySelector(".loop-name")?.textContent).toBe("inner · task 1 of 2");
});

test("every state has a class, an icon and a text", () => {
  const svg = graph(working, 384);

  const titles = [...svg.querySelectorAll("title")].map((t) => t.textContent);
  expect(titles).toEqual([
    "Produce: at work",
    "Gates: waiting",
    "Merge request: waiting",
    "specify: passed",
    "inner: at work, task 1 of 2",
    "implement: passed",
    "verify: at work, attempt 2 of 3",
  ]);
  expect(svg.querySelector('[data-phase="produce"]')?.classList.contains("s-working")).toBe(true);
  expect(svg.querySelector('[data-phase="produce"] .phase-state')?.textContent).toBe("at work");
  expect(svg.querySelectorAll(".phase .icon")).toHaveLength(3);
  expect(svg.getAttribute("aria-label")).toBe("Produce at work, Gates waiting, Merge request waiting");
});

test("a phase with a page links to it, in a new tab", () => {
  const svg = graph(working, 384);

  const links = [...svg.querySelectorAll("a")];
  expect(links.map((a) => a.getAttribute("href"))).toEqual([`${base}/jobs/1`]);
  expect(links[0].getAttribute("rel")).toBe("noopener noreferrer");
});

test("the graph is as wide as asked, and as high as its rows need", () => {
  const narrow = graph(working, 384).getAttribute("viewBox")!.split(" ").map(Number);
  const wide = graph(working, 760).getAttribute("viewBox")!.split(" ").map(Number);

  expect(narrow[2]).toBe(384);
  expect(wide[2]).toBe(760);
  expect(narrow[3]).toBeGreaterThanOrEqual(wide[3]);
});

test("a run without steps yet shows the phases only", () => {
  const svg = graph({ ...working, phases: working.phases.map((p) => ({ ...p, nodes: [] })) }, 384);

  expect(svg.querySelectorAll(".phase")).toHaveLength(3);
  expect(svg.querySelector(".lane")).toBeNull();
});

test("the phases never reach beyond the width of the graph", () => {
  for (const width of [240, 408, 820]) {
    const boxes = [...graph(working, width).querySelectorAll(".phase-box")];
    const last = boxes.at(-1)!;
    expect(Number(last.getAttribute("x")) + Number(last.getAttribute("width"))).toBeLessThanOrEqual(width + 0.001);
  }
});

test("an address that is no http address is not a link", () => {
  const svg = graph({ ...working, phases: working.phases.map((p) => ({ ...p, url: "javascript:alert(1)" })) }, 408);

  expect(svg.querySelectorAll("a")).toHaveLength(0);
});
