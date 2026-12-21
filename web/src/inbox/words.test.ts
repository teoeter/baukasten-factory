import { expect, test } from "vitest";
import { copyOf, exampleDecisions, exampleWaiting } from "../api/examples";
import {
  canOf,
  costOf,
  decisionOf,
  failingOf,
  followedOf,
  groupOf,
  headOf,
  kindOf,
  kindsOf,
  longestOf,
  questionOf,
  readOf,
  rowsOf,
  shortDigest,
  stoppedOf,
  sumOf,
  times,
  waited,
  when,
  whereOf,
  whyOf,
} from "./words";

const now = new Date("2026-12-19T12:34:00Z");
const [approval, failed, limit] = exampleWaiting.waiting;

test("a wait is written as minutes, hours, or days and hours", () => {
  expect(waited("2026-12-19T12:33:40Z", now)).toBe("under a minute");
  expect(waited(approval.since, now)).toBe("17 min");
  expect(waited(limit.since, now)).toBe("22 h");
  expect(waited(failed.since, now)).toBe("1 d 2 h");
  expect(waited("2026-12-17T12:34:00Z", now)).toBe("2 d");
});

test("a moment is said as today, yesterday, or its day", () => {
  expect(when("2026-12-19T11:40:00Z", now, "UTC")).toBe("Today 11:40");
  expect(when("2026-12-18T16:58:00Z", now, "UTC")).toBe("Yesterday 16:58");
  expect(when("2026-12-17T11:05:00Z", now, "UTC")).toBe("17 Dec 11:05");
});

test("each kind of wait has its name, its question and its reason", () => {
  expect(kindOf(approval)).toEqual({ text: "Approval", tone: "wait" });
  expect(kindOf(failed)).toEqual({ text: "Escalation", tone: "bad" });
  expect(kindOf(limit)).toEqual({ text: "Cost limit", tone: "bad" });

  expect(questionOf(approval)).toBe("May this change pass review?");
  expect(questionOf(failed)).toBe("Review failed three times. What now?");
  expect(questionOf(limit)).toBe("This run spent its $10.00. Raise the limit?");

  expect(whyOf(approval)).toBe("Every blocking check of the gate passed, so the gate of review asks a person.");
  expect(whyOf(failed)).toContain("No agent has an attempt left, so a person takes the run over.");
  expect(stoppedOf(failed).text).toBe("The gate of review failed three times. No agent has an attempt left.");
  expect(stoppedOf(limit).text).toBe("The run reached its cost limit before a session of verify.");
});

test("a gate that asks again says so in its question and its reason", () => {
  const again = { ...copyOf(approval), asks_again: true };

  expect(questionOf(again)).toBe("Files changed after an approval. Approve again?");
  expect(stoppedOf(again)).toEqual({ label: "Why it asks again", text: "An approval counts for the content it was given for. Files have other content now." });
  expect(stoppedOf(again, 2).text).toBe("An approval counts for the content it was given for. Two files have other content now.");
  expect(stoppedOf(again, 1).text).toBe("An approval counts for the content it was given for. One file has other content now.");
});

test("the rows of a wait say where it waits, since when and what it is about", () => {
  expect(rowsOf(approval, now, "UTC")).toEqual([
    ["Waits at", "the gate of review"],
    ["Since", "today 12:17"],
    ["It covers", "4 files, as they are now"],
  ]);
  expect(rowsOf(failed, now, "UTC")[2]).toEqual(["The judge that fails", "wording, 0.52 of 0.80"]);
  expect(rowsOf(failed, now, "UTC")[1]).toEqual(["Since", "yesterday 10:31"]);
  expect(rowsOf(limit, now, "UTC")).toContainEqual(["Spent", "$10.00 in 4 sessions"]);
  expect(failingOf(failed)).toBe("wording, 0.52 of 0.80");
});

test("what a person can do depends on whether an agent works at the step", () => {
  expect(canOf(approval)[1]).toBe("Reject with a reason. The agent of review works again with it.");
  expect(canOf({ ...approval, agent: false })[1]).toBe("Reject with a reason. No agent works at review, so the run fails.");
  expect(canOf(failed)).toEqual(["Repair the files yourself. The run continues at the gate.", "Give the agent 3 new attempts.", "Leave the run failed."]);
  expect(canOf({ ...failed, agent: false })).toHaveLength(2);
  expect(canOf(limit)).toEqual(["Raise the limit. The run continues at verify.", "Leave the run stopped. Nothing more is spent."]);
});

test("the head of the inbox counts the runs and their kinds", () => {
  expect(headOf(3)).toBe("Three runs wait for you");
  expect(headOf(1)).toBe("One run waits for you");
  expect(headOf(0)).toBe("No run waits for you");
  expect(kindsOf(exampleWaiting.waiting).map((k) => k.text)).toEqual(["1 approval", "1 escalation", "1 cost limit"]);
  expect(longestOf(exampleWaiting.waiting, now)).toBe("1 d 2 h");
  expect(whereOf(approval)).toBe("Four of five steps passed. The run waits at review.");
  expect(costOf(approval)).toBe("$0.58 of $10.00");
  expect(costOf({ cost_usd: 1.5, limit_usd: 0 })).toBe("$1.50");
});

test("small words: how often, a digest, the group of a file, a check that read a file", () => {
  expect(times(1)).toBe("once");
  expect(times(2)).toBe("twice");
  expect(times(12)).toBe("12 times");
  expect(shortDigest("sha256:a16b57f90d298d7bfab34c10b5af3de7777463276c128c31dec77c14e0e110e1")).toBe("a16b…10e1");
  expect(groupOf("specs/use-cases/a.md")).toBe("specs");
  expect(groupOf("README.md")).toBe("workspace");
  expect(readOf({ check: "wording", status: "pass", score: 0.95 })).toEqual({ text: "wording 0.95", tone: "ok" });
  expect(readOf({ check: "format", status: "pass", score: null })).toEqual({ text: "format passed", tone: "ok" });
  expect(readOf({ check: "format", status: "fail", score: null })).toEqual({ text: "format failed", tone: "bad" });
});

test("the record names each decision and says what followed", () => {
  const [lapsed, rejected, again, first] = exampleDecisions.decisions;

  expect(decisionOf(rejected)).toEqual({ text: "Rejected", tone: "bad" });
  expect(decisionOf(again)).toEqual({ text: "Approved again", tone: "ok" });
  expect(decisionOf(first)).toEqual({ text: "Approved, then asked again", tone: "wait" });
  expect(decisionOf(lapsed).text).toBe("Approved, then asked again");

  expect(followedOf(rejected)).toBe("“UC-004 misses the empty list.” The run failed.");
  expect(followedOf(again)).toBe("The run went on and completed.");
  expect(followedOf(first)).toBe("A file changed after it. The approval no longer counted.");
  expect(sumOf(exampleDecisions)).toBe("4 decisions in 2 days: 3 approvals, 1 rejection. Two approvals were asked again after the files changed.");
  expect(sumOf({ decisions: [rejected], approved: 0, rejected: 1, lapsed: 0 })).toBe("1 decision: 0 approvals, 1 rejection.");
});
