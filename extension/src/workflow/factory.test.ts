import { expect, test } from "vitest";
// An answer of `GET /runs/{id}`, as the tests of the web API check it.
import example from "../../../api/testdata/run.json";
import type { ApiRun } from "../factory/api";
import { fromRun } from "./factory";

const run = example as unknown as ApiRun;
const base = "http://127.0.0.1:8321";

test("a run of the web API shows one phase with its steps", () => {
  const w = fromRun(run, base);

  expect(w.phases).toHaveLength(1);
  expect(w.phases[0]).toMatchObject({ id: "run", title: "Factory run", state: "working", url: `${base}/runs/20261219-123000-a1b2` });
  expect(w.phases[0].nodes).toEqual([
    { kind: "step", name: "specify", state: "passed", note: "attempt 2 of 3" },
    {
      kind: "loop",
      name: "build",
      state: "working",
      note: "task 2 of 3 · pass 2",
      steps: [
        { kind: "step", name: "implement", state: "passed", note: "" },
        { kind: "step", name: "verify", state: "working", note: "" },
      ],
    },
    { kind: "step", name: "review", state: "waiting", note: "" },
  ]);
  expect(w.outcome).toBe("working");
  expect(w.message).toBe("The factory works at the step verify.");
  expect(w.links).toEqual([{ label: "Run in the web UI", url: `${base}/runs/20261219-123000-a1b2` }]);
  expect(w.title).toBe("Cancel an order");
});

test("a run that ended says how", () => {
  expect(fromRun({ ...run, status: "completed" }, base)).toMatchObject({ outcome: "passed" });
  expect(fromRun({ ...run, status: "failed", message: "gate outer/review failed" }, base)).toMatchObject({
    outcome: "failed",
    message: "The run failed: gate outer/review failed",
  });
  expect(fromRun({ ...run, status: "stopped" }, base)).toMatchObject({ outcome: "failed", message: "The run was stopped. Continue it in the web UI." });
});

test("a run that waits for a person is still at work for the ticket", () => {
  const w = fromRun({ ...run, status: "awaiting-approval" }, base);

  expect(w.outcome).toBe("working");
  expect(w.phases[0]).toMatchObject({ state: "waiting", note: "waits for a person" });
  expect(w.message).toBe("The run waits for a person. Decide in the web UI.");
});
