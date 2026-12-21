import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { exampleFactory } from "../api/examples";
import { text } from "../ui/testing";
import type { Mark } from "./FactoryMap";
import { StepLine } from "./StepLine";

afterEach(cleanup);

const marks: Record<string, Mark> = {
  "outer/specify": { state: "passed", label: "passed" },
  "outer/build": { state: "loop", label: "task 2 of 3" },
  "inner/implement": { state: "passed", label: "passed" },
  "inner/verify": { state: "works", label: "works now" },
};

test("the line has every step from the first to the last, with the steps of a loop below the step that runs it", () => {
  render(<StepLine steps={exampleFactory.steps} marks={marks} notes={{ "outer/build": { title: "inner loop", detail: "Task 2 of 3" } }} selected="inner/verify" />);

  const line = screen.getByRole("navigation", { name: "The steps of the factory, from the first to the last" });
  expect(within(line).getAllByRole("button").map((b) => b.getAttribute("aria-label"))).toEqual([
    "specify, passed",
    "build, task 2 of 3",
    "implement, passed",
    "verify, works now",
    "review, to do",
  ]);
  // The steps of the loop are a list inside the row of build.
  const build = within(line).getByRole("button", { name: "build, task 2 of 3" }).closest("li");
  expect(text(build?.querySelector(".line-loop .eyebrow") ?? null)).toBe("inner loop · Task 2 of 3");
  expect(within(build as HTMLElement).getAllByRole("button")).toHaveLength(3);
  expect(within(line).getByRole("button", { name: "verify, works now" }).getAttribute("aria-pressed")).toBe("true");
  expect(build?.className).toBe("line-at s-loop");
});

test("a step of the line is chosen with a click", () => {
  const onSelect = vi.fn();
  render(<StepLine steps={exampleFactory.steps} marks={marks} onSelect={onSelect} />);

  fireEvent.click(screen.getByRole("button", { name: "review, to do" }));

  expect(onSelect).toHaveBeenCalledWith("outer/review");
  // Without a note the loop is named after the factory.
  expect(text(document.querySelector(".line-loop .eyebrow"))).toBe("inner loop");
});
