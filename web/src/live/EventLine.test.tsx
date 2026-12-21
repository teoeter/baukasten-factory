import { cleanup, render, screen, within } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";
import { exampleRun } from "../api/examples";
import { EventLine } from "./EventLine";

afterEach(cleanup);

test("the four newest events, each with its time and one sentence", () => {
  render(<EventLine events={exampleRun.events} timeZone="UTC" />);

  const items = within(screen.getByRole("list", { name: "What happened last" })).getAllByRole("listitem");
  expect(items.map((li) => li.textContent)).toEqual([
    "12:35The gate of implement passed",
    "12:35A tool call was refused at implement: Bash(go install *)",
    "12:34The gate of verify passed",
    "12:33The gate of implement passed",
  ]);
});

test("a run in which nothing happened yet has no line", () => {
  const { container } = render(<EventLine events={[]} />);

  expect(container.innerHTML).toBe("");
});
