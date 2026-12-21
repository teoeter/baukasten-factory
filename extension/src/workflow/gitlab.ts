import type { Job, MergeRequest, Pipeline } from "../gitlab/api";
import { fail, parseLog } from "../gitlab/log";
import type { Link, Phase, State, Workflow } from "./model";

// The model of a run that GitLab runs. A run is two pipelines: the job
// factory-produce on the default branch, then the jobs factory-gates and
// factory-merge-request on the branch factory/<run id> that the first job
// pushed (docs/run-in-a-pipeline.md). The steps of the factory come from the
// log of the first job (ADR-0057).

/** The names of the jobs of the package gitlab-pipeline. */
export const jobNames = { produce: "factory-produce", gates: "factory-gates", mergeRequest: "factory-merge-request" };

/** What the extension read from GitLab about one run. */
export interface Seen {
  title: string;
  startedAt: string;
  pipeline: Pipeline;
  jobs: Job[];
  /** The log of the job factory-produce. Empty until it has one. */
  log: string;
  /** The newest pipeline of the branch of the run, with its jobs. Null until the branch has one. */
  branch: { pipeline: Pipeline; jobs: Job[] } | null;
  mergeRequest: MergeRequest | null;
}

/** The branch that a run commits on: BR-0403. */
export function branchOf(runId: string): string {
  return `factory/${runId}`;
}

const states: Record<string, State> = {
  success: "passed",
  failed: "failed",
  canceled: "failed",
  canceling: "failed",
  running: "working",
  skipped: "skipped",
};

const notes: Record<string, string> = {
  created: "not started yet",
  pending: "waits for a runner",
  preparing: "the runner prepares",
  waiting_for_resource: "waits for another run to end",
  scheduled: "scheduled",
  manual: "waits for a person to start it",
  canceled: "canceled",
  canceling: "canceled",
};

function phase(id: string, title: string, job: Job | undefined): Phase {
  return {
    id,
    title,
    state: job ? (states[job.status] ?? "waiting") : "waiting",
    note: job ? (notes[job.status] ?? "") : "",
    url: job?.web_url ?? "",
    nodes: [],
  };
}

/** The step that is at work, by its name, or empty. */
function atWork(produce: Phase): string {
  for (const node of produce.nodes) {
    if (node.kind === "loop" && node.state === "working") {
      const inner = node.steps.find((step) => step.state === "working");
      return inner ? `${inner.name}${node.note === "" ? "" : `, ${node.note}`}` : node.name;
    }
    if (node.state === "working") {
      return node.name;
    }
  }
  return "";
}

export function fromGitLab(seen: Seen): Workflow {
  const log = parseLog(seen.log);
  const produceJob = seen.jobs.find((job) => job.name === jobNames.produce);
  const produce = phase("produce", "Produce", produceJob);
  const gates = phase("gates", "Gates", seen.branch?.jobs.find((job) => job.name === jobNames.gates));
  const mergeRequest = phase("merge-request", "Merge request", seen.branch?.jobs.find((job) => job.name === jobNames.mergeRequest));
  produce.nodes = log.nodes;

  const links: Link[] = [{ label: "Pipeline", url: seen.pipeline.web_url }];
  const workflow: Workflow = {
    title: seen.title,
    runId: log.runId,
    startedAt: seen.startedAt,
    outcome: "working",
    message: "",
    phases: [produce, gates, mergeRequest],
    links,
    note: "",
  };
  const end = (outcome: "passed" | "failed", message: string): Workflow => ({ ...workflow, outcome, message });

  if (!produceJob) {
    // GitLab makes the jobs of a pipeline a moment after the pipeline.
    if (seen.jobs.length === 0 && ["created", "waiting_for_resource", "preparing", "pending", "running"].includes(seen.pipeline.status)) {
      return { ...workflow, message: "The pipeline is starting." };
    }
    produce.state = "failed";
    gates.state = "skipped";
    mergeRequest.state = "skipped";
    return end(
      "failed",
      `The pipeline started no run: it has no job ${jobNames.produce}. The job runs only on the default branch, with a request, in a project that includes the jobs of the factory.`,
    );
  }

  if (produce.state === "failed") {
    fail(produce.nodes);
    gates.state = "skipped";
    mergeRequest.state = "skipped";
    const why = produceJob.status === "failed" ? "failed" : "was canceled";
    return end("failed", log.failed !== "" ? `The run failed: ${log.failed}` : `The job ${jobNames.produce} ${why} before the factory reported a result. Its log says more.`);
  }
  if (produce.state === "skipped") {
    gates.state = "skipped";
    mergeRequest.state = "skipped";
    return end("failed", `GitLab skipped the job ${jobNames.produce}, so no run started.`);
  }
  if (produce.state !== "passed") {
    const step = atWork(produce);
    const waits = produce.note !== "" ? `The job ${jobNames.produce}: ${produce.note}.` : "The job sets up the factory.";
    return { ...workflow, message: step !== "" ? `The factory works at the step ${step}.` : waits };
  }

  // The change is produced and its branch is pushed.
  if (seen.branch) {
    links.push({ label: "Pipeline of the branch", url: seen.branch.pipeline.web_url });
  }
  if (seen.mergeRequest) {
    links.push({ label: "Merge request", url: seen.mergeRequest.web_url });
    mergeRequest.url = seen.mergeRequest.web_url;
  }
  if (gates.state === "failed") {
    mergeRequest.state = "skipped";
    return end("failed", `The gates failed on a clean machine, so no merge request was opened. The log of the job ${jobNames.gates} says which.`);
  }
  if (mergeRequest.state === "failed") {
    return end("failed", `The job ${jobNames.mergeRequest} failed, so the branch has no merge request. Its log says why.`);
  }
  if (seen.mergeRequest && (mergeRequest.state === "passed" || !seen.branch)) {
    mergeRequest.state = "passed";
    if (gates.state === "waiting" && !seen.branch) {
      gates.state = "skipped";
    }
    return end("passed", `The merge request !${seen.mergeRequest.iid} is ready for review.`);
  }
  if (mergeRequest.state === "passed") {
    return end("passed", "The merge request is open. GitLab does not show it to you: you may not be allowed to see it.");
  }
  if (!seen.branch) {
    const branch = log.runId === "" ? "of the run" : branchOf(log.runId);
    return {
      ...workflow,
      message: `The change is produced. The pipeline of the branch ${branch} has not started. A branch that was pushed with the token of a job starts none.`,
    };
  }
  return { ...workflow, message: gates.state === "passed" ? "The gates passed. The merge request is being opened." : "The gates run again on a clean machine." };
}
