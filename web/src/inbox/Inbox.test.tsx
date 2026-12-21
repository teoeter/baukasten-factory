import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import * as client from "../api/client";
import { copyOfFactory, exampleApprovalsAgain, exampleDecide, exampleOf, exampleRunLimit, exampleWaiting } from "../api/examples";
import { walk } from "../api/types";
import { screenIs, text } from "../ui/testing";
import { Inbox, marksOf } from "./Inbox";

const now = new Date("2026-12-19T12:34:00Z");
const [approval, failed, limit] = exampleWaiting.waiting;
const asked: string[] = [];
// The runs that the stand-in for the web API says wait.
let waiting = exampleWaiting.waiting;

beforeEach(() => {
  asked.length = 0;
  waiting = exampleWaiting.waiting;
  vi.stubGlobal(
    "fetch",
    vi.fn(async (path: string) => {
      asked.push(path);
      if (path === "/api/v1/waiting") {
        return new Response(JSON.stringify({ waiting }));
      }
      return new Response(JSON.stringify(exampleOf(path)));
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

test("the inbox lists every run that waits, and the decisions of today", async () => {
  render(<Inbox person="ana" at={now} />);

  expect(await screen.findByRole("heading", { level: 1, name: "Three runs wait for you" })).toBeDefined();
  expect(within(screen.getByRole("group", { name: "What waits for you" })).getAllByRole("button")).toHaveLength(3);
  expect(await screen.findByText(/Export the orders as CSV · review/)).toBeDefined();
  expect(asked).toContain("/api/v1/waiting");
  expect(asked).toContain("/api/v1/decisions");
});

test("an inbox where nothing waits says so", async () => {
  waiting = [];
  render(<Inbox person="ana" at={now} />);

  expect(await screen.findByRole("heading", { level: 1, name: "No run waits for you" })).toBeDefined();
});

test("a run that waits for an approval shows on the map beside its question", async () => {
  render(<Inbox runId={approval.id} person="ana" at={now} />);

  expect(await screen.findByRole("heading", { level: 1, name: "Cancel an order" })).toBeDefined();
  const main = screen.getByRole("main");
  expect(text(main)).toContain("‹ Inbox · 1 of 3");
  expect(text(main)).toContain("Waits for a person at review");
  expect(text(main)).toContain("4 of 5 steps passed");
  expect(text(main)).toContain("$0.58 of $10.00");
  expect(text(main)).toContain("Why it stopped Every blocking check passed, so the gate of review asks a person.");
  expect(text(main)).toContain("Gate waits for a person");
  // The map says whose turn it is.
  expect((await screen.findByRole("img", { name: /The steps of the factory as a graph/ })).getAttribute("aria-label")).toContain("review your turn");
  expect(await screen.findByRole("heading", { level: 2, name: "May this change pass review?" })).toBeDefined();
  expect(await screen.findByText("You approve")).toBeDefined();
  expect(asked).toContain(`/api/v1/runs/${approval.id}/approvals`);
  expect(screen.getByRole("link", { name: "The next decision" }).getAttribute("href")).toBe(`/inbox/${failed.id}`);
  expect(screen.getByRole("link", { name: "The decision before" }).getAttribute("href")).toBe(`/inbox/${limit.id}`);
});

test("the sheet of the files shows the file that the address names, and counts it as opened", async () => {
  render(<Inbox runId={approval.id} sheet="files" file="specs/b.md" person="ana" at={now} />);

  const dialog = await screen.findByRole("dialog", { name: "The files of the approval" });
  expect(await within(dialog).findByText("1. The shop refunds a cancelled order.")).toBeDefined();
  expect(asked).toContain(`/api/v1/runs/${approval.id}/files?path=specs%2Fb.md`);
  expect(within(dialog).getByRole("img", { name: "You opened 1 of 4 files" })).toBeDefined();

  // Another file opens at an address of its own.
  fireEvent.click(within(dialog).getByRole("button", { name: /orders_test\.go/ }));
  expect(window.location.pathname + window.location.search).toBe(`/inbox/${approval.id}/files?path=app%2Forders_test.go`);
});

test("without a file in the address the sheet shows the first file", async () => {
  render(<Inbox runId={approval.id} sheet="files" person="ana" at={now} />);

  const dialog = await screen.findByRole("dialog", { name: "The files of the approval" });
  expect(within(dialog).getByRole("button", { name: /^orders\.go/ }).getAttribute("aria-pressed")).toBe("true");
  await waitFor(() => expect(asked).toContain(`/api/v1/runs/${approval.id}/files?path=app%2Forders.go`));
});

test("a gate that asks again says how many files changed since the approval of the person", async () => {
  waiting = [{ ...approval, asks_again: true }, failed, limit];
  vi.spyOn(client, "getApprovals").mockResolvedValue(exampleApprovalsAgain);
  render(<Inbox runId={approval.id} person="ana" at={now} />);

  expect(await screen.findByText("2 of 4 files changed since your approval")).toBeDefined();
  const main = text(screen.getByRole("main"));
  expect(main).toContain("‹ Inbox · Asked again");
  expect(main).toContain("Asks again at review");
  expect(main).toContain("Why it asks again An approval counts for the content it was given for. Two files have other content now.");
  expect(screen.getByRole("heading", { level: 2, name: "Two files changed after you approved. Approve again?" })).toBeDefined();
});

test("a run that failed its gate shows its three ways on, and its findings in a sheet", async () => {
  const { rerender } = render(<Inbox runId={failed.id} person="ana" at={now} />);

  expect(await screen.findByRole("heading", { level: 1, name: "Refund a cancelled order" })).toBeDefined();
  expect(text(screen.getByRole("main"))).toContain("Failed at review");
  expect(text(screen.getByRole("main"))).toContain("Gate failed");
  expect((await screen.findByRole("img", { name: /The steps of the factory as a graph/ })).getAttribute("aria-label")).toContain("review failed 3 of 3");
  expect(await screen.findByRole("link", { name: "Read all" })).toBeDefined();
  expect(screen.getByRole("group", { name: "What to do" })).toBeDefined();

  rerender(<Inbox runId={failed.id} sheet="findings" person="ana" at={now} />);
  expect(await screen.findByRole("dialog", { name: "The findings of review" })).toBeDefined();
  expect(asked).toContain(`/api/v1/runs/${failed.id}/findings`);
});

test("a run at its cost limit shows what each step spent", async () => {
  render(<Inbox runId={limit.id} person="ana" at={now} />);

  expect(await screen.findByRole("heading", { level: 1, name: "List all orders of a customer" })).toBeDefined();
  expect(text(screen.getByRole("main"))).toContain("Stopped at its cost limit");
  expect(text(screen.getByRole("main"))).toContain("Stopped here");
  const map = await screen.findByRole("img", { name: /The steps of the factory as a graph/ });
  await screen.findByRole("button", { name: /implement/ });
  expect(screen.getByRole("heading", { level: 2, name: "This run spent its $10.00. Raise the limit?" })).toBeDefined();
  expect(map).toBeDefined();

  const marks = marksOf(walk(copyOfFactory().steps), exampleRunLimit, limit);
  expect(marks["inner/implement"]).toEqual({ state: "passed", label: "$4.10" });
  expect(marks["inner/verify"]).toEqual({ state: "failed", label: "$5.59" });
  expect(marks["outer/review"]).toEqual({ state: "todo", label: "to do" });
  // The step that runs the loop of verify did not get through either.
  expect(marks["outer/build"]).toEqual({ state: "failed", label: "stopped" });
  // An approval inside a loop leaves the step that runs the loop as the run has it.
  expect(marksOf(walk(copyOfFactory().steps), undefined, { ...approval, loop: "inner", step: "verify" })["outer/build"].state).toBe("passed");
});

test("the record of decisions opens over the inbox", async () => {
  render(<Inbox sheet="record" person="ana" at={now} />);

  const dialog = await screen.findByRole("dialog", { name: "The record of decisions" });
  expect(within(dialog).getAllByRole("row")).toHaveLength(5);
  fireEvent.click(within(dialog).getByRole("button", { name: "Close" }));
  expect(window.location.pathname).toBe("/inbox");
});

test("a run that does not wait for a person says so and leads to the map", async () => {
  render(<Inbox runId="20261218-160000-dddd" person="ana" at={now} />);

  const note = await screen.findByRole("status");
  expect(text(note)).toContain("This run does not wait for a person");
  expect(within(note).getByRole("link", { name: "See the run on the map" }).getAttribute("href")).toBe("/runs/20261218-160000-dddd");
  expect(within(note).getByRole("link", { name: "Back to the inbox" }).getAttribute("href")).toBe("/inbox");
});

test("after an approval the run leaves the list, and the answer stays on the screen", async () => {
  vi.spyOn(client, "decide").mockImplementation(async () => {
    // The run goes on: it no longer waits.
    waiting = [failed, limit];
    return exampleDecide;
  });
  render(<Inbox runId={approval.id} person="ana" at={now} />);

  // The files of the approval are loaded before a person can approve them.
  await screen.findByText("You approve");
  fireEvent.click(screen.getByRole("button", { name: "Approve as ana" }));
  fireEvent.click(screen.getByRole("button", { name: "Yes, approve" }));

  expect(text(await screen.findByRole("status"))).toContain("Approved. The gate of review opens and the run goes on.");
  // The list was asked for again, and the run is no longer part of it.
  expect(await screen.findByText(/· decided/)).toBeDefined();
  expect(screen.getByRole("heading", { level: 1, name: "Cancel an order" })).toBeDefined();
  expect(screen.getByRole("link", { name: "Next decision" }).getAttribute("href")).toBe(`/inbox/${failed.id}`);
});

test("when the web API does not answer, the inbox says how to start it", async () => {
  vi.stubGlobal(
    "fetch",
    vi.fn(async () => {
      throw new TypeError("Failed to fetch");
    }),
  );
  render(<Inbox person="ana" at={now} />);

  expect(text(await screen.findByRole("alert"))).toContain("The web API did not answer");
});

test("on a narrow screen a decision has the steps as a strip in place of the map", async () => {
  screenIs(true);
  render(<Inbox runId={approval.id} person="ana" at={now} />);

  expect(await screen.findByRole("heading", { level: 1, name: "Cancel an order" })).toBeDefined();
  expect(text(screen.getByRole("main"))).toContain("‹ Inbox · 1 of 3");
  const strip = screen.getByRole("img", { name: /^4 of 5 steps passed\. Why it stopped/ });
  expect(strip.children).toHaveLength(5);
  expect(screen.queryByRole("img", { name: /The steps of the factory as a graph/ })).toBeNull();
  // The decision is the same as beside the map.
  expect(await screen.findByRole("heading", { level: 2, name: "May this change pass review?" })).toBeDefined();
  expect(await screen.findByRole("button", { name: "Approve as ana" })).toBeDefined();
});
