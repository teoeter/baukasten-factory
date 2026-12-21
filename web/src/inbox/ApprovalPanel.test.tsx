import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import * as client from "../api/client";
import { ApiError } from "../api/client";
import { copyOf, exampleApprovals, exampleApprovalsAgain, exampleConflict, exampleDecide, exampleWaiting } from "../api/examples";
import type { Approvals } from "../api/types";
import { text } from "../ui/testing";
import { ApprovalPanel } from "./ApprovalPanel";
import { useDecide } from "./useDecide";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  window.history.replaceState(null, "", "/");
});

const now = new Date("2026-12-19T12:34:00Z");
const wait = exampleWaiting.waiting[0];
const digest = exampleApprovals.checks[0].digest;

interface Props {
  approvals?: Approvals;
  person?: string;
  next?: string;
  onDecided?: () => void;
  onStale?: () => void;
}

/** The panel with the steps of its decision, as the view of the inbox holds them. */
function Panel({ approvals = exampleApprovals, person = "ana", next = "/inbox/20261218-100000-bbbb", onDecided = () => {}, onStale = () => {} }: Props) {
  const deciding = useDecide(approvals, onDecided, onStale);
  return <ApprovalPanel wait={wait} approvals={approvals} deciding={deciding} person={person} now={now} before="/inbox/20261218-135000-cccc" next={next} />;
}

test("the panel shows the question, what the approval covers and the checks that passed", () => {
  render(<Panel />);

  const panel = screen.getByRole("complementary", { name: "The decision" });
  expect(text(panel)).toContain("Approval · waits 17 min");
  expect(screen.getByRole("heading", { level: 2, name: "May this change pass review?" })).toBeDefined();
  expect(text(panel)).toContain("A person releases the change.");
  expect(text(panel)).toContain("You approve 4 files, as they are now");
  expect(text(panel)).toContain("Checks before you 1 of 1 passed");
  expect(text(panel)).toContain("Scores of the judges 0.95");
  expect(text(panel)).toContain("Cost $0.58 in 4 sessions");
  expect(text(panel)).toContain("2 new files and 2 changed files.");
  expect(screen.getByRole("link", { name: "Read the files and the diff" }).getAttribute("href")).toBe("/inbox/20261219-121100-aaaa/files");
  expect(screen.getByRole("button", { name: "Approve as ana" })).toBeDefined();
  expect(screen.getByRole("link", { name: "The next decision" }).getAttribute("href")).toBe("/inbox/20261218-100000-bbbb");
  expect(screen.getByRole("link", { name: "The decision before" }).getAttribute("href")).toBe("/inbox/20261218-135000-cccc");
});

test("an approval is sent only when the person confirms it, with the digest of the files", async () => {
  const decide = vi.spyOn(client, "decide").mockResolvedValue(exampleDecide);
  const onDecided = vi.fn();
  render(<Panel onDecided={onDecided} />);

  fireEvent.click(screen.getByRole("button", { name: "Approve as ana" }));

  const confirm = screen.getByRole("alertdialog", { name: "Confirm the approval" });
  expect(text(confirm)).toContain("Approve 4 files as ana? The approval holds for the files as they are now. If one changes, the gate asks again.");
  expect(decide).not.toHaveBeenCalled();

  fireEvent.click(screen.getByRole("button", { name: "Yes, approve" }));

  expect(text(await screen.findByRole("status"))).toContain("Approved. The gate of review opens and the run goes on.");
  expect(decide).toHaveBeenCalledWith("20261219-121100-aaaa", { reject: false, reason: "", digests: { "demo/sign": digest } });
  expect(onDecided).toHaveBeenCalledTimes(1);
  expect(screen.getByRole("link", { name: "Next decision" }).getAttribute("href")).toBe("/inbox/20261218-100000-bbbb");
  expect(screen.getByRole("link", { name: "See the record" }).getAttribute("href")).toBe("/inbox/record");
});

test("an approval that is not confirmed is not sent, and the question shows again", () => {
  const decide = vi.spyOn(client, "decide").mockResolvedValue(exampleDecide);
  render(<Panel />);

  fireEvent.click(screen.getByRole("button", { name: "Approve as ana" }));
  fireEvent.click(screen.getByRole("button", { name: "No" }));

  expect(decide).not.toHaveBeenCalled();
  expect(screen.queryByRole("alertdialog")).toBeNull();
  expect(screen.getByRole("button", { name: "Approve as ana" })).toBeDefined();
  expect(screen.queryByRole("status")).toBeNull();
});

test("a rejection without a reason is not sent, and one with a reason is", async () => {
  const decide = vi.spyOn(client, "decide").mockResolvedValue(exampleDecide);
  render(<Panel />);

  fireEvent.click(screen.getByRole("button", { name: "Reject" }));
  expect(text(screen.getByRole("complementary"))).toContain("The reason becomes a finding. The agent of review works again with it, and the new result waits for an approval again.");
  fireEvent.click(screen.getByRole("button", { name: "Reject, send it back" }));

  expect(screen.getByRole("alert").textContent).toBe("A rejection needs a reason. Nothing was recorded.");
  expect(decide).not.toHaveBeenCalled();

  fireEvent.change(screen.getByLabelText("Why may it not pass?"), { target: { value: " UC-002 misses the refund. " } });
  expect(screen.queryByRole("alert")).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "Reject, send it back" }));

  expect(text(await screen.findByRole("status"))).toContain("Rejected. The agent of review works again with your reason.");
  expect(decide).toHaveBeenCalledWith("20261219-121100-aaaa", { reject: true, reason: "UC-002 misses the refund.", digests: { "demo/sign": digest } });
});

test("at a step without an agent the panel says that a rejection fails the run", async () => {
  vi.spyOn(client, "decide").mockResolvedValue(exampleDecide);
  render(<Panel approvals={{ ...copyOf(exampleApprovals), agent: false }} />);

  fireEvent.click(screen.getByRole("button", { name: "Reject" }));

  expect(text(screen.getByRole("complementary"))).toContain("No agent works at review, so nothing can repair the change there: this rejection fails the run.");
  fireEvent.change(screen.getByLabelText("Why may it not pass?"), { target: { value: "UC-002 misses the refund." } });
  fireEvent.click(screen.getByRole("button", { name: "Reject, fail the run" }));
  expect(text(await screen.findByRole("status"))).toContain("Rejected. The run fails at review with your reason.");
});

test("when a file changed after an approval, the panel says that the gate asks again", () => {
  render(<Panel approvals={exampleApprovalsAgain} />);

  const panel = screen.getByRole("complementary", { name: "The decision" });
  expect(text(panel)).toContain("Approval · asks again");
  expect(screen.getByRole("heading", { level: 2, name: "Two files changed after you approved. Approve again?" })).toBeDefined();
  expect(text(panel)).toContain("Your approval of 12:21 was for the 4 files as they were then. It does not count for the new content.");
  // The two files that changed, each with a link to its changes.
  const orders = screen.getByRole("link", { name: /orders\.go/ });
  expect(text(orders)).toContain("orders.go Changed at 12:26 +17");
  expect(orders.getAttribute("href")).toBe("/inbox/20261219-121100-aaaa/files?path=app%2Forders.go");
  expect(text(screen.getByRole("link", { name: /b\.md/ }))).toContain("b.md Changed at 12:26 +7");
  expect(text(panel)).toContain("Unchanged 2 files");
  expect(text(panel)).toContain("Digest you approved a16b…10e1");
  expect(text(panel)).toContain("Digest now 8e66…6ecc");
  expect(text(panel)).toContain("Checks before you 1 of 1 passed again");
  expect(screen.getByRole("button", { name: "Approve again as ana" })).toBeDefined();
});

test("an approval of another person that no longer counts names that person", () => {
  render(<Panel approvals={exampleApprovalsAgain} person="ben" />);

  expect(screen.getByRole("heading", { level: 2, name: "Two files changed after ana approved. Approve again?" })).toBeDefined();
  const panel = screen.getByRole("complementary", { name: "The decision" });
  expect(text(panel)).toContain("The approval of 12:21 was for the 4 files as they were then.");
  expect(text(panel)).toContain("Digest that was approved a16b…10e1");
});

test("when the files changed meanwhile, nothing is recorded and the panel says so", async () => {
  vi.spyOn(client, "decide").mockRejectedValue(new ApiError(409, { ...exampleConflict, message: "The files of demo/sign changed after you opened them, so nothing was recorded for it. Read the files as they are now, then decide." }));
  const onStale = vi.fn();
  const onDecided = vi.fn();
  render(<Panel onStale={onStale} onDecided={onDecided} />);

  fireEvent.click(screen.getByRole("button", { name: "Approve as ana" }));
  fireEvent.click(screen.getByRole("button", { name: "Yes, approve" }));

  expect((await screen.findByRole("alert")).textContent).toContain("changed after you opened them, so nothing was recorded");
  expect(onStale).toHaveBeenCalledTimes(1);
  expect(onDecided).not.toHaveBeenCalled();
  expect(screen.queryByRole("status")).toBeNull();
  // The question shows again, for the files as they are now.
  expect(screen.getByRole("button", { name: "Approve as ana" })).toBeDefined();
});

test("a decision that is recorded while the run cannot go on says why", async () => {
  vi.spyOn(client, "decide").mockResolvedValue({ ...exampleDecide, continued: false, message: "Run 20261219-123000-a1b2 is at work in this workspace." });
  render(<Panel next="" />);

  fireEvent.click(screen.getByRole("button", { name: "Approve as ana" }));
  fireEvent.click(screen.getByRole("button", { name: "Yes, approve" }));

  const status = await screen.findByRole("status");
  expect(text(status)).toContain("Approved. The approval is recorded. The run did not go on yet.");
  expect(text(status)).toContain("Run 20261219-123000-a1b2 is at work in this workspace.");
  expect(screen.getByRole("link", { name: "Back to the inbox" }).getAttribute("href")).toBe("/inbox");
});

test("without a person the panel says that no answer will be recorded", () => {
  render(<Panel person="" />);

  expect(text(screen.getByRole("complementary"))).toContain("Nobody is named for this browser, so the web API will not record an answer.");
  expect(screen.getByRole("button", { name: "Approve" })).toBeDefined();
});
