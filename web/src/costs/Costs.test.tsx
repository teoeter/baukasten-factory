import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import * as client from "../api/client";
import { copyOf, copyOfRun, exampleCosts, exampleLimits, exampleLimitsSaved, exampleNotFound, exampleOf, exampleRunLimit } from "../api/examples";
import { text } from "../ui/testing";
import { Costs } from "./Costs";

const asked: string[] = [];
// What the stand-in of the web API gives for a path, in place of its example.
let given: Record<string, { status: number; body: unknown }> = {};

beforeEach(() => {
  asked.length = 0;
  given = {};
  vi.stubGlobal(
    "fetch",
    vi.fn(async (path: string) => {
      asked.push(path);
      const own = given[path];
      return new Response(JSON.stringify(own ? own.body : exampleOf(path)), { status: own?.status ?? 200 });
    }),
  );
  vi.stubGlobal(
    "EventSource",
    class {
      addEventListener() {}
      close() {}
    },
  );
});

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

test("the costs show the newest run on the map with the cost of each step", async () => {
  render(<Costs />);

  expect(await screen.findByRole("heading", { level: 1, name: "$0.64 of a limit of $34.00" })).toBeDefined();
  const main = screen.getByRole("main");
  expect(text(main)).toContain("Costs · this run");
  expect(text(main)).toContain("Cancel an order 2% of its limit 6 agent sessions");
  // Each step says what its sessions cost. The step that runs the loop says its passes.
  const map = screen.getByRole("img", { name: /The steps of the factory as a graph/ });
  expect(map.getAttribute("aria-label")).toContain("specify $0.26, implement $0.33, verify $0.05, build 2 passes, review no agent");
  expect(text(main)).toContain("Task 2 of 3 · $0.38 in the loop so far");
  // The share of each step that cost something is a bar under it.
  expect((main.querySelector('[data-bar="inner/implement"] > div') as HTMLElement).style.width).toBe("100%");
  expect((main.querySelector('[data-bar="outer/specify"] > div') as HTMLElement).style.width).toBe("79%");
  expect(main.querySelector('[data-bar="outer/build"]')).toBeNull();
  expect(text(main)).toContain("Dearest step implement, $0.33 in two passes of the loop. The calls of the judges are not in these numbers.");
  expect(text(main)).toContain("Share of the cost of the run");
  expect(asked).toContain("/api/v1/runs/latest");
});

test("beside the map stand all runs and the limits of the runner settings", async () => {
  render(<Costs />);

  const side = screen.getByRole("complementary", { name: "All runs and the budget" });
  expect(await within(side).findByRole("heading", { level: 2, name: "$12.79 spent" })).toBeDefined();
  expect(within(side).getAllByRole("listitem")).toHaveLength(5);
  expect(((await within(side).findByLabelText("One run, $")) as HTMLInputElement).value).toBe("10");
  expect((within(side).getByLabelText("More for each task, $") as HTMLInputElement).value).toBe("8");
  expect(asked).toContain("/api/v1/costs");
  expect(asked).toContain("/api/v1/limits");
});

test("a run without a limit shows its cost and says that it has no limit", async () => {
  given["/api/v1/runs/latest"] = { status: 200, body: { ...copyOfRun(), limit_usd: 0 } };
  render(<Costs />);

  expect(await screen.findByRole("heading", { level: 1, name: "$0.64, and no limit" })).toBeDefined();
  expect(text(screen.getByRole("main"))).not.toContain("of its limit");
});

test("the address can name another run, and the costs lead back to the newest", async () => {
  render(<Costs runId={exampleRunLimit.id} />);

  expect(await screen.findByRole("heading", { level: 1, name: "$10.00 of a limit of $10.00" })).toBeDefined();
  const main = screen.getByRole("main");
  expect(text(main)).toContain("‹ Costs · this run");
  expect(within(main).getByRole("link", { name: "‹ Costs" }).getAttribute("href")).toBe("/costs");
  expect(text(main)).toContain("List all orders of a customer 100% of its limit 4 agent sessions");
  expect(screen.getByRole("img", { name: /The steps of the factory as a graph/ }).getAttribute("aria-label")).toContain("implement $4.10, verify $5.59");
  expect(asked).toContain(`/api/v1/runs/${exampleRunLimit.id}`);
  // The run on the map is the one that the list marks.
  const side = screen.getByRole("complementary");
  await within(side).findByRole("heading", { level: 2, name: "$12.79 spent" });
  const marked = within(side)
    .getAllByRole("listitem")
    .filter((row) => row.getAttribute("aria-current") === "true");
  expect(marked).toHaveLength(1);
  expect(text(marked[0])).toContain("List all orders of a customer");
});

test("a workspace without a run says so, and its budget can be set", async () => {
  given["/api/v1/runs/latest"] = { status: 404, body: exampleNotFound };
  given["/api/v1/costs"] = { status: 200, body: { cost_usd: 0, sessions: 0, at_limit: 0, runs: [] } };
  given["/api/v1/limits"] = { status: 200, body: { ...exampleLimits, run_usd: 0, task_usd: 0, from: "none" } };
  render(<Costs />);

  expect(await screen.findByRole("heading", { level: 2, name: "No run was recorded yet" })).toBeDefined();
  expect(await screen.findByText("No run was recorded in this workspace yet.")).toBeDefined();
  expect(((await screen.findByLabelText("One run, $")) as HTMLInputElement).value).toBe("");
  expect(text(screen.getByRole("form", { name: "Budget" }))).toContain("The workspace has no runner.yaml yet. Saving writes one.");
});

test("after the budget is saved, the costs are asked for again with the new limit", async () => {
  const save = vi.spyOn(client, "setLimits").mockImplementation(async () => {
    // Every run has the new limit from now on.
    const costs = copyOf(exampleCosts);
    costs.runs.forEach((run) => (run.limit_usd = 15));
    given["/api/v1/costs"] = { status: 200, body: costs };
    given["/api/v1/limits"] = { status: 200, body: { ...exampleLimits, run_usd: 15 } };
    return { ...exampleLimitsSaved, commit: "0a1b2c3d4e5f" };
  });
  render(<Costs />);
  const side = screen.getByRole("complementary");
  fireEvent.change(await within(side).findByLabelText("One run, $"), { target: { value: "15" } });

  fireEvent.click(within(side).getByRole("button", { name: "Save the budget" }));

  expect(text(await within(side).findByRole("status"))).toContain("Saved. Commit 0a1b2c3 holds runner.yaml alone.");
  expect(save).toHaveBeenCalledWith({ run_usd: 15, task_usd: 8, session_usd: 0 });
  await waitFor(() => expect(text(within(side).getAllByRole("listitem")[0])).toContain("$0.58 of $15.00"));
  expect(asked.filter((path) => path === "/api/v1/costs").length).toBeGreaterThan(1);
});

test("runner settings that do not load are said where the budget stands, and the costs still show", async () => {
  given["/api/v1/limits"] = { status: 422, body: { kind: "not-valid", message: "The factory or the runner settings of the workspace are not valid: runner.yaml: yaml: line 2: did not find expected node content" } };
  render(<Costs />);

  expect(await screen.findByText(/runner settings of the workspace are not valid/)).toBeDefined();
  expect(screen.queryByRole("form", { name: "Budget" })).toBeNull();
  expect(await screen.findByRole("heading", { level: 2, name: "$12.79 spent" })).toBeDefined();
});
