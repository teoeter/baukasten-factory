import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { copyOf, exampleFindings, exampleWaiting } from "../api/examples";
import { text } from "../ui/testing";
import { FindingsSheet } from "./FindingsSheet";

afterEach(cleanup);

const wait = exampleWaiting.waiting[1];

function found(): string[] {
  return [...document.querySelectorAll(".found")].map((f) => text(f.querySelector("span > span")));
}

test("the sheet shows the score of the failing judge and the cost of each attempt", () => {
  render(<FindingsSheet wait={wait} findings={exampleFindings} onClose={vi.fn()} />);

  const dialog = screen.getByRole("dialog", { name: "The findings of review" });
  expect(screen.getByRole("heading", { level: 2, name: "Why review failed three times" })).toBeDefined();
  expect(text(dialog)).toContain("review · Refund a cancelled order");
  expect(screen.getByRole("img", { name: "The score of wording was 0.48, 0.55, 0.52 in 3 attempts. It needs 0.80." })).toBeDefined();
  expect(text(dialog)).toContain("Attempt 1 8 findings $0.21");
  expect(text(dialog)).toContain("Attempt 2 6 findings $0.19");
  expect(text(dialog)).toContain("Attempt 3 8 findings $0.22");
  expect(text(dialog)).toContain("The score does not rise. Five findings came back in every attempt. New attempts cost money and may end the same way.");
  expect(text(dialog)).toContain("Spent at review $0.62 in 3 sessions");
  expect(text(dialog)).toContain("Blocking yes, below 0.80");
});

test("each finding of the last attempt names its place and the attempts it came up in", () => {
  render(<FindingsSheet wait={wait} findings={exampleFindings} onClose={vi.fn()} />);

  expect(found()).toHaveLength(8);
  expect(found()[0]).toBe("“checks that the order is acceptable” is vague.");
  expect(text(document.querySelector(".found"))).toContain("specs/b.md, line 5 · precise wording · demo/wording");
  expect(screen.getAllByRole("img", { name: "Came up in attempt 1, 2, 3" })).toHaveLength(5);
  expect(screen.getByRole("img", { name: "Came up in attempt 2, 3" })).toBeDefined();
  expect(screen.getByRole("img", { name: "Came up in attempt 1, 3" })).toBeDefined();
  expect(screen.getByRole("img", { name: "Came up in attempt 3" })).toBeDefined();
});

test("the findings can be narrowed to those that came back every time, and to the new ones", () => {
  render(<FindingsSheet wait={wait} findings={exampleFindings} onClose={vi.fn()} />);

  expect(screen.getByRole("button", { name: "All 8" }).getAttribute("aria-pressed")).toBe("true");
  fireEvent.click(screen.getByRole("button", { name: "Came back every time 5" }));

  expect(found()).toHaveLength(5);
  expect(found().every((_, i) => exampleFindings.findings[i].attempts.length === 3)).toBe(true);
  expect(found()).not.toContain("“should” is used for a rule that must hold.");

  fireEvent.click(screen.getByRole("button", { name: "New in attempt 3 · 1" }));
  expect(found()).toEqual(["“should” is used for a rule that must hold."]);

  fireEvent.click(screen.getByRole("button", { name: "All 8" }));
  expect(found()).toHaveLength(8);
});

test("the sheet leads back to the choice of what to do", () => {
  render(<FindingsSheet wait={wait} findings={exampleFindings} onClose={vi.fn()} />);

  expect(screen.getByRole("link", { name: "Choose what to do" }).getAttribute("href")).toBe(`/inbox/${wait.id}`);
  expect(text(screen.getByRole("dialog"))).toContain("Repair the files yourself, give the agent of review new attempts with these findings, or leave the run failed.");
});

test("a gate that failed without a judge lists its attempts as rows", () => {
  const findings = copyOf(exampleFindings);
  findings.judge = null;
  render(<FindingsSheet wait={{ ...wait, agent: false }} findings={findings} onClose={vi.fn()} />);

  const dialog = screen.getByRole("dialog");
  expect(screen.queryByRole("img", { name: /The score of/ })).toBeNull();
  expect(text(dialog)).toContain("Attempt 1 8 findings · $0.21");
  expect(text(dialog)).toContain("The gate failed three times.");
  expect(text(dialog)).toContain("No agent works at review. Repair the files yourself, or leave the run failed.");
});
