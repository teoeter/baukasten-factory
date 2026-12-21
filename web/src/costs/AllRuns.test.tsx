import { cleanup, render, screen, within } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";
import { exampleCosts } from "../api/examples";
import { text } from "../ui/testing";
import { AllRuns } from "./AllRuns";

afterEach(cleanup);

const limit = exampleCosts.runs[3];

test("the list says what all runs spent, and each run against its limit", () => {
  render(<AllRuns costs={exampleCosts} shown={exampleCosts.runs[0].id} />);

  expect(screen.getByRole("heading", { level: 2, name: "$12.79 spent" })).toBeDefined();
  const rows = within(screen.getByRole("list", { name: "Each run against its cost limit" })).getAllByRole("listitem");
  expect(rows).toHaveLength(5);
  expect(text(rows[0])).toContain("Cancel an order $0.58 of $10.00");
  expect(text(rows[0])).toContain("Waits for approval");
  expect(text(rows[2])).toContain("Rename a customer $0.56 of $10.00 Completed");
  expect(text(rows[4])).toContain("Refund a cancelled order $1.06 of $10.00 Failed at review");
  // The run on the map is marked, and each run leads to its costs.
  expect(rows[0].getAttribute("aria-current")).toBe("true");
  expect(rows[1].getAttribute("aria-current")).toBeNull();
  expect(within(rows[2]).getByRole("link", { name: "Rename a customer" }).getAttribute("href")).toBe("/costs/20261218-160000-dddd");
});

test("a run that stopped at its limit is marked and leads to its decision", () => {
  render(<AllRuns costs={exampleCosts} shown="" />);

  expect(text(screen.getByText(/5 runs, 22 agent sessions/))).toBe("5 runs, 22 agent sessions. One run reached its limit and waits for a decision.");
  expect(screen.getByRole("link", { name: "waits for a decision" }).getAttribute("href")).toBe(`/inbox/${limit.id}`);

  const row = within(screen.getByRole("list")).getAllByRole("listitem")[3];
  expect(text(row)).toContain("List all orders of a customer $10.00 of $10.00 Stopped at its limit at verify");
  expect(within(row).getByRole("link", { name: "Stopped at its limit at verify" }).getAttribute("href")).toBe(`/inbox/${limit.id}`);
  // Its bar is full, in the color of a failure.
  const bar = row.querySelector(".spent-bar > div") as HTMLElement;
  expect(bar.className).toBe("full");
  expect(bar.style.width).toBe("100%");
  // A run that completed leads nowhere but to its costs.
  expect(within(within(screen.getByRole("list")).getAllByRole("listitem")[2]).getAllByRole("link")).toHaveLength(1);
});

test("a run without a limit shows its cost alone, and a workspace without runs says so", () => {
  const free = { ...exampleCosts, at_limit: 0, runs: [{ ...exampleCosts.runs[2], limit_usd: 0 }] };
  const { rerender } = render(<AllRuns costs={free} shown="" />);

  const row = screen.getByRole("listitem");
  expect(text(row)).toContain("Rename a customer $0.56, no limit Completed");
  expect((row.querySelector(".spent-bar > div") as HTMLElement).style.width).toBe("0%");

  rerender(<AllRuns costs={{ cost_usd: 0, sessions: 0, at_limit: 0, runs: [] }} shown="" />);
  expect(screen.getByRole("heading", { level: 2, name: "$0.00 spent" })).toBeDefined();
  expect(screen.getByText("No run was recorded in this workspace yet.")).toBeDefined();
});
