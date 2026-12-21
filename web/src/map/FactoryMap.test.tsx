import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { exampleFactory } from "../api/examples";
import { FactoryMap, type Mark } from "./FactoryMap";

afterEach(cleanup);

const marks: Record<string, Mark> = {
  "outer/specify": { state: "passed", label: "passed" },
  "inner/implement": { state: "passed", label: "passed" },
  "inner/verify": { state: "works", label: "works now" },
  "outer/build": { state: "loop", label: "task 2 of 3" },
  "outer/review": { state: "todo", label: "to do" },
};

test("each step is a button with its name and its words, in the class of its state", () => {
  render(<FactoryMap steps={exampleFactory.steps} marks={marks} />);

  expect(screen.getAllByRole("button")).toHaveLength(5);
  expect(screen.getByRole("button", { name: /specify, passed/ }).className).toContain("s-p");
  expect(screen.getByRole("button", { name: /verify, works now/ }).className).toContain("s-r");
  expect(screen.getByRole("button", { name: /build, task 2 of 3/ }).className).toContain("s-r");
  expect(screen.getByRole("button", { name: /review, to do/ }).className).toContain("s-o");
  // A step on the loop is lower than a step of the row.
  expect(screen.getByRole("button", { name: /verify/ }).className).toContain("st-in");
});

test("a step without a mark is to do", () => {
  render(<FactoryMap steps={exampleFactory.steps} marks={{}} />);

  expect(screen.getByRole("button", { name: /specify, to do/ }).className).toContain("s-o");
});

test("the selected step is pressed, and a click on another step tells the view", () => {
  const onSelect = vi.fn();
  render(<FactoryMap steps={exampleFactory.steps} marks={marks} selected="inner/verify" onSelect={onSelect} />);

  expect(screen.getByRole("button", { name: /verify/ }).getAttribute("aria-pressed")).toBe("true");
  expect(screen.getByRole("button", { name: /specify/ }).getAttribute("aria-pressed")).toBe("false");

  fireEvent.click(screen.getByRole("button", { name: /review/ }));

  expect(onSelect).toHaveBeenCalledWith("outer/review");
});

test("the graph says the state of each step to a screen reader", () => {
  render(<FactoryMap steps={exampleFactory.steps} marks={marks} />);

  expect(screen.getByRole("img").getAttribute("aria-label")).toBe(
    "The steps of the factory as a graph: specify passed, implement passed, verify works now, build task 2 of 3, review to do.",
  );
});

test("the gate of a step that passed is open, and the gate of a step that did not is closed", () => {
  const { container } = render(<FactoryMap steps={exampleFactory.steps} marks={marks} />);

  const gate = (step: string) => container.querySelector(`[data-gate="${step}"]`);
  expect(gate("outer/specify")?.getAttribute("data-open")).toBe("true");
  // Two short bars: the gate stands open.
  expect(gate("outer/specify")?.querySelectorAll("rect")).toHaveLength(2);
  // The change moves on to the step that works.
  expect(gate("outer/specify")?.querySelector("path.fl")).not.toBeNull();
  expect(gate("outer/build")?.getAttribute("data-open")).toBe("false");
  expect(gate("outer/build")?.querySelectorAll("rect")).toHaveLength(1);
});

test("the gate of a step that failed is closed in the color of a failure", () => {
  const { container } = render(
    <FactoryMap steps={exampleFactory.steps} marks={{ ...marks, "outer/build": { state: "failed", label: "failed" } }} />,
  );

  expect(container.querySelector('[data-gate="outer/build"] rect')?.getAttribute("fill")).toBe("var(--bad)");
  // The loop that the step runs did not get through either.
  expect(container.querySelector('[data-loop="outer/build"] path')?.getAttribute("stroke")).toBe("var(--bad)");
});

test("the change does not get past a step that failed: the line into it has the color of a failure", () => {
  const stuck = { ...marks, "outer/specify": { state: "passed" as const, label: "passed" }, "outer/build": { state: "failed" as const, label: "failed" } };
  const { container } = render(<FactoryMap steps={exampleFactory.steps} marks={stuck} />);

  const paths = [...container.querySelectorAll('[data-gate="outer/specify"] path')].map((p) => p.getAttribute("stroke"));
  expect(paths).toEqual(["var(--line2)", "var(--bad)"]);
});

test("a step whose gate asks a person carries a person, and the change waits before it", () => {
  const waiting = {
    ...marks,
    "outer/specify": { state: "passed" as const, label: "passed" },
    "outer/build": { state: "awaiting-approval" as const, label: "your turn" },
  };
  const { container } = render(<FactoryMap steps={exampleFactory.steps} marks={waiting} />);

  // The change stands before the step: its line moves in the color of a wait.
  expect(container.querySelector('[data-gate="outer/specify"] path.fl')?.getAttribute("stroke")).toBe("var(--warn)");
  // The gate of the step is shut and calls for a person.
  const gate = container.querySelector('[data-gate="outer/build"]');
  expect(gate?.getAttribute("data-open")).toBe("false");
  expect(gate?.querySelector("rect")?.getAttribute("fill")).toBe("var(--warn)");
  expect(gate?.querySelector("circle.pu")).not.toBeNull();
  expect(screen.getByRole("button", { name: "build, your turn" }).querySelector(".bd svg circle")).not.toBeNull();
});

test("the loop of a step that runs it moves, and carries what the view writes into it", () => {
  const { container } = render(
    <FactoryMap
      steps={exampleFactory.steps}
      marks={marks}
      notes={{ "outer/build": { title: "inner loop", detail: "Task 2 of 3 · Refuse to cancel a dispatched order" } }}
    />,
  );

  expect(container.querySelector('[data-loop="outer/build"] path.cm')).not.toBeNull();
  expect(screen.getByText("INNER LOOP")).toBeDefined();
  expect(screen.getByText("Task 2 of 3 · Refuse to cancel a dispatched order")).toBeDefined();
});

test("the loop of a step that does not run it stands still and has its own name", () => {
  const { container } = render(<FactoryMap steps={exampleFactory.steps} marks={{}} />);

  expect(container.querySelector("path.cm")).toBeNull();
  expect(container.querySelector("path.fl")).toBeNull();
  expect(screen.getByText("INNER LOOP")).toBeDefined();
});

test("a view can put a bar under a step, as wide as the share it gives", () => {
  const { container } = render(<FactoryMap steps={exampleFactory.steps} marks={marks} bars={{ "outer/specify": 0.59, "inner/implement": 1, "inner/verify": 1.4 }} />);

  const width = (step: string) => (container.querySelector(`[data-bar="${step}"] > div`) as HTMLElement | null)?.style.width;
  expect(width("outer/specify")).toBe("59%");
  expect(width("inner/implement")).toBe("100%");
  // A share is at most the whole.
  expect(width("inner/verify")).toBe("100%");
  // A step that the view gives no share has no bar.
  expect(container.querySelector('[data-bar="outer/review"]')).toBeNull();
  expect(container.querySelectorAll("[data-bar]")).toHaveLength(3);
});

test("the packages of a step stand above it as bricks, and a click on one tells the view", () => {
  const onBrick = vi.fn();
  const bricks = { "outer/review": [{ name: "demo" }, { name: "strict" }], "inner/verify": [{ name: "demo" }] };
  const { container } = render(<FactoryMap steps={exampleFactory.steps} marks={{ "outer/review": { state: "todo", label: "2 checks", plain: true } }} bricks={bricks} onBrick={onBrick} />);

  const above = container.querySelector('[data-bricks="outer/review"]') as HTMLElement;
  expect(Array.from(above.children).map((b) => b.textContent)).toEqual(["demo", "strict"]);
  expect(container.querySelector('[data-bricks="outer/specify"]')).toBeNull();
  // The bricks end above their step: the map makes room for them.
  const step = screen.getByRole("button", { name: "review, 2 checks" });
  expect(parseInt(above.style.top, 10) + 2 * 21).toBeLessThan(parseInt(step.style.top, 10));
  expect(parseInt(above.style.top, 10)).toBeGreaterThanOrEqual(0);
  // A step of the design shows no state of a run.
  expect(step.className).toContain("s-d");

  fireEvent.click(screen.getByRole("button", { name: "strict on review" }));
  expect(onBrick).toHaveBeenCalledWith("strict");
});

test("without a listener a brick is text, marked or dimmed as the view says", () => {
  const bricks = { "outer/review": [{ name: "demo", tone: "on" as const }, { name: "strict", tone: "dim" as const }] };
  const { container } = render(<FactoryMap steps={exampleFactory.steps} marks={{}} bricks={bricks} />);

  expect(screen.queryByRole("button", { name: /demo on review/ })).toBeNull();
  const [demo, strict] = Array.from(container.querySelectorAll('[data-bricks="outer/review"] > span'));
  expect(demo.className).toContain("brick-on");
  expect(strict.className).toContain("brick-dim");
});
