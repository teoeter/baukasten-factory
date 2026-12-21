// The words that the live view puts on a run and its steps. They are the
// words of the artboard "Live: the factory as one map". No rule of the
// factory is here: each word says what the web API gave.
import type { Attempt, ConsoleLine, FactoryStep, Run, RunEvent, RunStep, RunSummary, SessionLimits, StepState } from "../api/types";
import { keyOf } from "../api/types";
import type { Tone } from "../ui/Chip";
import { clock, cut, listOf } from "../ui/format";

export interface Word {
  text: string;
  tone: Tone;
}

/** Whether a person decides at the gate of a step. */
function asksAPerson(step: FactoryStep | undefined): boolean {
  return step?.checks.some((c) => c.type === "approval") ?? false;
}

/** The words below the name of a step on the map. */
export function labelOf(state: StepState, step: FactoryStep | undefined, run: Run | undefined): string {
  switch (state) {
    case "passed":
      return "passed";
    case "works":
      return "works now";
    case "loop":
      return run?.task && step && run.task.step === keyOf(step)
        ? `task ${run.task.index} of ${run.task.total}`
        : "runs its loop";
    case "failed":
      return "failed";
    case "awaiting-approval":
      return "waits for you";
    case "skipped":
      return "skipped";
    case "todo":
      return asksAPerson(step) ? "a person" : "to do";
  }
}

/** The chip of a step in its panel. */
export function stateOf(state: StepState, step: FactoryStep | undefined): Word {
  switch (state) {
    case "passed":
      return { text: "Passed", tone: "ok" };
    case "works":
      return { text: "Works now", tone: "rest" };
    case "loop":
      return { text: "Runs its loop", tone: "rest" };
    case "failed":
      return { text: "Failed", tone: "bad" };
    case "awaiting-approval":
      return { text: "Waits for a person", tone: "wait" };
    case "skipped":
      return { text: "Skipped", tone: "rest" };
    case "todo":
      return asksAPerson(step) ? { text: "Will wait for a person", tone: "wait" } : { text: "To do", tone: "rest" };
  }
}

/** The chip of a run. */
export function statusOf(run: Run): Word {
  switch (run.status) {
    case "running":
      return { text: "Works now", tone: "rest" };
    case "completed":
      return { text: "Completed", tone: "ok" };
    case "failed":
      return { text: "Failed", tone: "bad" };
    case "awaiting-approval":
      return { text: "Waits for a person", tone: "wait" };
    case "stopped":
      return { text: "Stopped", tone: "rest" };
  }
}

/** One sentence on what a step is for, when the factory gives none. */
export function whatOf(step: FactoryStep): string {
  if (step.description) {
    return step.description;
  }
  if (step.runs_loop) {
    return step.per_task
      ? `This step runs the ${step.runs_loop} loop once for each task, then checks the whole change.`
      : `This step runs the ${step.runs_loop} loop, then its own gate.`;
  }
  if (step.packages.length === 0) {
    return "No package extends this step yet.";
  }
  if (!step.agent) {
    return asksAPerson(step)
      ? "The gate asks a person to approve the change."
      : "No package gives guidance to this step, so no agent starts here.";
  }
  const checks = step.checks.length;
  return checks === 0
    ? "An agent does the work of this step. No check is attached to its gate."
    : `An agent does the work of this step. ${checks === 1 ? "1 check decides" : `${checks} checks decide`} at its gate.`;
}

/** The row "Attempts" of a step. */
export function attemptsOf(step: FactoryStep, at: RunStep | undefined): string {
  if (!step.agent) {
    return "No agent";
  }
  return `${at?.attempts ?? 0} of ${step.max_attempts}`;
}

/** The row "Passes of the loop" of a step. above is the step that runs the loop of the step. */
export function passesOf(step: FactoryStep, at: RunStep | undefined, above: FactoryStep | undefined): string {
  const passes = at?.passes ?? 0;
  if (step.runs_loop) {
    if (passes === 0) {
      return "None yet";
    }
    return at?.state === "loop" ? `${passes} so far` : `${passes}`;
  }
  if (!above) {
    return "Not in a loop";
  }
  if (passes === 0) {
    return "None yet";
  }
  return above.per_task ? `${passes}, one for each task` : `${passes}`;
}

/** What happens now, in one sentence. */
export function nowOf(run: Run, steps: FactoryStep[]): string {
  const find = (state: StepState) => run.steps.find((s) => s.state === state);
  switch (run.status) {
    case "running": {
      const at = find("works");
      if (!at) {
        return "The run is at work.";
      }
      const step = steps.find((s) => keyOf(s) === keyOf(at));
      return step && !step.agent ? `The gate of ${at.step} runs.` : `The agent of ${at.step} works.`;
    }
    case "completed":
      return "Every step passed its gate.";
    case "awaiting-approval": {
      const at = find("awaiting-approval");
      return at ? `The gate of ${at.step} waits for a person.` : "A gate waits for a person.";
    }
    case "failed":
    case "stopped":
      return sentence(run.message) || (run.status === "failed" ? "The run failed." : "The run was stopped.");
  }
}

// A message of the engine as a sentence: with a capital and a full stop.
function sentence(message: string): string {
  const text = message.trim();
  if (!text) {
    return "";
  }
  const start = text[0].toUpperCase() + text.slice(1);
  return /[.!?]$/.test(start) ? start : `${start}.`;
}

/** One event of a run as a sentence. */
export function eventOf(event: RunEvent): string {
  switch (event.kind) {
    case "gate":
      if (event.status === "pass") {
        return `The gate of ${event.step} passed`;
      }
      if (event.status === "pending") {
        return `The gate of ${event.step} waits for a person`;
      }
      return event.max_attempts > 0 && event.attempt > 0
        ? `The gate of ${event.step} failed, attempt ${event.attempt} of ${event.max_attempts}`
        : `The gate of ${event.step} failed`;
    case "refused":
      return `A tool call was refused at ${event.step}: ${cut(event.detail, 60)}`;
    case "agent-failed":
      return `The session of ${event.step} failed: ${cut(event.detail, 60)}`;
    case "action-failed":
      return `An action failed at ${event.step}: ${cut(event.detail, 60)}`;
    case "started":
      return event.detail ? `${event.detail} started the run` : "The run started";
    case "continued":
      return event.detail ? `${event.detail} continued the run` : "The run continued";
    case "stopped": {
      const where = event.step ? ` at ${event.step}` : "";
      return event.detail ? `${event.detail} stopped the run${where}` : `The run stopped${where}`;
    }
    case "left":
      return event.detail ? `${event.detail} left the run as it is` : "The run was left as it is";
  }
}

/**
 * The step a person wants to see first: the one at work, else the one that
 * failed or waits, else the first.
 */
export function stepThatMatters(steps: FactoryStep[], run: Run | undefined): FactoryStep {
  for (const state of ["works", "awaiting-approval", "failed"]) {
    const at = run?.steps.find((s) => s.state === state);
    const step = at && steps.find((s) => keyOf(s) === keyOf(at));
    if (step) {
      return step;
    }
  }
  return steps[0];
}

/** The kinds of line that the console in full screen can show alone. */
/** What a line is about. "said" is what another person or the agent said: no filter shows it alone. */
export type LineGroup = "files" | "shell" | "yours" | "said";

/** One line as a console shows it. */
export interface ShownLine {
  key: string;
  /** The moment of the line. Empty when it has none. */
  at: string;
  /** The word in the second column: the tool, or who speaks. */
  kind: string;
  text: string;
  output: string;
  group: LineGroup;
  /** The name of the person who wrote a prompt. */
  by?: string;
}

/** A line of the record of a session as a line of the console: a tool call, a prompt of a person, or the answer of the agent. */
export function lineOf(line: ConsoleLine): ShownLine {
  const shell = line.tool === "Bash";
  let output = line.output;
  if (line.cut) {
    output += line.kind === "call" ? "\n… the output was longer and is cut here" : "\n… the text was longer and is cut here";
  }
  if (line.kind === "prompt") {
    return {
      key: `call-${line.n}`,
      at: line.at,
      kind: line.by || "A person",
      text: line.failed ? `${line.detail}  (the session ended before it took this prompt)` : line.detail,
      output: output || line.detail,
      group: "said",
      by: line.by,
    };
  }
  if (line.kind === "answer") {
    return { key: `call-${line.n}`, at: line.at, kind: "Agent", text: line.detail, output: output || line.detail, group: "said" };
  }
  if (line.refused) {
    return {
      key: `call-${line.n}`,
      at: line.at,
      kind: "Refused",
      text: `${line.tool}(${line.detail})  denied by the runner settings`,
      output,
      group: "shell",
    };
  }
  return {
    key: `call-${line.n}`,
    at: line.at,
    kind: line.tool,
    text: line.failed ? `${line.detail}  (failed)` : line.detail,
    output,
    group: shell ? "shell" : "files",
  };
}

/** The colour of the second column of a line of the console. The console is dark in both themes. */
export function colourOf(kind: string): string {
  switch (kind) {
    case "Bash":
    case "Action":
      return "#ffcc00";
    case "Refused":
      return "#ff9396";
    case "You":
      return "#93edae";
    case "Agent":
      return "#ffffff";
    case "Factory":
      return "#a6d8d9";
    default:
      return "#70bfc2";
  }
}

/** The row "Tool calls" of a session. */
export function callsOf(attempt: Attempt): string {
  if (!attempt.console_kept) {
    return "Not kept";
  }
  if (attempt.calls === 0) {
    return "None";
  }
  return `${attempt.calls}, ${attempt.refused === 0 ? "none" : attempt.refused} refused`;
}

/** What the agent of a step may do, and what it may not change. */
export function mayOf(limits: SessionLimits): string {
  const may = limits.tools.length > 0 ? `It may use ${listOf(limits.tools)}.` : "The runner settings give it no tool.";
  const not = [...limits.protect, "anything that judges it"];
  return `${may} It may not change ${not.length === 1 ? not[0] : `${limits.protect.join(", ")}, or ${not[not.length - 1]}`}.`;
}

/** The chip of a session. */
export function sessionOf(attempt: Attempt): Word {
  if (attempt.live) {
    return attempt.session ? { text: "Its gate runs", tone: "rest" } : { text: "Works now", tone: "rest" };
  }
  if (attempt.session?.error) {
    return { text: "Failed", tone: "bad" };
  }
  switch (attempt.gate?.status) {
    case "pass":
      return { text: "Passed its gate", tone: "ok" };
    case "fail":
      return { text: "Failed its gate", tone: "bad" };
    case "pending":
      return { text: "Waits for a person", tone: "wait" };
    default:
      return { text: "Ended", tone: "rest" };
  }
}

/** A part of what the engine wrote for an agent: a heading and the text below it. */
export interface Part {
  name: string;
  text: string;
}

/**
 * The parts of a text that the engine wrote in Markdown, one for each
 * heading of the second level. What stands before the first such heading is
 * a part without a name.
 */
export function partsOf(markdown: string): Part[] {
  const parts: Part[] = [];
  let current: Part = { name: "", text: "" };
  for (const line of markdown.split("\n")) {
    const heading = /^##\s+(.*)$/.exec(line);
    if (heading) {
      parts.push(current);
      current = { name: heading[1].trim(), text: "" };
    } else {
      current.text += `${line}\n`;
    }
  }
  parts.push(current);
  return parts
    .map((p) => ({ name: p.name, text: p.text.replace(/^#\s+/, "").trim() }))
    .filter((p) => p.name !== "" || p.text !== "");
}

/** The result of a check in the tab "Its gate". */
export function resultOf(status: string, state: StepState | undefined): { text: string; tone: "pass" | "fail" | "wait" } {
  if (status === "pass") {
    return { text: "pass", tone: "pass" };
  }
  if (status === "") {
    return { text: state === "works" ? "next" : "to do", tone: "wait" };
  }
  if (status === "fail" || status === "error") {
    return { text: status, tone: "fail" };
  }
  return { text: status, tone: "wait" };
}

/** One tab of the row of the runs at work. */
export interface RunTab {
  id: string;
  /** The name of the run, cut to the room of a tab. */
  name: string;
  /** The time at which the run started. Empty unless another tab has the same name. */
  started: string;
  /** How many steps passed, as "2 of 5". */
  passed: string;
  /** What a screen reader calls the tab: the whole name. */
  label: string;
  to: string;
}

// How many characters of a name a tab shows.
const nameFits = 40;

/**
 * The tabs of the runs at work, in the order in which the runs started, so
 * that a tab keeps its place. A run is named by the first line of its
 * request, or by its id when it has none. timeZone is for the tests.
 */
export function tabsOf(runs: RunSummary[], timeZone?: string): RunTab[] {
  const inOrder = [...runs].sort((a, b) => Date.parse(a.started_at) - Date.parse(b.started_at) || a.id.localeCompare(b.id));
  const names = inOrder.map((run) => run.title || run.id);
  return inOrder.map((run, i) => {
    const shared = names.filter((name) => name === names[i]).length > 1;
    const started = shared ? clock(run.started_at, timeZone) : "";
    const passed = `${run.steps_passed} of ${run.steps_total}`;
    return {
      id: run.id,
      name: cut(names[i], nameFits),
      started,
      passed,
      label: `${names[i]}${started ? `, started at ${started}` : ""}, ${passed} steps passed`,
      to: `/runs/${encodeURIComponent(run.id)}`,
    };
  });
}
