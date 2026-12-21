import { expect, test } from "vitest";
import failedRun from "../../../core/runner/testdata/lines-failed.log?raw";
import passedRun from "../../../core/runner/testdata/lines.log?raw";
import type { Job } from "../gitlab/api";
import { fromGitLab, type Seen } from "./gitlab";

const base = "https://gitlab.example.com/shop/orders/-";
const job = (id: number, name: string, status: string): Job => ({ id, name, status, web_url: `${base}/jobs/${id}` });
const seen = (over: Partial<Seen>): Seen => ({
  title: "SHOP-12: Customers can cancel an order",
  startedAt: "2026-12-19T10:15:00Z",
  pipeline: { id: 41, status: "running", web_url: `${base}/pipelines/41` },
  jobs: [job(1, "factory-produce", "running")],
  log: "",
  branch: null,
  mergeRequest: null,
  ...over,
});
const states = (w: ReturnType<typeof fromGitLab>) => w.phases.map((p) => `${p.title}: ${p.state}`);

test("a run at work shows its jobs and the steps of the log", () => {
  const log = [
    "run 20261219-101500-a1b2",
    "step outer/specify: agent started, attempt 1 of 3",
    "gate outer/specify: PASS",
    "  pass    demo/format (validator, block)",
    "task T1 (1 of 2): started: Add a task",
    "step inner/implement: agent started, attempt 1 of 3",
  ].join("\n");

  const w = fromGitLab(seen({ log }));

  expect(states(w)).toEqual(["Produce: working", "Gates: waiting", "Merge request: waiting"]);
  expect(w.outcome).toBe("working");
  expect(w.runId).toBe("20261219-101500-a1b2");
  expect(w.phases[0].url).toBe(`${base}/jobs/1`);
  expect(w.phases[0].nodes).toEqual([
    { kind: "step", name: "specify", state: "passed", note: "" },
    { kind: "loop", name: "inner", state: "working", note: "task 1 of 2", steps: [{ kind: "step", name: "implement", state: "working", note: "" }] },
  ]);
  expect(w.message).toBe("The factory works at the step implement, task 1 of 2.");
  expect(w.links).toEqual([{ label: "Pipeline", url: `${base}/pipelines/41` }]);
});

test("a job that waits says what it waits for", () => {
  const w = fromGitLab(seen({ jobs: [job(1, "factory-produce", "waiting_for_resource")] }));

  expect(w.phases[0]).toMatchObject({ state: "waiting", note: "waits for another run to end" });
  expect(w.message).toBe("The job factory-produce: waits for another run to end.");
});

test("a pipeline that has no jobs yet is starting", () => {
  const w = fromGitLab(seen({ pipeline: { id: 41, status: "created", web_url: "" }, jobs: [] }));

  expect(w.outcome).toBe("working");
  expect(w.message).toBe("The pipeline is starting.");
});

test("a pipeline without the job factory-produce started no run", () => {
  const w = fromGitLab(seen({ pipeline: { id: 41, status: "success", web_url: "" }, jobs: [job(5, "unit-tests", "success")] }));

  expect(w.outcome).toBe("failed");
  expect(states(w)).toEqual(["Produce: failed", "Gates: skipped", "Merge request: skipped"]);
  expect(w.message).toBe(
    "The pipeline started no run: it has no job factory-produce. The job runs only on the default branch, with a request, in a project that includes the jobs of the factory.",
  );
});

test("a failed run names the step that failed and what the factory said", () => {
  const w = fromGitLab(seen({ jobs: [job(1, "factory-produce", "failed")], log: failedRun }));

  expect(w.outcome).toBe("failed");
  expect(states(w)).toEqual(["Produce: failed", "Gates: skipped", "Merge request: skipped"]);
  const loop = w.phases[0].nodes[1];
  expect(loop).toMatchObject({ kind: "loop", state: "failed" });
  expect(loop.kind === "loop" && loop.steps.map((s) => `${s.name}: ${s.state}`)).toEqual(["implement: passed", "verify: failed"]);
  expect(w.message).toBe(
    "The run failed: task T2 (Mark a task as done) failed: gate inner/verify failed and no installed package gives guidance to this step, so no agent can repair it",
  );
});

test("a job that was canceled while a step worked marks that step", () => {
  const log = "run 20261219-101500-a1b2\nstep outer/specify: agent started, attempt 1 of 3\n";

  const w = fromGitLab(seen({ jobs: [job(1, "factory-produce", "canceled")], log }));

  expect(w.phases[0].nodes).toEqual([{ kind: "step", name: "specify", state: "failed", note: "" }]);
  expect(w.message).toBe("The job factory-produce was canceled before the factory reported a result. Its log says more.");
});

test("a branch without a pipeline leaves the gates waiting and says so", () => {
  const w = fromGitLab(seen({ jobs: [job(1, "factory-produce", "success")], log: passedRun }));

  expect(states(w)).toEqual(["Produce: passed", "Gates: waiting", "Merge request: waiting"]);
  expect(w.outcome).toBe("working");
  expect(w.message).toBe(
    "The change is produced. The pipeline of the branch factory/20261219-101500-a1b2 has not started. A branch that was pushed with the token of a job starts none.",
  );
});

test("the branch of the run gives the gates and the merge request", () => {
  const produced = { jobs: [job(1, "factory-produce", "success")], log: passedRun };
  const branch = (gates: string, mr: string) => ({
    pipeline: { id: 42, status: "running", web_url: `${base}/pipelines/42` },
    jobs: [job(2, "factory-gates", gates), job(3, "factory-merge-request", mr)],
  });

  const running = fromGitLab(seen({ ...produced, branch: branch("running", "created") }));
  expect(states(running)).toEqual(["Produce: passed", "Gates: working", "Merge request: waiting"]);
  expect(running.message).toBe("The gates run again on a clean machine.");

  const open = fromGitLab(
    seen({
      ...produced,
      branch: branch("success", "success"),
      mergeRequest: { iid: 8, title: "SHOP-12: Customers can cancel an order", state: "opened", web_url: "https://gitlab.example.com/shop/orders/-/merge_requests/8" },
    }),
  );
  expect(states(open)).toEqual(["Produce: passed", "Gates: passed", "Merge request: passed"]);
  expect(open.outcome).toBe("passed");
  expect(open.message).toBe("The merge request !8 is ready for review.");
  expect(open.phases[2].url).toBe("https://gitlab.example.com/shop/orders/-/merge_requests/8");
  expect(open.links.map((l) => l.label)).toEqual(["Pipeline", "Pipeline of the branch", "Merge request"]);
});

test("gates that fail on a clean machine open no merge request", () => {
  const w = fromGitLab(
    seen({
      jobs: [job(1, "factory-produce", "success")],
      log: passedRun,
      branch: { pipeline: { id: 42, status: "failed", web_url: "" }, jobs: [job(2, "factory-gates", "failed"), job(3, "factory-merge-request", "skipped")] },
    }),
  );

  expect(states(w)).toEqual(["Produce: passed", "Gates: failed", "Merge request: skipped"]);
  expect(w.outcome).toBe("failed");
  expect(w.message).toBe("The gates failed on a clean machine, so no merge request was opened. The log of the job factory-gates says which.");
});
