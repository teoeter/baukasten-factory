import { expect, test } from "vitest";
// The lines of two sample runs of the engine. The test of the engine that
// writes them: core/runner/lines_test.go (ADR-0057).
import failedRun from "../../../core/runner/testdata/lines-failed.log?raw";
import passedRun from "../../../core/runner/testdata/lines.log?raw";
import { clean, parseLog } from "./log";

test("the lines of a run give its steps in order", () => {
  expect(parseLog(passedRun)).toEqual({
    runId: "20261219-101500-a1b2",
    failed: "",
    nodes: [
      { kind: "step", name: "specify", state: "passed", note: "" },
      {
        kind: "loop",
        name: "build",
        state: "passed",
        note: "task 2 of 2",
        steps: [
          { kind: "step", name: "implement", state: "passed", note: "" },
          { kind: "step", name: "verify", state: "passed", note: "" },
        ],
      },
      // No agent worked and no check is attached: the step did nothing.
      { kind: "step", name: "review", state: "skipped", note: "" },
    ],
  });
});

test("the lines of a failed run name the step that failed and why", () => {
  const run = parseLog(failedRun);

  expect(run.failed).toBe(
    "task T2 (Mark a task as done) failed: gate inner/verify failed and no installed package gives guidance to this step, so no agent can repair it",
  );
  expect(run.nodes).toEqual([
    { kind: "step", name: "specify", state: "passed", note: "" },
    {
      kind: "loop",
      // The gate of the step that runs the loop never came, so the loop keeps its own name.
      name: "inner",
      state: "failed",
      note: "task 2 of 2",
      steps: [
        { kind: "step", name: "implement", state: "passed", note: "" },
        { kind: "step", name: "verify", state: "failed", note: "" },
      ],
    },
  ]);
});

test("a run at work shows the step and the attempt at work", () => {
  const run = parseLog(
    [
      "run 20261219-101500-a1b2",
      "step outer/specify: agent started, attempt 1 of 3",
      "step outer/specify: agent finished: 3 turn(s), $0.50, 12s",
      "gate outer/specify: FAIL",
      "  fail    demo/format (validator, block)",
      "step outer/specify: agent started, attempt 2 of 3",
    ].join("\n"),
  );

  expect(run.nodes).toEqual([{ kind: "step", name: "specify", state: "working", note: "attempt 2 of 3" }]);
});

test("a loop that its gate sends back runs again and says which pass", () => {
  const run = parseLog(
    [
      "step outer/specify: no guidance installed, no agent started",
      "gate outer/specify: PASS",
      "  no checks attached",
      "step inner/implement: agent started, attempt 1 of 3",
      "gate inner/implement: PASS",
      "  no checks attached",
      "gate outer/build: FAIL",
      "  fail    demo/built (validator, block)",
      "loop inner: pass 2 of 3, sent back by gate outer/build",
      "step inner/implement: agent started, attempt 1 of 3",
    ].join("\n"),
  );

  expect(run.nodes).toEqual([
    { kind: "step", name: "specify", state: "skipped", note: "" },
    { kind: "loop", name: "build", state: "working", note: "pass 2 of 3", steps: [{ kind: "step", name: "implement", state: "working", note: "" }] },
  ]);
});

test("a step with an action worked, and a gate that waits for a person says so", () => {
  const run = parseLog(
    [
      "step outer/review: agent started, attempt 1 of 3",
      "gate outer/review: PENDING",
      "step outer/release: no guidance installed, no agent started",
      "step outer/release: action git-release/commit-change done",
      "gate outer/release: PASS",
      "  no checks attached",
    ].join("\n"),
  );

  expect(run.nodes).toEqual([
    { kind: "step", name: "review", state: "waiting", note: "waits for a person" },
    { kind: "step", name: "release", state: "passed", note: "" },
  ]);
});

test("the marks of a GitLab log are ignored", () => {
  const log =
    "section_start:1766138100:step_script\r\u001b[0K\u001b[32;1m$ factory produce --progress plain --intent \"$FACTORY_INTENT\"\u001b[0;m\r\n" +
    "2026-12-19T10:15:00.123456Z 00O run 20261219-101500-a1b2\r\n" +
    "2026-12-19T10:15:01.000000Z 00O step outer/specify: agent started, attempt 1 of 3\r\n" +
    "2026-12-19T10:15:09.000000Z 00O+gate outer/specify: PASS\r\n" +
    "2026-12-19T10:15:09.000001Z 00O   pass    demo/format (validator, block)\r\n" +
    "section_end:1766138200:step_script\r\u001b[0K";

  expect(clean(log)).toContain("run 20261219-101500-a1b2");
  expect(parseLog(log)).toEqual({
    runId: "20261219-101500-a1b2",
    failed: "",
    nodes: [{ kind: "step", name: "specify", state: "passed", note: "" }],
  });
});

test("a log that names no run gives nothing", () => {
  expect(parseLog("Running with gitlab-runner 18.2.0\nPreparing environment\n")).toEqual({ runId: "", nodes: [], failed: "" });
});
