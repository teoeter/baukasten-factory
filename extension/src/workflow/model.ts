// The model of the graph: what the panel draws and what the comment says.
// It is built from the data of GitLab (gitlab.ts) or from a run of the web
// API (factory.ts). The extension holds no rule of the factory: a state here
// is what one of the two said (ADR-0055).

/** The state of a phase, a step or a loop. */
export type State = "waiting" | "working" | "passed" | "failed" | "skipped";

/** One step of the factory. note says the attempt, when it is not the first. */
export interface StepNode {
  kind: "step";
  name: string;
  state: State;
  note: string;
}

/** A step that runs a loop, with the steps of that loop. note says the task and the pass at work. */
export interface LoopNode {
  kind: "loop";
  name: string;
  state: State;
  note: string;
  steps: StepNode[];
}

export type Node = StepNode | LoopNode;

/** One phase of a run: a job of the pipeline, or the run of the web API. */
export interface Phase {
  id: string;
  title: string;
  state: State;
  note: string;
  /** Where the phase can be read in full. Empty when it has no page yet. */
  url: string;
  nodes: Node[];
}

export interface Link {
  label: string;
  url: string;
}

export interface Workflow {
  /** The first line of the request: the key and the title of the ticket. */
  title: string;
  /** The id of the run of the factory. Empty until the log names it. */
  runId: string;
  startedAt: string;
  outcome: "working" | "passed" | "failed";
  /** One sentence that says where the run stands. */
  message: string;
  phases: Phase[];
  links: Link[];
  /** What went wrong beside the run: a comment that was not written, a person who is signed out. */
  note: string;
}

/** Something that failed, said so that the person knows what to do. */
export interface Problem {
  message: string;
  link?: Link;
  /** The settings page is where the person repairs it. */
  settings?: boolean;
}

/** An error that carries a Problem. Every call of a site throws only this. */
export class Trouble extends Error {
  readonly problem: Problem;
  constructor(problem: Problem) {
    super(problem.message);
    this.problem = problem;
  }
}

/** The Problem of anything that was thrown. */
export function problemOf(thrown: unknown): Problem {
  if (thrown instanceof Trouble) {
    return thrown.problem;
  }
  return { message: thrown instanceof Error ? thrown.message : String(thrown) };
}

/** The words of a state, as the graph and the comment say them. */
export const stateText: Record<State, string> = {
  waiting: "waiting",
  working: "at work",
  passed: "passed",
  failed: "failed",
  skipped: "skipped",
};

/** Whether a run has ended, so that nothing reads it again. */
export function ended(workflow: Workflow | null): boolean {
  return workflow !== null && workflow.outcome !== "working";
}
