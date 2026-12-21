import type { ApiRun, ApiStep } from "../factory/api";
import type { Node, State, StepNode, Workflow } from "./model";

// The model of a run that the web API runs: one phase, with the steps as
// `GET /runs/{id}` gives them (api/openapi.yaml).

const states: Record<ApiStep["state"], State> = {
  todo: "waiting",
  works: "working",
  loop: "working",
  passed: "passed",
  failed: "failed",
  "awaiting-approval": "waiting",
  skipped: "skipped",
};

function stepNode(step: ApiStep): StepNode {
  const notes = [
    step.state === "awaiting-approval" ? "waits for a person" : "",
    step.attempts > 1 ? `attempt ${step.attempts} of ${step.max_attempts}` : "",
  ];
  return { kind: "step", name: step.step, state: states[step.state], note: notes.filter(Boolean).join(" · ") };
}

/** The steps of a run as the row of the graph. The steps of a loop come before the step that runs it. */
export function nodesOf(run: ApiRun): Node[] {
  // The run lists its steps in the order the factory reaches their gates,
  // so the last one is a step of the entry loop.
  const entry = run.steps.at(-1)?.loop ?? "";
  const nodes: Node[] = [];
  let inner: StepNode[] = [];
  for (const step of run.steps) {
    if (step.loop !== entry) {
      inner.push(stepNode(step));
      continue;
    }
    if (inner.length === 0) {
      nodes.push(stepNode(step));
      continue;
    }
    const task = run.task !== null && run.task.step === `${step.loop}/${step.step}` ? `task ${run.task.index} of ${run.task.total}` : "";
    const pass = step.passes > 1 ? `pass ${step.passes}` : "";
    nodes.push({ kind: "loop", name: step.step, state: states[step.state], note: [task, pass].filter(Boolean).join(" · "), steps: inner });
    inner = [];
  }
  return nodes;
}

/** base is the address of the web API, which also serves the web UI. */
export function fromRun(run: ApiRun, base: string): Workflow {
  const url = `${base}/runs/${encodeURIComponent(run.id)}`;
  const nodes = nodesOf(run);
  const phaseState: Record<ApiRun["status"], State> = {
    running: "working",
    completed: "passed",
    failed: "failed",
    stopped: "failed",
    "awaiting-approval": "waiting",
  };
  const working = run.steps.find((step) => step.state === "works");
  const messages: Record<ApiRun["status"], string> = {
    running: working ? `The factory works at the step ${working.step}.` : "The factory works.",
    completed: "The run is completed. The change is a commit on the branch of the run.",
    failed: run.message !== "" ? `The run failed: ${run.message}` : "The run failed. The web UI says why.",
    stopped: "The run was stopped. Continue it in the web UI.",
    "awaiting-approval": "The run waits for a person. Decide in the web UI.",
  };
  return {
    title: run.title,
    runId: run.id,
    startedAt: run.started_at,
    outcome: run.status === "completed" ? "passed" : run.status === "failed" || run.status === "stopped" ? "failed" : "working",
    message: messages[run.status],
    phases: [{ id: "run", title: "Factory run", state: phaseState[run.status], note: run.status === "awaiting-approval" ? "waits for a person" : "", url, nodes }],
    links: [{ label: "Run in the web UI", url }],
    note: "",
  };
}
