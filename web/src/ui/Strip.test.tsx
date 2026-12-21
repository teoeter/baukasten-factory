import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";
import { Strip } from "./Strip";

afterEach(cleanup);

test("the strip shows one block for each step in the class of its state, and says where the run stands", () => {
  render(<Strip states={["passed", "works", "awaiting-approval", "failed", "todo"]} label="Two of five steps passed." />);

  const strip = screen.getByRole("img", { name: "Two of five steps passed." });
  expect(Array.from(strip.children).map((b) => b.className)).toEqual(["s-p", "s-r", "s-w", "s-f", "s-o"]);
});

test("a step of a loop that another step runs is a lower block, when the factory still has the steps of the run", () => {
  const { rerender } = render(<Strip states={["passed", "passed", "todo"]} label="x" inner={[false, true, false]} />);
  expect(Array.from(screen.getByRole("img").children).map((b) => b.className)).toEqual(["s-p", "s-p s-in", "s-o"]);

  rerender(<Strip states={["passed", "passed", "todo"]} label="x" inner={[false, true]} />);
  expect(Array.from(screen.getByRole("img").children).map((b) => b.className)).toEqual(["s-p", "s-p", "s-o"]);
});
