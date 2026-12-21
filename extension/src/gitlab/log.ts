import type { LoopNode, Node, StepNode } from "../workflow/model";

// Reads the log of the job factory-produce. The job runs
// `factory produce --progress plain`, which prints one line for each event
// of the run: core/report/lines.go. These lines are an interface (ADR-0057):
// the files under core/runner/testdata/ hold them for the engine and for the
// test of this parser. A line that is not known here is skipped.

export interface LogRun {
  /** The id of the run. Empty until the log names it. */
  runId: string;
  /** The steps of the entry loop in the order of the run. A step that runs a loop is a LoopNode. */
  nodes: Node[];
  /** What the factory said when the run failed. Empty when it did not say so. */
  failed: string;
}

const patterns = {
  run: /^run (\S+)$/,
  failed: /^run failed: (.*)$/,
  pass: /^loop (\S+): pass (\d+) of (\d+), sent back by gate (\S+)\/(\S+)$/,
  taskStarted: /^task (\S+) \((\d+) of (\d+)\): (?:started|continues): /,
  agentStarted: /^step (\S+)\/(\S+): agent started, attempt (\d+) of (\d+)$/,
  agentFailed: /^step (\S+)\/(\S+): agent failed: /,
  action: /^step (\S+)\/(\S+): action \S+ /,
  step: /^step (\S+)\/(\S+): /,
  gate: /^gate (\S+)\/(\S+): (\w+)$/,
  noChecks: /^ {2}no checks attached$/,
};

/**
 * The lines of a job log without what GitLab adds: colours, the marks of a
 * section, a time stamp in front of each line, and carriage returns.
 */
export function clean(text: string): string[] {
  return text
    .replace(/section_(?:start|end):\d+:[^\r\n]*\r/g, "")
    .replace(/\u001b\[[0-9;]*[A-Za-z]/g, "")
    .replace(/\r\n?/g, "\n")
    .split("\n")
    .map((line) => line.replace(/^\d{4}-\d\d-\d\dT[\d:.]+Z \d\d[OE][+ ]?/, "").trimEnd());
}

export function parseLog(text: string): LogRun {
  const out: LogRun = { runId: "", nodes: [], failed: "" };
  /** The loop of the first step: its steps are the row of the graph. */
  let entry = "";
  /** The loop whose steps are running, until the gate of its step closes it. */
  let open: LoopNode | null = null;
  /** The task and the pass of the open loop, which make its note. */
  let task = "";
  let pass = "";
  /** The steps at which an agent or an action worked. A gate that passes with no work and no checks was skipped. */
  const worked = new Set<StepNode>();
  /** The step whose gate passed in the line before. */
  let gated: StepNode | null = null;

  const openLoop = (name: string): LoopNode => {
    if (open === null) {
      open = { kind: "loop", name, state: "working", note: "", steps: [] };
      out.nodes.push(open);
    } else if (open.name === "") {
      open.name = name;
    }
    return open;
  };
  const note = () => [task, pass].filter(Boolean).join(" · ");
  const step = (loop: string, name: string): StepNode => {
    if (entry === "") {
      entry = loop;
    }
    const row = loop === entry ? out.nodes : openLoop(loop).steps;
    for (let i = row.length - 1; i >= 0; i--) {
      const node = row[i];
      if (node.kind === "step" && node.name === name) {
        return node;
      }
    }
    const node: StepNode = { kind: "step", name, state: "waiting", note: "" };
    row.push(node);
    return node;
  };

  for (const line of clean(text)) {
    let found: RegExpExecArray | null;
    const afterGate = gated;
    gated = null;

    if ((found = patterns.failed.exec(line))) {
      out.failed = found[1];
    } else if ((found = patterns.run.exec(line))) {
      out.runId = found[1];
    } else if ((found = patterns.pass.exec(line))) {
      // The gate of a step sent its loop back: the loop of that step runs again.
      const [, loop, n, of, , owner] = found;
      const again = out.nodes.find((node): node is LoopNode => node.kind === "loop" && node.name === owner);
      open = again ?? openLoop(loop);
      open.state = "working";
      pass = `pass ${n} of ${of}`;
      task = "";
      open.note = note();
      for (const inner of open.steps) {
        inner.state = "waiting";
        inner.note = "";
      }
    } else if ((found = patterns.taskStarted.exec(line))) {
      // A task runs the loop once. The name of the loop comes with its first step.
      const loop = openLoop("");
      task = `task ${found[2]} of ${found[3]}`;
      loop.note = note();
      for (const inner of loop.steps) {
        inner.state = "waiting";
        inner.note = "";
      }
    } else if ((found = patterns.agentStarted.exec(line))) {
      const node = step(found[1], found[2]);
      node.state = "working";
      node.note = found[3] === "1" ? "" : `attempt ${found[3]} of ${found[4]}`;
      worked.add(node);
    } else if ((found = patterns.agentFailed.exec(line))) {
      step(found[1], found[2]).state = "failed";
    } else if ((found = patterns.action.exec(line))) {
      const node = step(found[1], found[2]);
      if (node.state === "waiting") {
        node.state = "working";
      }
      worked.add(node);
    } else if ((found = patterns.step.exec(line))) {
      step(found[1], found[2]);
    } else if ((found = patterns.gate.exec(line))) {
      const [, loop, name, status] = found;
      if (entry === "") {
        entry = loop;
      }
      const owner = loop === entry && open !== null && !out.nodes.some((node) => node.kind === "step" && node.name === name);
      if (owner && open !== null) {
        // The gate of the step that runs the open loop: it names the loop and closes it.
        open.name = name;
        open.state = status === "PASS" ? "passed" : status === "FAIL" ? "failed" : "waiting";
        open = null;
        task = "";
        pass = "";
      } else {
        const node = step(loop, name);
        if (status === "PASS") {
          node.state = "passed";
          gated = node;
        } else if (status === "FAIL") {
          node.state = "failed";
        } else {
          // PENDING: the gate waits for a person.
          node.state = "waiting";
          node.note = "waits for a person";
        }
      }
    } else if (patterns.noChecks.test(line) && afterGate !== null && !worked.has(afterGate)) {
      afterGate.state = "skipped";
    }
  }

  // A loop that is still open is named by its own name until its step closes it.
  if (out.failed !== "") {
    fail(out.nodes);
  }
  return out;
}

/** Marks what was at work as failed: the run ended, so nothing works any more. */
export function fail(nodes: Node[]): void {
  for (const node of nodes) {
    if (node.state === "working") {
      node.state = "failed";
    }
    if (node.kind === "loop") {
      const before = node.steps.some((inner) => inner.state === "failed");
      fail(node.steps);
      if (before || node.steps.some((inner) => inner.state === "failed")) {
        node.state = node.state === "passed" ? "passed" : "failed";
      }
    }
  }
}
