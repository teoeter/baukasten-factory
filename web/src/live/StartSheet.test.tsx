import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import * as client from "../api/client";
import { ApiError } from "../api/client";
import {
  copyOfFactory,
  exampleConflict,
  exampleIntentCheck,
  exampleIntentDraft,
  exampleIntentInterview,
  exampleIntentReview,
  exampleWorkspace,
} from "../api/examples";
import type { Workspace } from "../api/types";
import { text } from "../ui/testing";
import { StartSheet } from "./StartSheet";

beforeEach(() => {
  vi.spyOn(client, "getWorkspace").mockResolvedValue(exampleWorkspace);
  vi.spyOn(client, "checkIntent").mockResolvedValue({ pass: true, findings: [] });
});

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

function show(onStarted = vi.fn()) {
  render(<StartSheet factory={copyOfFactory()} person="ana" onClose={() => {}} onStarted={onStarted} />);
  return onStarted;
}

// Fills the form of the intent that the tests start a run from.
async function write() {
  fireEvent.change(await screen.findByLabelText("Title"), { target: { value: "Cancel an order" } });
  fireEvent.change(screen.getByLabelText("Problem"), { target: { value: "Customers cannot cancel an order." } });
}

test("the sheet shows the form of an intent and what a run starts with", async () => {
  show();

  const dialog = screen.getByRole("dialog", { name: "Start a run" });
  expect(await screen.findByLabelText("Problem")).toBeDefined();
  for (const name of ["Title", "Proposed outcome", "Affected users and systems", "Constraints", "Open questions"]) {
    expect(screen.getByLabelText(name)).toBeDefined();
  }
  expect(text(dialog)).toContain("Authorana");
  expect(text(dialog)).toContain("Saved inintents/");
  expect(text(dialog)).toContain("Limit of the run$10, and $8 for each task");
  expect(text(dialog)).toContain("WorkspaceNo uncommitted changes");
  expect((screen.getByLabelText("Start at") as HTMLSelectElement).options).toHaveLength(3);
  expect((screen.getByLabelText("Stop after") as HTMLSelectElement).options[0].text).toBe("The last step");
});

test("each part of the intent says whether it meets the rules", async () => {
  vi.mocked(client.checkIntent).mockResolvedValue(exampleIntentCheck);
  show();
  await write();
  fireEvent.change(screen.getByLabelText("Proposed outcome"), { target: { value: "tbd" } });

  await waitFor(() => expect(screen.getAllByText("Not yet")).toHaveLength(3));
  expect(screen.getAllByText("Meets the rules")).toHaveLength(3);
  expect(screen.getByText(/"tbd" says nothing/)).toBeDefined();
  // An empty field shows its guide in the field, not what the rules say below it.
  expect(screen.queryByText(/Nothing is written here yet/)).toBeNull();
  expect((screen.getByRole("button", { name: "Start the run" }) as HTMLButtonElement).disabled).toBe(true);
});

test("an intent that meets the rules starts a run with one request", async () => {
  const save = vi.spyOn(client, "saveIntent");
  const start = vi.spyOn(client, "startRun").mockResolvedValue("20261220-090000-abcd");
  const onStarted = show();
  await write();
  await waitFor(() => expect(screen.getAllByText("Meets the rules")).toHaveLength(5));

  fireEvent.change(screen.getByLabelText("Stop after"), { target: { value: "outer/specify" } });
  fireEvent.click(screen.getByRole("button", { name: "Start the run" }));

  await waitFor(() => expect(onStarted).toHaveBeenCalledWith("20261220-090000-abcd"));
  // The web API saves the intent when it starts the run: the sheet saves nothing itself.
  expect(save).not.toHaveBeenCalled();
  expect(start).toHaveBeenCalledTimes(1);
  const sent = start.mock.calls[0][0];
  expect(sent.until).toBe("outer/specify");
  expect(sent.run_workspace).toBe(true);
  expect(sent.intent).toBeUndefined();
  expect(sent.new_intent?.title).toBe("Cancel an order");
  expect(sent.new_intent?.author).toBe("ana");
  expect(sent.new_intent?.sections[0]).toEqual({ name: "Problem", text: "Customers cannot cancel an order." });
});

test("a new run asks for a run workspace unless the person says otherwise", async () => {
  const start = vi.spyOn(client, "startRun").mockResolvedValue("20261220-090000-abcd");
  const onStarted = show();
  await screen.findByLabelText("Problem");

  // The tick is set when the sheet opens: a new run works in a folder of its own.
  expect((screen.getByLabelText("Give the run a run workspace") as HTMLInputElement).checked).toBe(true);
  expect(text(screen.getByRole("dialog"))).toContain("The run works in a worktree of its own, at the last commit. This workspace stays as it is");
  fireEvent.click(screen.getByRole("button", { name: "Just a sentence" }));
  fireEvent.change(screen.getByLabelText("What should the factory build?"), { target: { value: "Customers can cancel an order." } });
  fireEvent.click(screen.getByRole("button", { name: "Start the run" }));

  await waitFor(() => expect(onStarted).toHaveBeenCalledWith("20261220-090000-abcd"));
  expect(start).toHaveBeenCalledWith({ request: "Customers can cancel an order.", run_workspace: true });
});

test("a run without the tick works in the workspace itself", async () => {
  const start = vi.spyOn(client, "startRun").mockResolvedValue("20261220-090000-abcd");
  const onStarted = show();
  await screen.findByLabelText("Problem");

  fireEvent.click(screen.getByRole("button", { name: "Just a sentence" }));
  fireEvent.change(screen.getByLabelText("What should the factory build?"), { target: { value: "Customers can cancel an order." } });
  fireEvent.click(screen.getByLabelText("Give the run a run workspace"));
  expect(text(screen.getByRole("dialog"))).toContain("The run works in this workspace, which holds one run at work.");
  fireEvent.click(screen.getByRole("button", { name: "Start the run" }));

  await waitFor(() => expect(onStarted).toHaveBeenCalledWith("20261220-090000-abcd"));
  expect(start).toHaveBeenCalledWith({ request: "Customers can cancel an order." });
});

test("a ticket is drafted into the form of the intent", async () => {
  const draft = vi.spyOn(client, "draftIntent").mockResolvedValue(exampleIntentDraft);
  show();
  await screen.findByLabelText("Problem");

  fireEvent.click(screen.getByRole("button", { name: "From a ticket" }));
  fireEvent.change(screen.getByLabelText("The text of the ticket"), { target: { value: "SHOP-42: let customers cancel orders" } });
  fireEvent.click(screen.getByRole("button", { name: "Draft the intent · one call" }));

  expect(((await screen.findByLabelText("Title")) as HTMLInputElement).value).toBe("Cancel an order");
  expect((screen.getByLabelText("Problem") as HTMLTextAreaElement).value).toContain("Customers cannot cancel an order.");
  expect(draft).toHaveBeenCalledWith("SHOP-42: let customers cancel orders");
});

test("an interview asks one question at a time", async () => {
  const interview = vi.spyOn(client, "interviewIntent").mockResolvedValue(exampleIntentInterview);
  show();
  await screen.findByLabelText("Problem");

  fireEvent.click(screen.getByRole("button", { name: "Ask me questions" }));
  fireEvent.change(screen.getByLabelText(exampleWorkspace.opening), { target: { value: "Customers cannot cancel." } });
  fireEvent.click(screen.getByRole("button", { name: "Next question · one call" }));

  expect(await screen.findByLabelText("Who cancels an order?")).toBeDefined();
  expect(interview).toHaveBeenCalledWith([{ question: exampleWorkspace.opening, answer: "Customers cannot cancel." }], false);
  expect(screen.getByText("Customers cannot cancel.")).toBeDefined();
});

test("a review says the score and whether the intent passes", async () => {
  vi.spyOn(client, "reviewIntent").mockResolvedValue(exampleIntentReview);
  show();
  await write();
  await waitFor(() => expect(screen.getAllByText("Meets the rules")).toHaveLength(5));

  fireEvent.click(screen.getByRole("button", { name: "Let Claude review it first · one call" }));

  expect(text(await screen.findByRole("status"))).toContain("Review: 0.90, passes 0.80");
});

test("a workspace with uncommitted changes starts no run in itself and says which files", async () => {
  const dirty: Workspace = { ...exampleWorkspace, changed: ["notes.txt"] };
  vi.mocked(client.getWorkspace).mockResolvedValue(dirty);
  show();
  await write();
  await waitFor(() => expect(screen.getAllByText("Meets the rules")).toHaveLength(5));
  // Without a run workspace the run works in the workspace, which must be clean.
  fireEvent.click(screen.getByLabelText("Give the run a run workspace"));

  expect(text(screen.getByRole("dialog"))).toContain("Workspace1 uncommitted change");
  expect(screen.getByText(/A run does not start while files have changes that are not committed: notes.txt/)).toBeDefined();
  expect((screen.getByRole("button", { name: "Start the run" }) as HTMLButtonElement).disabled).toBe(true);
});

test("what the web API refuses is said in the sheet", async () => {
  vi.spyOn(client, "startRun").mockRejectedValue(new ApiError(409, exampleConflict));
  const onStarted = show();
  await screen.findByLabelText("Problem");
  fireEvent.click(screen.getByRole("button", { name: "Just a sentence" }));
  fireEvent.change(screen.getByLabelText("What should the factory build?"), { target: { value: "Customers can cancel an order." } });

  fireEvent.click(screen.getByRole("button", { name: "Start the run" }));

  expect(text(await screen.findByRole("alert"))).toContain("is not at work");
  expect(onStarted).not.toHaveBeenCalled();
});

test("uncommitted changes do not hold back a run with a run workspace", async () => {
  const dirty: Workspace = { ...exampleWorkspace, changed: ["notes.txt"] };
  vi.mocked(client.getWorkspace).mockResolvedValue(dirty);
  const start = vi.spyOn(client, "startRun").mockResolvedValue("20261220-090000-abcd");
  const onStarted = show();
  await screen.findByLabelText("Problem");
  fireEvent.click(screen.getByRole("button", { name: "Just a sentence" }));
  fireEvent.change(screen.getByLabelText("What should the factory build?"), { target: { value: "Customers can cancel an order." } });
  // Without the tick the changes hold the run back, and with it they do not.
  fireEvent.click(screen.getByLabelText("Give the run a run workspace"));
  expect((screen.getByRole("button", { name: "Start the run" }) as HTMLButtonElement).disabled).toBe(true);

  fireEvent.click(screen.getByLabelText("Give the run a run workspace"));

  expect(text(screen.getByRole("dialog"))).toContain("The run works in a worktree of its own, at the last commit. This workspace stays as it is");
  expect(screen.queryByText(/A run does not start while files have changes that are not committed/)).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "Start the run" }));
  await waitFor(() => expect(onStarted).toHaveBeenCalledWith("20261220-090000-abcd"));
  expect(start).toHaveBeenCalledWith({ request: "Customers can cancel an order.", run_workspace: true });
});

test("the start sheet says that the limit of the runs at once is reached", async () => {
  const limit = "1 run is at work, and the limit of the runs at once is 1. Wait until a run has ended, or raise max_runs in the runner settings.";
  vi.spyOn(client, "startRun").mockRejectedValue(new ApiError(409, { kind: "conflict", message: limit }));
  show();
  await screen.findByLabelText("Problem");
  fireEvent.click(screen.getByRole("button", { name: "Just a sentence" }));
  fireEvent.change(screen.getByLabelText("What should the factory build?"), { target: { value: "Customers can cancel an order." } });

  fireEvent.click(screen.getByRole("button", { name: "Start the run" }));

  expect(await screen.findByText(limit)).toBeDefined();
});
